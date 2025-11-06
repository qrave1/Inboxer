package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/qrave1/Inboxer/internal/usecase"
)

// InboxHandler handles HTTP requests for inbox items.
type InboxHandler struct {
	useCase *usecase.InboxUseCase
}

// NewInboxHandler creates a new InboxHandler instance.
func NewInboxHandler(useCase *usecase.InboxUseCase) *InboxHandler {
	return &InboxHandler{
		useCase: useCase,
	}
}

// GetItem handles GET /api/items/{id} requests.
func (h *InboxHandler) GetItem(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "id is required")
		return
	}

	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr == "" {
		h.writeError(w, http.StatusBadRequest, "user_id query parameter is required")
		return
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid user_id format")
		return
	}

	item, err := h.useCase.GetItem(r.Context(), id)
	if err != nil {
		slog.Error("error getting item",
			slog.String("id", id),
			slog.String("error", err.Error()),
		)
		h.writeError(w, http.StatusNotFound, "item not found")
		return
	}

	// Проверяем, что запись принадлежит пользователю
	if item.UserID != userID {
		h.writeError(w, http.StatusForbidden, "access denied")
		return
	}

	h.writeJSON(w, http.StatusOK, item)
}

// ListItems handles GET /api/items requests.
func (h *InboxHandler) ListItems(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr == "" {
		h.writeError(w, http.StatusBadRequest, "user_id query parameter is required")
		return
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid user_id format")
		return
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 10
	if limitStr != "" {
		parsedLimit, err := strconv.Atoi(limitStr)
		if err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	items, err := h.useCase.ListItems(r.Context(), userID, limit)
	if err != nil {
		slog.Error("error listing items",
			slog.Int64("user_id", userID),
			slog.String("error", err.Error()),
		)
		h.writeError(w, http.StatusInternalServerError, "failed to list items")
		return
	}

	h.writeJSON(w, http.StatusOK, items)
}

// UpdateCategoryRequest represents the request body for updating category.
type UpdateCategoryRequest struct {
	Category string `json:"category"`
}

// UpdateCategory handles PATCH /api/items/{id}/category requests.
func (h *InboxHandler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "id is required")
		return
	}

	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr == "" {
		h.writeError(w, http.StatusBadRequest, "user_id query parameter is required")
		return
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid user_id format")
		return
	}

	var req UpdateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	item, err := h.useCase.UpdateCategory(r.Context(), id, req.Category)
	if err != nil {
		slog.Error("error updating category",
			slog.String("id", id),
			slog.String("category", req.Category),
			slog.String("error", err.Error()),
		)
		h.writeError(w, http.StatusNotFound, "item not found or update failed")
		return
	}

	// Проверяем, что запись принадлежит пользователю
	if item.UserID != userID {
		h.writeError(w, http.StatusForbidden, "access denied")
		return
	}

	h.writeJSON(w, http.StatusOK, item)
}

// writeJSON writes a JSON response.
func (h *InboxHandler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("error encoding JSON response",
			slog.String("error", err.Error()),
		)
	}
}

// ErrorResponse represents an error response.
type ErrorResponse struct {
	Error string `json:"error"`
}

// writeError writes an error response.
func (h *InboxHandler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, ErrorResponse{Error: message})
}

