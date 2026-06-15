package book

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"

	"go-crud-docker/internal/httpx"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateBookRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_body", "invalid request body")
		return
	}

	book, err := h.service.Create(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	httpx.WriteSuccess(w, http.StatusCreated, "book created", book, nil)
}

func (h *Handler) FindAll(w http.ResponseWriter, r *http.Request) {
	params := ListBooksParams{
		Page:      parseInt(r.URL.Query().Get("page"), 1),
		PageSize:  parseInt(r.URL.Query().Get("page_size"), 10),
		Search:    r.URL.Query().Get("search"),
		Author:    r.URL.Query().Get("author"),
		SortBy:    r.URL.Query().Get("sort_by"),
		SortOrder: r.URL.Query().Get("sort_order"),
	}

	books, err := h.service.FindAll(r.Context(), params)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to fetch books")
		return
	}

	httpx.WriteSuccess(w, http.StatusOK, "books fetched", books.Items, books.Meta)
}

func (h *Handler) FindByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_id", "invalid book id")
		return
	}

	book, err := h.service.FindByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "book not found")
			return
		}

		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to fetch book")
		return
	}

	httpx.WriteSuccess(w, http.StatusOK, "book fetched", book, nil)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_id", "invalid book id")
		return
	}

	var req UpdateBookRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_body", "invalid request body")
		return
	}

	book, err := h.service.Update(r.Context(), id, req)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "book not found")
			return
		}

		if isValidationError(err) {
			httpx.WriteError(w, http.StatusBadRequest, "validation_error", err.Error())
			return
		}

		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to update book")
		return
	}

	httpx.WriteSuccess(w, http.StatusOK, "book updated", book, nil)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_id", "invalid book id")
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found", "book not found")
		return
	}

	httpx.WriteSuccess(w, http.StatusOK, "book deleted", map[string]string{
		"message": "book deleted successfully",
	}, nil)
}

func parseInt(value string, fallback int) int {
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func isValidationError(err error) bool {
	switch err.Error() {
	case "title is required", "author is required", "year must be greater than 0":
		return true
	default:
		return false
	}
}
