package model

import (
	"time"
)

type Auction struct {
	ID            string    `gorm:"primaryKey;type:uuid" json:"id"`
	ProductName   string    `gorm:"not null" json:"product_name"`
	CurrentPrice  float64   `gorm:"not null" json:"current_price"`
	HighestBidder string    `gorm:"default:null" json:"highest_bidder"`
	Status        string    `gorm:"type:text;check:status IN ('open','closed')" json:"status"` // "active" | "closed"
	CreatedAt     time.Time `gorm:"not null" json:"created_at"`
	LastBidTime   time.Time `gorm:"not null" json:"last_bid_time"`
}
