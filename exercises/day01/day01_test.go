package day01

import (
	"context"
	"errors"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"social-todo-list/internal/testx"
)

func TestRunKeepsOrderAndLimit(t *testing.T) {
	jobs := make([]int, 50)
	for i := range jobs {
		jobs[i] = i
	}
	var running, peak atomic.Int64
	got, err := Run(context.Background(), 5, jobs, func(_ context.Context, n int) (int, error) {
		cur := running.Add(1)
		defer running.Add(-1)
		for p := peak.Load(); cur > p && !peak.CompareAndSwap(p, cur); p = peak.Load() {
		}
		time.Sleep(2 * time.Millisecond)
		return n * n, nil
	})
	testx.SkipIfTODO(t, 1, err)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(jobs) {
		t.Fatalf("len = %d, muốn %d", len(got), len(jobs))
	}
	for i, v := range got {
		if v != i*i {
			t.Fatalf("got[%d] = %d, muốn %d", i, v, i*i)
		}
	}
	if p := peak.Load(); p > 5 || p < 2 {
		t.Fatalf("số goroutine cùng lúc = %d, muốn từ 2 đến 5", p)
	}
}

func TestRunCancelsOnError(t *testing.T) {
	boom := errors.New("boom")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := Run(ctx, 2, []int{0, 1}, func(ctx context.Context, n int) (int, error) {
		if n == 0 {
			return 0, boom
		}
		<-ctx.Done() // chỉ thoát sớm nếu lỗi của job 0 huỷ ctx
		return 0, ctx.Err()
	})
	testx.SkipIfTODO(t, 1, err)
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, muốn boom", err)
	}
}

func TestMerge(t *testing.T) {
	a, b := make(chan int), make(chan int)
	out := Merge(context.Background(), a, b)
	if out == nil {
		testx.Skip(t, 1)
	}
	go func() { a <- 1; a <- 2; close(a) }()
	go func() { b <- 3; close(b) }()
	var got []int
	for v := range out {
		got = append(got, v)
	}
	slices.Sort(got)
	if !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("got %v", got)
	}
}

func TestMergeStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	out := Merge(ctx, make(chan int)) // nguồn không bao giờ đóng
	if out == nil {
		cancel()
		testx.Skip(t, 1)
	}
	cancel()
	select {
	case _, ok := <-out:
		if ok {
			t.Fatal("nhận được giá trị lạ")
		}
	case <-time.After(time.Second):
		t.Fatal("goroutine leak: channel không đóng sau khi huỷ")
	}
}

func hammer(inc func()) {
	var wg sync.WaitGroup
	for range 1000 {
		wg.Add(1)
		go func() { defer wg.Done(); inc() }()
	}
	wg.Wait()
}

func TestSafeCounter(t *testing.T) {
	var c SafeCounter
	hammer(c.Inc)
	if c.Value() == 0 {
		testx.Skip(t, 1)
	}
	if c.Value() != 1000 {
		t.Fatalf("Value = %d, muốn 1000", c.Value())
	}
}

func TestRacyCounter(t *testing.T) {
	if os.Getenv("RACE_DEMO") == "" {
		t.Skip("demo: chạy với RACE_DEMO=1 và -race để thấy race bị bắt")
	}
	var c RacyCounter
	hammer(c.Inc)
	t.Logf("Value = %d", c.Value())
}
