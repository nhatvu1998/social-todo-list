package item

import (
	"context"

	"gorm.io/gorm"

	"social-todo-list/internal/common"
)

// PostgresStore là bản thật của Store. Luôn dùng s.db.WithContext(ctx), và bọc lỗi
// bằng fmt.Errorf("create item: %w", err).
type PostgresStore struct{ db *gorm.DB }

func NewPostgresStore(db *gorm.DB) *PostgresStore { return &PostgresStore{db: db} }

var _ Store = (*PostgresStore)(nil)

// Create TODO(ngày 2)
func (s *PostgresStore) Create(ctx context.Context, it *Item) error {
	return common.ErrNotImplemented
}

// Get TODO(ngày 2): đổi gorm.ErrRecordNotFound thành common.ErrNotFound.
func (s *PostgresStore) Get(ctx context.Context, id int64) (*Item, error) {
	return nil, common.ErrNotImplemented
}

// Update TODO(ngày 2): chỉ cập nhật field khác nil.
func (s *PostgresStore) Update(ctx context.Context, id int64, in UpdateInput) error {
	return common.ErrNotImplemented
}

// List TODO(ngày 2 rồi ngày 5): WHERE status <> 'deleted' AND id < cursor
// ORDER BY id DESC LIMIT n. Không dùng OFFSET.
func (s *PostgresStore) List(ctx context.Context, cursor int64, limit int) ([]Item, error) {
	return nil, common.ErrNotImplemented
}
