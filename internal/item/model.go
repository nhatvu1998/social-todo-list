// Package item: module todo item, chia layer transport → business → storage.
package item

import "time"

type Status string

const (
	StatusDoing   Status = "doing"
	StatusDone    Status = "done"
	StatusDeleted Status = "deleted"
)

type Item struct {
	ID          int64     `json:"id" gorm:"primaryKey"`
	UserID      int64     `json:"user_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	LikedCount  int       `json:"liked_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Item) TableName() string { return "todo_items" }

type CreateInput struct {
	UserID      int64  `json:"-"` // ngày 4: lấy từ token, không nhận từ client
	Title       string `json:"title"`
	Description string `json:"description"`
}

// UpdateInput dùng con trỏ để phân biệt "không gửi" với "gửi chuỗi rỗng".
type UpdateInput struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Status      *Status `json:"status"`
}
