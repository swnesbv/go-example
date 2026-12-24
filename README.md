# go-example

An educational web application built in Go, featuring: user registration and authentication (JWT and RSA-signed cookies), PostgreSQL integration via `pgxpool`, a WebSocket-based chat, booking functionality, scheduling, CSV import/export, sliders, and sitemap generation.

## Requirements

- The Go version specified in `go.mod` (currently `1.27.5`).
- A PostgreSQL database with migrations applied.

## Setup

1. Create a local `.env` file based on the provided example:

```sh
cp .env.example .env
```

2. Configure your PostgreSQL and SMTP settings. For `JWT_SECRET`, use a long, random string—for example, generate one using:

```sh
openssl rand -base64 48
```

At a minimum, you must provide `DATABASE_URL` and `JWT_SECRET`. To enable email functionality, also configure `SMTP_FROM`, `SMTP_PASSWORD`, `SMTP_HOST`, and `SMTP_PORT`.

3. Apply the database migrations from the project root:

```sh
migrate -path db/migration -database "$DATABASE_URL" up
```

## Running the Application

```sh
go test ./...
go run .
```

The server will be accessible at `http://localhost:8080`.

For development mode (which enables reloading of HTML templates):

```sh
TPL_RELOAD=1 go run .
```

## HTTP Route Structure

URL routing logic has been moved from the main `main.go` file into a dedicated `router` package:

- `router/router.go` — initializes `http.ServeMux` and registers route groups;
- `router/profile.go` — handles user profiles and authentication;
- `router/article.go` — manages articles, CSV operations, search, and sitemap generation. - `router/planning.go` — resources, bookings, schedules, and appointments;
- `router/chat.go` — chat pages and WebSocket handlers;
- `router/subscription.go` — subscriptions;
- `router/slider.go` — sliders and collections.

`main.go` handles the database connection, starting the HTTP server, and ensuring its graceful shutdown.

## File Storage and Security

- Place public files only in `sfl/static`: the entire contents of this directory are accessible via `/static/`.
- Store RSA private keys outside the public directory—for example, in `./data/key`. Do not move private keys into `sfl/static`.
- Store CSV files in a location such as `data/legacy-csv`; these are not accessible via the HTTP static file server. The application code does not use this directory as a working storage area.
- For production, enable HTTPS and set the `Secure` flag for cookies. The current cookie settings are configured for local development/educational use.

## Checks

After setting up the appropriate version of Go, run `go test ./...` and `go vet ./...`. The test in `router/router_test.go` verifies that an unknown URL returns a `404 Not Found` status.