package integration_test

import (
	"context"
	"os"
	"testing"

	"bookhub/internal/model"
	"bookhub/internal/repository"
	"bookhub/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestIntegrationFlow(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("db connect error: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(ctx, `TRUNCATE favorites, reviews, books, users RESTART IDENTITY`); err != nil {
		t.Fatalf("truncate error: %v", err)
	}

	usersRepo := repository.NewUserRepository(db)
	booksRepo := repository.NewBookRepository(db)
	reviewsRepo := repository.NewReviewRepository(db)
	favoritesRepo := repository.NewFavoriteRepository(db)

	authService := service.NewAuthService(usersRepo, "testsecret", 60)
	bookService := service.NewBookService(booksRepo)
	reviewService := service.NewReviewService(reviewsRepo, booksRepo)
	favoriteService := service.NewFavoriteService(favoritesRepo, booksRepo)

	_, user, err := authService.Register(ctx, "tester", "tester@example.com", "password1")
	if err != nil {
		t.Fatalf("register error: %v", err)
	}

	_, _, err = authService.Login(ctx, "tester@example.com", "password1")
	if err != nil {
		t.Fatalf("login error: %v", err)
	}

	book, err := bookService.Create(ctx, model.Book{
		Title:       "Test Book",
		Author:      "Author",
		Description: "A description",
		Tags:        []string{"test"},
	})
	if err != nil {
		t.Fatalf("create book error: %v", err)
	}

	_, err = reviewService.Upsert(ctx, user.ID, book.ID, 5, "Great!")
	if err != nil {
		t.Fatalf("upsert review error: %v", err)
	}

	reviews, total, err := reviewService.ListByBook(ctx, book.ID, 1, 10)
	if err != nil || total == 0 || len(reviews) == 0 {
		t.Fatalf("list reviews error: %v", err)
	}

	if err := favoriteService.Add(ctx, user.ID, book.ID); err != nil {
		t.Fatalf("add favorite error: %v", err)
	}

	favorites, total, err := favoriteService.List(ctx, user.ID, 1, 10)
	if err != nil || total == 0 || len(favorites) == 0 {
		t.Fatalf("list favorites error: %v", err)
	}
}
