package migrations

import (
	"context"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addAIOrganisation(ctx context.Context) error {
	if db.From(ctx).Dialect() == db.SQLite {
		// Native additive changes preserve rows without rebuilding tables or disabling foreign keys.
		return db.Transaction(ctx, func(ctx context.Context) error {
			for _, column := range []struct{ table, name, definition string }{
				{"users", "ai_api_key", "TEXT"},
				{"users", "ai_model", "TEXT NOT NULL DEFAULT 'gpt-4.1-mini'"},
				{"users", "ai_enabled", "INTEGER NOT NULL DEFAULT 0"},
				{"items", "ai_organised", "INTEGER NOT NULL DEFAULT 0"},
				{"items", "labels_edited", "INTEGER NOT NULL DEFAULT 0"},
				{"items", "ai_error", "TEXT"},
			} {
				exists, err := schema.HasColumn(ctx, column.table, column.name)
				if err != nil {
					return err
				}
				if !exists {
					if _, err := db.Exec(ctx, "ALTER TABLE "+column.table+" ADD COLUMN "+column.name+" "+column.definition); err != nil {
						return err
					}
				}
			}
			return nil
		})
	}
	if err := schema.Alter(ctx, "users", func(t *schema.Blueprint) {
		t.Text("ai_api_key").Nullable()
		t.String("ai_model").Default("gpt-4.1-mini")
		t.Boolean("ai_enabled").Default(false)
	}); err != nil {
		return err
	}
	return schema.Alter(ctx, "items", func(t *schema.Blueprint) {
		t.Boolean("ai_organised").Default(false)
		t.Boolean("labels_edited").Default(false)
		t.String("ai_error").Nullable()
	})
}
