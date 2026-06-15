package auth

import (
	"encoding/json"
	"net/http"

	"go-crud-docker/internal/httpx"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_body", "invalid request body")
		return
	}

	response, err := h.service.Login(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "invalid_credentials", "email or password is incorrect")
		return
	}

	httpx.WriteSuccess(w, http.StatusOK, "login successful", response, nil)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := ClaimsFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "missing auth context")
		return
	}

	httpx.WriteSuccess(w, http.StatusOK, "authenticated user", User{
		ID:    claims.Subject,
		Email: claims.Email,
		Role:  claims.Role,
	}, nil)
}
