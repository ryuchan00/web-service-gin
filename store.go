package main

import (
	"maps"
	"slices"
	"sync"
)

// Store はユーザーと所持品をメモリ上に保存する。DB の代わり。
//
// Gin はリクエストごとに goroutine を作って並行に処理するため、
// 複数のリクエストが同時に同じ map を読み書きすることがある。
// Go の map は並行アクセスに安全ではないので、mu（ミューテックス）で守る。
type Store struct {
	mu sync.Mutex // ゼロ値のまま使える。ロック中は他の goroutine が Lock で待たされる

	nextUserID  int
	users       map[int]User
	inventories map[int]map[int]int // userID -> itemID -> 個数

	// items はマスターデータ。NewStore で作った後は読むだけなので、ロックなしで読んでよい。
	items map[int]Item
}

// NewStore はマスターデータを受け取って空の Store を作る。
func NewStore(items []Item) *Store {
	s := &Store{
		nextUserID:  1,
		users:       make(map[int]User),
		inventories: make(map[int]map[int]int),
		items:       make(map[int]Item, len(items)),
	}
	for _, it := range items {
		s.items[it.ID] = it
	}
	return s
}

func (s *Store) CreateUser(name string) User {
	s.mu.Lock()
	defer s.mu.Unlock() // defer: この関数を抜けるときに必ず実行される。return が複数あっても解除漏れがない

	u := User{ID: s.nextUserID, Name: name}
	s.users[u.ID] = u
	s.inventories[u.ID] = make(map[int]int)
	s.nextUserID++
	return u
}

func (s *Store) ListUsers() []User {
	s.mu.Lock()
	defer s.mu.Unlock()

	// map の反復順序は毎回ランダムなので、ID 順に並べてから返す。
	// maps.Keys はキーのイテレーター、slices.Sorted はそれを集めて並べたスライスを返す。
	users := make([]User, 0, len(s.users))
	for _, id := range slices.Sorted(maps.Keys(s.users)) {
		users = append(users, s.users[id])
	}
	return users
}

func (s *Store) GetUser(id int) (User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	u, ok := s.users[id] // ok はキーが存在したかどうか（comma ok イディオム）
	if !ok {
		return User{}, ErrUserNotFound
	}
	return u, nil
}

func (s *Store) ListItems() []Item {
	items := make([]Item, 0, len(s.items))
	for _, id := range slices.Sorted(maps.Keys(s.items)) {
		items = append(items, s.items[id])
	}
	return items
}

func (s *Store) GetItem(id int) (Item, error) {
	it, ok := s.items[id]
	if !ok {
		return Item{}, ErrItemNotFound
	}
	return it, nil
}

// AddItem はユーザーにアイテムを quantity 個付与し、付与後の所持状況を返す。
// 「今の個数を読む」と「足して書き戻す」を 1 回のロックの中で行うのが重要。
// 別々にロックすると、その間に他のリクエストが割り込んで付与が消えることがある（lost update）。
func (s *Store) AddItem(userID, itemID, quantity int) (InventoryEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	inv, ok := s.inventories[userID]
	if !ok {
		return InventoryEntry{}, ErrUserNotFound
	}
	it, ok := s.items[itemID]
	if !ok {
		return InventoryEntry{}, ErrItemNotFound
	}

	inv[itemID] += quantity // map に無いキーはゼロ値（0）として読めるので、初回もこれで済む
	return InventoryEntry{ItemID: it.ID, Name: it.Name, Quantity: inv[itemID]}, nil
}

func (s *Store) ListInventory(userID int) ([]InventoryEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	inv, ok := s.inventories[userID]
	if !ok {
		return nil, ErrUserNotFound
	}

	entries := make([]InventoryEntry, 0, len(inv))
	for _, itemID := range slices.Sorted(maps.Keys(inv)) {
		it := s.items[itemID]
		entries = append(entries, InventoryEntry{ItemID: it.ID, Name: it.Name, Quantity: inv[itemID]})
	}
	return entries, nil
}
