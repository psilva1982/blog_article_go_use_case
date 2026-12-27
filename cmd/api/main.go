package main

import (
	"log"
	"net/http"
	"time"

	"github.com/psilva1982/blog_article_go_use_case/internal/httpapi"
	"github.com/psilva1982/blog_article_go_use_case/internal/library"
	"github.com/psilva1982/blog_article_go_use_case/internal/memory"
	"github.com/psilva1982/blog_article_go_use_case/internal/usecase"
)

func main() {
	store := memory.NewStore(
		library.Book{ID: "1", Title: "Dom Casmurro"},
		library.Book{ID: "2", Title: "Vidas Secas"},
	)
	borrowBook := usecase.NewBorrowBook(store, time.Now)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /books/{id}/loans", httpapi.BorrowBook(borrowBook))

	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
