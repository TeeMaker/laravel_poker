package poker

import (
	"errors"
	"testing"
)

func newTable(t *testing.T, players int) *Table {
	t.Helper()
	table := &Table{}
	for i := range players {
		must(t, table.Sit(int64(i+1), "Player"))
	}
	return table
}

func assertSeats(t *testing.T, hand *Hand, sb, bb, turn int) {
	t.Helper()
	if *hand.SBSeat != sb || *hand.BBSeat != bb || *hand.TurnSeat != turn {
		t.Fatalf("got small blind %d, big blind %d, turn %d; want %d, %d, %d",
			*hand.SBSeat, *hand.BBSeat, *hand.TurnSeat, sb, bb, turn)
	}
}

func TestBlindsSwitchAfterAHeadsUpFold(t *testing.T) {
	table := newTable(t, 2)
	assertSeats(t, table.CurrentHand(), 0, 1, 0)

	must(t, table.Fold(1))
	assertSeats(t, table.NewHand(), 1, 0, 1)

	must(t, table.Fold(2))
	assertSeats(t, table.NewHand(), 0, 1, 0)
}

func TestBlindsMoveOneSeatWhenEveryoneFolds(t *testing.T) {
	// The third player sits once the first hand is under way, so joins from the second.
	table := newTable(t, 3)
	must(t, table.Fold(1))
	assertSeats(t, table.NewHand(), 1, 2, 0)

	must(t, table.Fold(1))
	must(t, table.Fold(2))
	assertSeats(t, table.NewHand(), 2, 0, 1)
}

func TestASeventhPlayerCannotSit(t *testing.T) {
	table := newTable(t, 6)

	if err := table.Sit(7, "Player"); !errors.Is(err, ErrTableFull) {
		t.Fatalf("got %v, want %v", err, ErrTableFull)
	}
}

func TestASatOutPlayerIsSkippedInTheNextHand(t *testing.T) {
	table := newTable(t, 3)
	must(t, table.SitOut(2))
	if table.Player(2).SatOut {
		t.Fatal("sitting out changed the current hand")
	}
	must(t, table.Fold(1))

	hand := table.NewHand()
	assertSeats(t, hand, 2, 0, 2)

	player := table.Player(2)
	if !player.SatOut || len(player.Cards) != 0 || player.Committed != 0 {
		t.Fatalf("sat out player was dealt in: %+v", player)
	}

	must(t, table.Fold(3))
	if !hand.Over {
		t.Fatal("expected the hand to end with one player left")
	}
}

func TestAHandNeedsTwoPlayersWhoAreNotSatOut(t *testing.T) {
	table := newTable(t, 1)
	must(t, table.SitOut(1))
	must(t, table.Sit(2, "Player"))

	if table.CurrentHand() != nil {
		t.Fatal("a hand started with only one player ready")
	}
}
