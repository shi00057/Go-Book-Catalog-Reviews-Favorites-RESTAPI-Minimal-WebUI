package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bookhub/internal/config"
	httpapi "bookhub/internal/http"
	"bookhub/internal/middleware"
	"bookhub/internal/repository"
	"bookhub/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config error", slog.String("error", err.Error()))
		os.Exit(1)
	}

	ctx := context.Background()
	db, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("db connect error", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer db.Close()

	usersRepo := repository.NewUserRepository(db)
	booksRepo := repository.NewBookRepository(db)
	reviewsRepo := repository.NewReviewRepository(db)
	favoritesRepo := repository.NewFavoriteRepository(db)

	authService := service.NewAuthService(usersRepo, cfg.JWTSecret, cfg.JWTExpiresMin)
	bookService := service.NewBookService(booksRepo)
	reviewService := service.NewReviewService(reviewsRepo, booksRepo)
	favoriteService := service.NewFavoriteService(favoritesRepo, booksRepo)

	handler := httpapi.NewHandler(authService, bookService, reviewService, favoriteService, db.Ping, cfg.JWTSecret)
	router := handler.Router(middleware.Logger(logger))

	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("server started", slog.String("port", cfg.AppPort))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown error", slog.String("error", err.Error()))
	}
}
