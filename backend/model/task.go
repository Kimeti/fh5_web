package model

import "time"

type Task struct {
	ID               uint      `json:"id" gorm:"primaryKey"`
	CardID           uint      `json:"card_id" gorm:"index;not null"`
	Card             Card      `json:"card" gorm:"foreignKey:CardID"`
	DeviceID         *uint     `json:"device_id" gorm:"index"`
	Device           *Device   `json:"device" gorm:"foreignKey:DeviceID"`
	Account          string    `json:"account" gorm:"size:200;not null"`
	Password         string    `json:"password" gorm:"size:500;not null;default:''"`
	PurchaseQuantity int       `json:"purchase_quantity" gorm:"not null;default:1"`
	Status           string    `json:"status" gorm:"size:20;not null;default:'queued';index"` // queued, running, completed, failed
	ResultMessage    string    `json:"result_message" gorm:"size:1000"`
	IPAddress        string    `json:"ip_address" gorm:"size:45"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
