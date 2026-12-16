// Package subscriber: vỏ bọc an toàn cho handler của NATS.
package subscriber

import (
	"context"

	"social-todo-list/internal/common"
)

// Safe TODO(ngày 12): gọi h; nếu h panic thì ghi log kèm stack và trả về error,
// để consumer Nak message rồi chạy tiếp thay vì sập cả process.
func Safe(h func(context.Context, []byte) error) func(context.Context, []byte) error {
	return func(context.Context, []byte) error { return common.ErrNotImplemented }
}
