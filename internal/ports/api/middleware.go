package api

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/qrave1/Inboxer/internal/usecase"
)

const (
	// UserIDKey is the key used to store user ID in Echo context.
	UserIDKey = "user_id"
)

// ExtractUserIDMiddleware извлекает user_id из query параметра или header и сохраняет в контексте.
func ExtractUserIDMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Сначала пробуем получить из query параметра
			userIDStr := c.QueryParam("user_id")
			
			// Если нет в query, пробуем из header
			if userIDStr == "" {
				userIDStr = c.Request().Header.Get("X-User-ID")
			}

			if userIDStr == "" {
				return c.JSON(http.StatusBadRequest, map[string]string{
					"error": "user_id is required (query parameter or X-User-ID header)",
				})
			}

			userID, err := strconv.ParseInt(userIDStr, 10, 64)
			if err != nil {
				return c.JSON(http.StatusBadRequest, map[string]string{
					"error": "invalid user_id format",
				})
			}

			if userID <= 0 {
				return c.JSON(http.StatusBadRequest, map[string]string{
					"error": "user_id must be greater than zero",
				})
			}

			// Сохраняем user_id в контексте
			c.Set(UserIDKey, userID)

			return next(c)
		}
	}
}

// CheckItemOwnershipMiddleware проверяет, что item принадлежит пользователю из контекста.
func CheckItemOwnershipMiddleware(useCase *usecase.InboxUseCase) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Получаем user_id из контекста
			userID, ok := c.Get(UserIDKey).(int64)
			if !ok {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "user_id not found in context",
				})
			}

			// Получаем id из параметров пути
			id := c.Param("id")
			if id == "" {
				return c.JSON(http.StatusBadRequest, map[string]string{
					"error": "id is required",
				})
			}

			// Получаем item из базы данных
			item, err := useCase.GetItem(c.Request().Context(), id)
			if err != nil {
				slog.Error("error getting item for ownership check",
					slog.String("id", id),
					slog.String("error", err.Error()),
				)
				return c.JSON(http.StatusNotFound, map[string]string{
					"error": "item not found",
				})
			}

			// Проверяем, что запись принадлежит пользователю
			if item.UserID != userID {
				slog.Warn("access denied: item does not belong to user",
					slog.String("item_id", id),
					slog.Int64("item_user_id", item.UserID),
					slog.Int64("request_user_id", userID),
				)
				return c.JSON(http.StatusForbidden, map[string]string{
					"error": "access denied: item does not belong to you",
				})
			}

			// Сохраняем item в контексте для использования в handler
			c.Set("item", item)

			return next(c)
		}
	}
}


