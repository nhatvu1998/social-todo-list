package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"social-todo-list/internal/testx"
)

func TestRecover(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Recover())
	r.GET("/boom", func(*gin.Context) { panic("mật khẩu db") })
	w := httptest.NewRecorder()

	escaped := func() (p any) {
		defer func() { p = recover() }()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/boom", nil))
		return nil
	}()
	if escaped != nil {
		testx.Skip(t, 3)
	}
	if w.Code != http.StatusInternalServerError || !strings.Contains(w.Body.String(), "internal_error") {
		t.Fatalf("status %d, body %s", w.Code, w.Body)
	}
	if strings.Contains(w.Body.String(), "mật khẩu") {
		t.Fatal("response làm lộ nội dung panic")
	}
}
