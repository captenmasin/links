package migrations

import (
	"context"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addUserAvatar(ctx context.Context) error {
	if db.From(ctx).Dialect() == db.SQLite {
		exists, err := schema.HasColumn(ctx, "users", "avatar")
		if err != nil || exists {
			return err
		}
		// SQLite can add this column without rebuilding users or disabling foreign keys.
		_, err = db.Exec(ctx, "ALTER TABLE users ADD COLUMN avatar BLOB")
		return err
	}
	return schema.Alter(ctx, "users", func(t *schema.Blueprint) {
		t.Binary("avatar").Nullable()
	})
}
