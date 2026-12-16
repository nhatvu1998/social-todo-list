// Package cache: cache-aside cho thông tin user.
package cache

import (
	"context"
	"errors"
	"time"

	"social-todo-list/internal/common"
	"social-todo-list/internal/userclient"
)

var ErrMiss = errors.New("cache miss")

// KV là phần của Redis mà cache cần. Ngày 10 viết bản thật bằng go-redis.
type KV interface {
	Get(ctx context.Context, key string) ([]byte, error) // ErrMiss khi không có key
	Set(ctx context.Context, key string, val []byte, ttl time.Duration) error
	Del(ctx context.Context, key string) error
}

type Loader interface {
	Get(ctx context.Context, id int64) (*userclient.User, error)
}

type Users struct {
	kv   KV
	load Loader
	ttl  time.Duration
}

func NewUsers(kv KV, l Loader, ttl time.Duration) *Users { return &Users{kv: kv, load: l, ttl: ttl} }

// Get TODO(ngày 10): đọc kv trước; miss hoặc Redis lỗi thì gọi load, rồi ghi lại kèm
// TTL. Redis chết vẫn phải trả đúng. Làm thêm: singleflight và jitter cho TTL.
func (u *Users) Get(ctx context.Context, id int64) (*userclient.User, error) {
	return nil, common.ErrNotImplemented
}

// Invalidate TODO(ngày 10): xoá key khi user đổi thông tin.
func (u *Users) Invalidate(ctx context.Context, id int64) error {
	return common.ErrNotImplemented
}
