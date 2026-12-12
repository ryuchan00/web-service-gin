package main

import "errors"

// User はゲームのプレイヤー 1 人を表す。
// `json:"id"` は struct タグ。encoding/json や Gin が JSON のキー名として読む。
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Item はアイテムのマスターデータ（全プレイヤー共通の定義）を表す。
// 「誰が何個持っているか」は Item ではなく、Store の所持品（inventories）で管理する。
type Item struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Rarity string `json:"rarity"`
}

// InventoryEntry はユーザーが持っているアイテム 1 種類分を、API の応答用にまとめたもの。
type InventoryEntry struct {
	ItemID   int    `json:"item_id"`
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
}

// センチネルエラー: パッケージ変数として 1 つだけ作っておき、
// 呼び出し側は errors.Is(err, ErrUserNotFound) で種類を判定する。
var (
	ErrUserNotFound = errors.New("user not found")
	ErrItemNotFound = errors.New("item not found")
)

// masterItems はアイテムのマスターデータ。
// 実際のゲームでは CSV や DB から読み込むが、ここでは簡単のためコードに直接書く。
var masterItems = []Item{
	{ID: 1, Name: "回復薬", Rarity: "N"},
	{ID: 2, Name: "スタミナドリンク", Rarity: "R"},
	{ID: 3, Name: "ガチャチケット", Rarity: "SR"},
}
