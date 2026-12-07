package articles

import (
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// StoreArticle は記事作成の入力構造体です。
// title / body / published_at だけを定義し、それ以外の項目は
// DB 用の構造体に渡さないことでマスアサインメント対策とします。
// これは以下と対応します:
// - Laravel PHP の $fillable
// - Rails のストロングパラメータ (permit)
// - Django の Meta.fields
// - Next.js の zod スキーマ（スキーマに無いキーは捨てられる）
// - Rust の #[laravel::input(fills = Article)]
type StoreArticle struct {
	Title       string     `json:"title"`
	Body        string     `json:"body"`
	PublishedAt *time.Time `json:"published_at"`
}

func (f *StoreArticle) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title,
			rule.Required.Message("タイトルは必須です"),
			rule.Max(100).Message("タイトルは100文字以内で入力してください"),
		).Label("タイトル"),
		rule.Field(&f.Body,
			rule.Required.Message("本文は必須です"),
		).Label("本文"),
	)
}

// UpdateArticle は記事更新の入力構造体です。
// published_at が送られなかった場合は元の値を保持するため、
// validation.Sometimes を使用します。
type UpdateArticle struct {
	Title       string                           `json:"title"`
	Body        string                           `json:"body"`
	PublishedAt validation.Sometimes[*time.Time] `json:"published_at"`
}

func (f *UpdateArticle) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title,
			rule.Required.Message("タイトルは必須です"),
			rule.Max(100).Message("タイトルは100文字以内で入力してください"),
		).Label("タイトル"),
		rule.Field(&f.Body,
			rule.Required.Message("本文は必須です"),
		).Label("本文"),
	)
}

func articleValues(form *StoreArticle) db.Values {
	now := time.Now().UTC()
	return db.Values{
		"title":        form.Title,
		"body":         form.Body,
		"published_at": form.PublishedAt,
		"created_at":   now,
		"updated_at":   now,
	}
}

func articleUpdateValues(form *UpdateArticle) db.Values {
	values := db.Values{
		"title":      form.Title,
		"body":       form.Body,
		"updated_at": time.Now().UTC(),
	}
	if form.PublishedAt.Present && form.PublishedAt.Value != nil {
		values["published_at"] = *form.PublishedAt.Value
	} else if form.PublishedAt.Present {
		values["published_at"] = nil
	}
	return values
}

func Index(r *web.Request) *web.Response {
	var articles []models.Article
	if err := models.Published(time.Now().UTC()).OrderByDesc("published_at").GetInto(r, &articles); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Articles/Index", inertia.Props{
		"articles": articles,
	})
}

func All(r *web.Request) *web.Response {
	var articles []models.Article
	if err := db.Table("articles").OrderByDesc("created_at").GetInto(r, &articles); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Articles/All", inertia.Props{
		"articles": articles,
	})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Articles/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreArticle]()
	if err != nil {
		return web.Fail(err)
	}

	id, err := db.Table("articles").InsertGetID(r, articleValues(&form))
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("articles.show", "article", id)
}

func Show(r *web.Request) *web.Response {
	id, err := strconv.Atoi(r.PathValue("article"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	var article models.Article
	if err := db.Table("articles").Where("id", "=", id).FirstInto(r, &article); err != nil {
		return web.Abort(http.StatusNotFound)
	}

	return inertia.Render("Articles/Show", inertia.Props{
		"article": article,
	})
}

func Edit(r *web.Request) *web.Response {
	id, err := strconv.Atoi(r.PathValue("article"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	var article models.Article
	if err := db.Table("articles").Where("id", "=", id).FirstInto(r, &article); err != nil {
		return web.Abort(http.StatusNotFound)
	}

	return inertia.Render("Articles/Edit", inertia.Props{
		"article": article,
	})
}

func Update(r *web.Request) *web.Response {
	id, err := strconv.Atoi(r.PathValue("article"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[UpdateArticle]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := db.Table("articles").Where("id", "=", id).Update(r, articleUpdateValues(&form)); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("articles.show", "article", id)
}

func Destroy(r *web.Request) *web.Response {
	id, err := strconv.Atoi(r.PathValue("article"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := db.Table("articles").Where("id", "=", id).Delete(r); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("articles.index")
}
