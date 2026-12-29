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
	if table.ActivePlayer(2).SatOut {
		t.Fatal("sitting out changed the current hand")
	}
	must(t, table.Fold(1))

	hand := table.NewHand()
	assertSeats(t, hand, 2, 0, 2)

	player := table.ActivePlayer(2)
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

func assertButton(t *testing.T, hand *Hand, want int) {
	t.Helper()
	if *hand.ButtonSeat != want {
		t.Fatalf("got button %d, want %d", *hand.ButtonSeat, want)
	}
}

func TestTheSmallBlindHasTheButtonHeadsUp(t *testing.T) {
	table := newTable(t, 2)
	assertButton(t, table.CurrentHand(), 0)
}

func TestTheButtonIsBehindTheSmallBlindAndStaysPutOnAFold(t *testing.T) {
	table := newTable(t, 5)
	must(t, table.Fold(1))

	hand := table.NewHand()
	assertSeats(t, hand, 1, 2, 3)
	assertButton(t, hand, 0)

	must(t, table.Fold(4))
	assertButton(t, hand, 0)
}

func TestTheButtonSkipsASatOutPlayer(t *testing.T) {
	table := newTable(t, 5)
	must(t, table.SitOut(1))
	must(t, table.Fold(1))

	assertButton(t, table.NewHand(), 4)
}

func TestOnlyAPlayerWhoFoldedTheirCardsCountsAsActed(t *testing.T) {
	table := newTable(t, 4)
	must(t, table.SitOut(4))
	must(t, table.Fold(1))

	hand := table.NewHand()
	must(t, table.Fold(1))
	must(t, table.Call(2))
	must(t, table.Check(3))
	if !hand.FlopDelt {
		t.Fatal("expected the flop")
	}

	if folded := hand.Player(1); !folded.Folded || !folded.Acted {
		t.Fatalf("folded player lost their fold on the flop: %+v", folded)
	}
	if satOut := hand.Player(4); !satOut.Folded || satOut.Acted {
		t.Fatalf("sat out player looks like they folded: %+v", satOut)
	}
}

func TestComingBackStartsTheHandTheTableIsWaitingFor(t *testing.T) {
	table := newTable(t, 2)
	must(t, table.SitOut(1))
	must(t, table.Fold(1))
	table.StartNextHand()
	if len(table.Hands) != 1 {
		t.Fatal("dealt a hand to a single player")
	}

	must(t, table.ComeBack(1))
	if len(table.Hands) != 2 || len(table.ActivePlayer(1).Cards) != 2 {
		t.Fatal("expected coming back to start a hand")
	}
}

func TestComingBackDoesNotCutTheShowdownShort(t *testing.T) {
	table := newTable(t, 2)
	must(t, table.SitOut(1))
	must(t, table.Fold(1))

	must(t, table.ComeBack(1))
	if len(table.Hands) != 1 {
		t.Fatal("started a hand before the next one was due")
	}

	table.StartNextHand()
	must(t, table.SitOut(2))
	must(t, table.ComeBack(2))
	if len(table.Hands) != 2 {
		t.Fatalf("got %d hands, want 2", len(table.Hands))
	}
}
