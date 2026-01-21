APP_NAME=bookhub

.PHONY: run up down test migrate seed

run:
	go run ./cmd/server

up:
	docker compose up --build -d

down:
	docker compose down

test:
	go test ./...

migrate:
	go run github.com/pressly/goose/v3/cmd/goose@v3.17.0 -dir migrations postgres "$$DATABASE_URL" up

seed:
	go run ./cmd/seed
