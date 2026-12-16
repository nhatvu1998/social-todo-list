package item

import (
	"context"
	"errors"
	"slices"
	"testing"

	"social-todo-list/internal/common"
	"social-todo-list/internal/testx"
)

// fakeStore thay PostgreSQL trong test business.
type fakeStore struct {
	items []Item
	limit int // limit lớn nhất từng được yêu cầu
}

func (f *fakeStore) Create(_ context.Context, it *Item) error {
	it.ID = int64(len(f.items) + 1)
	f.items = append(f.items, *it)
	return nil
}

func (f *fakeStore) Get(_ context.Context, id int64) (*Item, error) {
	for _, it := range f.items {
		if it.ID == id {
			return &it, nil
		}
	}
	return nil, common.ErrNotFound
}

func (f *fakeStore) Update(_ context.Context, id int64, in UpdateInput) error {
	for i := range f.items {
		if f.items[i].ID != id {
			continue
		}
		if in.Title != nil {
			f.items[i].Title = *in.Title
		}
		if in.Description != nil {
			f.items[i].Description = *in.Description
		}
		if in.Status != nil {
			f.items[i].Status = *in.Status
		}
		return nil
	}
	return common.ErrNotFound
}

func (f *fakeStore) List(_ context.Context, cursor int64, limit int) ([]Item, error) {
	f.limit = max(f.limit, limit)
	var out []Item
	for _, it := range slices.Backward(f.items) {
		if it.Status != StatusDeleted && (cursor == 0 || it.ID < cursor) && len(out) < limit {
			out = append(out, it)
		}
	}
	return out, nil
}

func TestCreate(t *testing.T) {
	for name, tc := range map[string]struct {
		title string
		want  error
	}{
		"hợp lệ":              {"  học Go  ", nil},
		"rỗng":                {"", common.ErrInvalid},
		"chỉ có khoảng trắng": {"   ", common.ErrInvalid},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := NewService(&fakeStore{}).Create(context.Background(), CreateInput{Title: tc.title})
			testx.SkipIfTODO(t, 3, err)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, muốn %v", err, tc.want)
			}
			if err == nil && (got.Title != "học Go" || got.Status != StatusDoing || got.ID == 0) {
				t.Fatalf("got %+v", got)
			}
		})
	}
}

func TestDeletedItemIsGone(t *testing.T) {
	ctx := context.Background()
	st := &fakeStore{items: []Item{{ID: 1, Title: "a", Status: StatusDoing}}}
	s := NewService(st)
	err := s.Delete(ctx, 1)
	testx.SkipIfTODO(t, 3, err)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.items) != 1 || st.items[0].Status != StatusDeleted {
		t.Fatalf("phải xoá mềm, store = %+v", st.items)
	}
	_, err = s.Get(ctx, 1)
	testx.SkipIfTODO(t, 3, err)
	if !errors.Is(err, common.ErrNotFound) {
		t.Fatalf("Get err = %v", err)
	}
	title := "b"
	err = s.Update(ctx, 1, UpdateInput{Title: &title})
	testx.SkipIfTODO(t, 3, err)
	if !errors.Is(err, common.ErrNotFound) {
		t.Fatalf("Update err = %v", err)
	}
	if err := s.Delete(ctx, 1); !errors.Is(err, common.ErrNotFound) {
		t.Fatalf("Delete lần hai err = %v", err)
	}
}

func TestUpdateRejectsBadStatus(t *testing.T) {
	s := NewService(&fakeStore{items: []Item{{ID: 1, Title: "a", Status: StatusDoing}}})
	for _, st := range []Status{"abc", StatusDeleted} {
		err := s.Update(context.Background(), 1, UpdateInput{Status: &st})
		testx.SkipIfTODO(t, 3, err)
		if !errors.Is(err, common.ErrInvalid) {
			t.Fatalf("status %q: err = %v", st, err)
		}
	}
}

func TestListWalksEveryPage(t *testing.T) {
	st := &fakeStore{}
	for i := int64(1); i <= 5; i++ {
		st.items = append(st.items, Item{ID: i, Status: StatusDoing})
	}
	s := NewService(st)
	var ids []int64
	var cursor int64
	for range 10 {
		items, next, err := s.List(context.Background(), cursor, 2)
		testx.SkipIfTODO(t, 5, err)
		if err != nil {
			t.Fatal(err)
		}
		for _, it := range items {
			ids = append(ids, it.ID)
		}
		if next == 0 {
			break
		}
		cursor = next
	}
	if !slices.Equal(ids, []int64{5, 4, 3, 2, 1}) {
		t.Fatalf("ids = %v", ids)
	}
	if _, _, err := s.List(context.Background(), 0, 100000); err != nil || st.limit > 101 {
		t.Fatalf("limit xuống store = %d, err = %v", st.limit, err)
	}
}
