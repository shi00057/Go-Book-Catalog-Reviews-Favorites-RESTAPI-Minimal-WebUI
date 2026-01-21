package repository

import (
	"context"
	"fmt"
	"strings"

	"bookhub/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BookRepository struct {
	db *pgxpool.Pool
}

type BookListFilter struct {
	Query    string
	Tag      string
	Page     int
	PageSize int
	Sort     string
}

func NewBookRepository(db *pgxpool.Pool) *BookRepository {
	return &BookRepository{db: db}
}

func (r *BookRepository) Create(ctx context.Context, book model.Book) (model.Book, error) {
	query := `
		INSERT INTO books (id, title, author, isbn, description, tags, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
		RETURNING id, title, author, isbn, description, tags, created_at`
	err := r.db.QueryRow(ctx, query, book.ID, book.Title, book.Author, book.ISBN, book.Description, book.Tags).
		Scan(&book.ID, &book.Title, &book.Author, &book.ISBN, &book.Description, &book.Tags, &book.CreatedAt)
	if err != nil {
		return model.Book{}, err
	}
	return book, nil
}

func (r *BookRepository) Update(ctx context.Context, id string, book model.Book) (model.Book, error) {
	query := `
		UPDATE books
		SET title = $2, author = $3, isbn = $4, description = $5, tags = $6
		WHERE id = $1
		RETURNING id, title, author, isbn, description, tags, created_at`
	err := r.db.QueryRow(ctx, query, id, book.Title, book.Author, book.ISBN, book.Description, book.Tags).
		Scan(&book.ID, &book.Title, &book.Author, &book.ISBN, &book.Description, &book.Tags, &book.CreatedAt)
	if err != nil {
		return model.Book{}, err
	}
	return book, nil
}

func (r *BookRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM books WHERE id = $1`, id)
	return err
}

func (r *BookRepository) GetByID(ctx context.Context, id string) (*model.BookWithStats, error) {
	query := `
		SELECT b.id, b.title, b.author, b.isbn, b.description, b.tags, b.created_at,
		       COALESCE(AVG(r.rating), 0) AS average_rating,
		       COUNT(r.id) AS review_count
		FROM books b
		LEFT JOIN reviews r ON r.book_id = b.id
		WHERE b.id = $1
		GROUP BY b.id`
	row := r.db.QueryRow(ctx, query, id)
	var book model.BookWithStats
	err := row.Scan(
		&book.ID,
		&book.Title,
		&book.Author,
		&book.ISBN,
		&book.Description,
		&book.Tags,
		&book.CreatedAt,
		&book.AverageRating,
		&book.ReviewCount,
	)
	if err != nil {
		return nil, err
	}
	return &book, nil
}

func (r *BookRepository) List(ctx context.Context, filter BookListFilter) ([]model.BookWithStats, int, error) {
	where := []string{"1=1"}
	args := []any{}
	argPos := 1

	if filter.Query != "" {
		where = append(where, fmt.Sprintf("(b.title ILIKE $%d OR b.author ILIKE $%d)", argPos, argPos))
		args = append(args, "%"+filter.Query+"%")
		argPos++
	}
	if filter.Tag != "" {
		where = append(where, fmt.Sprintf("b.tags @> $%d", argPos))
		args = append(args, []string{filter.Tag})
		argPos++
	}

	whereSQL := strings.Join(where, " AND ")
	sortSQL := "b.title ASC"
	switch filter.Sort {
	case "rating":
		sortSQL = "average_rating DESC NULLS LAST"
	case "newest":
		sortSQL = "b.created_at DESC"
	}

	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM books b WHERE %s`, whereSQL)
	var total int
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	listQuery := fmt.Sprintf(`
		SELECT b.id, b.title, b.author, b.isbn, b.description, b.tags, b.created_at,
		       COALESCE(AVG(r.rating), 0) AS average_rating,
		       COUNT(r.id) AS review_count
		FROM books b
		LEFT JOIN reviews r ON r.book_id = b.id
		WHERE %s
		GROUP BY b.id
		ORDER BY %s
		LIMIT $%d OFFSET $%d`, whereSQL, sortSQL, argPos, argPos+1)
	args = append(args, filter.PageSize, (filter.Page-1)*filter.PageSize)

	rows, err := r.db.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	books := []model.BookWithStats{}
	for rows.Next() {
		var book model.BookWithStats
		if err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.Author,
			&book.ISBN,
			&book.Description,
			&book.Tags,
			&book.CreatedAt,
			&book.AverageRating,
			&book.ReviewCount,
		); err != nil {
			return nil, 0, err
		}
		books = append(books, book)
	}
	if rows.Err() != nil {
		return nil, 0, rows.Err()
	}
	return books, total, nil
}

func (r *BookRepository) Random(ctx context.Context, tag string) (*model.BookWithStats, error) {
	where := "1=1"
	args := []any{}
	if tag != "" {
		where = "b.tags @> $1"
		args = append(args, []string{tag})
	}
	query := fmt.Sprintf(`
		SELECT b.id, b.title, b.author, b.isbn, b.description, b.tags, b.created_at,
		       COALESCE(AVG(r.rating), 0) AS average_rating,
		       COUNT(r.id) AS review_count
		FROM books b
		LEFT JOIN reviews r ON r.book_id = b.id
		WHERE %s
		GROUP BY b.id
		ORDER BY RANDOM()
		LIMIT 1`, where)
	row := r.db.QueryRow(ctx, query, args...)
	var book model.BookWithStats
	if err := row.Scan(
		&book.ID,
		&book.Title,
		&book.Author,
		&book.ISBN,
		&book.Description,
		&book.Tags,
		&book.CreatedAt,
		&book.AverageRating,
		&book.ReviewCount,
	); err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}
	return &book, nil
}
