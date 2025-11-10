package http

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/qrave1/Inboxer/internal/application/config"
	"github.com/qrave1/Inboxer/internal/ports/http/handler"
	"github.com/qrave1/Inboxer/internal/usecase"
)

// Router sets up HTTP routes and returns the Echo instance.
func Router(cfg *config.Config, useCase *usecase.InboxUseCase) *echo.Echo {
	e := echo.New()

	// Базовая конфигурация Echo
	e.HideBanner = true

	// Middleware
	e.Use(middleware.RequestID())
	e.Use(middleware.Recover())
	e.Use(middleware.Logger())
	e.Use(CORSMiddleware(cfg))

	// API routes
	apiGroup := e.Group("/http")
	{
		itemsGroup := apiGroup.Group("/items")
		{
			inboxHandler := handler.NewInboxHandler(useCase)

			// ListItems - требует только user_id
			itemsGroup.GET("", inboxHandler.ListItems, ExtractUserIDMiddleware())

			// Операции с конкретным item - требуют user_id и проверку прав доступа
			// Применяем middleware через группу для всех операций с :id
			itemOperationsGroup := itemsGroup.Group("/:id", ExtractUserIDMiddleware(), CheckItemOwnershipMiddleware(useCase))
			{
				itemOperationsGroup.GET("", inboxHandler.GetItem)
				itemOperationsGroup.PATCH("", inboxHandler.UpdateText)
				itemOperationsGroup.PATCH("/category", inboxHandler.UpdateCategory)
				itemOperationsGroup.PATCH("/status", inboxHandler.UpdateStatus)
				itemOperationsGroup.PATCH("/remind_at", inboxHandler.UpdateRemindAt)
				itemOperationsGroup.DELETE("", inboxHandler.DeleteItem)
			}
		}
	}

	return e
}
