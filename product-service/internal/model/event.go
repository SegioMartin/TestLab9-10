package model

import (
	"gorm.io/datatypes"
	"time"
)

type AuctionEvent struct {
	ID        string         `gorm:"primaryKey;type:uuid"`
	AuctionID string         `gorm:"type:uuid;index;not null"`
	Type      string         `gorm:"not null"`
	Payload   datatypes.JSON `gorm:"type:jsonb;not null"`
	CreatedAt time.Time      `gorm:"autoCreateTime"`
}
