package memory

import (
	"context"
	"sync"

	"github.com/psilva1982/blog_article_go_use_case/internal/library"
)

// Store pretends to be a database. Restart the program and it forgets everything.
type Store struct {
	mu    sync.Mutex
	books map[string]library.Book
	loans []library.Loan
}

func NewStore(books ...library.Book) *Store {
	s := &Store{books: make(map[string]library.Book)}
	for _, b := range books {
		s.books[b.ID] = b
	}
	return s
}

// In SQL: SELECT ... FROM books WHERE id = $1
func (s *Store) FindBook(_ context.Context, id string) (library.Book, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	book, ok := s.books[id]
	if !ok {
		return library.Book{}, library.ErrBookNotFound
	}
	return book, nil
}

// In SQL: SELECT count(*) FROM loans WHERE reader_id = $1
func (s *Store) CountActiveLoans(_ context.Context, readerID string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	n := 0
	for _, loan := range s.loans {
		if loan.ReaderID == readerID {
			n++
		}
	}
	return n, nil
}

// In SQL: an INSERT into loans and an UPDATE on books, in the same transaction
func (s *Store) SaveLoan(_ context.Context, loan library.Loan) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	book, ok := s.books[loan.BookID]
	if !ok {
		return library.ErrBookNotFound
	}
	if book.OnLoan { // someone got here first
		return library.ErrBookOnLoan
	}
	book.OnLoan = true
	s.books[book.ID] = book
	s.loans = append(s.loans, loan)
	return nil
}
