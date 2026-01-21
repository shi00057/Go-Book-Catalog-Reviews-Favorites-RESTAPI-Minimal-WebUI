-- +goose Up
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";

CREATE TABLE IF NOT EXISTS users (
	id uuid PRIMARY KEY,
	username text NOT NULL UNIQUE,
	email text NOT NULL UNIQUE,
	password_hash text NOT NULL,
	role text NOT NULL,
	created_at timestamptz NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS books (
	id uuid PRIMARY KEY,
	title text NOT NULL,
	author text NOT NULL,
	isbn text UNIQUE,
	description text NOT NULL,
	tags text[] NOT NULL DEFAULT '{}'::text[],
	created_at timestamptz NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS reviews (
	id uuid PRIMARY KEY,
	user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	book_id uuid NOT NULL REFERENCES books(id) ON DELETE CASCADE,
	rating int NOT NULL CHECK (rating BETWEEN 1 AND 5),
	comment text NOT NULL,
	created_at timestamptz NOT NULL DEFAULT NOW(),
	UNIQUE (user_id, book_id)
);

CREATE TABLE IF NOT EXISTS favorites (
	user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	book_id uuid NOT NULL REFERENCES books(id) ON DELETE CASCADE,
	created_at timestamptz NOT NULL DEFAULT NOW(),
	UNIQUE (user_id, book_id)
);

CREATE INDEX IF NOT EXISTS idx_books_title_trgm ON books USING GIN (title gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_books_author_trgm ON books USING GIN (author gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_books_created_at ON books (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_books_tags_gin ON books USING GIN (tags);
CREATE INDEX IF NOT EXISTS idx_reviews_book_id ON reviews (book_id);
CREATE INDEX IF NOT EXISTS idx_favorites_user_id ON favorites (user_id);

-- +goose Down
DROP TABLE IF EXISTS favorites;
DROP TABLE IF EXISTS reviews;
DROP TABLE IF EXISTS books;
DROP TABLE IF EXISTS users;
DROP EXTENSION IF EXISTS "pg_trgm";
DROP EXTENSION IF EXISTS "pgcrypto";
