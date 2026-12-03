# Laravel Go 学習リポジトリ（WSL環境）

Laravel Go（ベータ版）を WSL 上で動かして学ぶためのリポジトリです。環境構築手順と、学習で進めた内容のメモをここに残します。あとから見直して復習するための記録です。

- 対象：Laravel Go（`go.laravel.com` v0.1.1、ベータ。v1.0 までは API や設定に互換性のない変更がありうる）
- 参考：[Laravel Go ドキュメント](https://laravel.com/go/docs)
- 姉妹リポジトリ：[rust-wsl](https://github.com/stangler/rust-wsl)（Laravel Rust 版）

---

## 学習メモ

セクションごとに「やったこと」「Laravel PHP / Rust 版との違い」「つまずいた点」を残します。新しいセクションが終わるたびに、上に追記していきます。

### 1. 環境構築と全体像 — 2026-12-03 ✅ 完了

**やったこと**

- WSL2 上で、mise を使って Go を導入（Node.js と Laravel CLI は Rust 版で導入済み）
- `laravel new go-wsl --go` でプロジェクトを作成
- DB を PostgreSQL から SQLite に切り替えて `laravel migrate` を実行
- `laravel dev` で開発サーバーを起動し、ウェルカムページの表示を確認

**Laravel PHP / Rust 版との違いメモ**

- `laravel migrate` / `laravel dev` など、操作コマンドは Rust 版と共通
- Go 版の `.env` には `DB_CONNECTION` がなく、接続先は `DATABASE_URL` だけで決まる（Rust 版は `DB_CONNECTION` と `DATABASE_URL` の両方）
- 使える DB ドライバは `bootstrap/app.go` の `Drivers` で決まる（Rust 版は `Cargo.toml` の features で決まる）
- 初回コンパイルは Go 版が約24秒、Rust 版は約71秒と、Go 版のほうが速い
- 新規アプリは Inertia + React + TypeScript + Tailwind 構成で作成される（Rust 版と同じ）

**つまずいた点・注意点**

- `laravel migrate` が PostgreSQL に接続できない状態だったため、学習用に SQLite へ切り替えた
- `bootstrap/app.go` を `cat > ... <<'EOF'` で書き換える際、タブ文字を含む内容をターミナルに貼り付けるとタブが補完として解釈され、ファイルが壊れた。インデントをスペースで書き込み、あとから `gofmt -w` でタブに整形して解決した
- SQLite ドライバを追加した直後は `go: updates to go.mod needed` というエラーになる。`go mod tidy` を実行して依存を取り込む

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
