package migrations

import (
	"context"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// SQLite triggers cover changes from requests, queued jobs and imports, atomically
// with the item write. A revision survives restarts and carries no private data.
func addLibraryRevision(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(t *schema.Blueprint) {
		t.BigInteger("library_revision").Default(0)
	}); err != nil {
		return err
	}
	for _, statement := range []string{
		`CREATE TRIGGER items_library_insert AFTER INSERT ON items BEGIN UPDATE users SET library_revision = library_revision + 1 WHERE id = NEW.user_id; END`,
		`CREATE TRIGGER items_library_update AFTER UPDATE ON items BEGIN UPDATE users SET library_revision = library_revision + 1 WHERE id = NEW.user_id OR id = OLD.user_id; END`,
		`CREATE TRIGGER items_library_delete AFTER DELETE ON items BEGIN UPDATE users SET library_revision = library_revision + 1 WHERE id = OLD.user_id; END`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
