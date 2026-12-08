# Laravel Go 学習リポジトリ（WSL環境）

Laravel Go（ベータ版）を WSL 上で動かして学ぶためのリポジトリです。環境構築手順と、学習で進めた内容のメモをここに残します。あとから見直して復習するための記録です。

- 対象：Laravel Go（`go.laravel.com` v0.1.1、ベータ。v1.0 までは API や設定に互換性のない変更がありうる）
- 参考：[Laravel Go ドキュメント](https://laravel.com/go/docs)
- 姉妹リポジトリ：[rust-wsl](https://github.com/stangler/rust-wsl)（Laravel Rust 版）
- 進捗サマリ：**5 / 14 モジュール完了**（フェーズ1 進行中）

---

## セットアップ手順（モジュール1の詳細記録）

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

### 5. Eloquent基礎 — 2026-12-07 ✅ 完了

**やったこと**

- Article モデルで CRUD と「公開済みだけ」のスコープを書いた。Laravel Go では Eloquent のモデルに `$fillable` を書く形ではなく、クエリビルダ `db.Table("articles")` と素の構造体 `models.Article` で実装した
- マイグレーション `0001_01_01_000003_create_articles_table.go` で `articles` テーブルを作成（`title`、`body`、`published_at` は null 許可、`published_at` に index、`Timestamps()`）。`migrations.go` の `All` に登録した
- `models/article.go` に `Article` 構造体と、公開済みスコープ `Published(now time.Time) *db.Query` を定義。`published_at` が null でなく、`published_at <= now` のものだけに絞る。現在時刻を引数で受け取るので、テストで時刻を固定できる
- マスアサインメント対策は、入力用の構造体 `StoreArticle` / `UpdateArticle` に `title` / `body` / `published_at` だけを定義し、`articleValues` / `articleUpdateValues` が保存する値を明示的に組み立てる形にした。リクエストにある他の項目（`id`、`created_at`、任意の列）は保存されない
- 更新では `published_at` に `validation.Sometimes[*time.Time]` を使い、送られなかった場合は元の値を保持する
- ハンドラ `Index`（公開済みだけ、`published_at` の新しい順）、`All`（全件、管理用）、`Create`、`Store`、`Show`、`Edit`、`Update`、`Destroy` を実装。`routes/web.go` に `/articles/all` を追加
- ページは Inertia + React（`resources/js/pages/Articles/` の `Index` / `All` / `Show` / `Create` / `Edit`）。`Index.tsx` に `map`（タイトルの配列化）と `filter`（本文が30文字以上の記事を抽出）の例を入れ、`All.tsx` に公開状態のバッジ（公開済み／公開予定／未公開）を表示した
- `go test ./...` は全16件（`articles_test.go` が13件、`articles_timestamps_test.go` が1件、API・ウェルカムが各1件）。モジュール5で追加したのは9件（作成2、更新3、削除1、公開スコープ1、マスアサインメント1、画面経由の作成・表示1）で、モジュール4の5件は Inertia 対応に修正した
- `gofmt -l .`（差分なし）、`go vet ./...`、`go test ./...`、`vp check`、`vp build` が通ることを確認。`/articles` と `/articles/all` が 200 を返すことも確認した。さらにブラウザで、記事の作成→表示、一覧・全件への表示、編集（公開日時が欄に入る）→更新、バッジが「公開済み」のまま残ることを確認した

**Laravel PHP / Rust 版との対応**

| 項目 | Laravel PHP | Laravel Rust | Laravel Go |
| --- | --- | --- | --- |
| モデル定義 | `class Article extends Model` | `#[model] struct Article { ... }` | 素の構造体 `models.Article`（`json` タグ） |
| マスアサインメント保護 | `$fillable` | `#[laravel::input(fills = Article)]` | 入力構造体 + `articleValues` で保存する値を明示 |
| 公開スコープ | `scopePublished($query)` | `pub fn published(now) -> Builder<Article>` | `func Published(now time.Time) *db.Query` |
| クエリ | `Article::published()->get()` | `Article::published(now).get().await?` | `models.Published(now).OrderByDesc(...).GetInto(r, &articles)` |
| 作成 | `Article::create([...])` | `create!(Article { ..form }).await?` | `db.Table("articles").InsertGetID(r, articleValues(&form))` |
| 更新 | `$article->update([...])` | `update!(article { ..form }).await?` | `db.Table("articles").Where("id", "=", id).Update(r, values)` |
| 削除 | `$article->delete()` | `article.delete().await?` | `db.Table("articles").Where("id", "=", id).Delete(r)` |
| 更新で未送信の項目 | キーが無ければ保持 | `Sometimes<T>` | `validation.Sometimes[T]` |
| マイグレーション | `Schema::create(...)` | `tx.schema().create(...)` | `schema.Create(ctx, "articles", func(table *schema.Blueprint) { ... })` |

**Rails / Django / Next.js との対応**

| 項目 | Rails | Django | Next.js (Prisma + zod) | Laravel Go |
| --- | --- | --- | --- | --- |
| マスアサインメント保護 | ストロングパラメータ `permit` | `ModelForm` の `Meta.fields` | zod スキーマで取り出す（スキーマに無いキーは捨てられる） | 入力構造体 + `articleValues` |
| 公開スコープ | `scope :published, ->(now) { ... }` | カスタム `QuerySet` の `published()` | Prisma クライアント拡張の `published()` | `models.Published(now)` |
| 保護が無い書き方 | `Article.new(params)`（例外になる） | `Article.objects.create(**kwargs)` | `prisma.article.create({ data: リクエスト全体 })` | `db.Values` にリクエストの値をそのまま渡す |

**つまずいた点・注意点**

- `Published` はモデルのメソッドではなく、`*db.Query` を返す関数。`models.Published(now)` と呼び、続けて `OrderByDesc("published_at")` や `GetInto(r, &articles)` をつなぐ。Rust 版のようにモデルの型に紐づいたスコープではない
- マスアサインメントの保護はフレームワークの仕組みではなく、**入力構造体の定義と、保存する値を自分で組み立てること**で成り立つ。`db.Values` は単なるマップなので、リクエストの値をそのまま渡す書き方には保護が無い
- 更新の `published_at` は3通りになる。送られない（`Present` が false）なら元の値を保持、日時が送られれば更新、空で送られると `NULL` に戻る（`articleUpdateValues`）
- モジュール4のハンドラは `web.Text` を返していたが、`inertia.Render` に変えたので、モジュール4のテストも直した。成功時は `AssertOK` / `AssertSee("articles.store")` ではなく、`AssertRedirectToRoute("articles.show", "article", 1)` で確認する
- マスアサインメントのテストで `created_at` の混入を確認するときは、`time.Date(...)` の値で `AssertDatabaseMissing` する。DB の列は日時なので、`"2020-01-01T00:00:00Z"` のような文字列で比べると形式が合わず、保存されていても通ってしまう
- `articleValues`（作成）と `articleUpdateValues`（更新）は、`created_at` / `updated_at` も設定する（作成は両方、更新は `updated_at`）。最初は設定しておらず、画面から作った記事は両方が `NULL` になり、`Show` が 404 を返した。テストはデータを作るときに日時を自分で入れていたため見つからず、ブラウザで確認して分かった。画面経由の作成・表示は `TestAnArticleCreatedFromTheFormCanBeShown` で確認する
- ブラウザの `datetime-local` は `2026-12-06T09:22` のようにタイムゾーンの無い値を送るため、そのままだとサーバーが「The published at field must be a valid date.」を返す。`Create.tsx` / `Edit.tsx` は、`useForm` の `transform` で送る前に `toISOString()`（UTC、末尾 `Z`）へ変換し、日時が空のときは項目ごと送らない（更新では元の値を保持する）。編集欄に表示する値は、`toInputValue` でブラウザのローカル時刻に変換する
- `All`（管理用）は `created_at` の降順、`Index`（公開済み）は `published_at` の降順で並べている
- 開発サーバー（`laravel dev`、`air`）は、確認後に必ず停止する。`database/database.sqlite` は追跡対象のため、動作確認で `migrate:fresh` などを実行すると変更として出る。コミットせず `git restore database/database.sqlite` で戻す。`*.sqlite-shm`、`*.sqlite-wal`、`nohup.out` は `.gitignore` に追加した

#### 手を動かす課題：Article モデルとマイグレーション、CRUD、公開スコープ、マスアサインメントを実装する

**1. マイグレーション（`database/migrations/0001_01_01_000003_create_articles_table.go`）**

```go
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
```

`database/migrations/migrations.go` の `All` に追加する。

```go
	{Name: "0001_01_01_000003_create_articles_table", Run: createArticlesTable},
```

**2. モデルと公開スコープ（`models/article.go`）**

```go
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
```

**3. ハンドラと入力構造体（`handlers/articles/articles.go`）**

```go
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
```

**4. ルート（`routes/web.go`）に `/articles/all` を追加**

```go
	route.Get("/articles/all", articles.All)
```

**5. ページ（`resources/js/pages/Articles/`）** — `Show.tsx` は記事の表示のみ。一覧の `Index.tsx`、管理用の `All.tsx`、作成の `Create.tsx`、編集の `Edit.tsx` は次のとおり。

`Index.tsx`（`map` / `filter` の例）

```tsx
import { Link } from '@inertiajs/react';

interface Article {
    id: number;
    title: string;
    body: string;
    published_at: string | null;
    created_at: string;
    updated_at: string;
}

interface Props {
    articles: Article[];
}

export default function Index({ articles }: Props) {
    // map / filter の例: タイトル一覧の配列化と、本文が30文字以上の記事の抽出
    const titles = articles.map((a) => a.title);
    const longBodyArticles = articles.filter((a) => a.body.length >= 30);

    return (
        <div>
            <h1>記事一覧</h1>
            <ul>
                {articles.map((article) => (
                    <li key={article.id}>
                        <Link href={`/articles/${article.id}`}>{article.title}</Link>
                    </li>
                ))}
            </ul>
            {articles.length === 0 && <p>記事なし</p>}

            <h2>タイトル一覧（map の例）</h2>
            <ul>
                {titles.map((title, i) => (
                    <li key={i}>{title}</li>
                ))}
            </ul>

            <h2>本文が30文字以上の記事（filter の例）</h2>
            <ul>
                {longBodyArticles.map((article) => (
                    <li key={article.id}>{article.title}</li>
                ))}
            </ul>

            <p>
                <Link href="/articles/create">新規作成</Link>
            </p>
            <p>
                <Link href="/articles/all">全件表示（管理用）</Link>
            </p>
        </div>
    );
}
```

`All.tsx`（公開状態のバッジ）

```tsx
import { Link } from '@inertiajs/react';

interface Article {
    id: number;
    title: string;
    body: string;
    published_at: string | null;
    created_at: string;
    updated_at: string;
}

interface Props {
    articles: Article[];
}

function statusBadge(publishedAt: string | null): string {
    if (!publishedAt) return '未公開';
    const now = new Date();
    const pub = new Date(publishedAt);
    if (pub <= now) return '公開済み';
    return '公開予定';
}

export default function All({ articles }: Props) {
    return (
        <div>
            <h1>記事一覧（全件・管理用）</h1>
            <table>
                <thead>
                    <tr>
                        <th>ID</th>
                        <th>タイトル</th>
                        <th>状態</th>
                        <th>公開日時</th>
                        <th></th>
                    </tr>
                </thead>
                <tbody>
                    {articles.map((article) => (
                        <tr key={article.id}>
                            <td>{article.id}</td>
                            <td>{article.title}</td>
                            <td>{statusBadge(article.published_at)}</td>
                            <td>{article.published_at ?? '-'}</td>
                            <td>
                                <Link href={`/articles/${article.id}`}>表示</Link>{' '}
                                <Link href={`/articles/${article.id}/edit`}>編集</Link>
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>
            {articles.length === 0 && <p>記事なし</p>}
            <p>
                <Link href="/articles">公開済み一覧へ</Link>
            </p>
        </div>
    );
}
```

`Create.tsx`（日時を UTC の ISO 形式へ変換して送る）

```tsx
import { useForm, Link } from '@inertiajs/react';

export default function Create() {
    const { data, setData, post, processing, errors, transform } = useForm({
        title: '',
        body: '',
        published_at: '',
    });

    // datetime-local の値（例: 2026-12-06T09:22）はタイムゾーンが無いため、
    // 送る前に UTC の ISO 形式（...Z）へ変換する。空のときは項目ごと送らない。
    transform((formData) => {
        const { published_at, ...rest } = formData;
        return published_at ? { ...rest, published_at: new Date(published_at).toISOString() } : rest;
    });

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        post('/articles');
    };

    return (
        <div>
            <h1>記事作成</h1>
            <form onSubmit={submit}>
                <div>
                    <label htmlFor="title">タイトル</label>
                    <input
                        id="title"
                        type="text"
                        value={data.title}
                        onChange={(e) => setData('title', e.target.value)}
                    />
                    {errors.title && <p>{errors.title}</p>}
                </div>
                <div>
                    <label htmlFor="body">本文</label>
                    <textarea id="body" rows={6} value={data.body} onChange={(e) => setData('body', e.target.value)} />
                    {errors.body && <p>{errors.body}</p>}
                </div>
                <div>
                    <label htmlFor="published_at">公開日時</label>
                    <input
                        id="published_at"
                        type="datetime-local"
                        value={data.published_at}
                        onChange={(e) => setData('published_at', e.target.value)}
                    />
                    {errors.published_at && <p>{errors.published_at}</p>}
                </div>
                <button type="submit" disabled={processing}>
                    保存する
                </button>
            </form>
            <p>
                <Link href="/articles">一覧へ戻る</Link>
            </p>
        </div>
    );
}
```

`Edit.tsx`（日時を欄に表示できる形式へ変換、空のときは送らない）

```tsx
import { useForm, Link } from '@inertiajs/react';
import { useEffect } from 'react';

interface Article {
    id: number;
    title: string;
    body: string;
    published_at: string | null;
    created_at: string;
    updated_at: string;
}

interface Props {
    article: Article;
}

// サーバーの日時（例: 2026-12-07T00:00:00Z）を、datetime-local の入力欄で
// 表示できる形式（例: 2026-12-07T09:00、ブラウザのローカル時刻）に変換する。
function toInputValue(iso: string | null): string {
    if (!iso) return '';
    const d = new Date(iso);
    if (isNaN(d.getTime())) return '';
    const pad = (n: number) => String(n).padStart(2, '0');
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

export default function Edit({ article }: Props) {
    const { data, setData, put, processing, errors, transform } = useForm({
        title: article.title,
        body: article.body,
        published_at: toInputValue(article.published_at),
    });

    useEffect(() => {
        setData({
            title: article.title,
            body: article.body,
            published_at: toInputValue(article.published_at),
        });
    }, [article]);

    // 送る前に UTC の ISO 形式（...Z）へ変換する。空のときは項目ごと送らない（元の値を保持）。
    transform((formData) => {
        const { published_at, ...rest } = formData;
        return published_at ? { ...rest, published_at: new Date(published_at).toISOString() } : rest;
    });

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        put(`/articles/${article.id}`);
    };

    return (
        <div>
            <h1>記事編集</h1>
            <form onSubmit={submit}>
                <div>
                    <label htmlFor="title">タイトル</label>
                    <input
                        id="title"
                        type="text"
                        value={data.title}
                        onChange={(e) => setData('title', e.target.value)}
                    />
                    {errors.title && <p>{errors.title}</p>}
                </div>
                <div>
                    <label htmlFor="body">本文</label>
                    <textarea id="body" rows={6} value={data.body} onChange={(e) => setData('body', e.target.value)} />
                    {errors.body && <p>{errors.body}</p>}
                </div>
                <div>
                    <label htmlFor="published_at">公開日時</label>
                    <input
                        id="published_at"
                        type="datetime-local"
                        value={data.published_at}
                        onChange={(e) => setData('published_at', e.target.value)}
                    />
                    {errors.published_at && <p>{errors.published_at}</p>}
                </div>
                <button type="submit" disabled={processing}>
                    更新する
                </button>
            </form>
            <p>
                <Link href={`/articles/${article.id}`}>表示へ戻る</Link>
            </p>
            <p>
                <Link href="/articles">一覧へ戻る</Link>
            </p>
        </div>
    );
}
```

**6. テスト（`tests/feature/articles_test.go`）— 主要な3グループ**

```go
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
```

`tests/feature/articles_timestamps_test.go`（画面経由の作成・表示）

```go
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
```

```bash
go test ./... -v
```
