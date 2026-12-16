// Package day01: bài tập concurrency của ngày 1.
// Chạy: go test -race -v ./exercises/day01
package day01

import (
	"context"

	"social-todo-list/internal/common"
)

// Run gọi fn cho từng job với tối đa workers goroutine cùng lúc.
// Kết quả giữ đúng thứ tự của jobs. Lỗi đầu tiên huỷ ctx của các job còn lại.
//
// TODO(ngày 1): dùng errgroup.WithContext và SetLimit.
// go get golang.org/x/sync/errgroup
func Run(ctx context.Context, workers int, jobs []int, fn func(context.Context, int) (int, error)) ([]int, error) {
	return nil, common.ErrNotImplemented
}

// Merge (fan-in) gộp nhiều channel thành một. Channel trả về đóng khi mọi
// nguồn đã đóng hoặc ctx bị huỷ; không được để lại goroutine nào bị kẹt.
//
// TODO(ngày 1): mỗi nguồn một goroutine, WaitGroup, select với ctx.Done().
func Merge(ctx context.Context, sources ...<-chan int) <-chan int {
	return nil
}

// RacyCounter cố ý có data race. Xem nó bị bắt:
// RACE_DEMO=1 go test -race -run Racy ./exercises/day01
type RacyCounter struct{ n int }

func (c *RacyCounter) Inc()       { c.n++ }
func (c *RacyCounter) Value() int { return c.n }

// SafeCounter phải đúng khi nhiều goroutine cùng gọi Inc.
//
// TODO(ngày 1): sync.Mutex hoặc atomic.Int64.
type SafeCounter struct{}

func (c *SafeCounter) Inc()       {}
func (c *SafeCounter) Value() int { return 0 }
