// Package pubsub: pub/sub trong một process (tuần 1). Crash là mất event.
package pubsub

import (
	"context"

	"social-todo-list/internal/common"
)

type Handler func(ctx context.Context, payload any)

type Local struct{}

func NewLocal() *Local { return &Local{} }

// Subscribe TODO(ngày 6): đăng ký handler cho topic, chạy tới khi ctx bị huỷ.
// Handler bị panic không được làm sập process hay dừng subscription.
func (l *Local) Subscribe(ctx context.Context, topic string, h Handler) {}

// Publish TODO(ngày 6): gửi tới mọi subscriber của topic, không chờ handler chạy xong.
// Nhiều goroutine có thể gọi cùng lúc.
func (l *Local) Publish(ctx context.Context, topic string, payload any) error {
	return common.ErrNotImplemented
}
