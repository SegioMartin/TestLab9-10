package internal

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type AuctionHandler struct {
	service *AuctionService
}

func NewAuctionHandler(s *AuctionService) *AuctionHandler {
	return &AuctionHandler{
		service: s,
	}
}

// @Summary Получить аналитику по аукционам
// @Description Возвращает общее количество и количество закрытых аукционов
// @Tags Analytics
// @Produce json
// @Success 200 {object} AuctionStats
// @Failure 500 {object} map[string]string
// @Router /analyze [get]
func (h *AuctionHandler) Analyze(c echo.Context) error {
	auctions, err := h.service.FetchAuctions()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to fetch auctions"})
	}

	stats := h.service.CalculateStats(auctions)
	return c.JSON(http.StatusOK, stats)
}
