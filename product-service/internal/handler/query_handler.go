package handler

import (
	"net/http"
	"product-service/internal/service"

	"github.com/labstack/echo/v4"
)

type QueryHandler struct {
	queryService service.QueryService
}

func NewQueryHandler(service service.QueryService) *QueryHandler {
	return &QueryHandler{queryService: service}
}

// GetAuctionByID godoc
// @Summary Получить аукцион по ID
// @Description Возвращает аукцион по заданному идентификатору
// @Tags Query
// @Produce json
// @Param id path string true "ID аукциона"
// @Success 200 {object} model.Auction
// @Failure 404 {object} map[string]string "Аукцион не найден"
// @Router /auctions/{id} [get]
func (h *QueryHandler) GetAuctionByID(c echo.Context) error {
	id := c.Param("id")
	auction, err := h.queryService.GetAuctionByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Auction not found"})
	}
	return c.JSON(http.StatusOK, auction)
}

// GetAllAuctions godoc
// @Summary Получить все аукционы
// @Description Возвращает список всех аукционов
// @Tags Query
// @Produce json
// @Success 200 {array} model.Auction
// @Failure 500 {object} map[string]string "Ошибка сервера"
// @Router /auctions [get]
func (h *QueryHandler) GetAllAuctions(c echo.Context) error {
	auctions, err := h.queryService.GetAllAuctions()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to fetch auctions"})
	}
	return c.JSON(http.StatusOK, auctions)
}
