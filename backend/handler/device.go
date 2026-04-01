package handler

import (
	"net/http"
	"strconv"

	"fh5_web/database"
	"fh5_web/model"

	"github.com/gin-gonic/gin"
)

type deviceWithTask struct {
	model.Device
	CurrentTask *taskBrief `json:"current_task"`
}

type taskBrief struct {
	ID      uint   `json:"id"`
	Account string `json:"account"`
	Status  string `json:"status"`
}

func ListDevices(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	status := c.Query("status")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	query := database.DB.Model(&model.Device{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	query.Count(&total)

	var devices []model.Device
	if page == 1 {
		query.Order("id asc").Limit(pageSize).Find(&devices)
	} else {
		var lastID uint
		query.Select("id").Order("id asc").Offset((page - 1) * pageSize).Limit(1).Scan(&lastID)
		if lastID > 0 {
			query.Where("id >= ?", lastID).Order("id asc").Limit(pageSize).Find(&devices)
		}
	}

	// Attach current running task for busy devices
	result := make([]deviceWithTask, len(devices))
	var busyIDs []uint
	for i, d := range devices {
		result[i] = deviceWithTask{Device: d}
		if d.Status == "busy" {
			busyIDs = append(busyIDs, d.ID)
		}
	}
	if len(busyIDs) > 0 {
		var tasks []model.Task
		database.DB.Where("device_id IN ? AND status = ?", busyIDs, "running").Find(&tasks)
		taskMap := make(map[uint]*taskBrief)
		for _, t := range tasks {
			if t.DeviceID != nil {
				taskMap[*t.DeviceID] = &taskBrief{ID: t.ID, Account: t.Account, Status: t.Status}
			}
		}
		for i := range result {
			if tb, ok := taskMap[result[i].ID]; ok {
				result[i].CurrentTask = tb
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func GetDeviceStats(c *gin.Context) {
	var total, online, offline, busy int64
	database.DB.Model(&model.Device{}).Count(&total)
	database.DB.Model(&model.Device{}).Where("status = ?", "online").Count(&online)
	database.DB.Model(&model.Device{}).Where("status = ?", "offline").Count(&offline)
	database.DB.Model(&model.Device{}).Where("status = ?", "busy").Count(&busy)

	c.JSON(http.StatusOK, gin.H{
		"total":   total,
		"online":  online,
		"offline": offline,
		"busy":    busy,
	})
}

func DeleteDevice(c *gin.Context) {
	id := c.Param("id")
	database.DB.Delete(&model.Device{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}
