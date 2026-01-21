package service

import (
	"context"

	"bookhub/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type ReviewService struct {
	reviews ReviewRepository
	books   BookRepository
}

func NewReviewService(reviews ReviewRepository, books BookRepository) *ReviewService {
	return &ReviewService{reviews: reviews, books: books}
}

func (s *ReviewService) Upsert(ctx context.Context, userID, bookID string, rating int, comment string) (model.Review, error) {
	details := []FieldError{}
	if rating < 1 || rating > 5 {
		details = append(details, FieldError{Field: "rating", Issue: "must be between 1 and 5"})
	}
	if len(details) > 0 {
		return model.Review{}, ValidationError(details)
	}

	_, err := s.books.GetByID(ctx, bookID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return model.Review{}, NotFoundError("book not found")
		}
		return model.Review{}, InternalError()
	}

	review := model.Review{
		ID:      uuid.NewString(),
		UserID:  userID,
		BookID:  bookID,
		Rating:  rating,
		Comment: comment,
	}
	created, err := s.reviews.Upsert(ctx, review)
	if err != nil {
		if isForeignKeyViolation(err) {
			return model.Review{}, NotFoundError("book or user not found")
		}
		return model.Review{}, InternalError()
	}
	return created, nil
}

func (s *ReviewService) ListByBook(ctx context.Context, bookID string, page, pageSize int) ([]model.ReviewWithUser, int, error) {
	page = clampPage(page)
	pageSize = clampPageSize(pageSize)
	reviews, total, err := s.reviews.ListByBook(ctx, bookID, page, pageSize)
	if err != nil {
		return nil, 0, InternalError()
	}
	return reviews, total, nil
}

func (s *ReviewService) Delete(ctx context.Context, reviewID, requesterID, requesterRole string) error {
	review, err := s.reviews.FindByID(ctx, reviewID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return NotFoundError("review not found")
		}
		return InternalError()
	}
	if review.UserID != requesterID && requesterRole != "admin" {
		return ForbiddenError()
	}
	if err := s.reviews.Delete(ctx, reviewID); err != nil {
		return InternalError()
	}
	return nil
}
