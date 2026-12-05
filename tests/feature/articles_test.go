package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"app/tests"
)

func TestTheCreatePageRendersTheForm(t *testing.T) {
	client := tests.New(t)

	client.Get("/articles/create").AssertOK().AssertSee("記事作成")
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
		AssertOK().
		AssertSee("articles.store")

	client.From("/articles/create").
		Post("/articles", url.Values{"title": {hundredAndOne}, "body": {"本文です"}}).
		AssertRedirectBackWithErrors("title").
		AssertSessionHasInput("title", hundredAndOne)
}

func TestAValidArticleIsAccepted(t *testing.T) {
	client := tests.New(t)

	client.From("/articles/create").
		Post("/articles", url.Values{"title": {"Goのバリデーション"}, "body": {"r.Validate で検証する"}}).
		AssertOK().
		AssertSee("articles.store")
}
