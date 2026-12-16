package job

import (
	"context"
	"errors"
	"testing"
	"time"

	"social-todo-list/internal/testx"
)

func TestRetry(t *testing.T) {
	boom := errors.New("boom")
	delays := []time.Duration{time.Millisecond, time.Millisecond}
	for name, tc := range map[string]struct {
		failures, wantCalls int
		want                error
	}{
		"được ngay":    {0, 1, nil},
		"lần ba được":  {2, 3, nil},
		"hết lượt thử": {9, 3, boom},
	} {
		t.Run(name, func(t *testing.T) {
			calls := 0
			err := Retry(context.Background(), delays, func(context.Context) error {
				calls++
				if calls <= tc.failures {
					return boom
				}
				return nil
			})
			testx.SkipIfTODO(t, 6, err)
			if !errors.Is(err, tc.want) || calls != tc.wantCalls {
				t.Fatalf("err = %v, calls = %d", err, calls)
			}
		})
	}
}

func TestRetryStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	start := time.Now()
	err := Retry(ctx, []time.Duration{time.Minute}, func(context.Context) error { cancel(); return errors.New("boom") })
	cancel()
	testx.SkipIfTODO(t, 6, err)
	if !errors.Is(err, context.Canceled) || time.Since(start) > time.Second {
		t.Fatalf("err = %v sau %v", err, time.Since(start))
	}
}
