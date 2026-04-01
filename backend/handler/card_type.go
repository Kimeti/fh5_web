package handler

import (
	"net/http"

	"fh5_web/database"
	"fh5_web/model"

	"github.com/gin-gonic/gin"
)

func ListCardTypes(c *gin.Context) {
	var types []model.CardType
	database.DB.Order("id asc").Find(&types)

	// Attach card count per type
	type countResult struct {
		CardTypeID uint
		Count      int64
	}
	var counts []countResult
	database.DB.Model(&model.Card{}).Select("card_type_id, count(*) as count").Group("card_type_id").Scan(&counts)
	countMap := make(map[uint]int64)
	for _, cr := range counts {
		countMap[cr.CardTypeID] = cr.Count
	}

	type cardTypeWithCount struct {
		model.CardType
		CardCount int64 `json:"card_count"`
	}
	result := make([]cardTypeWithCount, len(types))
	for i, t := range types {
		result[i] = cardTypeWithCount{CardType: t, CardCount: countMap[t.ID]}
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

func CreateCardType(c *gin.Context) {
	var ct model.CardType
	if err := c.ShouldBindJSON(&ct); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	if ct.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "名称不能为空"})
		return
	}
	if err := database.DB.Create(&ct).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": ct})
}

func UpdateCardType(c *gin.Context) {
	id := c.Param("id")
	var ct model.CardType
	if err := database.DB.First(&ct, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "类型不存在"})
		return
	}
	var req model.CardType
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	ct.Name = req.Name
	ct.Description = req.Description
	database.DB.Save(&ct)
	c.JSON(http.StatusOK, gin.H{"data": ct})
}

func DeleteCardType(c *gin.Context) {
	id := c.Param("id")
	var count int64
	database.DB.Model(&model.Card{}).Where("card_type_id = ?", id).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该类型下还有卡密，无法删除"})
		return
	}
	database.DB.Delete(&model.CardType{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}
