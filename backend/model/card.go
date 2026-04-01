package model

import "time"

type Card struct {
	ID         uint       `json:"id" gorm:"primaryKey"`
	Code       string     `json:"code" gorm:"uniqueIndex;size:64;not null"`
	CardTypeID uint       `json:"card_type_id" gorm:"index;not null"`
	CardType   CardType   `json:"card_type" gorm:"foreignKey:CardTypeID"`
	MaxUses    int        `json:"max_uses" gorm:"not null;default:1"`
	UsedCount  int        `json:"used_count" gorm:"not null;default:0"`
	Status     string     `json:"status" gorm:"size:20;not null;default:'active';index"` // active, disabled
	ExpiresAt  *time.Time `json:"expires_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

func (c *Card) IsValid() (bool, string) {
	if c.Status != "active" {
		return false, "卡密已禁用"
	}
	if c.ExpiresAt != nil && c.ExpiresAt.Before(time.Now()) {
		return false, "卡密已过期"
	}
	if c.UsedCount >= c.MaxUses {
		return false, "卡密使用次数已用完"
	}
	return true, ""
}
