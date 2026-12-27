package library

import (
	"errors"
	"time"
)

const (
	MaxActiveLoans = 3
	LoanPeriod     = 14 * 24 * time.Hour
)

var (
	ErrBookNotFound   = errors.New("book not found")
	ErrBookOnLoan     = errors.New("book is already on loan")
	ErrReaderRequired = errors.New("reader is required")
	ErrLimitReached   = errors.New("reader has reached the loan limit")
)

type Book struct {
	ID     string
	Title  string
	OnLoan bool
}

type Loan struct {
	BookID   string
	ReaderID string
	DueAt    time.Time
}

// Lend applies the library rules. It neither reads nor writes any data.
func Lend(book Book, readerID string, activeLoans int, now time.Time) (Loan, error) {
	switch {
	case readerID == "":
		return Loan{}, ErrReaderRequired
	case book.OnLoan:
		return Loan{}, ErrBookOnLoan
	case activeLoans >= MaxActiveLoans:
		return Loan{}, ErrLimitReached
	}
	return Loan{BookID: book.ID, ReaderID: readerID, DueAt: now.Add(LoanPeriod)}, nil
}
