package service

import (
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"product-service/internal/command"
	"product-service/internal/model"
	"product-service/internal/projector"
	"product-service/internal/repository"
	"product-service/pkg/cache"
)

type AuctionService struct {
	eventRepo *repository.EventRepository
	projector *projector.AuctionProjector
	QueryRepo repository.QueryRepository
}

func NewAuctionService(eventRepo *repository.EventRepository, projector *projector.AuctionProjector, queryRepo repository.QueryRepository) *AuctionService {
	return &AuctionService{
		eventRepo: eventRepo,
		projector: projector,
		QueryRepo: queryRepo,
	}
}

// Создание аукциона
func (s *AuctionService) HandleCreateAuction(cmd command.CreateAuctionCommand) error {
	id := uuid.New().String()

	payload, err := json.Marshal(cmd)
	if err != nil {
		return err
	}

	event := model.AuctionEvent{
		ID:        uuid.New().String(),
		AuctionID: id,
		Type:      "AuctionCreated",
		Payload:   payload,
	}

	if err := s.eventRepo.Save(event); err != nil {
		return err
	}

	return s.projector.Project(event)
}

// Обработка команды ставки
func (s *AuctionService) HandlePlaceBid(cmd command.PlaceBidCommand, id string) error {
	auction, err := s.QueryRepo.GetAuctionByID(id)
	if err != nil {
		return fmt.Errorf("auction not found: %w", err)
	}
	if auction.Status == "closed" {
		return fmt.Errorf("cannot place bid: auction is closed")
	}
	if auction.CurrentPrice >= cmd.Amount {
		return fmt.Errorf("cannot place bid: bid is smaller than the current price")
	}

	cacheKey := "auction:" + id
	cache.SetToCache(cacheKey, "", 0)

	// Формирование события
	payload, err := json.Marshal(cmd)
	if err != nil {
		return err
	}

	event := model.AuctionEvent{
		ID:        uuid.New().String(),
		AuctionID: id,
		Type:      "BidPlaced",
		Payload:   payload,
	}

	// Сохранение события и проекция
	if err := s.eventRepo.Save(event); err != nil {
		return err
	}

	return s.projector.Project(event)
}

func (s *AuctionService) HandleCloseAuction(cmd command.CloseAuctionCommand) error {
	if s.QueryRepo == nil {
		return fmt.Errorf("queryRepo is nil")
	}
	auction, err := s.QueryRepo.GetAuctionByID(cmd.AuctionID)
	if err != nil {
		return fmt.Errorf("auction not found: %w", err)
	}
	if auction.Status == "closed" {
		return fmt.Errorf("cannot close auction: auction is already closed")
	}
	if auction.HighestBidder == "" {
		return fmt.Errorf("cannot close auction: nobody placed a bid")
	}

	cacheKey := "auction:" + cmd.AuctionID
	cache.SetToCache(cacheKey, "", 0)

	payload, err := json.Marshal(cmd)
	if err != nil {
		return err
	}

	event := model.AuctionEvent{
		ID:        uuid.New().String(),
		AuctionID: cmd.AuctionID,
		Type:      "AuctionClosed",
		Payload:   payload,
	}

	if err := s.eventRepo.Save(event); err != nil {
		return err
	}

	return s.projector.Project(event)
}
