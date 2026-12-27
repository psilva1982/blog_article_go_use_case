package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/psilva1982/blog_article_go_use_case/internal/usecase"
)

type borrowBookRequest struct {
	ReaderID string `json:"reader_id"`
}

type borrowBookResponse struct {
	Book  string `json:"book"`
	DueAt string `json:"due_at"`
}

func BorrowBook(uc *usecase.BorrowBook) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. Translate the request
		var req borrowBookRequest
		body := http.MaxBytesReader(w, r.Body, 1<<20) // 1 MiB at most
		if err := json.NewDecoder(body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
			return
		}

		// 2. Call the use case
		out, err := uc.Execute(r.Context(), usecase.BorrowBookInput{
			BookID:   r.PathValue("id"),
			ReaderID: req.ReaderID,
		})
		if err != nil {
			writeError(w, r, err)
			return
		}

		// 3. Translate the response
		writeJSON(w, http.StatusCreated, borrowBookResponse{
			Book:  out.BookTitle,
			DueAt: out.DueAt.Format("2006-01-02"),
		})
	}
}
