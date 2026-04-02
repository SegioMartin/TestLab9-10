package repository

import (
	"encoding/json"
	"fmt"
	"product-service/internal/model"
	"product-service/pkg/cache"
	"time"

	"gorm.io/gorm"
)

type QueryRepository interface {
	GetAuctionByID(id string) (*model.Auction, error)
	GetAllAuctions() ([]model.Auction, error)
}

type queryRepository struct {
	db *gorm.DB
}

func NewQueryRepository(db *gorm.DB) QueryRepository {
	return &queryRepository{db: db}
}

func (r *queryRepository) GetAuctionByID(id string) (*model.Auction, error) {
	cacheKey := "auction:" + id
	cachedData, err := cache.GetFromCache(cacheKey)
	if err == nil && cachedData != "" {
		fmt.Printf("Cache hit for key: %s\n", cacheKey) // Логирование при попадании в кэш
		var auction model.Auction
		if err := json.Unmarshal([]byte(cachedData), &auction); err != nil {
			return nil, err
		}
		return &auction, nil
	}
	fmt.Printf("Cache miss for key: %s\n", cacheKey) // Логирование при промахе в кэше

	// Теперь пытаемся получить данные из БД
	println("Searching auction in DB...")
	var auction model.Auction
	if err := r.db.First(&auction, "id = ?", id).Error; err != nil {
		return nil, err
	}

	// Сохранить в кэш
	cachedAuction, err := json.Marshal(auction)
	if err != nil {
		return nil, err
	}
	cache.SetToCache(cacheKey, string(cachedAuction), time.Hour) // TTL - час

	return &auction, nil
}

func (r *queryRepository) GetAllAuctions() ([]model.Auction, error) {
	var auctions []model.Auction
	if err := r.db.Find(&auctions).Error; err != nil {
		return nil, err
	}
	return auctions, nil
}
