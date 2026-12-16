// Package like: user like và unlike item.
package like

import (
	"context"

	"social-todo-list/internal/common"
)

const (
	TopicLiked   = "item.liked"
	TopicUnliked = "item.unliked"
)

type Event struct {
	UserID int64 `json:"user_id"`
	ItemID int64 `json:"item_id"`
}

type Store interface {
	// Create trả common.ErrConflict khi đã like rồi (trùng khoá chính).
	Create(ctx context.Context, userID, itemID int64) error
	// Delete trả common.ErrNotFound khi chưa like.
	Delete(ctx context.Context, userID, itemID int64) error
}

// Publisher là local pub/sub ở tuần 1 và NATS ở tuần 2; business không cần đổi.
type Publisher interface {
	Publish(ctx context.Context, topic string, ev Event) error
}

type Service struct {
	store Store
	pub   Publisher
}

func NewService(s Store, p Publisher) *Service { return &Service{store: s, pub: p} }

// Like TODO(ngày 5, event ở ngày 6): ghi like rồi publish TopicLiked.
// Ghi lỗi thì không publish. Publish lỗi thì chỉ log, vì like đã được ghi.
func (s *Service) Like(ctx context.Context, userID, itemID int64) error {
	return common.ErrNotImplemented
}

// Unlike TODO(ngày 5, event ở ngày 6): ngược lại với Like, dùng TopicUnliked.
func (s *Service) Unlike(ctx context.Context, userID, itemID int64) error {
	return common.ErrNotImplemented
}
