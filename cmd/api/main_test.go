package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHealthRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for name, tc := range map[string]struct {
		path string
		err  error
		want int
	}{
		"ping":    {"/ping", nil, http.StatusOK},
		"ready":   {"/readyz", nil, http.StatusOK},
		"db down": {"/readyz", errors.New("down"), http.StatusServiceUnavailable},
	} {
		t.Run(name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := router(nil, func(context.Context) error { return tc.err })
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if w.Code != tc.want {
				t.Fatalf("status %d, muốn %d", w.Code, tc.want)
			}
		})
	}
}
