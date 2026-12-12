package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMain はこのパッケージのテスト全体の前に 1 回だけ実行される。
// gin をテストモードにして、起動時のデバッグログを抑える。
func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	m.Run()
}

// testServer はテストごとに新しい Store を持つ。テスト同士がデータを共有しないので、後片付けが要らない。
type testServer struct {
	t      *testing.T
	router *gin.Engine
}

func newTestServer(t *testing.T) *testServer {
	return &testServer{t: t, router: NewRouter(NewStore(masterItems))}
}

// do はサーバーを起動せずにリクエストを 1 本処理し、レスポンスを返す。
func (s *testServer) do(method, path, body string) *httptest.ResponseRecorder {
	s.t.Helper()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	s.router.ServeHTTP(w, req)
	return w
}

// decode はレスポンスの JSON を T 型に読み込む。[T any] は型パラメーター（ジェネリクス）。
func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &v))
	return v
}

func TestCreateAndGetUser(t *testing.T) {
	s := newTestServer(t)

	w := s.do(http.MethodPost, "/users", `{"name":"alice"}`)
	require.Equal(t, http.StatusCreated, w.Code)
	created := decode[User](t, w)
	assert.Equal(t, User{ID: 1, Name: "alice"}, created)

	w = s.do(http.MethodGet, "/users/1", "")
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, created, decode[User](t, w))

	w = s.do(http.MethodGet, "/users", "")
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, []User{created}, decode[[]User](t, w))
}

func TestCreateUser_Validation(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "壊れた JSON", body: `{"name": `},
		{name: "name が無い", body: `{}`},
		{name: "name が長すぎる", body: `{"name":"` + strings.Repeat("a", 21) + `"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer(t)
			w := s.do(http.MethodPost, "/users", tt.body)
			assert.Equal(t, http.StatusBadRequest, w.Code)
		})
	}
}

func TestGetUser_Errors(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{name: "存在しないユーザー", path: "/users/999", wantStatus: http.StatusNotFound},
		{name: "数値でない ID", path: "/users/abc", wantStatus: http.StatusBadRequest},
		{name: "存在しないユーザーの所持品", path: "/users/999/items", wantStatus: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer(t)
			w := s.do(http.MethodGet, tt.path, "")
			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}

func TestItems(t *testing.T) {
	s := newTestServer(t)

	w := s.do(http.MethodGet, "/items", "")
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, masterItems, decode[[]Item](t, w))

	w = s.do(http.MethodGet, "/items/3", "")
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "ガチャチケット", decode[Item](t, w).Name)

	w = s.do(http.MethodGet, "/items/999", "")
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestAddUserItem(t *testing.T) {
	s := newTestServer(t)
	require.Equal(t, http.StatusCreated, s.do(http.MethodPost, "/users", `{"name":"alice"}`).Code)

	// 同じアイテムを 2 回付与すると個数が足し算される
	w := s.do(http.MethodPost, "/users/1/items", `{"item_id":1,"quantity":3}`)
	require.Equal(t, http.StatusOK, w.Code)
	w = s.do(http.MethodPost, "/users/1/items", `{"item_id":1,"quantity":2}`)
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, InventoryEntry{ItemID: 1, Name: "回復薬", Quantity: 5}, decode[InventoryEntry](t, w))

	w = s.do(http.MethodPost, "/users/1/items", `{"item_id":3,"quantity":1}`)
	require.Equal(t, http.StatusOK, w.Code)

	w = s.do(http.MethodGet, "/users/1/items", "")
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, []InventoryEntry{
		{ItemID: 1, Name: "回復薬", Quantity: 5},
		{ItemID: 3, Name: "ガチャチケット", Quantity: 1},
	}, decode[[]InventoryEntry](t, w))
}

func TestAddUserItem_Errors(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		body       string
		wantStatus int
	}{
		{name: "存在しないユーザー", path: "/users/999/items", body: `{"item_id":1,"quantity":1}`, wantStatus: http.StatusNotFound},
		{name: "存在しないアイテム", path: "/users/1/items", body: `{"item_id":999,"quantity":1}`, wantStatus: http.StatusBadRequest},
		{name: "個数が 0", path: "/users/1/items", body: `{"item_id":1,"quantity":0}`, wantStatus: http.StatusBadRequest},
		{name: "個数が上限超え", path: "/users/1/items", body: `{"item_id":1,"quantity":1000}`, wantStatus: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer(t)
			require.Equal(t, http.StatusCreated, s.do(http.MethodPost, "/users", `{"name":"alice"}`).Code)

			w := s.do(http.MethodPost, tt.path, tt.body)
			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}
