package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"product-service/internal/command"
	"product-service/internal/service"
)

type CommandHandler struct {
	auctionService *service.AuctionService
}

func NewCommandHandler(as *service.AuctionService) *CommandHandler {
	return &CommandHandler{
		auctionService: as,
	}
}

// CreateAuction godoc
// @Summary Create a new auction
// @Description Creates a new auction with provided details
// @Tags Auction
// @Accept json
// @Produce json
// @Param auction body command.CreateAuctionCommand true "Auction data"
// @Success 201 {string} string "Created"
// @Failure 400 {object} map[string]string "Invalid input"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /create-auction [post]
func (h *CommandHandler) CreateAuction(c echo.Context) error {
	var cmd command.CreateAuctionCommand
	if err := c.Bind(&cmd); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid input"})
	}
	if err := h.auctionService.HandleCreateAuction(cmd); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.NoContent(http.StatusCreated)
}

// PlaceBid godoc
// @Summary Place a bid on an auction
// @Description Places a bid on the auction with the given ID
// @Tags Auction
// @Accept json
// @Produce json
// @Param id path string true "Auction ID"
// @Param bid body command.PlaceBidCommand true "Bid data"
// @Success 200 {string} string "OK"
// @Failure 400 {object} map[string]string "Invalid input"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /place-bid/{id} [post]
func (h *CommandHandler) PlaceBid(c echo.Context) error {
	var cmd command.PlaceBidCommand
	if err := c.Bind(&cmd); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid input"})
	}
	var id = c.Param("id")
	if err := h.auctionService.HandlePlaceBid(cmd, id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.NoContent(http.StatusOK)
}

// CloseAuction godoc
// @Summary Close an auction
// @Description Closes the auction with the given ID
// @Tags Auction
// @Produce json
// @Param auction_id body command.CloseAuctionCommand true "Auction ID"
// @Success 200 {string} string "OK"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /close-auction [post]
func (h *CommandHandler) CloseAuction(c echo.Context) error {
	var cmd command.CloseAuctionCommand
	if err := c.Bind(&cmd); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid input"})
	}

	if err := h.auctionService.HandleCloseAuction(cmd); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.NoContent(http.StatusOK)
}
