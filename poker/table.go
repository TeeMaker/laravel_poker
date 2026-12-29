package poker

import (
	"errors"
	"slices"
)

var (
	ErrAlreadySeated  = errors.New("you are already seated at this table")
	ErrTableFull      = errors.New("this table is full")
	ErrPlayerNotFound = errors.New("player not found at table")
)

const maxSeats = 6

type Table struct {
	ID      int64
	Hands   []Hand
	Players []Player

	// waiting is set when the next hand was due but too few players were ready.
	waiting bool
}

func (t *Table) CurrentHand() *Hand {
	if len(t.Hands) == 0 {
		return nil
	}

	return &t.Hands[len(t.Hands)-1]
}

// Player finds a seated player, preferring their state in the current hand.
// Players who sit before or during a hand are not part of it.
func (t *Table) ActivePlayer(userID int64) *Player {
	if player := t.CurrentHand().Player(userID); player != nil {
		return player
	}

	for i := range t.Players {
		if t.Players[i].UserID == userID {
			return &t.Players[i]
		}
	}

	return nil
}

func (t *Table) Player(userID int64) *Player {
	for i := range t.Players {
		if t.Players[i].UserID == userID {
			return &t.Players[i]
		}
	}

	return nil
}

func (t *Table) Sit(userID int64, name string) error {
	if t.ActivePlayer(userID) != nil {
		return ErrAlreadySeated
	}

	if len(t.Players) >= maxSeats {
		return ErrTableFull
	}

	// Find the next available seat
	nextSeat := len(t.Players)
	player := Player{
		UserID: userID,
		Name:   name,
		Seat:   nextSeat,
		Stack:  1000, // Default stack size
	}

	t.Players = append(t.Players, player)

	t.startWaitingHand()

	return nil
}

// CanStartHand reports whether at least two players can be dealt in.
func (t *Table) CanStartHand() bool {
	ready := 0
	for i := range t.Players {
		if t.Players[i].canPlay() {
			ready++
		}
	}

	return ready >= 2
}

// StartNextHand deals the next hand, or leaves the table waiting for players.
func (t *Table) StartNextHand() {
	t.Players = slices.DeleteFunc(t.Players, func(p Player) bool { return p.Leaving })

	t.waiting = !t.CanStartHand()
	if !t.waiting {
		t.NewHand()
	}
}

// startWaitingHand does nothing during a hand or the pause after it, when the
// next hand is already on its way.
func (t *Table) startWaitingHand() {
	if t.CurrentHand() == nil || t.waiting {
		t.StartNextHand()
	}
}

func (t *Table) NewHand() *Hand {
	lastHand := t.CurrentHand()

	hand := Hand{
		Pot:        0,
		CurrentBet: 0,
		TurnSeat:   nil,
	}

	//Add players at table to the hand
	hand.Players = make([]Player, len(t.Players))
	for i, player := range t.Players {
		if !player.Leaving {
			// Hand players are indexed by seat, so anyone not dealt in keeps their place as folded.
			hand.Players[i] = Player{
				UserID:    player.UserID,
				Name:      player.Name,
				Seat:      player.Seat,
				Stack:     player.Stack,
				Committed: 0,
				Folded:    !player.canPlay(),
				SatOut:    player.SatOut,
			}
		} else {
			t.RemovePlayer(player.UserID)
		}

	}

	if lastHand != nil {
		hand.SBSeat = hand.NextSeat(lastHand.SBSeat)
	} else {
		lastSeat := len(hand.Players) - 1
		hand.SBSeat = hand.NextSeat(&lastSeat)
	}
	hand.BBSeat = hand.NextSeat(hand.SBSeat)
	hand.ButtonSeat = hand.buttonSeat()

	//Set turn seat
	if hand.BBSeat != nil {
		hand.TurnSeat = hand.NextSeat(hand.BBSeat)
	}

	hand.PostBlinds()

	hand.Deck = NewDeck()
	hand.Deck.Shuffle()

	for i := range hand.Players {
		if !hand.Players[i].Folded {
			hand.Players[i].Cards = []*Card{hand.Deck.Draw(), hand.Deck.Draw()}
		}
	}

	t.Hands = append(t.Hands, hand)
	return &t.Hands[len(t.Hands)-1]
}

func (t *Table) Bet(userID int64, amount int) error {
	return t.act(func(h *Hand) error { return h.Bet(userID, amount) })
}

func (t *Table) Fold(userID int64) error {
	return t.act(func(h *Hand) error { return h.Fold(userID) })
}

func (t *Table) Check(userID int64) error {
	return t.act(func(h *Hand) error { return h.Check(userID) })
}

func (t *Table) Call(userID int64) error {
	return t.act(func(h *Hand) error { return h.Call(userID) })
}

func (t *Table) act(action func(*Hand) error) error {
	hand := t.CurrentHand()

	if err := action(hand); err != nil {
		return err
	}

	if hand.Over {
		t.saveStacks(hand)
	}

	return nil
}

func (t *Table) saveStacks(hand *Hand) {
	for i := range t.Players {
		if player := hand.Player(t.Players[i].UserID); player != nil {
			t.Players[i].Stack = player.Stack
		}
	}
}

// SitOut keeps a player out of future hands. They still finish the current one.
func (t *Table) SitOut(userID int64) error {
	for i := range t.Players {
		if t.Players[i].UserID == userID {
			t.Players[i].SatOut = true
		}
	}

	return nil
}

func (t *Table) ComeBack(userID int64) error {
	for i := range t.Players {
		if t.Players[i].UserID == userID {
			t.Players[i].SatOut = false
		}
	}

	t.startWaitingHand()

	return nil
}

func (t *Table) Leave(userID int64) error {
	var leavingPlayer *Player
	for i := range t.Players {
		if t.Players[i].UserID == userID {
			leavingPlayer = &t.Players[i]
		}
	}

	if len(t.Hands) == 0 {
		t.RemovePlayer(userID)
	}

	leavingPlayer.Leaving = true

	return nil
}

func (t *Table) RemovePlayer(userID int64) error {
	index := -1
	for i := range t.Players {
		if t.Players[i].UserID == userID {
			index = i
		}
	}

	if index == -1 {
		return ErrPlayerNotFound
	}

	t.Players = append(t.Players[:index], t.Players[index+1:]...)

	return nil
}
