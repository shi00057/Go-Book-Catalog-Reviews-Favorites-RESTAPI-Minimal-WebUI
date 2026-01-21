package repository

import (
	"context"

	"bookhub/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type FavoriteRepository struct {
	db *pgxpool.Pool
}

func NewFavoriteRepository(db *pgxpool.Pool) *FavoriteRepository {
	return &FavoriteRepository{db: db}
}

func (r *FavoriteRepository) Add(ctx context.Context, userID, bookID string) error {
	query := `
		INSERT INTO favorites (user_id, book_id, created_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (user_id, book_id) DO NOTHING`
	_, err := r.db.Exec(ctx, query, userID, bookID)
	return err
}

func (r *FavoriteRepository) Remove(ctx context.Context, userID, bookID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM favorites WHERE user_id = $1 AND book_id = $2`, userID, bookID)
	return err
}

func (r *FavoriteRepository) List(ctx context.Context, userID string, page, pageSize int) ([]model.BookWithStats, int, error) {
	countQuery := `SELECT COUNT(*) FROM favorites WHERE user_id = $1`
	var total int
	if err := r.db.QueryRow(ctx, countQuery, userID).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `
		SELECT b.id, b.title, b.author, b.isbn, b.description, b.tags, b.created_at,
		       COALESCE(AVG(r.rating), 0) AS average_rating,
		       COUNT(r.id) AS review_count
		FROM favorites f
		JOIN books b ON b.id = f.book_id
		LEFT JOIN reviews r ON r.book_id = b.id
		WHERE f.user_id = $1
		GROUP BY b.id
		ORDER BY f.created_at DESC
		LIMIT $2 OFFSET $3`
	rows, err := r.db.Query(ctx, query, userID, pageSize, (page-1)*pageSize)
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
