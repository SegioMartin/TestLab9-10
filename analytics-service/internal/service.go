package internal

import (
	"encoding/json"
	"net/http"
)

type AuctionService struct {
	ProductServiceURL string
}

func NewAuctionService(url string) *AuctionService {
	return &AuctionService{
		ProductServiceURL: url,
	}
}

type AuctionStats struct {
	TotalAuctions  int     `json:"total_auctions"`
	ClosedAuctions int     `json:"closed_auctions"`
	AverageCost    float64 `json:"average_cost"`
}

func (s *AuctionService) FetchAuctions() ([]Auction, error) {
	resp, err := http.Get(s.ProductServiceURL + "/auctions")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var auctions []Auction
	if err := json.NewDecoder(resp.Body).Decode(&auctions); err != nil {
		return nil, err
	}

	return auctions, nil
}

func (s *AuctionService) CalculateStats(auctions []Auction) AuctionStats {
	var closed int
	var cost float64
	for _, a := range auctions {
		if a.Status == "closed" {
			closed++
		}
		cost += a.CurrentPrice
	}
	return AuctionStats{
		TotalAuctions:  len(auctions),
		ClosedAuctions: closed,
		AverageCost:    cost / float64(len(auctions)),
	}
}
