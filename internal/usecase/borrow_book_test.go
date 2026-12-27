package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/psilva1982/blog_article_go_use_case/internal/library"
	"github.com/psilva1982/blog_article_go_use_case/internal/usecase"
)

type fakeStore struct {
	book   library.Book
	active int
	saved  []library.Loan
}

func (f *fakeStore) FindBook(context.Context, string) (library.Book, error) {
	return f.book, nil
}

func (f *fakeStore) CountActiveLoans(context.Context, string) (int, error) {
	return f.active, nil
}

func (f *fakeStore) SaveLoan(_ context.Context, loan library.Loan) error {
	f.saved = append(f.saved, loan)
	return nil
}

func fixedNow() time.Time {
	return time.Date(2026, time.March, 2, 10, 0, 0, 0, time.UTC)
}

func TestBorrowBookSetsDueDate(t *testing.T) {
	store := &fakeStore{book: library.Book{ID: "1", Title: "Dom Casmurro"}, active: 2}
	uc := usecase.NewBorrowBook(store, fixedNow)

	out, err := uc.Execute(context.Background(), usecase.BorrowBookInput{BookID: "1", ReaderID: "ana"})
	if err != nil {
		t.Fatal(err)
	}

	want := time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC)
	if !out.DueAt.Equal(want) {
		t.Errorf("due at %v, want %v", out.DueAt, want)
	}
	if len(store.saved) != 1 {
		t.Errorf("saved %d loans, want 1", len(store.saved))
	}
}

func TestBorrowBookRespectsLimit(t *testing.T) {
	store := &fakeStore{book: library.Book{ID: "1"}, active: library.MaxActiveLoans}
	uc := usecase.NewBorrowBook(store, fixedNow)

	_, err := uc.Execute(context.Background(), usecase.BorrowBookInput{BookID: "1", ReaderID: "ana"})

	if !errors.Is(err, library.ErrLimitReached) {
		t.Errorf("got error %v, want %v", err, library.ErrLimitReached)
	}
	if len(store.saved) != 0 {
		t.Error("saved a loan that should have been refused")
	}
}
