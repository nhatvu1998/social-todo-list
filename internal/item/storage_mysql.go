package item

import (
	"context"

	"gorm.io/gorm"

	"social-todo-list/internal/common"
)

// MySQLStore là bản thật của Store. Luôn dùng s.db.WithContext(ctx), và bọc lỗi
// bằng fmt.Errorf("create item: %w", err).
type MySQLStore struct{ db *gorm.DB }

func NewMySQLStore(db *gorm.DB) *MySQLStore { return &MySQLStore{db: db} }

var _ Store = (*MySQLStore)(nil)

// Create TODO(ngày 2)
func (s *MySQLStore) Create(ctx context.Context, it *Item) error {
	return common.ErrNotImplemented
}

// Get TODO(ngày 2): đổi gorm.ErrRecordNotFound thành common.ErrNotFound.
func (s *MySQLStore) Get(ctx context.Context, id int64) (*Item, error) {
	return nil, common.ErrNotImplemented
}

// Update TODO(ngày 2): chỉ cập nhật field khác nil.
func (s *MySQLStore) Update(ctx context.Context, id int64, in UpdateInput) error {
	return common.ErrNotImplemented
}

// List TODO(ngày 2 rồi ngày 5): WHERE status <> 'deleted' AND id < cursor
// ORDER BY id DESC LIMIT n. Không dùng OFFSET.
func (s *MySQLStore) List(ctx context.Context, cursor int64, limit int) ([]Item, error) {
	return nil, common.ErrNotImplemented
}
