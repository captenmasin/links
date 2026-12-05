package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func addReadingAndTransfers(ctx context.Context) error {
	if err := schema.Alter(ctx, "items", func(t *schema.Blueprint) { t.String("preview_error").Nullable() }); err != nil {
		return err
	}
	if err := schema.Create(ctx, "uploads", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("user_id").Constrained().CascadeOnDelete()
		t.String("key").Unique()
		t.String("name")
		t.BigInteger("size")
		t.BigInteger("offset").Default(0)
		t.Text("chunks")
		t.BigInteger("item_id").Nullable()
		t.Timestamps()
		t.Index("user_id", "created_at")
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "library_imports", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("user_id").Constrained().CascadeOnDelete()
		t.String("path")
		t.String("status")
		t.String("error").Nullable()
		t.Integer("imported").Default(0)
		t.Integer("skipped").Default(0)
		t.Timestamps()
		t.Index("user_id", "created_at")
	})
}
