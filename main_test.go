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

// 標準 + testify の練習

// testify の 2 種類の比較:
//   - assert.Xxx: 失敗しても記録だけしてテストを続ける（標準の t.Errorf 相当）
//   - require.Xxx: 失敗したらそのテストを即終了する（標準の t.Fatalf 相当）
// 「これが失敗したら後続の検証が意味をなさない」所（ステータスコードや JSON の読み込み）は require を使う。

// TestMain はこのパッケージのテスト全体の前に 1 回だけ実行される。
// gin をテストモードにして、起動時のデバッグログを抑える。
func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	m.Run()
}

// resetAlbums は albums（グローバル変数）を初期データに戻す。
// POST のテストが albums を書き換えるので、テスト同士が影響し合わないようにする。
func resetAlbums(t *testing.T) {
	t.Helper()
	original := make([]album, len(albums))
	copy(original, albums)
	t.Cleanup(func() { albums = original }) // テスト終了時に元へ戻す
}

// doRequest はサーバーを起動せずにリクエストを 1 本処理し、レスポンスを返す。
// httptest.NewRecorder はレスポンスを記録するだけの偽の http.ResponseWriter。
func doRequest(method, path, body string) *httptest.ResponseRecorder {
	router := setupRouter()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	router.ServeHTTP(w, req)
	return w
}

func TestGetAlbums(t *testing.T) {
	w := doRequest(http.MethodGet, "/albums", "")

	require.Equal(t, http.StatusOK, w.Code)

	var got []album
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	assert.Len(t, got, 3)
}

// テーブル駆動テスト: 入力と期待値の組を並べて、同じ検証を繰り返す Go の定番の書き方。
func TestGetAlbumByID(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		wantStatus int
		wantTitle  string
	}{
		{name: "存在するID", id: "2", wantStatus: http.StatusOK, wantTitle: "Jeru"},
		{name: "存在しないID", id: "999", wantStatus: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := doRequest(http.MethodGet, "/albums/"+tt.id, "")

			require.Equal(t, tt.wantStatus, w.Code)
			if tt.wantTitle == "" {
				return
			}
			var got album
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
			assert.Equal(t, tt.wantTitle, got.Title)
		})
	}
}

func TestPostAlbums(t *testing.T) {
	resetAlbums(t)

	body := `{"id":"4","title":"The Modern Sound of Betty Carter","artist":"Betty Carter","price":49.99}`
	w := doRequest(http.MethodPost, "/albums", body)
	require.Equal(t, http.StatusCreated, w.Code)

	// 追加したアルバムが GET で取れることも確かめる
	w = doRequest(http.MethodGet, "/albums/4", "")
	require.Equal(t, http.StatusOK, w.Code)

	var got album
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	// struct 同士をまるごと比較できる。失敗時はフィールドごとの差分が表示される
	assert.Equal(t, album{ID: "4", Title: "The Modern Sound of Betty Carter", Artist: "Betty Carter", Price: 49.99}, got)
}

func TestPostAlbums_InvalidJSON(t *testing.T) {
	resetAlbums(t)

	w := doRequest(http.MethodPost, "/albums", `{"id": `) // 壊れた JSON

	// BindJSON は失敗すると自動で 400 を返す
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Len(t, albums, 3, "壊れた JSON で albums が増えてはいけない")
}
