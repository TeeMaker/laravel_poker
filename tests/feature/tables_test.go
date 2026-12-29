package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"

	"app/database/factories"
	"app/events"
	"app/tests"
)

func TestPlacingABetBroadcastsItToTheTable(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	user := client.Create(factories.User)
	opponent := client.Create(factories.User)

	client.ActingAs(&user).Post("/tables/7/sit", nil)
	client.ActingAs(&opponent).Post("/tables/7/sit", nil)

	client.ActingAs(&user).Post("/tables/7/bet", url.Values{"amount": {"25"}}).
		AssertRedirectToRoute("tables.show", 7)

	broadcasts.AssertBroadcastedTimes[events.PlayerBet](1)
	broadcasts.AssertBroadcasted(func(e events.PlayerBet, b broadcasttest.Broadcast) bool {
		return b.Channels[0] == broadcast.Presence("tables.7") &&
			e.UserID == user.ID && e.Name == user.Name && e.Amount == 25
	})
}

func TestGuestsCannotBet(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)

	client.Post("/tables/7/bet", url.Values{"amount": {"25"}}).AssertRedirectToRoute("login")

	broadcasts.AssertNothingBroadcasted()
}

func TestABetNeedsAPositiveAmount(t *testing.T) {
	for name, input := range map[string]url.Values{
		"missing": {},
		"zero":    {"amount": {"0"}},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			broadcasts := broadcasttest.New(client)
			user := client.Create(factories.User)

			client.ActingAs(&user).Post("/tables/7/bet", input).AssertInvalid("amount")

			broadcasts.AssertNothingBroadcasted()
		})
	}
}

func TestTheTableShowsTheSignedInPlayersState(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	opponent := client.Create(factories.User)

	client.ActingAs(&opponent).Post("/tables/7/sit", nil).AssertRedirectToRoute("tables.show", 7)
	client.ActingAs(&user).Post("/tables/7/sit", nil).AssertRedirectToRoute("tables.show", 7)

	client.ActingAs(&user).Get("/tables/7").
		AssertOK().
		AssertInertia("Tables").
		AssertProp("player.user_id", user.ID).
		AssertProp("player.seat", 1).
		AssertProp("player.stack", 980).
		AssertProp("player.committed", 20).
		AssertProp("players.0.committed", 10).
		AssertProp("players.1.committed", 20).
		AssertProp("buttonSeat", 0).
		AssertProp("sbSeat", 0).
		AssertProp("bbSeat", 1).
		AssertPropCount("player.cards", 2)
}

func TestTheTableHasNoPlayerForSomeoneNotSeated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/tables/7").
		AssertOK().
		AssertProp("player", nil).
		AssertProp("buttonSeat", nil).
		AssertProp("sbSeat", nil).
		AssertProp("bbSeat", nil)
}

func TestEveryPlayerSeesTheirSeatAfterSitting(t *testing.T) {
	client := tests.New(t)

	// The second player starts the hand, so the third waits for the next one.
	for seat, cards := range []int{0, 2, 0} {
		user := client.Create(factories.User)

		client.ActingAs(&user).Post("/tables/7/sit", nil).AssertRedirectToRoute("tables.show", 7)
		client.ActingAs(&user).Get("/tables/7").
			AssertOK().
			AssertProp("player.user_id", user.ID).
			AssertProp("player.seat", seat).
			AssertPropCount("player.cards", cards)
	}
}

func TestAPlayerCannotTakeTwoSeats(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	opponent := client.Create(factories.User)

	client.ActingAs(&user).Post("/tables/7/sit", nil)
	client.ActingAs(&user).Post("/tables/7/sit", nil)
	client.ActingAs(&opponent).Post("/tables/7/sit", nil)

	client.ActingAs(&opponent).Get("/tables/7").AssertProp("player.seat", 1)
}

func TestSittingDownIsBroadcastToTheTable(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	user := client.Create(factories.User)
	watcher := client.Create(factories.User)

	client.ActingAs(&user).Post("/tables/7/sit", nil).AssertRedirectToRoute("tables.show", 7)

	broadcasts.AssertBroadcasted(func(e events.PlayerSat, b broadcasttest.Broadcast) bool {
		return b.Channels[0] == broadcast.Presence("tables.7") && e.UserID == user.ID && e.Name == user.Name
	})

	client.ActingAs(&watcher).Get("/tables/7").
		AssertProp("player", nil).
		AssertPropCount("players", 1).
		AssertProp("players.0.name", user.Name).
		AssertPropMissing("players.0.cards")
}

func TestARejectedSitIsNotBroadcast(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/tables/7/sit", nil)
	client.ActingAs(&user).Post("/tables/7/sit", nil)

	broadcasts.AssertBroadcastedTimes[events.PlayerSat](1)
}

func TestSittingOutIsShownToTheTable(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	user := client.Create(factories.User)
	opponent := client.Create(factories.User)

	client.ActingAs(&user).Post("/tables/7/sit", nil)
	client.ActingAs(&user).Post("/tables/7/sitout", nil).AssertRedirectToRoute("tables.show", 7)
	client.ActingAs(&opponent).Post("/tables/7/sit", nil)

	broadcasts.AssertBroadcastedTimes[events.PlayerSatOut](1)

	client.ActingAs(&opponent).Get("/tables/7").
		AssertProp("players.0.sat_out", true).
		AssertProp("players.1.sat_out", false)
}

func TestSittingOutHeadsUpIsShownOnceTheHandEnds(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	opponent := client.Create(factories.User)

	client.ActingAs(&user).Post("/tables/7/sit", nil)
	client.ActingAs(&opponent).Post("/tables/7/sit", nil)
	client.ActingAs(&user).Post("/tables/7/sitout", nil)
	client.ActingAs(&opponent).Get("/tables/7").AssertProp("players.0.sat_out", false)
	client.ActingAs(&user).Get("/tables/7").
		AssertProp("player.sat_out", true).
		AssertPropCount("player.cards", 2)

	client.ActingAs(&user).Post("/tables/7/fold", nil)
	client.ActingAs(&opponent).Get("/tables/7").AssertProp("players.0.sat_out", true)
}

func TestCardsAreShownToTheTableAtShowdown(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	opponent := client.Create(factories.User)
	watcher := client.Create(factories.User)

	client.ActingAs(&user).Post("/tables/7/sit", nil)
	client.ActingAs(&opponent).Post("/tables/7/sit", nil)
	// Keeps the next hand from being dealt, so the finished one stays on the table.
	client.ActingAs(&user).Post("/tables/7/sitout", nil)

	client.ActingAs(&user).Post("/tables/7/call", nil)
	client.ActingAs(&opponent).Post("/tables/7/check", nil)
	for range 3 {
		client.ActingAs(&watcher).Get("/tables/7").
			AssertPropCount("players.0.showdown_cards", 0).
			AssertPropCount("players.1.showdown_cards", 0)

		client.ActingAs(&user).Post("/tables/7/check", nil)
		client.ActingAs(&opponent).Post("/tables/7/check", nil)
	}

	client.ActingAs(&watcher).Get("/tables/7").
		AssertPropCount("players.0.showdown_cards", 2).
		AssertPropCount("players.1.showdown_cards", 2)
}

func TestTheTableShowsWhoHasFolded(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	opponent := client.Create(factories.User)
	waiting := client.Create(factories.User)

	client.ActingAs(&user).Post("/tables/7/sit", nil)
	client.ActingAs(&opponent).Post("/tables/7/sit", nil)
	client.ActingAs(&waiting).Post("/tables/7/sit", nil)
	// Keeps the next hand from being dealt, so the finished one stays on the table.
	client.ActingAs(&user).Post("/tables/7/sitout", nil)
	client.ActingAs(&waiting).Post("/tables/7/sitout", nil)

	client.ActingAs(&waiting).Get("/tables/7").
		AssertProp("players.0.has_cards", true).
		AssertProp("players.0.folded", false).
		AssertPropCount("players.0.showdown_cards", 0).
		AssertProp("players.2.has_cards", false).
		AssertProp("players.2.folded", false)

	client.ActingAs(&user).Post("/tables/7/fold", nil)

	client.ActingAs(&waiting).Get("/tables/7").
		AssertProp("players.0.has_cards", false).
		AssertProp("players.0.folded", true).
		AssertProp("players.1.has_cards", true).
		AssertPropCount("players.1.showdown_cards", 0)
}

func TestComingBackStartsAHandWhenTheTableWasWaiting(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	opponent := client.Create(factories.User)

	client.ActingAs(&user).Post("/tables/7/sit", nil)
	client.ActingAs(&user).Post("/tables/7/sitout", nil)
	client.ActingAs(&opponent).Post("/tables/7/sit", nil)
	client.ActingAs(&user).Get("/tables/7").AssertPropCount("player.cards", 0)

	client.ActingAs(&user).Post("/tables/7/comeback", nil).AssertRedirectToRoute("tables.show", 7)

	client.ActingAs(&user).Get("/tables/7").
		AssertProp("player.sat_out", false).
		AssertPropCount("player.cards", 2)
}
