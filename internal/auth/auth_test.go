package auth

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"social-todo-list/internal/common"
	"social-todo-list/internal/testx"
)

const secret = "test-secret-at-least-32-bytes-long!"

func TestPassword(t *testing.T) {
	h, err := HashPassword("s3cret")
	testx.SkipIfTODO(t, 4, err)
	if err != nil || h == "s3cret" {
		t.Fatalf("hash = %q, err = %v", h, err)
	}
	err = CheckPassword(h, "s3cret")
	testx.SkipIfTODO(t, 4, err)
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckPassword(h, "sai"); !errors.Is(err, common.ErrUnauthorized) {
		t.Fatalf("mật khẩu sai: err = %v", err)
	}
}

func TestTokens(t *testing.T) {
	good := NewTokens(secret, time.Minute)
	tok, err := good.Issue(42)
	testx.SkipIfTODO(t, 4, err)
	if err != nil {
		t.Fatal(err)
	}
	id, err := good.Parse(tok)
	testx.SkipIfTODO(t, 4, err)
	if err != nil || id != 42 {
		t.Fatalf("id = %d, err = %v", id, err)
	}
	expired, _ := NewTokens(secret, -time.Minute).Issue(42)
	forged, _ := NewTokens("another-secret-at-least-32-bytes!!!", time.Minute).Issue(42)
	// {"alg":"none"} . {"sub":"42","exp":4102444800}
	none := "eyJhbGciOiJub25lIn0.eyJzdWIiOiI0MiIsImV4cCI6NDEwMjQ0NDgwMH0."
	for name, bad := range map[string]string{"hết hạn": expired, "sai khoá": forged, "alg none": none, "rác": "abc"} {
		if _, err := good.Parse(bad); !errors.Is(err, common.ErrUnauthorized) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestRequire(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tokens := NewTokens(secret, time.Minute)
	r := gin.New()
	r.GET("/me", Require(tokens), func(c *gin.Context) {
		id, _ := UserID(c.Request.Context())
		c.String(http.StatusOK, fmt.Sprint(id))
	})
	do := func(header string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/me", nil)
		req.Header.Set("Authorization", header)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	if w := do(""); w.Code == http.StatusNotImplemented {
		testx.Skip(t, 4)
	} else if w.Code != http.StatusUnauthorized {
		t.Fatalf("không có token: status %d", w.Code)
	}
	tok, err := tokens.Issue(7)
	testx.SkipIfTODO(t, 4, err)
	if w := do("Bearer " + tok); w.Code != http.StatusOK || w.Body.String() != "7" {
		t.Fatalf("status %d, body %q", w.Code, w.Body)
	}
}
