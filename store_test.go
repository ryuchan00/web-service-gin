package main

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAddItem_Concurrent は、同じユーザーへの付与が同時に来ても個数が失われないことを確かめる。
// go test -race で実行すると、Store のロックを外したときにデータ競合として検出される。
func TestAddItem_Concurrent(t *testing.T) {
	s := NewStore(masterItems)
	u := s.CreateUser("alice")

	const n = 100
	var wg sync.WaitGroup // WaitGroup: 起動した goroutine がすべて終わるまで待つための仕組み
	for range n {         // range に整数を渡すと 0..n-1 を回る（Go 1.22 以降）
		wg.Go(func() { // wg.Go は Add(1) と go 文と Done をまとめたもの（Go 1.25 以降）
			_, err := s.AddItem(u.ID, 1, 1)
			assert.NoError(t, err)
		})
	}
	wg.Wait()

	inv, err := s.ListInventory(u.ID)
	require.NoError(t, err)
	require.Len(t, inv, 1)
	assert.Equal(t, n, inv[0].Quantity)
}
