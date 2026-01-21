package service

import (
	"context"

	"bookhub/internal/model"
	"github.com/jackc/pgx/v5"
)

type FavoriteService struct {
	favorites FavoriteRepository
	books     BookRepository
}

func NewFavoriteService(favorites FavoriteRepository, books BookRepository) *FavoriteService {
	return &FavoriteService{favorites: favorites, books: books}
}

func (s *FavoriteService) Add(ctx context.Context, userID, bookID string) error {
	if _, err := s.books.GetByID(ctx, bookID); err != nil {
		if err == pgx.ErrNoRows {
			return NotFoundError("book not found")
		}
		return InternalError()
	}
	if err := s.favorites.Add(ctx, userID, bookID); err != nil {
		return InternalError()
	}
	return nil
}

func (s *FavoriteService) Remove(ctx context.Context, userID, bookID string) error {
	if err := s.favorites.Remove(ctx, userID, bookID); err != nil {
		return InternalError()
	}
	return nil
}

func (s *FavoriteService) List(ctx context.Context, userID string, page, pageSize int) ([]model.BookWithStats, int, error) {
	page = clampPage(page)
	pageSize = clampPageSize(pageSize)
	books, total, err := s.favorites.List(ctx, userID, page, pageSize)
	if err != nil {
		return nil, 0, InternalError()
	}
	return books, total, nil
}
