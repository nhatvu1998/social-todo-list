package subscriber

import (
	"context"
	"errors"
	"testing"

	"social-todo-list/internal/testx"
)

func TestSafe(t *testing.T) {
	boom := errors.New("boom")
	for name, tc := range map[string]struct {
		h       func(context.Context, []byte) error
		wantErr bool
		is      error
	}{
		"ok":    {func(context.Context, []byte) error { return nil }, false, nil},
		"error": {func(context.Context, []byte) error { return boom }, true, boom},
		"panic": {func(context.Context, []byte) error { panic("cố ý") }, true, nil},
	} {
		t.Run(name, func(t *testing.T) {
			err := Safe(tc.h)(context.Background(), nil)
			testx.SkipIfTODO(t, 12, err)
			if (err != nil) != tc.wantErr || (tc.is != nil && !errors.Is(err, tc.is)) {
				t.Fatalf("err = %v", err)
			}
		})
	}
}
