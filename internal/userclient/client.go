// Package userclient: item service gọi user service qua REST. Ngày 11 thay bằng gRPC.
package userclient

import (
	"context"
	"net/http"

	"social-todo-list/internal/common"
)

type User struct {
	ID          int64  `json:"id"`
	DisplayName string `json:"display_name"`
}

type Client struct {
	base string
	http *http.Client
}

func New(baseURL string, hc *http.Client) *Client { return &Client{base: baseURL, http: hc} }

// Get TODO(ngày 8): GET {base}/internal/users/{id}, body là JSON của User.
// Dùng http.NewRequestWithContext. 5xx thì thử lại tối đa 2 lần có backoff ngắn;
// 404 thì common.ErrNotFound và không thử lại. Nhớ đóng resp.Body.
func (c *Client) Get(ctx context.Context, id int64) (*User, error) {
	return nil, common.ErrNotImplemented
}
