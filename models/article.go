package models

import (
	"time"

	"go.laravel.com/db"
)

// Article は記事モデルです。
type Article struct {
	ID          int        `json:"id"`
	Title       string     `json:"title"`
	Body        string     `json:"body"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// Published は公開済みスコープです。published_at が null でなく、
// 現在時刻以前の記事だけを絞り込みます。
// 現在時刻を引数で受け取ることで、テストで時刻を固定できます。
func Published(now time.Time) *db.Query {
	return db.Table("articles").
		WhereNotNull("published_at").
		Where("published_at", "<=", now)
}
