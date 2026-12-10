# RentSync server

The server is a Go module. This directory contains the backend architecture
scaffold only; it does not start an HTTP server or implement application
behavior yet.

## Structure

```text
cmd/api/              Executable entry point
internal/config/      Runtime configuration
internal/domain/      Core business types and rules
internal/http/        HTTP handlers and middleware
internal/repository/  Persistence adapters
internal/service/     Application use cases
```

Keep transport concerns in `internal/http`, orchestration in `internal/service`,
and persistence behind `internal/repository`. The `internal/` boundary keeps
these implementation packages private to this module.

Run the module checks from `server/`:

```sh
go test ./...
go vet ./...
```
