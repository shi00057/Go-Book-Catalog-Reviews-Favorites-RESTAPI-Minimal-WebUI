package httpapi

import (
	"net/http"

	"bookhub/internal/middleware"
	"bookhub/internal/model"
	"github.com/go-chi/chi/v5"
)

type reviewRequest struct {
	Rating  int    `json:"rating"`
	Comment string `json:"comment"`
}

func (h *Handler) handleUpsertReview(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, unauthorizedError())
		return
	}
	bookID := chi.URLParam(r, "id")
	var req reviewRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, invalidJSONError())
		return
	}
	review, err := h.reviews.Upsert(r.Context(), userID, bookID, req.Rating, req.Comment)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, review)
}

func (h *Handler) handleListReviews(w http.ResponseWriter, r *http.Request) {
	bookID := chi.URLParam(r, "id")
	q := r.URL.Query()
	page := normalizePage(parseInt(q.Get("page"), 1))
	pageSize := normalizePageSize(parseInt(q.Get("pageSize"), 10))
	reviews, total, err := h.reviews.ListByBook(r.Context(), bookID, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	resp := listResponse[model.ReviewWithUser]{
		Items:    reviews,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) handleDeleteReview(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	role, _ := middleware.UserRoleFromContext(r.Context())
	reviewID := chi.URLParam(r, "id")
	if err := h.reviews.Delete(r.Context(), reviewID, userID, role); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
