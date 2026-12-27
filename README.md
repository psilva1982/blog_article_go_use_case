# 📚 Use case in Go

A tiny library that lends books and takes its rules very seriously: three books per reader, two weeks each, and no, you can't borrow the one Ana already took.

This is the code for the article "Use case em Go: a regra fica atrás do balcão", published in Portuguese on the blog psilva1982.dev. The business rule lives in the middle and has never heard of HTTP or databases. It's happier that way.

Built with Go 1.27 and nothing but the standard library. Anything from Go 1.22 on works too, if you adjust the `go` line in `go.mod`.

## 🚀 Open the library

```bash
go run ./cmd/api
```

Now, in another terminal, let two readers fight over the same book:

```bash
curl localhost:8080/books/1/loans -d '{"reader_id":"ana"}'
curl localhost:8080/books/1/loans -d '{"reader_id":"bia"}'
```

Ana walks out with *Dom Casmurro*. Bia walks out with a 409. 😬

## 🧪 Check that the librarian is awake

```bash
go test ./...
```

No server, no port, no database. Just the rule, being a rule.

## 🗂️ Who does what

| Folder | Role |
|---|---|
| `internal/library` | Entities and rules, the ones in charge |
| `internal/usecase` | `BorrowBook`, the use case that runs the show |
| `internal/httpapi` | The front desk: HTTP in, status codes out |
| `internal/memory` | A fake database with the memory of a goldfish: restart and it's all gone |
| `cmd/api` | Introduces everybody and starts the server |

## ⚠️ Don't try this in production

`reader_id` comes in the request body only to keep the example short. As it stands, anyone can borrow books in their neighbor's name. In real life, take it from the session or the token.
