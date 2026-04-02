package command

// CreateAuctionCommand содержит данные для создания аукциона.
// swagger:model
type CreateAuctionCommand struct {
	Product    string  `json:"product"`
	StartPrice float64 `json:"start_price"`
}
