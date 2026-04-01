package handler

import (
	"net/http"
	"strconv"

	"fh5_web/database"
	"fh5_web/model"

	"github.com/gin-gonic/gin"
)

type VerifyCardRequest struct {
	Code string `json:"code" binding:"required"`
}

type SubmitTaskRequest struct {
	Code             string `json:"code" binding:"required"`
	Account          string `json:"account" binding:"required"`
	Password         string `json:"password" binding:"required"`
	PurchaseQuantity int    `json:"purchase_quantity" binding:"required,min=1"`
}

// VerifyCard validates a card code (front-end step 1)
func VerifyCard(c *gin.Context) {
	var req VerifyCardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入卡密"})
		return
	}

	var card model.Card
	if err := database.DB.Preload("CardType").Where("code = ?", req.Code).First(&card).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "卡密不存在"})
		return
	}

	valid, msg := card.IsValid()
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"valid":      true,
		"card_type":  card.CardType.Name,
		"remaining":  card.MaxUses - card.UsedCount,
		"expires_at": card.ExpiresAt,
	})
}

// SubmitTask creates a new task (front-end step 2)
func SubmitTask(c *gin.Context) {
	var req SubmitTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	// Verify card
	var card model.Card
	if err := database.DB.Where("code = ?", req.Code).First(&card).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "卡密不存在"})
		return
	}

	valid, msg := card.IsValid()
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}

	// Create task (may or may not have a device)
	task := model.Task{
		CardID:           card.ID,
		Account:          req.Account,
		Password:         req.Password,
		PurchaseQuantity: req.PurchaseQuantity,
		Status:           "queued",
		IPAddress:        c.ClientIP(),
	}

	// Update card usage
	card.UsedCount++
	database.DB.Save(&card)

	// Try to find a free device
	var device model.Device
	hasDevice := database.DB.Where("status = ?", "online").First(&device).Error == nil

	if hasDevice {
		task.DeviceID = &device.ID
	}

	if err := database.DB.Create(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建任务失败"})
		return
	}

	// If a device is available, dispatch immediately
	if hasDevice {
		taskPayload := TaskPayload{
			TaskID:           task.ID,
			Account:          req.Account,
			Password:         req.Password,
			PurchaseQuantity: req.PurchaseQuantity,
		}
		database.DB.Model(&device).Update("status", "busy")
		if err := DeviceManager.SendTask(device.DeviceCode, taskPayload); err != nil {
			// Device disconnected, keep task queued
			task.DeviceID = nil
			database.DB.Save(&task)
			database.DB.Model(&device).Update("status", "offline")
			c.JSON(http.StatusOK, gin.H{
				"task_id": task.ID,
				"status":  "queued",
				"device":  "",
				"message": "任务已加入排队，等待空闲设备",
			})
			return
		}
		task.Status = "running"
		database.DB.Save(&task)
		c.JSON(http.StatusOK, gin.H{
			"task_id": task.ID,
			"status":  "running",
			"device":  device.Name,
			"message": "任务已下发到设备",
		})
		return
	}

	// No device available, task stays queued
	c.JSON(http.StatusOK, gin.H{
		"task_id": task.ID,
		"status":  "queued",
		"device":  "",
		"message": "任务已加入排队，等待空闲设备",
	})
}

// GetTaskStatus returns task status by ID
func GetTaskStatus(c *gin.Context) {
	taskID := c.Param("id")
	var task model.Task
	if err := database.DB.Preload("Device").First(&task, taskID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "任务不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": task})
}

// GetTasksByCard returns all tasks for a card code
func GetTasksByCard(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供卡密"})
		return
	}

	var card model.Card
	if err := database.DB.Where("code = ?", code).First(&card).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "卡密不存在"})
		return
	}

	var tasks []model.Task
	database.DB.Preload("Device").Where("card_id = ?", card.ID).Order("id asc").Find(&tasks)

	c.JSON(http.StatusOK, gin.H{
		"data":      tasks,
		"remaining": card.MaxUses - card.UsedCount,
	})
}

// ListAllTasks returns all tasks (admin)
func ListAllTasks(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	status := c.Query("status")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	query := database.DB.Model(&model.Task{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	query.Count(&total)

	var tasks []model.Task
	if page == 1 {
		query.Preload("Card").Preload("Device").Order("id asc").Limit(pageSize).Find(&tasks)
	} else {
		var lastID uint
		query.Select("id").Order("id asc").Offset((page - 1) * pageSize).Limit(1).Scan(&lastID)
		if lastID > 0 {
			query.Preload("Card").Preload("Device").Where("id >= ?", lastID).Order("id asc").Limit(pageSize).Find(&tasks)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      tasks,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}
