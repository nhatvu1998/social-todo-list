package pubsub

import (
	"context"
	"testing"
	"time"

	"social-todo-list/internal/testx"
)

func TestLocal(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ps := NewLocal()
	a, b := make(chan any, 10), make(chan any, 10)
	ps.Subscribe(ctx, "x", func(_ context.Context, p any) {
		if p == "panic" {
			panic("cố ý")
		}
		a <- p
	})
	ps.Subscribe(ctx, "x", func(_ context.Context, p any) { b <- p })
	ps.Subscribe(ctx, "y", func(_ context.Context, p any) { t.Errorf("sai topic: %v", p) })

	for _, p := range []string{"panic", "hello"} {
		err := ps.Publish(ctx, "x", p)
		testx.SkipIfTODO(t, 6, err)
		if err != nil {
			t.Fatal(err)
		}
	}
	for name, want := range map[string]struct {
		ch chan any
		n  int
	}{"a": {a, 1}, "b": {b, 2}} {
		for range want.n {
			select {
			case <-want.ch:
			case <-time.After(time.Second):
				t.Fatalf("subscriber %s thiếu event", name)
			}
		}
	}
}
