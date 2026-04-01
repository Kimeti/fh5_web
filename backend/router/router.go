package router

import (
	"fh5_web/handler"
	"fh5_web/middleware"

	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine) {
	r.Use(middleware.CORSMiddleware())

	// === Public API (Front-end) ===
	api := r.Group("/api")
	{
		api.POST("/verify", handler.VerifyCard)
		api.POST("/submit", handler.SubmitTask)
		api.GET("/task/:id", handler.GetTaskStatus)
		api.GET("/tasks", handler.GetTasksByCard)
	}

	// === Auth ===
	r.POST("/api/login", handler.Login)

	// === Admin API (requires JWT) ===
	admin := r.Group("/api/admin")
	admin.Use(middleware.AuthMiddleware())
	{
		admin.GET("/info", handler.GetAdminInfo)

		// Card Types
		admin.GET("/card-types", handler.ListCardTypes)
		admin.POST("/card-types", handler.CreateCardType)
		admin.PUT("/card-types/:id", handler.UpdateCardType)
		admin.DELETE("/card-types/:id", handler.DeleteCardType)

		// Cards
		admin.GET("/cards", handler.ListCards)
		admin.POST("/cards/batch", handler.BatchGenerateCards)
		admin.POST("/cards/batch-delete", handler.BatchDeleteCards)
		admin.PUT("/cards/:id/toggle", handler.ToggleCardStatus)
		admin.DELETE("/cards/:id", handler.DeleteCard)

		// Devices
		admin.GET("/devices", handler.ListDevices)
		admin.GET("/devices/stats", handler.GetDeviceStats)
		admin.DELETE("/devices/:id", handler.DeleteDevice)

		// Tasks
		admin.GET("/tasks", handler.ListAllTasks)
	}

	// === WebSocket (Device Client) ===
	r.GET("/ws/device", handler.HandleDeviceWS)
}
