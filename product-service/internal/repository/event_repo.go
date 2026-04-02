package repository

import (
	"encoding/json"
	"gorm.io/gorm"
	"product-service/internal/model"
)

type EventRepository struct {
	db *gorm.DB
}

func NewEventRepository(db *gorm.DB) *EventRepository {
	return &EventRepository{db: db}
}

func (r *EventRepository) Save(event model.AuctionEvent) error {
	payloadBytes, err := json.Marshal(event.Payload)
	if err != nil {
		return err
	}

	event.Payload = payloadBytes
	return r.db.Create(&event).Error
}
