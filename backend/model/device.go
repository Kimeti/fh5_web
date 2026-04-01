package model

import "time"

type Device struct {
	ID            uint       `json:"id" gorm:"primaryKey"`
	DeviceCode    string     `json:"device_code" gorm:"uniqueIndex;size:128;not null"`
	Name          string     `json:"name" gorm:"size:100"`
	Status        string     `json:"status" gorm:"size:20;not null;default:'offline';index"` // online, offline, busy
	LastHeartbeat *time.Time `json:"last_heartbeat"`
	CreatedAt     time.Time  `json:"created_at"`
}
