package internal

import "time"

// swagger:model
type Auction struct {
	ID            string    `json:"id"`
	ProductName   string    `json:"product_name"`
	CurrentPrice  float64   `json:"current_price"`
	HighestBidder string    `json:"highest_bidder"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	LastBidTime   time.Time `json:"last_bid_time"`
}
