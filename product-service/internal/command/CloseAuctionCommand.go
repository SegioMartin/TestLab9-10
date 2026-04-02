package command

// CloseAuctionCommand содержит ID аукциона для завершения.
// swagger:model
type CloseAuctionCommand struct {
	AuctionID string `json:"auction_id"`
}
