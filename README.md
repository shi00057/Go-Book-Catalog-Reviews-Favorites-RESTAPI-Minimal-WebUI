# BookHub

BookHub is a REST API for a book catalog with reviews and favorites. It supports JWT auth, admin-only book management, and public browsing with search and tags.

## Prerequisites

- Go 1.21+
- Docker + Docker Compose
- Make (optional, but convenient)

## Quick start (Docker)

```bash
docker compose up --build -d
set DATABASE_URL=postgres://bookhub:bookhub@localhost:5432/bookhub?sslmode=disable
set JWT_SECRET=devsecret
make migrate
make seed
```

Server runs at `http://localhost:8080`.

## Run locally (no Docker for app)

```bash
set APP_PORT=8080
set DATABASE_URL=postgres://bookhub:bookhub@localhost:5432/bookhub?sslmode=disable
set JWT_SECRET=devsecret
go run ./cmd/server
```

## Environment variables

- `APP_PORT` (default: 8080)
- `DATABASE_URL` (required)
- `JWT_SECRET` (required)
- `JWT_EXPIRES_MIN` (default: 60)

## Migrations

```bash
set DATABASE_URL=postgres://bookhub:bookhub@localhost:5432/bookhub?sslmode=disable
make migrate
```

## Seed data

```bash
set DATABASE_URL=postgres://bookhub:bookhub@localhost:5432/bookhub?sslmode=disable
set JWT_SECRET=devsecret
make seed
```

Seed creates:
- Admin user: `admin@local` / `Admin12345!`
- 10 sample books

## API

Base URL: `/api/v1`

### Health

```bash
curl http://localhost:8080/health
curl http://localhost:8080/ready
```

### Auth

Register:
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","email":"alice@example.com","password":"password1"}'
```

Login:
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@example.com","password":"password1"}'
```

Profile:
```bash
curl http://localhost:8080/api/v1/me \
  -H "Authorization: Bearer <TOKEN>"
```

### Books (public)

List/search:
```bash
curl "http://localhost:8080/api/v1/books?q=harbor&tag=mystery&page=1&pageSize=10&sort=title"
```

Get by ID:
```bash
curl http://localhost:8080/api/v1/books/<BOOK_ID>
```

Random:
```bash
curl "http://localhost:8080/api/v1/books/random?tag=sci-fi"
```

### Books (admin)

Create:
```bash
curl -X POST http://localhost:8080/api/v1/books \
  -H "Authorization: Bearer <ADMIN_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"title":"New Book","author":"Jane Doe","isbn":"9781234567890","description":"A story","tags":["fiction","drama"]}'
```

Update:
```bash
curl -X PUT http://localhost:8080/api/v1/books/<BOOK_ID> \
  -H "Authorization: Bearer <ADMIN_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"title":"Updated Book","author":"Jane Doe","isbn":"9781234567890","description":"Updated","tags":["fiction"]}'
```

Delete:
```bash
curl -X DELETE http://localhost:8080/api/v1/books/<BOOK_ID> \
  -H "Authorization: Bearer <ADMIN_TOKEN>"
```

### Reviews

List reviews:
```bash
curl "http://localhost:8080/api/v1/books/<BOOK_ID>/reviews?page=1&pageSize=10"
```

Create or update review (one per user per book, second POST updates):
```bash
curl -X POST http://localhost:8080/api/v1/books/<BOOK_ID>/reviews \
  -H "Authorization: Bearer <TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"rating":5,"comment":"Loved it"}'
```

Delete review (owner or admin):
```bash
curl -X DELETE http://localhost:8080/api/v1/reviews/<REVIEW_ID> \
  -H "Authorization: Bearer <TOKEN>"
```

### Favorites

Add:
```bash
curl -X POST http://localhost:8080/api/v1/books/<BOOK_ID>/favorite \
  -H "Authorization: Bearer <TOKEN>"
```

Remove:
```bash
curl -X DELETE http://localhost:8080/api/v1/books/<BOOK_ID>/favorite \
  -H "Authorization: Bearer <TOKEN>"
```

List favorites:
```bash
curl "http://localhost:8080/api/v1/me/favorites?page=1&pageSize=10" \
  -H "Authorization: Bearer <TOKEN>"
```

## Error format

```json
{
  "error": {
    "code": "SOME_CODE",
    "message": "Human readable message",
    "details": [{"field":"x","issue":"y"}]
  }
}
```

## Tests

Unit tests:
```bash
go test ./...
```

Integration test (requires DB and migrations):
```bash
set DATABASE_URL=postgres://bookhub:bookhub@localhost:5432/bookhub?sslmode=disable
go test ./internal/integration -run TestIntegrationFlow
```
