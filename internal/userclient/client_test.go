package userclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"social-todo-list/internal/common"
	"social-todo-list/internal/testx"
)

func TestGet(t *testing.T) {
	for name, tc := range map[string]struct {
		statuses  []int
		wantCalls int32
		want      error
	}{
		"được ngay":         {[]int{200}, 1, nil},
		"5xx rồi được":      {[]int{503, 200}, 2, nil},
		"404 không thử lại": {[]int{404}, 1, common.ErrNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n := int(calls.Add(1)) - 1
				if r.URL.Path != "/internal/users/7" {
					t.Errorf("path = %s", r.URL.Path)
				}
				w.WriteHeader(tc.statuses[min(n, len(tc.statuses)-1)])
				_, _ = w.Write([]byte(`{"id":7,"display_name":"An"}`))
			}))
			defer srv.Close()
			u, err := New(srv.URL, srv.Client()).Get(context.Background(), 7)
			testx.SkipIfTODO(t, 8, err)
			if !errors.Is(err, tc.want) || calls.Load() != tc.wantCalls {
				t.Fatalf("err = %v, calls = %d", err, calls.Load())
			}
			if err == nil && u.DisplayName != "An" {
				t.Fatalf("user = %+v", u)
			}
		})
	}
}

func TestGetHonoursDeadline(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := New(srv.URL, srv.Client()).Get(ctx, 7)
	testx.SkipIfTODO(t, 8, err)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v", err)
	}
}
