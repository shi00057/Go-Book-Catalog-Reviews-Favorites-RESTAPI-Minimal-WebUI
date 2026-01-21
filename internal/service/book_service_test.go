package service

import (
	"context"
	"testing"

	"bookhub/internal/model"
	"bookhub/internal/repository"
)

type fakeBookRepo struct{}

func (f *fakeBookRepo) Create(ctx context.Context, book model.Book) (model.Book, error) {
	return book, nil
}
func (f *fakeBookRepo) Update(ctx context.Context, id string, book model.Book) (model.Book, error) {
	return book, nil
}
func (f *fakeBookRepo) Delete(ctx context.Context, id string) error {
	return nil
}
func (f *fakeBookRepo) GetByID(ctx context.Context, id string) (*model.BookWithStats, error) {
	return nil, nil
}
func (f *fakeBookRepo) List(ctx context.Context, filter repository.BookListFilter) ([]model.BookWithStats, int, error) {
	return []model.BookWithStats{}, 0, nil
}
func (f *fakeBookRepo) Random(ctx context.Context, tag string) (*model.BookWithStats, error) {
	return nil, nil
}

func TestBookValidation(t *testing.T) {
	svc := NewBookService(&fakeBookRepo{})
	_, err := svc.Create(context.Background(), model.Book{})
	if err == nil {
		t.Fatalf("expected validation error")
	}
	appErr, ok := err.(*AppError)
	if !ok || appErr.Code != "VALIDATION_ERROR" {
		t.Fatalf("expected validation error, got %v", err)
	}
}
