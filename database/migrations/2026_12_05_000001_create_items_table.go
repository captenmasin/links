package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "items", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("user_id").Constrained().CascadeOnDelete()
		t.String("title")
		t.Text("url").Nullable()
		t.Text("notes").Nullable()
		t.String("type")
		t.String("path").Nullable()
		t.String("mime").Nullable()
		t.String("original_name").Nullable()
		t.BigInteger("size").Nullable()
		t.Boolean("favorite").Default(false)
		t.Boolean("archived").Default(false)
		t.Timestamps()
		t.Index("user_id", "archived", "created_at")
	})
}
