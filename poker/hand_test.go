package poker

import "testing"

func newBlindsHand() *Hand {
	sb, bb, turn := 0, 1, 2
	hand := &Hand{
		SBSeat:   &sb,
		BBSeat:   &bb,
		TurnSeat: &turn,
		Deck:     NewDeck(),
		Players: []Player{
			{UserID: 1, Seat: 0, Stack: 1000},
			{UserID: 2, Seat: 1, Stack: 1000},
			{UserID: 3, Seat: 2, Stack: 1000},
		},
	}
	hand.PostBlinds()
	return hand
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestBigBlindGetsOptionWhenEveryoneCalls(t *testing.T) {
	hand := newBlindsHand()
	must(t, hand.Bet(3, 20))
	must(t, hand.Bet(1, 10))

	if hand.CurrentBet != 20 || *hand.TurnSeat != 1 {
		t.Fatalf("round ended before the big blind acted: bet %d, turn %d", hand.CurrentBet, *hand.TurnSeat)
	}

	must(t, hand.Check(2))
	if hand.CurrentBet != 0 {
		t.Fatal("round should end once the big blind checks")
	}
}

func TestBigBlindWinsWhenEveryoneFolds(t *testing.T) {
	hand := newBlindsHand()
	must(t, hand.Fold(3))
	must(t, hand.Fold(1))

	if !hand.Over || hand.Player(2).Stack != 1010 {
		t.Fatalf("big blind should win the pot: over %v, stack %d", hand.Over, hand.Player(2).Stack)
	}
}

func TestBigBlindRaiseReopensBetting(t *testing.T) {
	sb, bb, turn := 0, 1, 0
	hand := &Hand{
		SBSeat:   &sb,
		BBSeat:   &bb,
		TurnSeat: &turn,
		Deck:     NewDeck(),
		Players: []Player{
			{UserID: 1, Seat: 0, Stack: 1000},
			{UserID: 2, Seat: 1, Stack: 1000},
		},
	}
	hand.PostBlinds()

	must(t, hand.Bet(1, 10))
	must(t, hand.Bet(2, 20))
	if hand.CurrentBet != 40 || *hand.TurnSeat != 0 {
		t.Fatalf("small blind should face the raise: bet %d, turn %d", hand.CurrentBet, *hand.TurnSeat)
	}

	must(t, hand.Bet(1, 20))
	if hand.CurrentBet != 0 || hand.Pot != 80 {
		t.Fatalf("round should end once the raise is called: bet %d, pot %d", hand.CurrentBet, hand.Pot)
	}
}
