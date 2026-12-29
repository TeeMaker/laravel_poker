package events

import (
	"fmt"

	"go.laravel.com/broadcast"
)

// PlayerSat reaches everyone at the table, so it must never carry cards.
type PlayerSat struct {
	TableID int64  `json:"table_id"`
	UserID  int64  `json:"user_id"`
	Name    string `json:"name"`
}

// PlayerBet
type PlayerBet struct {
	TableID int64  `json:"table_id"`
	UserID  int64  `json:"user_id"`
	Name    string `json:"name"`
	Amount  int    `json:"amount"`
}

type PlayerFold struct {
	TableID int64  `json:"table_id"`
	UserID  int64  `json:"user_id"`
	Name    string `json:"name"`
}

type PlayerCheck struct {
	TableID int64  `json:"table_id"`
	UserID  int64  `json:"user_id"`
	Name    string `json:"name"`
}

type HandStarted struct {
	TableID int64 `json:"table_id"`
}

type PlayerSatOut struct {
	TableID int64  `json:"table_id"`
	UserID  int64  `json:"user_id"`
	Name    string `json:"name"`
}

func (e PlayerSat) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Presence(fmt.Sprintf("tables.%d", e.TableID))}
}

func (e PlayerBet) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Presence(fmt.Sprintf("tables.%d", e.TableID))}
}

func (e PlayerFold) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Presence(fmt.Sprintf("tables.%d", e.TableID))}
}

func (e PlayerCheck) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Presence(fmt.Sprintf("tables.%d", e.TableID))}
}

func (e HandStarted) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Presence(fmt.Sprintf("tables.%d", e.TableID))}
}

func (e PlayerSatOut) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Presence(fmt.Sprintf("tables.%d", e.TableID))}
}
