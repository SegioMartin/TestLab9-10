package command

// PlaceBidCommand содержит данные для ставки.
// swagger:model
type PlaceBidCommand struct {
	Bidder string  `json:"bidder"`
	Amount float64 `json:"amount"`
}
