package service

import (
	"context"

	"bookhub/internal/model"
	"bookhub/internal/repository"
)

type UserRepository interface {
	Create(ctx context.Context, user model.User) (model.User, error)
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	FindByID(ctx context.Context, id string) (*model.User, error)
}

type BookRepository interface {
	Create(ctx context.Context, book model.Book) (model.Book, error)
	Update(ctx context.Context, id string, book model.Book) (model.Book, error)
	Delete(ctx context.Context, id string) error
	GetByID(ctx context.Context, id string) (*model.BookWithStats, error)
	List(ctx context.Context, filter repository.BookListFilter) ([]model.BookWithStats, int, error)
	Random(ctx context.Context, tag string) (*model.BookWithStats, error)
}

type ReviewRepository interface {
	Upsert(ctx context.Context, review model.Review) (model.Review, error)
	ListByBook(ctx context.Context, bookID string, page, pageSize int) ([]model.ReviewWithUser, int, error)
	FindByID(ctx context.Context, id string) (*model.Review, error)
	Delete(ctx context.Context, id string) error
}

type FavoriteRepository interface {
	Add(ctx context.Context, userID, bookID string) error
	Remove(ctx context.Context, userID, bookID string) error
	List(ctx context.Context, userID string, page, pageSize int) ([]model.BookWithStats, int, error)
}
