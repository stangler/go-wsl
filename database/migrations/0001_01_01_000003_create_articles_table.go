package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createArticlesTable(ctx context.Context) error {
	return schema.Create(ctx, "articles", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.Text("body")
		table.Timestamp("published_at").Nullable().Index()
		table.Timestamps()
	})
}
