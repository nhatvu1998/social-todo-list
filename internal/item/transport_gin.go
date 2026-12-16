package item

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"social-todo-list/internal/common"
)

type Handler struct{ svc *Service }

func NewHandler(s *Service) *Handler { return &Handler{svc: s} }

func (h *Handler) Register(g *gin.RouterGroup) {
	g.POST("/items", h.create)
	g.GET("/items", h.list)
	g.GET("/items/:id", h.get)
	g.PATCH("/items/:id", h.update)
	g.DELETE("/items/:id", h.delete)
}

// create là handler mẫu: đọc input → gọi business → trả kết quả. Không có logic ở đây.
func (h *Handler) create(c *gin.Context) {
	var in CreateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		common.WriteError(c, common.ErrInvalid)
		return
	}
	it, err := h.svc.Create(c.Request.Context(), in)
	if err != nil {
		common.WriteError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": it})
}

// TODO(ngày 2): viết bốn handler còn lại theo mẫu create.
// id lấy từ c.Param("id"); cursor và limit lấy từ c.Query.
func (h *Handler) list(c *gin.Context)   { common.WriteError(c, common.ErrNotImplemented) }
func (h *Handler) get(c *gin.Context)    { common.WriteError(c, common.ErrNotImplemented) }
func (h *Handler) update(c *gin.Context) { common.WriteError(c, common.ErrNotImplemented) }
func (h *Handler) delete(c *gin.Context) { common.WriteError(c, common.ErrNotImplemented) }
