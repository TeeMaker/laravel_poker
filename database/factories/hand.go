package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Hand = factory.New(func(fake *factory.Faker) models.Hand {
	return models.Hand{
		Pot:        0,
		CurrentBet: 0,
		TurnSeat:   nil,
	}
})
