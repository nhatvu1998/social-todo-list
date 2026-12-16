package cache

import (
	"context"
	"errors"
	"testing"
	"time"

	"social-todo-list/internal/testx"
	"social-todo-list/internal/userclient"
)

type fakeKV struct {
	data map[string][]byte
	ttl  time.Duration
	down bool
}

var errDown = errors.New("redis down")

func (f *fakeKV) Get(_ context.Context, k string) ([]byte, error) {
	if f.down {
		return nil, errDown
	}
	if v, ok := f.data[k]; ok {
		return v, nil
	}
	return nil, ErrMiss
}

func (f *fakeKV) Set(_ context.Context, k string, v []byte, ttl time.Duration) error {
	if f.down {
		return errDown
	}
	f.data[k], f.ttl = v, ttl
	return nil
}

func (f *fakeKV) Del(_ context.Context, k string) error { delete(f.data, k); return nil }

type fakeLoader struct{ calls int }

func (f *fakeLoader) Get(_ context.Context, id int64) (*userclient.User, error) {
	f.calls++
	return &userclient.User{ID: id, DisplayName: "An"}, nil
}

func TestUsersCacheAside(t *testing.T) {
	ctx := context.Background()
	kv, l := &fakeKV{data: map[string][]byte{}}, &fakeLoader{}
	u := NewUsers(kv, l, time.Minute)
	get := func(wantCalls int) {
		t.Helper()
		got, err := u.Get(ctx, 7)
		testx.SkipIfTODO(t, 10, err)
		if err != nil || got.ID != 7 || got.DisplayName != "An" || l.calls != wantCalls {
			t.Fatalf("got %+v, err %v, calls %d (muốn %d)", got, err, l.calls, wantCalls)
		}
	}
	get(1)
	get(1) // lần hai lấy từ cache
	if kv.ttl <= 0 {
		t.Fatal("key không có TTL")
	}
	err := u.Invalidate(ctx, 7)
	testx.SkipIfTODO(t, 10, err)
	if err != nil {
		t.Fatal(err)
	}
	get(2)
	kv.down = true
	get(3) // Redis chết vẫn trả đúng
}
