package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/psilva1982/blog_article_go_use_case/internal/library"
)

// LoanStore is what this use case needs from the data world. Nothing more.
type LoanStore interface {
	FindBook(ctx context.Context, id string) (library.Book, error)
	CountActiveLoans(ctx context.Context, readerID string) (int, error)
	SaveLoan(ctx context.Context, loan library.Loan) error
}

type BorrowBookInput struct {
	BookID   string
	ReaderID string
}

type BorrowBookOutput struct {
	BookTitle string
	DueAt     time.Time
}

type BorrowBook struct {
	store LoanStore
	now   func() time.Time
}

func NewBorrowBook(store LoanStore, now func() time.Time) *BorrowBook {
	return &BorrowBook{store: store, now: now}
}

func (uc *BorrowBook) Execute(ctx context.Context, in BorrowBookInput) (BorrowBookOutput, error) {
	book, err := uc.store.FindBook(ctx, in.BookID)
	if err != nil {
		return BorrowBookOutput{}, fmt.Errorf("find book: %w", err)
	}

	active, err := uc.store.CountActiveLoans(ctx, in.ReaderID)
	if err != nil {
		return BorrowBookOutput{}, fmt.Errorf("count active loans: %w", err)
	}

	loan, err := library.Lend(book, in.ReaderID, active, uc.now())
	if err != nil {
		return BorrowBookOutput{}, err
	}

	if err := uc.store.SaveLoan(ctx, loan); err != nil {
		return BorrowBookOutput{}, fmt.Errorf("save loan: %w", err)
	}

	return BorrowBookOutput{BookTitle: book.Title, DueAt: loan.DueAt}, nil
}
