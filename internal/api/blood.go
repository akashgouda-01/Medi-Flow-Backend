package api

// Blood represents a blood record.
type Blood struct {
	ID     int    `json:"id"`
	Type   string `json:"type"`
	Amount int    `json:"amount"`
}
