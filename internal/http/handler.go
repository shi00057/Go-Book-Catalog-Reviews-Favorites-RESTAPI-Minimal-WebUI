package httpapi

import (
	"context"
	"net/http"

	"bookhub/internal/middleware"
	"bookhub/internal/service"
	"github.com/go-chi/chi/v5"
)

type ReadyFunc func(ctx context.Context) error

type Handler struct {
	auth      *service.AuthService
	books     *service.BookService
	reviews   *service.ReviewService
	favorites *service.FavoriteService
	ready     ReadyFunc
	jwtSecret string
}

func NewHandler(auth *service.AuthService, books *service.BookService, reviews *service.ReviewService, favorites *service.FavoriteService, ready ReadyFunc, jwtSecret string) *Handler {
	return &Handler{
		auth:      auth,
		books:     books,
		reviews:   reviews,
		favorites: favorites,
		ready:     ready,
		jwtSecret: jwtSecret,
	}
}

func (h *Handler) Router(loggerMiddleware func(http.Handler) http.Handler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	if loggerMiddleware != nil {
		r.Use(loggerMiddleware)
	}

	r.Get("/health", h.handleHealth)
	r.Get("/ready", h.handleReady)

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/register", h.handleRegister)
		r.Post("/auth/login", h.handleLogin)

		r.Get("/books", h.handleListBooks)
		r.Get("/books/random", h.handleRandomBook)
		r.Get("/books/{id}", h.handleGetBook)
		r.Get("/books/{id}/reviews", h.handleListReviews)

		r.Group(func(r chi.Router) {
			r.Use(middleware.Auth(h.jwtSecret))
			r.Get("/me", h.handleMe)
			r.Post("/books/{id}/reviews", h.handleUpsertReview)
			r.Delete("/reviews/{id}", h.handleDeleteReview)
			r.Post("/books/{id}/favorite", h.handleAddFavorite)
			r.Delete("/books/{id}/favorite", h.handleRemoveFavorite)
			r.Get("/me/favorites", h.handleListFavorites)
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.Auth(h.jwtSecret))
			r.Use(middleware.AdminOnly)
			r.Post("/books", h.handleCreateBook)
			r.Put("/books/{id}", h.handleUpdateBook)
			r.Delete("/books/{id}", h.handleDeleteBook)
		})
	})

	return r
}
