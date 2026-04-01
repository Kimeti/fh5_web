package main

import (
	"log"

	"fh5_web/config"
	"fh5_web/database"
	"fh5_web/router"

	"github.com/gin-gonic/gin"
)

func main() {
	config.Init()
	database.Init()

	r := gin.Default()
	router.Setup(r)

	log.Printf("Server starting on %s", config.Cfg.Port)
	if err := r.Run(config.Cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
