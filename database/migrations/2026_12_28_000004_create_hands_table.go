package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createHandsTable(ctx context.Context) error {
	return schema.Create(ctx, "hands", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("table_id")
		table.Integer("pot").Default(0)
		table.Integer("current_bet").Default(0)
		table.Integer("turn_seat").Nullable()
	})
}
