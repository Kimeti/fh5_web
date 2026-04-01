package database

import (
	"log"
	"os"
	"path/filepath"

	"fh5_web/config"
	"fh5_web/model"

	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Init() {
	dbPath := config.Cfg.DBPath

	// Ensure data directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
	}

	var err error
	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect database: %v", err)
	}

	// Auto migrate
	err = DB.AutoMigrate(
		&model.Admin{},
		&model.CardType{},
		&model.Card{},
		&model.Device{},
		&model.Task{},
	)
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// Create default admin if not exists
	var count int64
	DB.Model(&model.Admin{}).Count(&count)
	if count == 0 {
		hash, _ := bcrypt.GenerateFromPassword([]byte(config.Cfg.AdminPass), bcrypt.DefaultCost)
		admin := model.Admin{
			Username:     config.Cfg.AdminUser,
			PasswordHash: string(hash),
		}
		DB.Create(&admin)
		log.Printf("Default admin created: %s", config.Cfg.AdminUser)
	}
}
