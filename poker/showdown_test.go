package poker

import (
	"slices"
	"testing"
)

// parseCards reads cards such as "Ah Td 2c".
func parseCards(t *testing.T, names ...string) []*Card {
	t.Helper()
	suits := map[byte]string{'h': "Hearts", 'd': "Diamonds", 'c': "Clubs", 's': "Spades"}
	values := map[byte]int{'2': 2, '3': 3, '4': 4, '5': 5, '6': 6, '7': 7, '8': 8, '9': 9, 'T': 10, 'J': 11, 'Q': 12, 'K': 13, 'A': 14}

	cards := make([]*Card, 0, len(names))
	for _, name := range names {
		if len(name) != 2 || values[name[0]] == 0 || suits[name[1]] == "" {
			t.Fatalf("invalid card %q", name)
		}
		cards = append(cards, &Card{Suit: suits[name[1]], Value: values[name[0]], Name: name[:1]})
	}
	return cards
}

func TestEvaluateCards(t *testing.T) {
	const (
		highCard = iota
		pair
		twoPair
		set
		straight
		flush
		fullHouse
		quads
		straightFlush
	)

	tests := map[string]struct {
		cards    []string
		category int
		values   []int
	}{
		"high card":                     {[]string{"Ah", "Kd", "9c", "7s", "5h", "3d", "2c"}, highCard, []int{14, 13, 9, 7, 5}},
		"pair":                          {[]string{"Ah", "Ad", "Kc", "Qs", "9h", "7d", "2c"}, pair, []int{14, 13, 12, 9}},
		"best two of three pairs":       {[]string{"Ah", "Ad", "Kc", "Ks", "2h", "2d", "Qc"}, twoPair, []int{14, 13, 12}},
		"set":                           {[]string{"7h", "7d", "7c", "As", "Kh", "3d", "2c"}, set, []int{7, 14, 13}},
		"highest straight":              {[]string{"9h", "8d", "7c", "6s", "5h", "4d", "2c"}, straight, []int{9, 8, 7, 6, 5}},
		"wheel":                         {[]string{"Ah", "2d", "3c", "4s", "5h", "Kd", "9c"}, straight, []int{5, 4, 3, 2, 1}},
		"flush":                         {[]string{"Ah", "Jh", "9h", "4h", "2h", "Kd", "Kc"}, flush, []int{14, 11, 9, 4, 2}},
		"full house from two sets":      {[]string{"Kh", "Kd", "Kc", "2s", "2h", "2d", "Ac"}, fullHouse, []int{13, 2}},
		"quads":                         {[]string{"7h", "2d", "Ah", "Ad", "Ac", "As", "Kh"}, quads, []int{14, 13}},
		"straight flush":                {[]string{"9h", "8h", "7h", "6h", "5h", "Ad", "Ac"}, straightFlush, []int{9, 8, 7, 6, 5}},
		"pair spanning five is a pair":  {[]string{"6h", "6d", "4c", "3s", "2h"}, pair, []int{6, 4, 3, 2}},
		"ace with paired fives is pair": {[]string{"Ah", "5d", "5c", "3s", "2h"}, pair, []int{5, 14, 3, 2}},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := (&Hand{}).EvaluateCards(parseCards(t, tt.cards...))

			if got.category() != tt.category {
				t.Errorf("category: got %d, want %d", got.category(), tt.category)
			}
			if values := got.rankedValues(); !slices.Equal(values, tt.values) {
				t.Errorf("values: got %v, want %v", values, tt.values)
			}
		})
	}
}

func newShowdownHand(t *testing.T, pot int, board []string, holeCards ...[]string) *Hand {
	t.Helper()
	hand := &Hand{Pot: pot, CommunityCards: parseCards(t, board...)}
	for i, cards := range holeCards {
		hand.Players = append(hand.Players, Player{UserID: int64(i + 1), Seat: i, Cards: parseCards(t, cards...)})
	}
	return hand
}

func assertStacks(t *testing.T, hand *Hand, want ...int) {
	t.Helper()
	for i, stack := range want {
		if hand.Players[i].Stack != stack {
			t.Errorf("player %d: got stack %d, want %d", i+1, hand.Players[i].Stack, stack)
		}
	}
	if !hand.Over || hand.Pot != 0 || hand.TurnSeat != nil {
		t.Errorf("hand should be over: over %v, pot %d, turn %v", hand.Over, hand.Pot, hand.TurnSeat)
	}
}

func TestShowdownPaysBestHand(t *testing.T) {
	hand := newShowdownHand(t, 100, []string{"Kh", "Qd", "9c", "7s", "2h"},
		[]string{"Kd", "3c"}, []string{"As", "Ad"}, []string{"Jh", "4d"})
	hand.HandOver()

	assertStacks(t, hand, 0, 100, 0)
}

func TestShowdownIgnoresFoldedPlayers(t *testing.T) {
	hand := newShowdownHand(t, 100, []string{"Kh", "Qd", "9c", "7s", "2h"},
		[]string{"Kd", "3c"}, []string{"As", "Ad"}, []string{"Jh", "4d"})
	hand.Players[1].Folded = true
	hand.HandOver()

	assertStacks(t, hand, 100, 0, 0)
}

func TestShowdownSplitsTiedPot(t *testing.T) {
	hand := newShowdownHand(t, 100, []string{"Ah", "Kd", "Qc", "Js", "9h"},
		[]string{"3h", "2d"}, []string{"3c", "2s"})
	hand.HandOver()

	assertStacks(t, hand, 50, 50)
}

func TestShowdownKeepsOddChips(t *testing.T) {
	hand := newShowdownHand(t, 101, []string{"Ah", "Kd", "Qc", "Js", "9h"},
		[]string{"3h", "2d"}, []string{"3c", "2s"})
	hand.HandOver()

	if total := hand.Players[0].Stack + hand.Players[1].Stack; total != 101 {
		t.Fatalf("got %d chips paid out, want 101", total)
	}
}

func TestPreflopFoldWinsPotOnceWithPocketPair(t *testing.T) {
	hand := newBlindsHand()
	hand.Players[1].Cards = parseCards(t, "Ah", "Ad")
	must(t, hand.Fold(3))
	must(t, hand.Fold(1))

	assertStacks(t, hand, 990, 1010, 1000)
	if len(hand.CommunityCards) != 0 {
		t.Errorf("dealt %d community cards after the hand ended", len(hand.CommunityCards))
	}
}

func TestTurnSkipsFoldedPlayers(t *testing.T) {
	hand := newBlindsHand()
	must(t, hand.Bet(3, 20))
	must(t, hand.Fold(1))
	must(t, hand.Check(2))

	must(t, hand.Check(3))
	must(t, hand.Bet(2, 20))
	if *hand.TurnSeat != 2 {
		t.Fatalf("got turn seat %d, want 2", *hand.TurnSeat)
	}

	must(t, hand.Bet(3, 40))
	if *hand.TurnSeat != 1 {
		t.Fatalf("turn should skip the folded player: got seat %d, want 1", *hand.TurnSeat)
	}
}

func TestShowdownRevealsOnlyActivePlayersCards(t *testing.T) {
	hand := newShowdownHand(t, 100, []string{"Kh", "Qd", "9c", "7s", "2h"},
		[]string{"Ah", "Ad"}, []string{"Kc", "3d"}, []string{"4s", "5s"})
	hand.Players[2].Folded = true

	if cards := hand.ShowdownCards(1); cards != nil {
		t.Errorf("cards revealed before the hand is over: %v", cards)
	}

	hand.HandOver()

	for userID, want := range map[int64]int{1: 2, 2: 2, 3: 0} {
		if got := len(hand.ShowdownCards(userID)); got != want {
			t.Errorf("player %d: got %d revealed cards, want %d", userID, got, want)
		}
	}
}

func TestUncontestedWinRevealsNoCards(t *testing.T) {
	hand := newShowdownHand(t, 100, nil, []string{"Ah", "Ad"}, []string{"Kc", "3d"})
	hand.Players[1].Folded = true
	hand.HandOver()

	if cards := hand.ShowdownCards(1); cards != nil {
		t.Errorf("uncontested winner revealed %v", cards)
	}
}
