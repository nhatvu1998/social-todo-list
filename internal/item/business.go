package item

import (
	"context"

	"social-todo-list/internal/common"
)

// Store khai báo ở phía dùng: business chỉ biết interface này, không biết PostgreSQL.
type Store interface {
	Create(ctx context.Context, it *Item) error
	// Get trả common.ErrNotFound khi không có dòng nào.
	Get(ctx context.Context, id int64) (*Item, error)
	Update(ctx context.Context, id int64, in UpdateInput) error
	// List không trả item đã xoá, sắp theo id giảm dần. cursor = 0 là trang đầu.
	List(ctx context.Context, cursor int64, limit int) ([]Item, error)
}

type Service struct{ store Store }

func NewService(s Store) *Service { return &Service{store: s} }

// Create TODO(ngày 3): bỏ khoảng trắng hai đầu title; rỗng thì common.ErrInvalid.
// Item mới có status doing.
func (s *Service) Create(ctx context.Context, in CreateInput) (*Item, error) {
	return nil, common.ErrNotImplemented
}

// Get TODO(ngày 3): item đã xoá mềm thì coi như common.ErrNotFound.
func (s *Service) Get(ctx context.Context, id int64) (*Item, error) {
	return nil, common.ErrNotImplemented
}

// Update TODO(ngày 3): không sửa được item đã xoá; status chỉ nhận doing hoặc done.
func (s *Service) Update(ctx context.Context, id int64, in UpdateInput) error {
	return common.ErrNotImplemented
}

// Delete TODO(ngày 3): xoá mềm, tức là đổi status thành deleted.
func (s *Service) Delete(ctx context.Context, id int64) error {
	return common.ErrNotImplemented
}

// List TODO(ngày 5): limit mặc định 20, tối đa 100. Trả kèm cursor của trang sau,
// bằng 0 khi đã hết.
func (s *Service) List(ctx context.Context, cursor int64, limit int) (items []Item, next int64, err error) {
	return nil, 0, common.ErrNotImplemented
}
