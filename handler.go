package main

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Handler は HTTP リクエストを受けて Store を操作する。
// Store をグローバル変数にせずフィールドで持つことで、テストごとに新しい Store を渡せる（依存性の注入）。
type Handler struct {
	store *Store
}

// NewRouter はルーティングを組み立てる。リクエストはすべてここで登録したハンドラーに入る。
func NewRouter(store *Store) *gin.Engine {
	h := &Handler{store: store}

	r := gin.Default() // Logger と Recovery（panic しても 500 を返して落ちない）ミドルウェア付き

	r.GET("/users", h.listUsers)
	r.POST("/users", h.createUser)
	r.GET("/users/:id", h.getUser)
	r.GET("/users/:id/items", h.listUserItems)
	r.POST("/users/:id/items", h.addUserItem)

	r.GET("/items", h.listItems)
	r.GET("/items/:id", h.getItem)

	return r
}

// errorResponse はエラー時に返す JSON を作る。gin.H は map[string]any の別名。
func errorResponse(msg string) gin.H {
	return gin.H{"message": msg}
}

// pathID は URL の :id を int に変換する。失敗したら 400 を返して ok=false にする。
func pathID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id")) // Atoi: 文字列を int に変換する
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("id must be an integer"))
		return 0, false
	}
	return id, true
}

// createUserRequest は POST /users の本文。
// binding タグは Gin が使うバリデーションのルール（go-playground/validator の書式）。
type createUserRequest struct {
	Name string `json:"name" binding:"required,max=20"`
}

func (h *Handler) createUser(c *gin.Context) {
	var req createUserRequest
	// ShouldBindJSON は失敗してもレスポンスを書かずにエラーを返す。
	// BindJSON は失敗すると自動で 400 を書いてしまうので、応答の形を自分で決めたいときは Should 系を使う。
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(err.Error()))
		return
	}

	u := h.store.CreateUser(req.Name)
	c.JSON(http.StatusCreated, u)
}

func (h *Handler) listUsers(c *gin.Context) {
	c.JSON(http.StatusOK, h.store.ListUsers())
}

func (h *Handler) getUser(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}

	u, err := h.store.GetUser(id)
	if errors.Is(err, ErrUserNotFound) {
		c.JSON(http.StatusNotFound, errorResponse(err.Error()))
		return
	}
	c.JSON(http.StatusOK, u)
}

func (h *Handler) listUserItems(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}

	entries, err := h.store.ListInventory(id)
	if errors.Is(err, ErrUserNotFound) {
		c.JSON(http.StatusNotFound, errorResponse(err.Error()))
		return
	}
	c.JSON(http.StatusOK, entries)
}

type addItemRequest struct {
	ItemID   int `json:"item_id" binding:"required"`
	Quantity int `json:"quantity" binding:"required,min=1,max=999"`
}

// addUserItem はユーザーにアイテムを付与する。
// 新しいリソースを作るのではなく既存の所持数を増やす操作なので、201 ではなく 200 を返す。
func (h *Handler) addUserItem(c *gin.Context) {
	userID, ok := pathID(c)
	if !ok {
		return
	}

	var req addItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(err.Error()))
		return
	}

	entry, err := h.store.AddItem(userID, req.ItemID, req.Quantity)
	switch {
	case errors.Is(err, ErrUserNotFound):
		// URL で指定したリソースが無い -> 404
		c.JSON(http.StatusNotFound, errorResponse(err.Error()))
		return
	case errors.Is(err, ErrItemNotFound):
		// 本文の item_id が不正 -> リクエストの誤りなので 400
		c.JSON(http.StatusBadRequest, errorResponse(err.Error()))
		return
	}
	c.JSON(http.StatusOK, entry)
}

func (h *Handler) listItems(c *gin.Context) {
	c.JSON(http.StatusOK, h.store.ListItems())
}

func (h *Handler) getItem(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}

	it, err := h.store.GetItem(id)
	if errors.Is(err, ErrItemNotFound) {
		c.JSON(http.StatusNotFound, errorResponse(err.Error()))
		return
	}
	c.JSON(http.StatusOK, it)
}
