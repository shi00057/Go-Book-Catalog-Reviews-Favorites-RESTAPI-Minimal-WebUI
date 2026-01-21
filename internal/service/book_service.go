package service

import (
	"context"
	"strings"

	"bookhub/internal/model"
	"bookhub/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type BookService struct {
	books BookRepository
}

func NewBookService(books BookRepository) *BookService {
	return &BookService{books: books}
}

func (s *BookService) Create(ctx context.Context, book model.Book) (model.Book, error) {
	details := validateBook(book)
	if len(details) > 0 {
		return model.Book{}, ValidationError(details)
	}
	book.ID = uuid.NewString()
	created, err := s.books.Create(ctx, book)
	if err != nil {
		if isUniqueViolation(err) {
			return model.Book{}, ConflictError("isbn already exists")
		}
		return model.Book{}, InternalError()
	}
	return created, nil
}

func (s *BookService) Update(ctx context.Context, id string, book model.Book) (model.Book, error) {
	details := validateBook(book)
	if len(details) > 0 {
		return model.Book{}, ValidationError(details)
	}
	updated, err := s.books.Update(ctx, id, book)
	if err != nil {
		if err == pgx.ErrNoRows {
			return model.Book{}, NotFoundError("book not found")
		}
		if isUniqueViolation(err) {
			return model.Book{}, ConflictError("isbn already exists")
		}
		return model.Book{}, InternalError()
	}
	return updated, nil
}

func (s *BookService) Delete(ctx context.Context, id string) error {
	if err := s.books.Delete(ctx, id); err != nil {
		return InternalError()
	}
	return nil
}

func (s *BookService) GetByID(ctx context.Context, id string) (model.BookWithStats, error) {
	book, err := s.books.GetByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return model.BookWithStats{}, NotFoundError("book not found")
		}
		return model.BookWithStats{}, InternalError()
	}
	return *book, nil
}

func (s *BookService) List(ctx context.Context, filter repository.BookListFilter) ([]model.BookWithStats, int, error) {
	filter.Page = clampPage(filter.Page)
	filter.PageSize = clampPageSize(filter.PageSize)
	filter.Sort = strings.ToLower(filter.Sort)
	if filter.Sort == "" {
		filter.Sort = "title"
	}
	books, total, err := s.books.List(ctx, filter)
	if err != nil {
		return nil, 0, InternalError()
	}
	return books, total, nil
}

func (s *BookService) Random(ctx context.Context, tag string) (model.BookWithStats, error) {
	book, err := s.books.Random(ctx, tag)
	if err != nil {
		if err == pgx.ErrNoRows {
			return model.BookWithStats{}, NotFoundError("no book found")
		}
		return model.BookWithStats{}, InternalError()
	}
	return *book, nil
}

func validateBook(book model.Book) []FieldError {
	details := []FieldError{}
	if strings.TrimSpace(book.Title) == "" {
		details = append(details, FieldError{Field: "title", Issue: "required"})
	}
	if strings.TrimSpace(book.Author) == "" {
		details = append(details, FieldError{Field: "author", Issue: "required"})
	}
	if book.ISBN != nil && strings.TrimSpace(*book.ISBN) == "" {
		details = append(details, FieldError{Field: "isbn", Issue: "cannot be empty"})
	}
	if strings.TrimSpace(book.Description) == "" {
		details = append(details, FieldError{Field: "description", Issue: "required"})
	}
	return details
}
