# Laravel Go 学習リポジトリ（WSL環境）

Laravel Go（ベータ版）を WSL 上で動かして学ぶためのリポジトリです。環境構築手順と、学習で進めた内容のメモをここに残します。あとから見直して復習するための記録です。

- 対象：Laravel Go（`go.laravel.com` v0.1.1、ベータ。v1.0 までは API や設定に互換性のない変更がありうる）
- 参考：[Laravel Go ドキュメント](https://laravel.com/go/docs)
- 姉妹リポジトリ：[rust-wsl](https://github.com/stangler/rust-wsl)（Laravel Rust 版）
- 進捗サマリ：**4 / 14 モジュール完了**（フェーズ1 進行中）

---

## 学習メモ

セクションごとに「やったこと」「Laravel PHP / Rust 版との違い」「つまずいた点」を残します。新しいセクションが終わるたびに、下に追記していきます。

### 1. 環境構築と全体像 — 2026-12-03 ✅ 完了

**やったこと**

- WSL2 上で、mise を使って Go を導入（Node.js と Laravel CLI は Rust 版で導入済み）
- `laravel new go-wsl --go` でプロジェクトを作成
- DB を PostgreSQL から SQLite に切り替えて `laravel migrate` を実行
- `laravel dev` で開発サーバーを起動し、ウェルカムページの表示を確認
- laravel-wsl の課題「tinker で User モデルを1件作って取得する」を Go 版で実施
- Laravel Go には tinker のような対話環境がないため、同じ流れをコンソールコマンド `user:tinker` として書いて実行した
- 作成 → 取得 → 全件取得 → 削除 → 件数0の確認まで成功
- コマンドは `commands/user_tinker.go` を作り、`commands/commands.go` の `All` に追加すると登録される（`laravel make:command` で雛形も作れる）

**Laravel PHP / Rust 版との違いメモ**

- `laravel migrate` / `laravel dev` など、操作コマンドは Rust 版と共通
- Go 版の `.env` には `DB_CONNECTION` がなく、接続先は `DATABASE_URL` だけで決まる（Rust 版は `DB_CONNECTION` と `DATABASE_URL` の両方）
- 使える DB ドライバは `bootstrap/app.go` の `Drivers` で決まる（Rust 版は `Cargo.toml` の features で決まる）
- 初回コンパイルは Go 版が約24秒、Rust 版は約71秒と、Go 版のほうが速い
- 新規アプリは Inertia + React + TypeScript + Tailwind 構成で作成される（Rust 版と同じ）
- tinker に相当する対話環境はない。同じ操作はコンソールコマンドを自作して `laravel user:tinker` で実行する

| 操作 | Laravel PHP（tinker） | Laravel Rust | Laravel Go |
| --- | --- | --- | --- |
| 作成 | `User::create([...])` | `create!(User { ... }).await?` | `model.Create(ctx, &user)` |
| 1件取得 | `User::find($id)` | `User::find(id).await?` | `model.Find[models.User](ctx, id)` |
| 全件取得 | `User::all()` | `User::all().await?` | `model.Query[models.User]().Get(ctx)` |
| 削除 | `$user->delete()` | `user.delete().await?` | `model.Delete(ctx, &user)` |
| 件数 | `User::count()` | `User::query().count().await?` | `model.Query[models.User]().Count(ctx)` |
| 実行方法 | `php artisan tinker` | `laravel user:tinker` | `laravel user:tinker` |

- Go 版のモデルは素の Go 構造体で、操作は `model` パッケージの関数に構造体を渡して行う（Rust 版はモデル自体にメソッドがある）
- どの操作にも `context.Context` を渡す。コマンドの `Run` が受け取る `ctx` を使う
- パスワードは自動でハッシュ化されない（Rust 版は `create!` が自動でハッシュ化する）。今回は削除する使い捨ての行なので平文のまま作成したが、実際のアプリでは保存前にハッシュ化が必要

**つまずいた点・注意点**

- `laravel migrate` が PostgreSQL に接続できない状態だったため、学習用に SQLite へ切り替えた
- `bootstrap/app.go` を `cat > ... <<'EOF'` で書き換える際、タブ文字を含む内容をターミナルに貼り付けるとタブが補完として解釈され、ファイルが壊れた。インデントをスペースで書き込み、あとから `gofmt -w` でタブに整形して解決した
- SQLite ドライバを追加した直後は `go: updates to go.mod needed` というエラーになる。`go mod tidy` を実行して依存を取り込む
- 詳しい API は、プロジェクト同梱の `.agents/skills/` と、フレームワーク同梱ドキュメント（`.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh` でパスが分かる）に載っている

#### 手を動かす課題：tinker で User モデルを1件作って取得する

**実行したコード（commands/user_tinker.go）**

```go
package commands

import (
    "context"

    "go.laravel.com/console"
    "go.laravel.com/db"
    "go.laravel.com/model"

    "app/models"
)

// UserTinker creates, fetches and deletes a User (tinker-style exercise).
type UserTinker struct{}

func (*UserTinker) Name() string        { return "user:tinker" }
func (*UserTinker) Description() string { return "Create, fetch and delete a User" }

func (*UserTinker) Run(ctx context.Context, c *console.Console) error {
    // Clean up leftovers from a previous run.
    if _, err := db.Table("users").Where("email", "=", "test@example.com").Delete(ctx); err != nil {
        return err
    }

    // 1. Create one User (password is a plain placeholder for this throwaway row).
    user := models.User{
        Name:     "Test User",
        Email:    "test@example.com",
        Password: "password",
    }
    if err := model.Create(ctx, &user); err != nil {
        return err
    }
    c.Successf("[create] id=%d name=%s email=%s", user.ID, user.Name, user.Email)

    // 2. Fetch it back.
    found, err := model.Find[models.User](ctx, user.ID)
    if err != nil {
        return err
    }
    c.Successf("[find] id=%d email=%s", found.ID, found.Email)

    all, err := model.Query[models.User]().Get(ctx)
    if err != nil {
        return err
    }
    c.Successf("[all] count=%d", len(all))

    // 3. Delete it.
    if err := model.Delete(ctx, &user); err != nil {
        return err
    }
    c.Successf("[delete] done")

    // 4. Confirm it is gone.
    count, err := model.Query[models.User]().Count(ctx)
    if err != nil {
        return err
    }
    c.Successf("[count] %d", count)

    return nil
}
```

登録（commands/commands.go）：

```go
package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
    &Inspire{},
    &UserTinker{},
}
```

実行結果：

```
[create] id=1 name=Test User email=test@example.com
[find] id=1 email=test@example.com
[all] count=1
[delete] done
[count] 0
```

---

### 2. ルーティングとコントローラ（resource 課題）— 2026-12-04 ✅ 完了

**やったこと**

- laravel-wsl の課題「`Route::resource` で記事の CRUD 7 ルートを定義して `route:list` で確認する」を Go 版で実施
- ハンドラのパッケージ `handlers/articles` を作り、`route.Resource("articles", routing.Resource{...})` で 7 ルートを登録
- 各ハンドラは固定文字列を返すだけの最小実装（`articles.index` など）
- `laravel route:list` で 7 ルートが登録されていることを確認

**Laravel PHP / Rust 版との対応**

| 項目 | Laravel PHP | Laravel Rust | Laravel Go |
| --- | --- | --- | --- |
| 登録 | `Route::resource('articles', ArticleController::class)` | `resource!(articles)` | `route.Resource("articles", routing.Resource{...})` |
| 置き場所 | `app/Http/Controllers/ArticleController.php` | `src/http/handlers/articles.rs` | `handlers/articles/articles.go` |
| コントローラ | クラスのメソッド | モジュール内の公開関数 | パッケージ内の関数（`func(r *web.Request) *web.Response`） |
| 確認 | `php artisan route:list` | `laravel route:list` | `laravel route:list` |

- Go 版は、各アクションの関数を `routing.Resource` の `Index` / `Create` / `Store` / `Show` / `Edit` / `Update` / `Destroy` フィールドに 1 つずつ渡す（Rust 版はモジュールを渡すだけで、関数名から自動で対応付けられる）
- 指定しなかったフィールドのルートは作られない
- URI のパラメータ名は、リソース名から自動で単数形になる（`articles` → `{article}`）。変えたい場合は `Parameter` フィールドを指定する
- Rust 版と違い、`route:list` にルート名の列が表示される（`articles.index` など）

**route:list の結果**

```
Method     URI                                   Name              Handler
GET|HEAD   /                                                       welcome.Show
GET|HEAD   /articles                             articles.index    articles.Index
GET|HEAD   /articles/create                      articles.create   articles.Create
POST       /articles                             articles.store    articles.Store
GET|HEAD   /articles/{article}                   articles.show     articles.Show
GET|HEAD   /articles/{article}/edit              articles.edit     articles.Edit
PUT|PATCH  /articles/{article}                   articles.update   articles.Update
DELETE     /articles/{article}                   articles.destroy  articles.Destroy
```

（フレームワークが持つ `/up` や `/api/version` などのルートは省略）

**実行したコード**

`handlers/articles/articles.go`：

```go
package articles

import "go.laravel.com/web"

func Index(r *web.Request) *web.Response {
    return web.Text("articles.index")
}

func Create(r *web.Request) *web.Response {
    return web.Text("articles.create")
}

func Store(r *web.Request) *web.Response {
    return web.Text("articles.store")
}

func Show(r *web.Request) *web.Response {
    return web.Text("articles.show")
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
```

`routes/web.go`：

```go
package routes

import (
    "net/http"

    "go.laravel.com/config"
    "go.laravel.com/routing"
    "go.laravel.com/web"

    "app/handlers/articles"
    "app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
    route.Get("/", welcome.Show)

    route.Resource("articles", routing.Resource{
        Index:   articles.Index,
        Create:  articles.Create,
        Store:   articles.Store,
        Show:    articles.Show,
        Edit:    articles.Edit,
        Update:  articles.Update,
        Destroy: articles.Destroy,
    })

    route.Fallback(func(*web.Request) *web.Response {
        return web.Abort(http.StatusNotFound)
    })
}
```

---

### 3. ビュー・テンプレート（Blade 課題）— 2026-12-04 ✅ 完了

**やったこと**

- laravel-wsl の課題「記事一覧・詳細画面を共通レイアウト付きで作る」を Go 版で実施
- Go 版のテンプレートは Go 標準の **`html/template`**（`resources/views/*.html`）。値は出力位置に応じて自動エスケープ
- レイアウト `layouts/app.html`、コンポーネント `components/card.html`、一覧 `articles/index.html`、詳細 `articles/show.html` を作成
- ハンドラ `articles.go` に記事データを配列で固定し、存在しない ID は 404
- `resources/resources.go` が `//go:embed views` で `views` 以下を丸ごと埋め込むため、ビューを追加するだけでよい（登録不要）
- ブラウザで `/articles`、`/articles/1`、`/articles/99`（404）を確認

**Laravel PHP（Blade）/ Rust 版との対応**

| 項目 | Blade | Laravel Rust（Jinja） | Laravel Go（html/template） |
| --- | --- | --- | --- |
| レイアウト継承 | `@extends('layouts.app')` | `{% extends "layouts.app" %}` | `{{template "layouts.app" .}}` |
| 差し込み位置 | `@yield` / `@section` | `{% block content %}` | `{{block "content" .}}{{end}}` + `{{define "content"}}` |
| 出力（エスケープあり） | `{{ $x }}` | `{{ x }}` | `{{.X}}` |
| 出力（エスケープなし） | `{!! $x !!}` | `{{ x\|safe }}` | 値を `template.HTML` 型にして渡す |
| 繰り返し | `@foreach` / `@forelse` | `{% for %}` ... `{% else %}` | `{{range}}` ... `{{else}}` ... `{{end}}` |
| 条件分岐 | `@if` | `{% if %}` | `{{if}}` |
| コンポーネント | `<x-card>` + `$slot` | マクロ + `caller()` | `components/card.html` + `dict` + `render` |
| ルートURL | `route('articles.show', $id)` | `route("articles::show", article)` | `route "articles.show" "article" .ID` |
| ハンドラでの描画 | `view('articles.index', [...])` | `view("articles.index", data! {...})` | `web.View("articles.index", IndexPage{...})` |

**つまずいた点・注意点**

- ビューのパスはドット記法（`layouts/app.html` → `layouts.app`）
- ビューに渡すデータは 1 つの値（`.`）。複数渡すときは構造体にまとめる。ビューから読めるのは**大文字始まり**のフィールドだけ
- エスケープ解除は `template.HTML` 型で渡す（Blade の `{!! !!}` に相当）。信頼できる HTML にだけ使う
- 通常の文字列をそのまま出すと、タグは文字として表示される。今回の「エスケープ表示」は `printf "%s"` で通常の文字列として出して比較した
- コンポーネントに中身（スロット）を渡すには、中身を `define` でブロックにして `render` で HTML 化し、`dict` で渡す
- `route` はルート名（`articles.show`）で指定し、パラメータは名前と値のペアで渡す（Rust 版はハンドラのパス指定）
- `go build` が通ってもテンプレートは検査されない。起動して確認が必要

**実行したコード**

`resources/views/layouts/app.html`：

```html
<!DOCTYPE html>
<html lang="ja">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    {{block "head" .}}{{head}}{{end}}
    <style>
        body { font-family: sans-serif; margin: 0; color: #222; }
        header { background: #00add8; padding: 12px 24px; }
        header a { color: #fff; font-weight: bold; text-decoration: none; }
        main { max-width: 720px; margin: 24px auto; padding: 0 16px; }
        footer { text-align: center; color: #888; padding: 24px; }
        .card { border: 1px solid #ddd; border-radius: 8px; padding: 16px; }
    </style>
</head>
<body>
    <header><a href="{{route "articles.index"}}">Articles</a></header>
    <main>
        {{block "content" .}}{{end}}
    </main>
    <footer>go-wsl</footer>
</body>
</html>
```

`resources/views/components/card.html`：

```html
<section class="card">
    <h2>{{.Title}}</h2>
    <div>{{.Content}}</div>
</section>
```

`resources/views/articles/index.html`：

```html
{{template "layouts.app" .}}

{{define "head"}}{{head "記事一覧"}}{{end}}

{{define "content"}}
    <h1>記事一覧</h1>

    <ul>
        {{range .Articles}}
            <li>
                <a href="{{route "articles.show" "article" .ID}}">{{.Title}}</a>
            </li>
        {{else}}
            <li>記事なし</li>
        {{end}}
    </ul>
{{end}}
```

`resources/views/articles/show.html`：

```html
{{template "layouts.app" .}}

{{define "head"}}{{head .Article.Title}}{{end}}

{{define "content"}}
    {{template "components.card" (dict "Title" .Article.Title "Content" (render "card_body" .))}}

    <p><a href="{{route "articles.index"}}">一覧へ戻る</a></p>
{{end}}

{{define "card_body"}}
    <p>{{.Article.Body}}</p>
    <p>エスケープ表示: {{printf "%s" .Article.Body}}</p>
{{end}}
```

`handlers/articles/articles.go`：

```go
package articles

import (
    "html/template"
    "net/http"
    "strconv"

    "go.laravel.com/web"
)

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
    return web.Text("articles.create")
}

func Store(r *web.Request) *web.Response {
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
```

---

### 4. バリデーションとフォーム — 2026-12-06 ✅ 完了

**やったこと**

- **フレームワークのバリデーション機能（`r.Validate[T]()` + `validation.For` + `rule`）を使った**（自作しない）。Laravel Go には FormRequest 相当の仕組みが組み込まれている。AGENTS.md の指示どおり `.agents/skills/validation-and-input` を読み、`docs-path.sh` で解決したインストール済み `go.laravel.com@v0.1.1/docs/validation.md` を参照した
- `handlers/articles/articles.go` に `StoreArticle`（`json` タグ付き）を定義し、ポインタレシーバの `Rules()` でルールを宣言。`title` は `rule.Required` + `rule.Max(100)`、`body` は `rule.Required`
- エラーメッセージは各ルールに `.Message("...")` で日本語を直書きし、項目名は `rule.Field(...).Label("タイトル")` で設定
- `Store` で `r.Validate[StoreArticle]()` を呼び、エラーを `web.Fail(err)` にそのまま渡す形に変更
- `Create` を `web.View("articles.create", CreatePage{})` に変更し、`resources/views/articles/create.html` に投稿フォームを作成
- テンプレートでは `old "title" ""` で入力値を復元、`error "title"` で項目ごとのエラー、`errors` で全体の一覧を表示。`{{csrfField}}` を追加
- 空送信・title 101文字（ASCII・日本語）・title 100文字ちょうど・正常値の4パターンを curl で確認。同じ4パターンを feature test（`tests/feature/articles_test.go`）として残した
- `go test ./...`・`go vet ./...`・`gofmt -l .` が通ることを確認

**Laravel PHP / Rust 版との対応**

| 項目 | Laravel PHP | Laravel Rust | Laravel Go |
| --- | --- | --- | --- |
| FormRequest 相当 | `StoreArticleRequest` クラス | `#[laravel::input]` 構造体 | `json` タグ付き構造体 + `Rules()` メソッド |
| ルールの定義 | `rules()` の配列 | `#[validate(...)]` 属性 | `validation.For(f, rule.Field(&f.Title, ...))` |
| 必須 | `'required'` | `required` | `rule.Required` |
| 最大文字数 | `'max:100'` | `max_length(100)` | `rule.Max(100)` |
| 認可 | `authorize()` | `#[validate(anyone)]` | フォーム特有の宣言は不要（ルートのミドルウェア/ポリシー） |
| 検証の受け取り | `store(StoreArticleRequest $r)` | `Valid(form): Valid<StoreArticle>` | `r.Validate[StoreArticle]()` |
| 検証NG時 | 302 でフォームへ | 302 でフォームへ（ハンドラは呼ばれない） | `web.Fail(err)` が 302 を返す（`Store` の残りは走らない） |
| エラー表示（テンプレート） | `@error('title')` | `error("title")` | `error "title"` |
| 入力値の復元 | `old('title')` | `old("title", "")` | `old "title" ""` |
| エラー一覧 | `$errors->all()` | `errors` マップ | `errors`（`.Messages` を range） |
| メッセージの日本語化 | `lang/ja/validation.php` | ルールに `.message(...)` | ルールに `.Message(...)` |
| CSRF | `@csrf` | `{{ csrf_field() }}` | `{{csrfField}}` |

**つまずいた点・注意点**

- ルールは**ポインタレシーバの `Rules()` メソッド**で宣言する。`validation.For(f, rule.Field(&f.Title, ...))` と書くと、フィールド名のタイポがコンパイルエラーになる
- `rule.Max` は **`utf8.RuneCountInString` で数える**（実装は `validation/field.go` の `Size()`）。バイト数ではないので、日本語100文字がOK・101文字がNGになることを確認した。上限は含む
- ルールに型チェックは不要。`string` フィールドは自動で文字列として扱われる
- **モデル構造体に直接 `r.Validate` しない**。専用の入力構造体を定義し、許可したフィールドだけをモデルへコピーする（マスアサインメント対策）。今回は保存処理がまだ無いので、検証だけしている
- エラーメッセージも項目名も、既定は英語（「The title field is required.」）。日本語にするにはルールごとに `.Message(...)` を付ける。言語ファイルによる一括翻訳の仕組みはドキュメントに見当たらなかった
- `.Label("タイトル")` を付けないと `:attribute` が英語のまま（`title` → "title"）になる。メッセージに `:attribute` を含めない書き方にしたので実害は無いが、付けている
- テンプレートの `error` は「その項目の最初のエラー」を文字列で返し、無ければ空。`with error "title"` で存在チェックできる
- `errors` は**フォームの構造体が宣言した順**に並ぶので、一覧がフォームの並びと一致する
- 検証NGのときは 302、成功時は 200（`web.Text`）を返す。テストで `AssertRedirectBackWithoutErrors` を使うと成功時は 200 なので失敗する。成功時は `AssertOK()` で確認する

#### 手を動かす課題：投稿フォームに r.Validate でバリデーションを入れ、エラー時に入力値を残す

**1. ハンドラに入力構造体とルールを定義（`handlers/articles/articles.go`）**

```go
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
```

**2. Create / Store を変更（同じファイル）**

```go
type CreatePage struct{}

func Create(r *web.Request) *web.Response {
	return web.View("articles.create", CreatePage{})
}

func Store(r *web.Request) *web.Response {
	if _, err := r.Validate[StoreArticle](); err != nil {
		return web.Fail(err)
	}

	return web.Text("articles.store")
}
```

**3. 投稿フォーム（`resources/views/articles/create.html`）**

```html
{{template "layouts.app" .}}

{{define "head"}}{{head "記事作成"}}{{end}}

{{define "content"}}
    <h1>記事作成</h1>

    {{with errors}}
        <div class="alert-error">
            <p>入力内容に {{len .}} 件のエラーがあります。</p>
            <ul>
                {{range .}}{{range .Messages}}<li>{{.}}</li>{{end}}{{end}}
            </ul>
        </div>
    {{end}}

    <form method="POST" action="{{route "articles.store"}}">
        {{csrfField}}

        <div class="field">
            <label for="title">タイトル</label>
            <input type="text" id="title" name="title" value="{{old "title" ""}}" class="{{if error "title"}}is-invalid{{end}}">
            {{with error "title"}}<p class="error-message">{{.}}</p>{{end}}
        </div>

        <div class="field">
            <label for="body">本文</label>
            <textarea id="body" name="body" rows="6" class="{{if error "body"}}is-invalid{{end}}">{{old "body" ""}}</textarea>
            {{with error "body"}}<p class="error-message">{{.}}</p>{{end}}
        </div>

        <button type="submit">保存する</button>
    </form>

    <p><a href="{{route "articles.index"}}">一覧へ戻る</a></p>
{{end}}
```

**4. レイアウトにエラー表示用のスタイルを追記（`resources/views/layouts/app.html` の `<style>` 内）**

```css
.field { margin-bottom: 16px; }
.field label { display: block; font-weight: bold; margin-bottom: 4px; }
.field input[type="text"], .field textarea { width: 100%; box-sizing: border-box; padding: 8px; border: 1px solid #ccc; border-radius: 4px; font: inherit; }
.is-invalid { border-color: #d32f2f; }
.error-message { color: #d32f2f; font-size: 0.9rem; margin: 4px 0 0; }
.alert-error { border: 1px solid #d32f2f; background: #fdecea; color: #d32f2f; border-radius: 8px; padding: 12px 16px; margin-bottom: 16px; }
.alert-error ul { margin: 8px 0 0; padding-left: 20px; }
```

**5. 動作確認**

```bash
go run . serve --port 8129
```

- `http://127.0.0.1:8129/articles/create` → フォームが表示される
- 空のまま送信 → 「タイトルは必須です」「本文は必須です」（2件）
- タイトルに101文字（日本語）を入れて送信 → 「タイトルは100文字以内で入力してください」。入力した101文字と本文がフォームに残る
- タイトル100文字ちょうど（日本語）→ 「articles.store」
- 正常な値 → 「articles.store」

**6. feature test（`tests/feature/articles_test.go`）**

```go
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
```

```bash
go test ./tests/feature -run "TheCreatePage|TheTitle|AValid" -v
```

---

## セットアップ手順

### 1. 前提

- WSL2 と Ubuntu がセットアップ済みであること
- mise がインストール済みであること
- Laravel CLI と Node.js が導入済みであること（手順は [rust-wsl](https://github.com/stangler/rust-wsl) を参照）
- 必要なバージョン：Go 1.27 以上、Node.js、Git

### 2. Go（mise 経由）

```bash
mise use -g go@latest && go version
```

動作確認時のバージョン：go 1.27.4

### 3. プロジェクト作成

```bash
laravel new go-wsl --go
cd go-wsl
```

### 4. DB を SQLite に切り替える

既定は PostgreSQL。ローカルに DB サーバーを立てない場合は SQLite に切り替える。

`bootstrap/app.go` に SQLite ドライバを追加する。変更点は 2 か所。

import に追加：

```go
"go.laravel.com/db/sqlite"
```

`Drivers` に追加：

```go
Drivers:    []db.Driver{postgres.Driver, sqlite.Driver},
```

依存を取り込んでビルドを確認する。

```bash
gofmt -w bootstrap/app.go && go mod tidy && go build ./...
```

`.env` の接続先を変更し、`database` ディレクトリを用意する（SQLite はファイルを作るがディレクトリは作らない）。

```bash
mkdir -p database
sed -i 's|^DATABASE_URL=.*|DATABASE_URL=sqlite://database/database.sqlite|' .env
```

### 5. マイグレーションと起動

```bash
laravel migrate
laravel dev
```

ブラウザで http://localhost:8000 を開き、ウェルカムページが表示されれば完了。
