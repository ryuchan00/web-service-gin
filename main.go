// エントリーポイント。サーバーを起動するだけで、ルーティングは handler.go の NewRouter にある。
package main

import (
	"log"
	"os"
)

func main() {
	store := NewStore(masterItems)
	router := NewRouter(store)

	// 待ち受けるアドレスは環境変数 ADDR で変えられる。
	// ローカルでは localhost だけで待ち受けるが、Docker のコンテナ内では外から届くように ":8080"（全インターフェース）にする。
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "localhost:8080"
	}

	log.Printf("listening on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatal(err) // 起動に失敗したら（ポート使用中など）エラーを出して終了する
	}
}
