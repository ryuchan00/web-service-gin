# ユーザーとアイテムの API

## リソースの設計

ゲームのサーバーでは、全プレイヤー共通の定義（マスターデータ）と、プレイヤーごとのデータを分けて持つのが基本である。

- アイテム（`/items`）はマスターデータ。名前やレアリティなど、全員に共通の定義。API からは読むだけ。
- 所持品（`/users/{id}/items`）はプレイヤーごとのデータ。「誰が、どのアイテムを、何個持っているか」。

所持品はユーザーに属するので、URL もユーザーの下にネストする。

```mermaid
erDiagram
    USER ||--o{ INVENTORY : "持つ"
    ITEM ||--o{ INVENTORY : "定義する"
    USER {
        int id
        string name
    }
    ITEM {
        int id
        string name
        string rarity
    }
    INVENTORY {
        int user_id
        int item_id
        int quantity
    }
```

## ステータスコードの使い分け

| 状況 | コード | 例 |
|---|---|---|
| 取得成功 | 200 | `GET /users/1` |
| 新しいリソースを作った | 201 | `POST /users` |
| 既存の所持数を増やした | 200 | `POST /users/1/items`（新しいリソースを作るわけではない） |
| リクエストの形式や値が不正 | 400 | 壊れた JSON、`quantity` が 0、数値でない ID、存在しない `item_id` |
| URL で指定したリソースが無い | 404 | `GET /users/999` |

存在しない `item_id` を 404 にしない理由: 404 は「URL が指すものが無い」ことを表す。`item_id` は URL ではなく本文の値なので、リクエストの誤りとして 400 にしている。

## アイテム付与の流れ

```mermaid
sequenceDiagram
    participant C as Client
    participant H as Handler
    participant S as Store
    C->>H: POST /users/1/items {"item_id":3,"quantity":2}
    H->>H: pathID で :id を int に変換（失敗なら 400）
    H->>H: ShouldBindJSON で本文を検証（失敗なら 400）
    H->>S: AddItem(1, 3, 2)
    S->>S: Lock
    S->>S: ユーザーとアイテムの存在確認
    S->>S: 所持数を加算
    S->>S: Unlock
    S-->>H: InventoryEntry または エラー
    H-->>C: 200 / 400 / 404
```

## BindJSON と ShouldBindJSON

Gin には JSON を読む関数が 2 種類ある。

- `BindJSON`: 失敗すると Gin が自動で 400 を書き込む。応答の本文は決められない。
- `ShouldBindJSON`: 失敗してもエラーを返すだけ。応答は自分で書く。

このプロジェクトでは、エラーの JSON を `{"message": "..."}` の形にそろえたいので、`ShouldBindJSON` を使っている。

## 並行アクセスとロック

Gin はリクエストごとに goroutine を作って並行に処理する。同じユーザーへの付与が同時に 2 本来たとき、ロックが無いと次のように付与が 1 本分消えることがある（lost update）。

```mermaid
sequenceDiagram
    participant A as リクエストA
    participant M as 所持数
    participant B as リクエストB
    A->>M: 読む（5）
    B->>M: 読む（5）
    A->>M: 書く（5+1=6）
    B->>M: 書く（5+1=6）
    Note over M: 7 になるはずが 6
```

`Store.AddItem` は、読む処理と書く処理を 1 回のロックの中で行うことでこれを防いでいる。`store_test.go` の `TestAddItem_Concurrent` は 100 本の付与を同時に行い、個数が 100 になることを確かめる。`AddItem` の `Lock` と `Unlock` を消して `go test -race ./...` を実行すると、データ競合として報告される。

DB に移したときは、同じ問題をトランザクションと行ロック（`SELECT ... FOR UPDATE`）や `UPDATE ... SET quantity = quantity + ?` で防ぐことになる。
