package models

type Hand struct {
	ID         int64 `json:"id"`
	TableID    int64 `json:"table_id"`
	Pot        int   `json:"pot"`
	CurrentBet int   `json:"current_bet"`
	TurnSeat   *int  `json:"turn_seat"`

	Players []HandPlayer `json:"players,omitzero" model:"has_many"`
}

type HandPlayer struct {
	ID        int64 `json:"id"`
	HandID    int64 `json:"hand_id"`
	UserID    int64 `json:"user_id"`
	Seat      int   `json:"seat"`
	Stack     int   `json:"stack"`
	Committed int   `json:"committed"`
	Folded    bool  `json:"folded"`
}
