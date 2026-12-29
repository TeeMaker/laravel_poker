package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createHandPlayersTable(ctx context.Context) error {
	return schema.Create(ctx, "hand_players", func(table *schema.Blueprint) {
		table.ID()
		table.Integer("hand_id").Unsigned()
		table.Integer("user_id").Unsigned()
		table.Integer("seat").Unsigned()
		table.Integer("stack").Default(0)
		table.Integer("committed").Default(0)
		table.Boolean("folded").Default(false)
		table.Unique("hand_id", "user_id")
		table.Unique("hand_id", "seat")
	})
}
