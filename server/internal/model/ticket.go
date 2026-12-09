package model

type TicketAsyncRequest struct {
	Dest           string     `json:"dest" example:"北京南"`
	Arrival        string     `json:"arrival" example:"大连北"`
	TravelDate     string     `json:"travel_date" example:"2026-07-10"`
	Preference     string     `json:"preference,omitempty" example:"价格优先"`
	AcceptTransfer bool       `json:"accept_transfer,omitempty" example:"true"`
	MaxBudgetCNY   *string    `json:"max_budget_cny,omitempty" example:"800"`
	SeatTypes      string     `json:"seat_types,omitempty" example:"二等座"`
	LatestArrival  string     `json:"latest_arrival,omitempty" example:"20:00"`
	Notes          string     `json:"notes,omitempty" example:"尽量少换乘"`
	ConversationID *string    `json:"conversation_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440000"`
	TransferArea   []GeoPoint `json:"transfer_area,omitempty"`
}
