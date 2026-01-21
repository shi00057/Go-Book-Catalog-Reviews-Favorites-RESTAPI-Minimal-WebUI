package repository

import (
	"context"

	"bookhub/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ReviewRepository struct {
	db *pgxpool.Pool
}

func NewReviewRepository(db *pgxpool.Pool) *ReviewRepository {
	return &ReviewRepository{db: db}
}

func (r *ReviewRepository) Upsert(ctx context.Context, review model.Review) (model.Review, error) {
	query := `
		INSERT INTO reviews (id, user_id, book_id, rating, comment, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		ON CONFLICT (user_id, book_id)
		DO UPDATE SET rating = EXCLUDED.rating, comment = EXCLUDED.comment, created_at = NOW()
		RETURNING id, user_id, book_id, rating, comment, created_at`
	err := r.db.QueryRow(ctx, query, review.ID, review.UserID, review.BookID, review.Rating, review.Comment).
		Scan(&review.ID, &review.UserID, &review.BookID, &review.Rating, &review.Comment, &review.CreatedAt)
	if err != nil {
		return model.Review{}, err
	}
	return review, nil
}

func (r *ReviewRepository) ListByBook(ctx context.Context, bookID string, page, pageSize int) ([]model.ReviewWithUser, int, error) {
	countQuery := `SELECT COUNT(*) FROM reviews WHERE book_id = $1`
	var total int
	if err := r.db.QueryRow(ctx, countQuery, bookID).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `
		SELECT r.id, r.user_id, r.book_id, r.rating, r.comment, r.created_at, u.username
		FROM reviews r
		JOIN users u ON u.id = r.user_id
		WHERE r.book_id = $1
		ORDER BY r.created_at DESC
		LIMIT $2 OFFSET $3`
	rows, err := r.db.Query(ctx, query, bookID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	reviews := []model.ReviewWithUser{}
	for rows.Next() {
		var rev model.ReviewWithUser
		if err := rows.Scan(&rev.ID, &rev.UserID, &rev.BookID, &rev.Rating, &rev.Comment, &rev.CreatedAt, &rev.Username); err != nil {
			return nil, 0, err
		}
		reviews = append(reviews, rev)
	}
	if rows.Err() != nil {
		return nil, 0, rows.Err()
	}
	return reviews, total, nil
}

func (r *ReviewRepository) FindByID(ctx context.Context, id string) (*model.Review, error) {
	query := `SELECT id, user_id, book_id, rating, comment, created_at FROM reviews WHERE id = $1`
	var review model.Review
	if err := r.db.QueryRow(ctx, query, id).
		Scan(&review.ID, &review.UserID, &review.BookID, &review.Rating, &review.Comment, &review.CreatedAt); err != nil {
		return nil, err
	}
	return &review, nil
}

func (r *ReviewRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM reviews WHERE id = $1`, id)
	return err
}
