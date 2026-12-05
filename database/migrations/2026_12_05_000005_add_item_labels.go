package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func addItemLabels(ctx context.Context) error {
	return schema.Alter(ctx, "items", func(t *schema.Blueprint) {
		t.String("category").Nullable()
		t.String("category_key").Nullable()
		t.JSON("tags").Default("[]")
		t.Index("user_id", "category_key")
	})
}
