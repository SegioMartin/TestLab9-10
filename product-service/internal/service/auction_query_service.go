package service

import (
	"product-service/internal/model"
	"product-service/internal/repository"
)

type QueryService interface {
	GetAuctionByID(id string) (*model.Auction, error)
	GetAllAuctions() ([]model.Auction, error)
}

type queryService struct {
	repo repository.QueryRepository
}

func NewQueryService(repo repository.QueryRepository) QueryService {
	return &queryService{repo: repo}
}

func (s *queryService) GetAuctionByID(id string) (*model.Auction, error) {
	return s.repo.GetAuctionByID(id)
}

func (s *queryService) GetAllAuctions() ([]model.Auction, error) {
	return s.repo.GetAllAuctions()
}
