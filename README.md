# recosake

Go (Echo v5) + GORM + PostgreSQL の Web アプリ。

## セットアップ

PostgreSQL と [golang-migrate](https://github.com/golang-migrate/migrate) が必要。

```sh
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

make db-create    # DB 作成
make migrate-up   # テーブル作成
make run          # http://localhost:1323
make test         # テスト（DB 不要）
```

| 環境変数 | 既定値 |
| --- | --- |
| `DATABASE_URL` | `postgres://localhost:5432/recosake_development?sslmode=disable` |
| `ADDR` | `:1323` |

テンプレートはバイナリに埋め込まれるため、変更したら再起動する。

## リソースの増やし方

`sake` をお手本に、次の順で真似る。

1. `make migrate-new name=create_xxx` でマイグレーションを作り、SQL を書く
2. `internal/model/sake.go` : 構造体とバリデーション
3. `internal/store/sake.go` : DB アクセス（GORM）
4. `internal/handler/sake.go` : リクエスト処理
5. `views/sakes/` : テンプレート（`{{define "xxx/index"}}` の名前も変える）
6. `main.go` : `run` でハンドラーを作り、`newServer` にルートを追加する
