// Package testx giúp test tự bỏ qua bài chưa làm, nên go test ./... luôn xanh.
package testx

import (
	"errors"
	"testing"

	"social-todo-list/internal/common"
)

func Skip(t *testing.T, day int) {
	t.Helper()
	t.Skipf("TODO ngày %d: %s", day, t.Name())
}

func SkipIfTODO(t *testing.T, day int, err error) {
	t.Helper()
	if errors.Is(err, common.ErrNotImplemented) {
		Skip(t, day)
	}
}
