package httpapi

import (
	"net/http"
	"strconv"

	"bookhub/internal/model"
	"bookhub/internal/repository"
	"github.com/go-chi/chi/v5"
)

type bookRequest struct {
	Title       string   `json:"title"`
	Author      string   `json:"author"`
	ISBN        *string  `json:"isbn"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
}

type listResponse[T any] struct {
	Items    []T `json:"items"`
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int `json:"total"`
}

func (h *Handler) handleCreateBook(w http.ResponseWriter, r *http.Request) {
	var req bookRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, invalidJSONError())
		return
	}
	book := model.Book{
		Title:       req.Title,
		Author:      req.Author,
		ISBN:        req.ISBN,
		Description: req.Description,
		Tags:        req.Tags,
	}
	created, err := h.books.Create(r.Context(), book)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) handleUpdateBook(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req bookRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, invalidJSONError())
		return
	}
	book := model.Book{
		Title:       req.Title,
		Author:      req.Author,
		ISBN:        req.ISBN,
		Description: req.Description,
		Tags:        req.Tags,
	}
	updated, err := h.books.Update(r.Context(), id, book)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) handleDeleteBook(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.books.Delete(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleGetBook(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	book, err := h.books.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, book)
}

func (h *Handler) handleListBooks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := repository.BookListFilter{
		Query:    q.Get("q"),
		Tag:      q.Get("tag"),
		Page:     normalizePage(parseInt(q.Get("page"), 1)),
		PageSize: normalizePageSize(parseInt(q.Get("pageSize"), 10)),
		Sort:     q.Get("sort"),
	}
	books, total, err := h.books.List(r.Context(), filter)
	if err != nil {
		writeError(w, err)
		return
	}
	resp := listResponse[model.BookWithStats]{
		Items:    books,
		Page:     filter.Page,
		PageSize: filter.PageSize,
		Total:    total,
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) handleRandomBook(w http.ResponseWriter, r *http.Request) {
	tag := r.URL.Query().Get("tag")
	book, err := h.books.Random(r.Context(), tag)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, book)
}

func parseInt(val string, def int) int {
	if val == "" {
		return def
	}
	if i, err := strconv.Atoi(val); err == nil {
		return i
	}
	return def
}
