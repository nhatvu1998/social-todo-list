// Package job: chạy một việc có retry.
package job

import (
	"context"
	"time"

	"social-todo-list/internal/common"
)

// Retry TODO(ngày 6): gọi fn; lỗi thì chờ delays[0], gọi lại, lỗi nữa thì chờ
// delays[1]... Hết delays thì trả lỗi cuối. Đang chờ mà ctx bị huỷ thì dừng ngay
// và trả ctx.Err().
func Retry(ctx context.Context, delays []time.Duration, fn func(context.Context) error) error {
	return common.ErrNotImplemented
}
