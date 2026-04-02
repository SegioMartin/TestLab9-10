package database

import (
	"fmt"
	"log"
	"os"

	"product-service/internal/model"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB() (*gorm.DB, error) {
	host := os.Getenv("DB_HOST")
	usr := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		host, usr, password, dbname, port)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	// Автомиграция: рид-модель и события
	if err := db.AutoMigrate(&model.Auction{}); err != nil {
		log.Fatalf("failed to auto migrate Auction: %v", err)
	}

	if err := db.AutoMigrate(&model.AuctionEvent{}); err != nil {
		log.Fatalf("failed to auto migrate AuctionEvent: %v", err)
	}

	return db, err
}
