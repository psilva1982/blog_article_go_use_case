# Use case in Go

Code for the article "Use case em Go: a regra fica atrás do balcão", published in Portuguese on the blog Notas de Campo.

A service that lends books, with the business rule kept apart from HTTP and storage. It uses Go 1.27 and only the standard library. It also works from Go 1.22 on, if you adjust the `go` line in `go.mod`.

## Running it

```bash
go run ./cmd/api
```

In another terminal, request the same book twice:

```bash
curl localhost:8080/books/1/loans -d '{"reader_id":"ana"}'
curl localhost:8080/books/1/loans -d '{"reader_id":"bia"}'
```

The second request is refused with status 409.

## Tests

```bash
go test ./...
```

## Layout

| Folder | Role |
|---|---|
| `internal/library` | Entities and rules |
| `internal/usecase` | The `BorrowBook` use case |
| `internal/httpapi` | HTTP handler and error-to-status mapping |
| `internal/memory` | Fake in-memory database |
| `cmd/api` | Wires everything together and starts the server |

`reader_id` comes in the request body only to keep the example short. In production, take it from the session or the token.
