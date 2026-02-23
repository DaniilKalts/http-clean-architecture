# HTTP Clean Architecture (Go)

Minimal HTTP server scaffold with a clean resource-oriented structure.

Each resource exposes a `Handler` interface with explicit methods:
- `Get`
- `Post`
- `Patch`
- `Delete`

Current method handlers are mocks and return plain text in format:
`TO-DO <resource> <METHOD>`.

## Requirements

- Go `1.25.7` (as defined in `go.mod`)

## Configuration

Environment variables:
- `PORT` - HTTP server port (default: `8080`)

Example configuration file:
- `.env.example`

Create local env file:

```bash
cp .env.example .env
```

## Run

```bash
go run ./cmd/server
```

Server starts on `http://localhost:${PORT}` (or `http://localhost:8080` by default).

## Available Routes

- `GET /api/v1/users`
- `POST /api/v1/users`
- `PATCH /api/v1/users`
- `DELETE /api/v1/users`
- `GET /api/v1/products`
- `POST /api/v1/products`
- `PATCH /api/v1/products`
- `DELETE /api/v1/products`
- `GET /api/v1/notifications`
- `POST /api/v1/notifications`
- `PATCH /api/v1/notifications`
- `DELETE /api/v1/notifications`

## Quick Check

```bash
curl -i http://localhost:8080/api/v1/users
```

Expected body:

```text
TO-DO users GET
```

## Tests

```bash
go test ./...
```
