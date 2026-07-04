package model

type TripAsyncRequest struct {
	Dest           string   `json:"dest" example:"大连市"`
	StartDate      string   `json:"start_date,omitempty" example:"2026-07-10"`
	EndDate        string   `json:"end_date,omitempty" example:"2026-07-13"`
	Preferences    []string `json:"preferences,omitempty" example:"经典必玩,吃吃喝喝"`
	Notes          string   `json:"notes,omitempty" example:"想要轻松一点的路线"`
	ConversationID *string  `json:"conversation_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440000"`
}
