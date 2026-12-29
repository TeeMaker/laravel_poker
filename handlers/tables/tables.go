package tables

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
	"app/poker"
	"app/services"
)

type PlaceBet struct {
	Amount int `json:"amount"`
}

func (f *PlaceBet) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Amount, rule.Required, rule.Min(1)))
}

// SeatedPlayer is what everyone at the table may see, so it only has cards revealed at showdown.
type SeatedPlayer struct {
	UserID        int64         `json:"user_id"`
	Name          string        `json:"name"`
	Seat          int           `json:"seat"`
	Stack         int           `json:"stack"`
	Committed     int           `json:"committed"`
	SatOut        bool          `json:"sat_out"`
	Folded        bool          `json:"folded"`
	HasCards      bool          `json:"has_cards"`
	ShowDownCards []*poker.Card `json:"showdown_cards"`
}

func Show(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	user := models.CurrentUser(r)

	var player *poker.Player
	var currentSeat *int
	var pot int
	var currentBet int
	var communityCards []*poker.Card
	var winningCards []*poker.Card
	var bbSeat *int
	var sbSeat *int
	var buttonSeat *int
	players := []SeatedPlayer{}
	err = services.From(r).Tables.With(id, func(table *poker.Table) error {
		if seated := table.Player(user.ID); seated != nil {
			// Copied because the page renders after the table's lock is released...
			snapshot := *table.ActivePlayer(user.ID)
			// Sitting out only reaches the hand when the next one starts.
			snapshot.SatOut = seated.SatOut
			player = &snapshot
		}
		if hand := table.CurrentHand(); hand != nil {
			currentSeat = hand.TurnSeat
			pot = hand.Pot
			currentBet = hand.CurrentBet
			communityCards = hand.CommunityCards
			winningCards = hand.WinningCards
			bbSeat = hand.BBSeat
			sbSeat = hand.SBSeat
			buttonSeat = hand.ButtonSeat
		}
		for _, seated := range table.Players {
			current := table.ActivePlayer(seated.UserID)
			satOut := current.SatOut
			// Players who were not dealt in also count as folded in the hand.
			dealtIn := len(current.Cards) > 0
			if hand := table.CurrentHand(); hand != nil && hand.Over {
				satOut = seated.SatOut
			}
			players = append(players, SeatedPlayer{
				UserID:        current.UserID,
				Name:          current.Name,
				Seat:          current.Seat,
				Stack:         current.Stack,
				Committed:     current.Committed,
				SatOut:        satOut,
				Folded:        current.Folded && current.Acted,
				HasCards:      dealtIn && !current.Folded,
				ShowDownCards: table.CurrentHand().ShowdownCards(seated.UserID),
			})
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Tables", inertia.Props{"id": id, "player": player,
		"players": players, "pot": pot, "currentSeat": currentSeat,
		"currentBet": currentBet, "communityCards": communityCards, "winningCards": winningCards,
		"bbSeat": bbSeat, "sbSeat": sbSeat, "buttonSeat": buttonSeat})
}

func Sit(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	user := models.CurrentUser(r)

	err = services.From(r).Tables.With(id, func(table *poker.Table) error {
		return table.Sit(user.ID, user.Name)
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.PlayerSat{TableID: id, UserID: user.ID, Name: user.Name}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("tables.show", id)
}

func Bet(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[PlaceBet]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	var over bool
	err = services.From(r).Tables.With(id, func(table *poker.Table) error {
		if err := table.Bet(user.ID, form.Amount); err != nil {
			return err
		}

		over = table.CurrentHand().Over
		return nil
	})
	if err != nil {
		return web.Invalid("amount", err.Error())
	}

	if err := event.Dispatch(r, events.PlayerBet{TableID: id, UserID: user.ID, Name: user.Name, Amount: form.Amount}); err != nil {
		return web.Fail(err)
	}

	if over {
		startNextHand(r, id)
	}

	return web.RedirectRoute("tables.show", id)
}

func Fold(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	user := models.CurrentUser(r)

	var over bool
	err = services.From(r).Tables.With(id, func(table *poker.Table) error {
		if err := table.Fold(user.ID); err != nil {
			return err
		}

		over = table.CurrentHand().Over
		return nil
	})

	if err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.PlayerFold{TableID: id, UserID: user.ID, Name: user.Name}); err != nil {
		return web.Fail(err)
	}

	if over {
		startNextHand(r, id)
	}

	return web.RedirectRoute("tables.show", id)
}

func Check(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	user := models.CurrentUser(r)

	var over bool
	err = services.From(r).Tables.With(id, func(table *poker.Table) error {
		if err := table.Check(user.ID); err != nil {
			return err
		}

		over = table.CurrentHand().Over
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.PlayerCheck{TableID: id, UserID: user.ID, Name: user.Name}); err != nil {
		return web.Fail(err)
	}

	if over {
		startNextHand(r, id)
	}

	return web.RedirectRoute("tables.show", id)
}

func Call(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	user := models.CurrentUser(r)

	var over bool
	err = services.From(r).Tables.With(id, func(table *poker.Table) error {
		if err := table.Call(user.ID); err != nil {
			return err
		}

		over = table.CurrentHand().Over
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.PlayerCheck{TableID: id, UserID: user.ID, Name: user.Name}); err != nil {
		return web.Fail(err)
	}

	if over {
		startNextHand(r, id)
	}

	return web.RedirectRoute("tables.show", id)
}

const showdownPause = 3 * time.Second

func startNextHand(r *web.Request, id int64) {
	r.Background(func(ctx context.Context) error {
		time.Sleep(showdownPause)

		err := services.From(ctx).Tables.With(id, func(table *poker.Table) error {
			table.StartNextHand()
			return nil
		})
		if err != nil {
			return err
		}

		return event.Dispatch(ctx, events.HandStarted{TableID: id})
	})
}

func SitOut(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	user := models.CurrentUser(r)

	err = services.From(r).Tables.With(id, func(table *poker.Table) error {
		return table.SitOut(user.ID)
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.PlayerSatOut{TableID: id, UserID: user.ID, Name: user.Name}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("tables.show", id)
}

func ComeBack(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	user := models.CurrentUser(r)

	err = services.From(r).Tables.With(id, func(table *poker.Table) error {
		return table.ComeBack(user.ID)
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.PlayerSatOut{TableID: id, UserID: user.ID, Name: user.Name}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("tables.show", id)
}

func Leave(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	user := models.CurrentUser(r)

	err = services.From(r).Tables.With(id, func(table *poker.Table) error {
		return table.Leave(user.ID)
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.PlayerSatOut{TableID: id, UserID: user.ID, Name: user.Name}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("tables.show", id)
}
