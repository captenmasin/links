package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
	"go.laravel.com/str"
)

func addItemPublicIDs(ctx context.Context) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		exists, err := schema.HasColumn(ctx, "items", "public_id")
		if err != nil {
			return err
		}
		if db.From(ctx).Dialect() == db.SQLite {
			// Add the column and index directly to preserve existing tables and their references.
			if !exists {
				if _, err := db.Exec(ctx, "ALTER TABLE items ADD COLUMN public_id TEXT"); err != nil {
					return err
				}
			}
			if _, err := db.Exec(ctx, "CREATE UNIQUE INDEX IF NOT EXISTS items_public_id_unique ON items (public_id)"); err != nil {
				return err
			}
		} else if !exists {
			if err := schema.Alter(ctx, "items", func(t *schema.Blueprint) {
				t.String("public_id").Nullable().Unique()
			}); err != nil {
				return err
			}
		}
		items, err := db.Table("items").WhereNull("public_id").Select("id").Get[struct{ ID int64 }](ctx)
		if err != nil {
			return err
		}
		for _, item := range items {
			if _, err := db.Table("items").WhereEq("id", item.ID).Update(ctx, db.Values{"public_id": str.Random(12)}); err != nil {
				return err
			}
		}
		return nil
	})
}
