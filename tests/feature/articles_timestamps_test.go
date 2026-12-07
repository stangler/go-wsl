package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

// 画面（フォーム）から作った記事に created_at / updated_at が入り、
// 一覧・全件・詳細の各画面が表示できることを確認する。
func TestAnArticleCreatedFromTheFormCanBeShown(t *testing.T) {
	client := tests.New(t)

	client.From("/articles/create").
		Post("/articles", url.Values{
			"title":        {"Form Article"},
			"body":         {"Created from the form."},
			"published_at": {"2026-12-06T12:00:00Z"},
		}).
		AssertRedirectToRoute("articles.show", "article", 1)

	client.AssertDatabaseMissing("articles", db.Values{"id": 1, "created_at": nil})
	client.AssertDatabaseMissing("articles", db.Values{"id": 1, "updated_at": nil})

	client.Get("/articles/1").AssertOK()
	client.Get("/articles").AssertOK()
	client.Get("/articles/all").AssertOK()

	client.From("/articles/1/edit").
		Put("/articles/1", url.Values{
			"title": {"Form Article Updated"},
			"body":  {"Updated from the form."},
		}).
		AssertRedirectToRoute("articles.show", "article", 1)

	client.AssertDatabaseMissing("articles", db.Values{"id": 1, "updated_at": nil})
	client.Get("/articles/1").AssertOK()
}
