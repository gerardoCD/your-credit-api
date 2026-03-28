package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/darient/credit-service/internal/domain"
	"github.com/darient/credit-service/internal/service"
)

// ClientHandler handles HTTP requests for client operations.
type ClientHandler struct {
	svc *service.ClientService
}

// NewClientHandler creates a new client handler.
func NewClientHandler(svc *service.ClientService) *ClientHandler {
	return &ClientHandler{svc: svc}
}

// Create handles POST /api/v1/clients.
func (h *ClientHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateClientRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON body", nil)
		return
	}

	client, err := req.ToEntity()
	if err != nil {
		respondDomainError(w, err)
		return
	}

	if err := h.svc.Create(r.Context(), client); err != nil {
		respondDomainError(w, err)
		return
	}

	respondSuccess(w, http.StatusCreated, client)
}

// List handles GET /api/v1/clients.
func (h *ClientHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)

	clients, total, err := h.svc.List(r.Context(), limit, offset)
	if err != nil {
		respondDomainError(w, err)
		return
	}

	respondList(w, clients, total, limit, offset)
}

// GetByID handles GET /api/v1/clients/{id}.
func (h *ClientHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid client ID", nil)
		return
	}

	client, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		respondDomainError(w, err)
		return
	}

	respondSuccess(w, http.StatusOK, client)
}

// Update handles PUT /api/v1/clients/{id}.
func (h *ClientHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid client ID", nil)
		return
	}

	var req UpdateClientRequest
	if err = json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON body", nil)
		return
	}

	bd, err := time.Parse("2006-01-02", req.BirthDate)
	if err != nil {
		respondError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "invalid birth_date format, expected YYYY-MM-DD", nil)
		return
	}

	client := &domain.Client{
		ID:        id,
		FullName:  req.FullName,
		Email:     req.Email,
		BirthDate: bd,
		Country:   req.Country,
	}

	if err := h.svc.Update(r.Context(), client); err != nil {
		respondDomainError(w, err)
		return
	}

	respondSuccess(w, http.StatusOK, client)
}

// Delete handles DELETE /api/v1/clients/{id}.
func (h *ClientHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid client ID", nil)
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		respondDomainError(w, err)
		return
	}

	respondSuccess(w, http.StatusNoContent, nil)
}
