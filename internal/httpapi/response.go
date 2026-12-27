package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/psilva1982/blog_article_go_use_case/internal/library"
)

// Each broken rule becomes an HTTP status. Only this file knows both.
var statusByError = map[error]int{
	library.ErrReaderRequired: http.StatusBadRequest,
	library.ErrBookNotFound:   http.StatusNotFound,
	library.ErrBookOnLoan:     http.StatusConflict,
	library.ErrLimitReached:   http.StatusConflict,
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	for known, status := range statusByError {
		if errors.Is(err, known) {
			writeJSON(w, status, map[string]string{"error": known.Error()})
			return
		}
	}
	slog.ErrorContext(r.Context(), "unexpected failure", "error", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("failed to write response", "error", err)
	}
}
