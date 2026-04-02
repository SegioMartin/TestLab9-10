package watcher

import "time"

type Auction struct {
	ID            string    `json:"id"`
	HighestBidder string    `json:"highest_bidder"`
	Status        string    `json:"status"`
	LastBidTime   time.Time `json:"last_bid_time"`
}

type CloseAuctionCommand struct {
	AuctionID string `json:"auction_id"`
}
