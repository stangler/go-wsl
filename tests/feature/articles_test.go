package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/models"
	"app/tests"
)

// ===== モジュール4の既存テスト（Inertia 対応に修正）=====

func TestTheCreatePageRendersTheForm(t *testing.T) {
	client := tests.New(t)

	client.Get("/articles/create").AssertOK().AssertSee("Articles/Create")
}

func TestTheTitleAndBodyAreRequired(t *testing.T) {
	client := tests.New(t)

	client.From("/articles/create").
		Post("/articles", url.Values{"title": {""}, "body": {""}}).
		AssertRedirectBackWithErrors("title", "body").
		AssertInvalidMessage("title", "タイトルは必須です").
		AssertInvalidMessage("body", "本文は必須です")
}

func TestTheTitleMayNotExceed100Characters(t *testing.T) {
	client := tests.New(t)
	title := strings.Repeat("a", 101)

	client.From("/articles/create").
		Post("/articles", url.Values{"title": {title}, "body": {"本文です"}}).
		AssertRedirectBackWithErrors("title").
		AssertInvalidMessage("title", "タイトルは100文字以内で入力してください").
		AssertSessionHasInput("title", title)
}

func TestTheTitleCountsMultibyteCharactersOneByOne(t *testing.T) {
	client := tests.New(t)
	hundred := strings.Repeat("あ", 100)
	hundredAndOne := strings.Repeat("あ", 101)

	client.From("/articles/create").
		Post("/articles", url.Values{"title": {hundred}, "body": {"本文です"}}).
		AssertRedirectToRoute("articles.show", "article", 1)

	client.From("/articles/create").
		Post("/articles", url.Values{"title": {hundredAndOne}, "body": {"本文です"}}).
		AssertRedirectBackWithErrors("title").
		AssertSessionHasInput("title", hundredAndOne)
}

func TestAValidArticleIsAccepted(t *testing.T) {
	client := tests.New(t)

	client.From("/articles/create").
		Post("/articles", url.Values{"title": {"Goのバリデーション"}, "body": {"r.Validate で検証する"}}).
		AssertRedirectToRoute("articles.show", "article", 1)
}

// ===== モジュール5: 作成・更新・削除 =====

func TestAnArticleCanBeCreated(t *testing.T) {
	client := tests.New(t)

	client.From("/articles/create").
		Post("/articles", url.Values{"title": {"Test Article"}, "body": {"This is the body."}}).
		AssertRedirectToRoute("articles.show", "article", 1)

	client.AssertDatabaseHas("articles", db.Values{
		"title":        "Test Article",
		"body":         "This is the body.",
		"published_at": nil,
	})
}

func TestAnArticleCanBeCreatedWithPublishedAt(t *testing.T) {
	client := tests.New(t)

	client.From("/articles/create").
		Post("/articles", url.Values{
			"title":        {"Published Article"},
			"body":         {"Body"},
			"published_at": {"2026-12-06T12:00:00Z"},
		}).
		AssertRedirectToRoute("articles.show", "article", 1)

	client.AssertDatabaseHas("articles", db.Values{
		"title": "Published Article",
	})
}

func TestAnArticleCanBeUpdated(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	id, err := db.Table("articles").InsertGetID(ctx, db.Values{
		"title":        "Original",
		"body":         "Original body",
		"published_at": nil,
		"created_at":   time.Now().UTC(),
		"updated_at":   time.Now().UTC(),
	})
	if err != nil {
		t.Fatal(err)
	}

	client.From("/articles/"+strconv.FormatInt(id, 10)+"/edit").
		Put("/articles/"+strconv.FormatInt(id, 10), url.Values{
			"title":        {"Updated"},
			"body":         {"Updated body"},
			"published_at": {"2026-12-07T00:00:00Z"},
		}).
		AssertRedirectToRoute("articles.show", "article", id)

	client.AssertDatabaseHas("articles", db.Values{
		"id":    id,
		"title": "Updated",
		"body":  "Updated body",
	})
}

func TestAnArticleCanBeUpdatedWithPublishedAt(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	id, err := db.Table("articles").InsertGetID(ctx, db.Values{
		"title":        "Original",
		"body":         "Original body",
		"published_at": nil,
		"created_at":   time.Now().UTC(),
		"updated_at":   time.Now().UTC(),
	})
	if err != nil {
		t.Fatal(err)
	}

	client.From("/articles/"+strconv.FormatInt(id, 10)+"/edit").
		Put("/articles/"+strconv.FormatInt(id, 10), url.Values{
			"title":        {"Updated"},
			"body":         {"Updated body"},
			"published_at": {"2026-12-07T00:00:00Z"},
		}).
		AssertRedirectToRoute("articles.show", "article", id)

	client.AssertDatabaseHas("articles", db.Values{
		"id":           id,
		"title":        "Updated",
		"body":         "Updated body",
		"published_at": time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC),
	})
}

func TestAnArticleCanBeUpdatedWithoutPublishedAt(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	originalTime := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	id, err := db.Table("articles").InsertGetID(ctx, db.Values{
		"title":        "Original",
		"body":         "Original body",
		"published_at": originalTime,
		"created_at":   time.Now().UTC(),
		"updated_at":   time.Now().UTC(),
	})
	if err != nil {
		t.Fatal(err)
	}

	client.From("/articles/"+strconv.FormatInt(id, 10)+"/edit").
		Put("/articles/"+strconv.FormatInt(id, 10), url.Values{
			"title": {"Updated Title"},
			"body":  {"Updated body"},
		}).
		AssertRedirectToRoute("articles.show", "article", id)

	client.AssertDatabaseHas("articles", db.Values{
		"id":           id,
		"title":        "Updated Title",
		"body":         "Updated body",
		"published_at": originalTime,
	})
}

func TestAnArticleCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	id, err := db.Table("articles").InsertGetID(ctx, db.Values{
		"title":        "To Delete",
		"body":         "Delete me",
		"published_at": nil,
		"created_at":   time.Now().UTC(),
		"updated_at":   time.Now().UTC(),
	})
	if err != nil {
		t.Fatal(err)
	}

	client.Delete("/articles/" + strconv.FormatInt(id, 10)).AssertRedirectToRoute("articles.index")

	client.AssertDatabaseMissing("articles", db.Values{"id": id})
}

// ===== モジュール5: 公開スコープ =====

func TestPublishedScope(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

	// 過去: 含まれる
	_, err := db.Table("articles").InsertGetID(ctx, db.Values{
		"title":        "Past Article",
		"body":         "Body",
		"published_at": now.Add(-time.Hour),
		"created_at":   time.Now().UTC(),
		"updated_at":   time.Now().UTC(),
	})
	if err != nil {
		t.Fatal(err)
	}

	// now ちょうど: 含まれる
	_, err = db.Table("articles").InsertGetID(ctx, db.Values{
		"title":        "Now Article",
		"body":         "Body",
		"published_at": now,
		"created_at":   time.Now().UTC(),
		"updated_at":   time.Now().UTC(),
	})
	if err != nil {
		t.Fatal(err)
	}

	// 1秒後: 含まれない
	_, err = db.Table("articles").InsertGetID(ctx, db.Values{
		"title":        "Future Article",
		"body":         "Body",
		"published_at": now.Add(time.Second),
		"created_at":   time.Now().UTC(),
		"updated_at":   time.Now().UTC(),
	})
	if err != nil {
		t.Fatal(err)
	}

	// null: 含まれない
	_, err = db.Table("articles").InsertGetID(ctx, db.Values{
		"title":        "Unpublished",
		"body":         "Body",
		"published_at": nil,
		"created_at":   time.Now().UTC(),
		"updated_at":   time.Now().UTC(),
	})
	if err != nil {
		t.Fatal(err)
	}

	var articles []models.Article
	if err := models.Published(now).OrderByDesc("published_at").GetInto(ctx, &articles); err != nil {
		t.Fatal(err)
	}

	if len(articles) != 2 {
		t.Fatalf("expected 2 published articles, got %d", len(articles))
	}

	// published_at の新しい順 = now が先、過去が後
	if articles[0].Title != "Now Article" {
		t.Errorf("expected first article to be 'Now Article', got %s", articles[0].Title)
	}
	if articles[1].Title != "Past Article" {
		t.Errorf("expected second article to be 'Past Article', got %s", articles[1].Title)
	}
}

// ===== モジュール5: マスアサインメント =====

func TestMassAssignmentIgnoresExtraFields(t *testing.T) {
	client := tests.New(t)

	client.From("/articles/create").
		Post("/articles", url.Values{
			"title":       {"Test Title"},
			"body":        {"Test Body"},
			"extra_field": {"ignored"},
			"id":          {"999"},
			"created_at":  {"2020-01-01T00:00:00Z"},
		}).
		AssertRedirectToRoute("articles.show", "article", 1)

	client.AssertDatabaseHas("articles", db.Values{
		"title": "Test Title",
		"body":  "Test Body",
	})

	// id=999 は無視され、auto-increment の 1 になるはず
	client.AssertDatabaseMissing("articles", db.Values{"id": 999})

	// created_at に混入した値も保存されていないはず
	client.AssertDatabaseMissing("articles", db.Values{"created_at": time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)})
}
