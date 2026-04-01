package model

import "time"

type UsageLog struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	CardID    uint      `json:"card_id" gorm:"index;not null"`
	Card      Card      `json:"card" gorm:"foreignKey:CardID"`
	DeviceID  *uint     `json:"device_id" gorm:"index"`
	Device    *Device   `json:"device" gorm:"foreignKey:DeviceID"`
	TaskID    *uint     `json:"task_id" gorm:"index"`
	IPAddress string    `json:"ip_address" gorm:"size:45"`
	UsedAt    time.Time `json:"used_at"`
}
