package poker

import (
	"cmp"
	"errors"
	"maps"
	"slices"
)

var (
	ErrNotInHand      = errors.New("you are not in this hand")
	ErrNotYourTurn    = errors.New("it is not your turn")
	ErrNotEnoughChips = errors.New("you do not have enough chips")
	ErrBetTooSmall    = errors.New("you must at least call the current bet")
	ErrCannotCheck    = errors.New("you cannot check")
	ErrCannotCall     = errors.New("you cannot call")
)

type Player struct {
	UserID    int64   `json:"user_id"`
	Name      string  `json:"name"`
	Seat      int     `json:"seat"`
	Stack     int     `json:"stack"`
	Committed int     `json:"committed"`
	Folded    bool    `json:"folded"`
	Cards     []*Card `json:"cards"`
	Acted     bool    `json:"acted"`
	SatOut    bool    `json:"sat_out"`
	Leaving   bool    `json:"leaving"`
}

func (p *Player) canPlay() bool {
	return p.Stack > 0 && !p.SatOut
}

type Hand struct {
	Pot            int
	CurrentBet     int
	TurnSeat       *int
	BBSeat         *int
	SBSeat         *int
	ButtonSeat     *int
	Players        []Player
	Deck           *Deck
	CommunityCards []*Card
	Over           bool
	FlopDelt       bool
	TurnDelt       bool
	RiverDelt      bool
	WinningCards   []*Card
}

type EvaluatedCards struct {
	Cards       []*Card
	isQuads     bool
	isFullHouse bool
	isSet       bool
	isTwoPair   bool
	isPair      bool
	isFlush     bool
	isStraight  bool
}

type kv struct {
	Key int
	Val int
}

// Player is safe to call on a nil hand, since a table has none until two players sit.
func (h *Hand) Player(userID int64) *Player {
	if h == nil {
		return nil
	}

	for i := range h.Players {
		if h.Players[i].UserID == userID {
			return &h.Players[i]
		}
	}

	return nil
}

func (h *Hand) CurrentPlayer() *Player {
	if h.TurnSeat == nil {
		return nil
	}

	for i := range h.Players {
		if h.Players[i].Seat == *h.TurnSeat {
			return &h.Players[i]
		}
	}

	return nil
}

func (h *Hand) NextSeat(seat *int) *int {
	if seat == nil || len(h.Players) == 0 {
		return nil
	}

	next := (*seat + 1) % len(h.Players)

	if h.Players[next].Folded {
		return h.NextSeat(&next)
	}

	return &next
}

// buttonSeat finds the last dealt-in seat before the small blind. It is only
// right before anyone folds, so it is worked out once when the hand starts.
func (h *Hand) buttonSeat() *int {
	// Heads-up, the button posts the small blind.
	if h.SBSeat == nil || len(h.ActivePlayers()) == 2 {
		return h.SBSeat
	}

	seat := h.BBSeat
	for next := h.NextSeat(seat); *next != *h.SBSeat; next = h.NextSeat(seat) {
		seat = next
	}

	return seat
}

func (h *Hand) Bet(UserID int64, amount int) error {
	player := h.Player(UserID)

	if err := h.VerifyPlayer(player); err != nil {
		return err
	}

	if amount > player.Stack {
		return ErrNotEnoughChips
	}

	if amount+player.Committed < h.CurrentBet { //TODO: all in for less + side pot, main pot etc.
		return ErrBetTooSmall
	}

	player.Acted = true
	player.Stack -= amount
	player.Committed += amount
	h.Pot += amount
	h.CurrentBet = max(h.CurrentBet, player.Committed)
	h.TurnSeat = h.NextSeat(h.TurnSeat)

	if h.CheckRoundOver() {
		h.NextRound()
	}

	return nil
}

func (h *Hand) Fold(UserID int64) error {
	player := h.Player(UserID)

	if err := h.VerifyPlayer(player); err != nil {
		return err
	}

	player.Folded = true
	player.Acted = true
	h.TurnSeat = h.NextSeat(h.TurnSeat)

	if h.CheckRoundOver() {
		h.NextRound()
	}

	return nil
}

func (h *Hand) Check(UserID int64) error {
	player := h.Player(UserID)

	if err := h.VerifyPlayer(player); err != nil {
		return err
	}

	if player.Committed < h.CurrentBet {
		return ErrCannotCheck
	}

	player.Acted = true
	h.TurnSeat = h.NextSeat(h.TurnSeat)

	if h.CheckRoundOver() {
		h.NextRound()
	}

	return nil
}

func (h *Hand) Call(UserID int64) error {
	player := h.Player(UserID)

	if err := h.VerifyPlayer(player); err != nil {
		return err
	}

	if player.Committed < h.CurrentBet {
		h.Bet(player.UserID, h.CurrentBet-player.Committed)
	} else {
		return ErrCannotCall
	}

	return nil
}

func (h *Hand) CheckRoundOver() bool {
	if len(h.ActivePlayers()) == 1 {
		return true
	}

	for i := range h.Players {
		player := &h.Players[i]

		//Folded and all-in players have no decisions left
		if player.Folded || player.Stack == 0 {
			continue
		}

		//Posting a blind is not acting, so this also gives the BB their pre-flop option
		if !player.Acted || player.Committed < h.CurrentBet {
			return false
		}
	}

	return true
}

func (h *Hand) ActivePlayers() []*Player {
	var activePlayers []*Player
	for i := range h.Players {
		player := &h.Players[i]
		if !player.Folded {
			activePlayers = append(activePlayers, player)
		}
	}
	return activePlayers
}

// ShowdownCards returns the hole cards a player must reveal. Nobody reveals
// theirs when everyone else folded, and folded players never do.
func (h *Hand) ShowdownCards(userID int64) []*Card {
	if h == nil || !h.Over || len(h.ActivePlayers()) < 2 {
		return nil
	}

	player := h.Player(userID)
	if player == nil || player.Folded {
		return nil
	}

	return player.Cards
}

func (h *Hand) PostBlinds() {
	//Small blind
	if h.SBSeat != nil {
		sbPlayer := &h.Players[*h.SBSeat]
		sbAmount := 10 // Small blind amount
		if sbAmount > sbPlayer.Stack {
			sbAmount = sbPlayer.Stack
		}
		sbPlayer.Stack -= sbAmount
		sbPlayer.Committed += sbAmount
		h.Pot += sbAmount
		h.CurrentBet = max(h.CurrentBet, sbPlayer.Committed)
	}

	//Big blind
	if h.BBSeat != nil {
		bbPlayer := &h.Players[*h.BBSeat]
		bbAmount := 20 // Big blind amount
		if bbAmount > bbPlayer.Stack {
			bbAmount = bbPlayer.Stack
		}
		bbPlayer.Stack -= bbAmount
		bbPlayer.Committed += bbAmount
		h.Pot += bbAmount
		h.CurrentBet = max(h.CurrentBet, bbPlayer.Committed)
	}
}

func (h *Hand) NextRound() {
	if len(h.ActivePlayers()) == 1 {
		h.HandOver()
		return
	}

	for i := range h.Players {
		player := &h.Players[i]
		player.Committed = 0
		// A folded player keeps Acted, which tells them apart from anyone not dealt in.
		if !player.Folded {
			player.Acted = false
		}
	}

	h.CurrentBet = 0
	h.TurnSeat = h.NextSeat(h.BBSeat)

	if !h.FlopDelt {
		h.Flop()
		h.FlopDelt = true
		return
	}

	if !h.TurnDelt {
		h.Deal()
		h.TurnDelt = true
		return
	}

	if !h.RiverDelt {
		h.Deal()
		h.RiverDelt = true
		return
	}

	// After river has been delt no further round
	h.HandOver()
}

func (h *Hand) VerifyPlayer(player *Player) error {

	//Player not found
	if player == nil {
		return ErrNotInHand
	}

	// Not the player's turn
	if player != h.CurrentPlayer() {
		return ErrNotYourTurn
	}

	return nil
}

func (h *Hand) HandOver() {
	activePlayers := h.ActivePlayers()

	//Only one active player left
	if len(activePlayers) == 1 {
		activePlayers[0].Stack += h.Pot
		h.Pot = 0
		h.TurnSeat = nil
		h.Over = true
		return
	}

	checkedHands := make(map[int64]EvaluatedCards)
	for i := range activePlayers {
		x := append(activePlayers[i].Cards, h.CommunityCards...)
		evaluatedCards := h.EvaluateCards(x)
		checkedHands[activePlayers[i].UserID] = evaluatedCards
	}

	type PlayerEvaluatedCards struct {
		UserID         int64
		EvaluatedCards EvaluatedCards
	}

	pairs := make([]PlayerEvaluatedCards, 0, len(checkedHands))
	for k, v := range checkedHands {
		pairs = append(pairs, PlayerEvaluatedCards{k, v})
	}

	slices.SortFunc(pairs, func(a, b PlayerEvaluatedCards) int { return CompareHands(b.EvaluatedCards, a.EvaluatedCards) }) //descending order

	var winners []*Player
	for _, p := range pairs {
		if CompareHands(p.EvaluatedCards, pairs[0].EvaluatedCards) == 0 {
			winners = append(winners, h.Player(p.UserID))
			h.WinningCards = append(h.WinningCards, p.EvaluatedCards.Cards...)
		}
	}

	share, remainder := h.Pot/len(winners), h.Pot%len(winners)
	for i, winner := range winners {
		winner.Stack += share
		if i < remainder {
			winner.Stack++ // odd chips
		}
	}

	h.Pot = 0
	h.TurnSeat = nil
	h.Over = true
}

// CompareHands returns 1 if a wins, -1 if b wins and 0 if they split.
func CompareHands(a, b EvaluatedCards) int {
	return cmp.Or(
		cmp.Compare(a.category(), b.category()),
		slices.Compare(a.rankedValues(), b.rankedValues()),
	)
}

// category orders the hand types from high card (0) to straight flush (8).
func (e EvaluatedCards) category() int {
	switch {
	case e.isStraight && e.isFlush:
		return 8
	case e.isQuads:
		return 7
	case e.isFullHouse:
		return 6
	case e.isFlush:
		return 5
	case e.isStraight:
		return 4
	case e.isSet:
		return 3
	case e.isTwoPair:
		return 2
	case e.isPair:
		return 1
	default:
		return 0
	}
}

// rankedValues returns the distinct card values in the order they break ties:
// most frequent first, then highest first.
func (e EvaluatedCards) rankedValues() []int {
	histogram := make(map[int]int)
	for _, card := range e.Cards {
		histogram[card.Value]++
	}

	values := slices.SortedFunc(maps.Keys(histogram), func(a, b int) int {
		return cmp.Or(cmp.Compare(histogram[b], histogram[a]), cmp.Compare(b, a))
	})

	// The ace plays low in a wheel (A - 2 - 3 - 4 - 5)
	if e.isStraight && values[0] == 14 && values[1] == 5 {
		return []int{5, 4, 3, 2, 1}
	}

	return values
}

func (h *Hand) EvaluateCards(cards []*Card) EvaluatedCards {
	if len(cards) > 5 {
		//Check all possible 5 card combinations and choose the best

		var checkedHands []EvaluatedCards

		for i := range cards {
			remaining := slices.Concat(cards[:i], cards[i+1:])

			evaluatedCards := h.EvaluateCards(remaining)
			checkedHands = append(checkedHands, evaluatedCards)
		}

		slices.SortFunc(checkedHands, func(a, b EvaluatedCards) int { return CompareHands(b, a) })

		return checkedHands[0]

	}

	//Otherwise return the value
	histogram := make(map[int]int)

	for i := range cards {
		histogram[cards[i].Value]++
	}

	// Sort by histogram values
	pairs := make([]kv, 0, len(histogram))
	for k, v := range histogram {
		pairs = append(pairs, kv{k, v})
	}

	slices.SortFunc(pairs, func(a, b kv) int { return cmp.Compare(b.Val, a.Val) }) //descending order

	// Histogram based checks
	isQuads := false
	isFullHouse := false
	isSet := false
	isTwoPair := false
	isPair := false

	if pairs[0].Val == 4 {
		//Hand is a quads
		isQuads = true
	}

	if pairs[0].Val == 3 {
		if pairs[1].Val == 2 {
			//Hand is full house
			isFullHouse = true
		} else {
			//Hand is a set
			isSet = true
		}
	}

	if pairs[0].Val == 2 {
		if pairs[1].Val == 2 {
			//Hand is two pair
			isTwoPair = true
		} else {
			//Hand is pair
			isPair = true
		}
	}

	//Check for flush
	isFlush := true

	for i := range len(cards) - 1 {
		if !(cards[i].Suit == cards[i+1].Suit) {
			isFlush = false
		}
	}

	//Check for straight
	isStraight := false

	slices.SortFunc(cards, func(a, b *Card) int { return cmp.Compare(b.Value, a.Value) })

	if len(pairs) == 5 && cards[0].Value-cards[len(cards)-1].Value == 4 {
		//Hand is a straight
		isStraight = true
	}

	//Check for wheel (A - 2 - 3 - 4 - 5)
	if len(pairs) == 5 && cards[0].Value == 14 && cards[1].Value == 5 {
		//Hand is a straight
		isStraight = true
	}

	return EvaluatedCards{cards, isQuads, isFullHouse, isSet, isTwoPair, isPair, isFlush, isStraight}
}

func (h *Hand) Deal() {
	h.CommunityCards = append(h.CommunityCards, h.Deck.Draw())
}

func (h *Hand) Flop() {
	for i := 0; i < 3; i++ {
		h.Deal()
	}
}
