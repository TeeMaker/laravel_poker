package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var HandPlayer = factory.New(func(fake *factory.Faker) models.HandPlayer {
	return models.HandPlayer{
		Seat:      0,
		Stack:     fake.Number(100, 1000),
		Committed: 0,
		Folded:    false,
	}
})
