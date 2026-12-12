# web-service-gin

Go と Gin で、ゲームのサーバーを想定した「ユーザーとアイテム」の RESTful API を作る学習用プロジェクト。

学ぶこと:

- Gin によるルーティング、JSON の入出力、バリデーション
- `errors.Is` によるエラーの種類の判定と、HTTP ステータスへの対応付け
- `sync.Mutex` による並行アクセスの保護と、`go test -race` による検証
- テーブル駆動テストと `httptest`
- Docker のマルチステージビルド

データはメモリ上に持つだけなので、サーバーを止めると消える（理由は [ADR 0001](docs/adr/0001-in-memory-store.md)）。

## ディレクトリ構成

| ファイル | 内容 |
|---|---|
| `main.go` | エントリーポイント。Store とルーターを作ってサーバーを起動する |
| `handler.go` | ルーティング（`NewRouter`）とハンドラー。リクエストの入口 |
| `store.go` | ユーザーと所持品をメモリに保存する。DB の代わり |
| `model.go` | 型の定義、エラー、アイテムのマスターデータ |
| `handler_test.go` | API のテスト |
| `store_test.go` | 並行アクセスのテスト |
| `docs/` | API の解説と ADR |

```mermaid
flowchart LR
    Client -->|HTTP| Router["NewRouter (handler.go)"]
    Router --> Handler["Handler のメソッド"]
    Handler --> Store["Store (store.go)"]
    Store --> Mem[("map + sync.Mutex")]
```

## API

| メソッド | パス | 内容 |
|---|---|---|
| GET | `/users` | ユーザー一覧 |
| POST | `/users` | ユーザー作成。本文 `{"name":"alice"}` |
| GET | `/users/{id}` | ユーザー 1 人 |
| GET | `/users/{id}/items` | ユーザーの所持品 |
| POST | `/users/{id}/items` | アイテム付与。本文 `{"item_id":1,"quantity":3}` |
| GET | `/items` | アイテムのマスターデータ一覧 |
| GET | `/items/{id}` | アイテム 1 件 |

詳しくは [docs/01-users-items-api.md](docs/01-users-items-api.md)。

## 実行

```zsh
go run .
```

`localhost:8080` で待ち受ける。待ち受けるアドレスは環境変数 `ADDR` で変えられる。

```zsh
curl -X POST localhost:8080/users -d '{"name":"alice"}'
curl -X POST localhost:8080/users/1/items -d '{"item_id":3,"quantity":2}'
curl localhost:8080/users/1/items
```

## テスト

```zsh
go test -race ./...
```

`-race` を付けると、データ競合（ロックを忘れた並行アクセス）を検出する。

## ビルド

```zsh
go build -o bin/server .
```

成果物は `bin/server` に出力される（`.gitignore` で除外済み）。

## Docker

Docker Desktop を起動してから実行する。

```zsh
docker compose up --build
```

ホストの `localhost:8080` で API に届く。イメージだけを作る場合は `docker build -t web-service-gin .`。

## 依存パッケージ

```zsh
go get github.com/xxx/yyy@latest   # 追加
go get -u ./...                    # 全部更新
go mod tidy                        # 使っていないものを go.mod から消す
```
