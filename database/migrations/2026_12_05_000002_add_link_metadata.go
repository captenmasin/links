package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func addLinkMetadata(ctx context.Context) error {
	return schema.Alter(ctx, "items", func(table *schema.Blueprint) {
		table.Text("description").Nullable()
		table.String("site_name").Nullable()
		table.Text("article_text").Nullable()
		table.String("url_key").Nullable()
		table.String("content_hash").Nullable()
		table.Boolean("title_custom").Default(false)
		table.Boolean("processing").Default(false)
		table.Unique("user_id", "url_key")
		table.Unique("user_id", "content_hash")
		table.String("preview_path").Nullable()
		table.String("preview_mime").Nullable()
	})
}
