package projector

import (
	"encoding/json"
	"product-service/internal/command"
	"product-service/internal/model"
	"time"

	"gorm.io/gorm"
)

type AuctionProjector struct {
	db *gorm.DB
}

func NewAuctionProjector(db *gorm.DB) *AuctionProjector {
	return &AuctionProjector{db: db}
}

func (p *AuctionProjector) Project(event model.AuctionEvent) error {
	switch event.Type {
	case "AuctionCreated":
		var payload command.CreateAuctionCommand
		if err := json.Unmarshal(event.Payload, &payload); err != nil {
			return err
		}
		return p.db.Create(&model.Auction{
			ID:            event.AuctionID,
			ProductName:   payload.Product,
			CurrentPrice:  payload.StartPrice,
			HighestBidder: "",
			Status:        "open",
			CreatedAt:     event.CreatedAt,
			LastBidTime:   time.Time{},
		}).Error

	case "BidPlaced":
		var payload command.PlaceBidCommand
		if err := json.Unmarshal(event.Payload, &payload); err != nil {
			return err
		}
		return p.db.Model(&model.Auction{}).Where("id = ?", event.AuctionID).
			Updates(map[string]interface{}{
				"current_price":  payload.Amount,
				"highest_bidder": payload.Bidder,
				"last_bid_time":  time.Now(),
			}).Error

	case "AuctionClosed":
		var payload command.CloseAuctionCommand
		if err := json.Unmarshal(event.Payload, &payload); err != nil {
			return err
		}
		return p.db.Model(&model.Auction{}).Where("id = ?", payload.AuctionID).
			Updates(map[string]interface{}{
				"status":        "closed",
				"last_bid_time": time.Now(),
			}).Error
	default:
		return nil
	}
}
