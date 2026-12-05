package articles

import (
	"html/template"
	"net/http"
	"strconv"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type StoreArticle struct {
	Title string `json:"title"`
	Body  string `json:"body"`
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

type Article struct {
	ID    int
	Title string
	Body  template.HTML
}

type IndexPage struct {
	Articles []Article
}

type ShowPage struct {
	Article Article
}

type CreatePage struct{}

func articleList() []Article {
	return []Article{
		{ID: 1, Title: "テンプレートの基本", Body: template.HTML("レイアウトは <strong>template</strong> と block を使う")},
		{ID: 2, Title: "コンポーネント", Body: template.HTML("<em>render</em> と dict で部品化")},
		{ID: 3, Title: "制御構文", Body: template.HTML("range と if で繰り返しと分岐")},
	}
}

func Index(r *web.Request) *web.Response {
	return web.View("articles.index", IndexPage{Articles: articleList()})
}

func Create(r *web.Request) *web.Response {
	return web.View("articles.create", CreatePage{})
}

func Store(r *web.Request) *web.Response {
	if _, err := r.Validate[StoreArticle](); err != nil {
		return web.Fail(err)
	}

	return web.Text("articles.store")
}

func Show(r *web.Request) *web.Response {
	id, err := strconv.Atoi(r.PathValue("article"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	for _, article := range articleList() {
		if article.ID == id {
			return web.View("articles.show", ShowPage{Article: article})
		}
	}

	return web.Abort(http.StatusNotFound)
}

func Edit(r *web.Request) *web.Response {
	return web.Text("articles.edit")
}

func Update(r *web.Request) *web.Response {
	return web.Text("articles.update")
}

func Destroy(r *web.Request) *web.Response {
	return web.Text("articles.destroy")
}
