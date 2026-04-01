package handler

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"fh5_web/database"
	"fh5_web/model"

	"github.com/gin-gonic/gin"
)

type BatchGenerateRequest struct {
	CardTypeID uint       `json:"card_type_id" binding:"required"`
	Count      int        `json:"count" binding:"required,min=1,max=1000"`
	ExpiresAt  *time.Time `json:"expires_at"`
}

func ListCards(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	search := c.Query("search")
	status := c.Query("status")
	cardTypeID := c.Query("card_type_id")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	query := database.DB.Model(&model.Card{})
	if search != "" {
		query = query.Where("code LIKE ?", search+"%")
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if cardTypeID != "" {
		query = query.Where("card_type_id = ?", cardTypeID)
	}

	var total int64
	query.Count(&total)

	var cards []model.Card
	if page == 1 {
		query.Preload("CardType").Order("id asc").Limit(pageSize).Find(&cards)
	} else {
		// Keyset pagination: find the last ID of previous page via subquery
		var lastID uint
		query.Select("id").Order("id asc").Offset((page - 1) * pageSize).Limit(1).Scan(&lastID)
		if lastID > 0 {
			query.Preload("CardType").Where("id >= ?", lastID).Order("id asc").Limit(pageSize).Find(&cards)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      cards,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func BatchGenerateCards(c *gin.Context) {
	var req BatchGenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	// Verify card type exists
	var ct model.CardType
	if err := database.DB.First(&ct, req.CardTypeID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "卡密类型不存在"})
		return
	}

	cards := make([]model.Card, 0, req.Count)
	for i := 0; i < req.Count; i++ {
		code := generateCardCode()
		card := model.Card{
			Code:       code,
			CardTypeID: req.CardTypeID,
			MaxUses:    1,
			Status:     "active",
			ExpiresAt:  req.ExpiresAt,
		}
		cards = append(cards, card)
	}

	if err := database.DB.CreateInBatches(cards, 100).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("成功生成 %d 张卡密", req.Count),
		"count":   req.Count,
	})
}

func ToggleCardStatus(c *gin.Context) {
	id := c.Param("id")
	var card model.Card
	if err := database.DB.First(&card, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "卡密不存在"})
		return
	}

	if card.Status == "active" {
		card.Status = "disabled"
	} else {
		card.Status = "active"
	}
	database.DB.Save(&card)
	c.JSON(http.StatusOK, gin.H{"data": card})
}

func DeleteCard(c *gin.Context) {
	id := c.Param("id")
	database.DB.Delete(&model.Card{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

type BatchDeleteRequest struct {
	IDs []uint `json:"ids" binding:"required"`
}

func BatchDeleteCards(c *gin.Context) {
	var req BatchDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil || len(req.IDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择要删除的卡密"})
		return
	}
	database.DB.Where("id IN ?", req.IDs).Delete(&model.Card{})
	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("成功删除 %d 张卡密", len(req.IDs))})
}

func generateCardCode() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}
