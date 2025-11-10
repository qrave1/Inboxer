package handler

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/qrave1/Inboxer/internal/models"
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

// GetItem handles GET /http/items/{id} requests.
func (h *InboxHandler) GetItem(c echo.Context) error {
	// Item уже проверен middleware и находится в контексте
	item, ok := c.Get("item").(*models.InboxItem)
	if !ok {
		// Если item не в контексте, получаем его напрямую (fallback)
		id := c.Param("id")
		if id == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "id is required",
			})
		}

		var err error
		item, err = h.useCase.GetItem(c.Request().Context(), id)
		if err != nil {
			slog.Error("error getting item",
				slog.String("id", id),
				slog.String("error", err.Error()),
			)
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": "item not found",
			})
		}
	}

	return c.JSON(http.StatusOK, item)
}

// ListItems handles GET /http/items requests.
func (h *InboxHandler) ListItems(c echo.Context) error {
	// user_id уже извлечен middleware и находится в контексте
	userID, ok := c.Get("user_id").(int64)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "user_id not found in context",
		})
	}

	limitStr := c.QueryParam("limit")
	limit := 10
	if limitStr != "" {
		parsedLimit, err := strconv.Atoi(limitStr)
		if err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	items, err := h.useCase.ListItems(c.Request().Context(), userID, limit)
	if err != nil {
		slog.Error("error listing items",
			slog.Int64("user_id", userID),
			slog.String("error", err.Error()),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to list items",
		})
	}

	return c.JSON(http.StatusOK, items)
}

// UpdateCategoryRequest represents the request body for updating category.
type UpdateCategoryRequest struct {
	Category string `json:"category"`
}

// UpdateCategory handles PATCH /http/items/{id}/category requests.
func (h *InboxHandler) UpdateCategory(c echo.Context) error {
	var req UpdateCategoryRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
	}

	if req.Category == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "category cannot be empty",
		})
	}

	id := c.Param("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "id is required",
		})
	}

	item, err := h.useCase.UpdateCategory(c.Request().Context(), id, req.Category)
	if err != nil {
		slog.Error("error updating category",
			slog.String("id", id),
			slog.String("category", req.Category),
			slog.String("error", err.Error()),
		)
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "item not found or update failed",
		})
	}

	// Проверка прав доступа уже выполнена middleware, но для безопасности проверяем еще раз
	userID, ok := c.Get("user_id").(int64)
	if ok && item.UserID != userID {
		return c.JSON(http.StatusForbidden, map[string]string{
			"error": "access denied",
		})
	}

	return c.JSON(http.StatusOK, item)
}

// UpdateTextRequest represents the request body for updating text.
type UpdateTextRequest struct {
	Text string `json:"text"`
}

// UpdateText handles PATCH /http/items/{id} requests.
func (h *InboxHandler) UpdateText(c echo.Context) error {
	var req UpdateTextRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
	}

	if req.Text == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "text cannot be empty",
		})
	}

	id := c.Param("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "id is required",
		})
	}

	item, err := h.useCase.UpdateText(c.Request().Context(), id, req.Text)
	if err != nil {
		slog.Error("error updating text",
			slog.String("id", id),
			slog.String("error", err.Error()),
		)
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "item not found or update failed",
		})
	}

	// Проверка прав доступа уже выполнена middleware, но для безопасности проверяем еще раз
	userID, ok := c.Get("user_id").(int64)
	if ok && item.UserID != userID {
		return c.JSON(http.StatusForbidden, map[string]string{
			"error": "access denied",
		})
	}

	return c.JSON(http.StatusOK, item)
}

// UpdateStatusRequest represents the request body for updating status.
type UpdateStatusRequest struct {
	Status string `json:"status"`
}

// UpdateStatus handles PATCH /http/items/{id}/status requests.
func (h *InboxHandler) UpdateStatus(c echo.Context) error {
	var req UpdateStatusRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
	}

	if req.Status == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "status cannot be empty",
		})
	}

	id := c.Param("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "id is required",
		})
	}

	item, err := h.useCase.UpdateStatus(c.Request().Context(), id, req.Status)
	if err != nil {
		slog.Error("error updating status",
			slog.String("id", id),
			slog.String("status", req.Status),
			slog.String("error", err.Error()),
		)
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "item not found or update failed",
		})
	}

	// Проверка прав доступа уже выполнена middleware, но для безопасности проверяем еще раз
	userID, ok := c.Get("user_id").(int64)
	if ok && item.UserID != userID {
		return c.JSON(http.StatusForbidden, map[string]string{
			"error": "access denied",
		})
	}

	return c.JSON(http.StatusOK, item)
}

// DeleteItem handles DELETE /http/items/{id} requests.
func (h *InboxHandler) DeleteItem(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "id is required",
		})
	}

	// Проверка прав доступа уже выполнена middleware
	if err := h.useCase.DeleteItem(c.Request().Context(), id); err != nil {
		slog.Error("error deleting item",
			slog.String("id", id),
			slog.String("error", err.Error()),
		)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to delete item",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "item deleted successfully",
	})
}

// UpdateRemindAtRequest represents the request body for updating remind_at.
type UpdateRemindAtRequest struct {
	RemindAt time.Time `json:"remind_at"`
}

// UpdateRemindAt handles PATCH /http/items/{id}/remind_at requests.
func (h *InboxHandler) UpdateRemindAt(c echo.Context) error {
	var req UpdateRemindAtRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
	}

	id := c.Param("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "id is required",
		})
	}

	item, err := h.useCase.UpdateRemindAt(c.Request().Context(), id, req.RemindAt)
	if err != nil {
		slog.Error("error updating remind_at",
			slog.String("id", id),
			slog.String("error", err.Error()),
		)
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "item not found or update failed",
		})
	}

	// Проверка прав доступа уже выполнена middleware, но для безопасности проверяем еще раз
	userID, ok := c.Get("user_id").(int64)
	if ok && item.UserID != userID {
		return c.JSON(http.StatusForbidden, map[string]string{
			"error": "access denied",
		})
	}

	return c.JSON(http.StatusOK, item)
}

