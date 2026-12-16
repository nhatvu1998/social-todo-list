package like

import (
	"context"
	"errors"
	"slices"
	"testing"

	"social-todo-list/internal/common"
	"social-todo-list/internal/testx"
)

type fakeStore map[[2]int64]bool

func (f fakeStore) Create(_ context.Context, u, i int64) error {
	if f[[2]int64{u, i}] {
		return common.ErrConflict
	}
	f[[2]int64{u, i}] = true
	return nil
}

func (f fakeStore) Delete(_ context.Context, u, i int64) error {
	if !f[[2]int64{u, i}] {
		return common.ErrNotFound
	}
	delete(f, [2]int64{u, i})
	return nil
}

type fakePub struct {
	topics []string
	err    error
}

func (f *fakePub) Publish(_ context.Context, topic string, _ Event) error {
	f.topics = append(f.topics, topic)
	return f.err
}

func TestLikeUnlike(t *testing.T) {
	ctx := context.Background()
	pub := &fakePub{}
	s := NewService(fakeStore{}, pub)
	err := s.Like(ctx, 1, 2)
	testx.SkipIfTODO(t, 5, err)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Like(ctx, 1, 2); !errors.Is(err, common.ErrConflict) {
		t.Fatalf("like trùng: err = %v", err)
	}
	err = s.Unlike(ctx, 1, 2)
	testx.SkipIfTODO(t, 5, err)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Unlike(ctx, 1, 2); !errors.Is(err, common.ErrNotFound) {
		t.Fatalf("unlike trùng: err = %v", err)
	}
	if len(pub.topics) == 0 {
		testx.Skip(t, 6)
	}
	if !slices.Equal(pub.topics, []string{TopicLiked, TopicUnliked}) {
		t.Fatalf("topics = %v, like trùng không được publish", pub.topics)
	}
}

func TestPublishFailureDoesNotFailLike(t *testing.T) {
	err := NewService(fakeStore{}, &fakePub{err: errors.New("bus down")}).Like(context.Background(), 1, 2)
	testx.SkipIfTODO(t, 6, err)
	if err != nil {
		t.Fatalf("like đã ghi xong nhưng trả lỗi: %v", err)
	}
}
