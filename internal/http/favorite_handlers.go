package httpapi

import (
	"net/http"

	"bookhub/internal/middleware"
	"bookhub/internal/model"
	"github.com/go-chi/chi/v5"
)

func (h *Handler) handleAddFavorite(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, unauthorizedError())
		return
	}
	bookID := chi.URLParam(r, "id")
	if err := h.favorites.Add(r.Context(), userID, bookID); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleRemoveFavorite(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, unauthorizedError())
		return
	}
	bookID := chi.URLParam(r, "id")
	if err := h.favorites.Remove(r.Context(), userID, bookID); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleListFavorites(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, unauthorizedError())
		return
	}
	q := r.URL.Query()
	page := normalizePage(parseInt(q.Get("page"), 1))
	pageSize := normalizePageSize(parseInt(q.Get("pageSize"), 10))
	books, total, err := h.favorites.List(r.Context(), userID, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	resp := listResponse[model.BookWithStats]{
		Items:    books,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}
	writeJSON(w, http.StatusOK, resp)
}
