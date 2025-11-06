package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/qrave1/Inboxer/internal/application/config"
	"github.com/qrave1/Inboxer/internal/ports/api/handler"
	"github.com/qrave1/Inboxer/internal/usecase"
)

// Router sets up HTTP routes and returns the router.
func Router(cfg *config.Config, useCase *usecase.InboxUseCase) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(CORS(cfg))

	inboxHandler := handler.NewInboxHandler(useCase)

	r.Route("/api", func(r chi.Router) {
		r.Route("/items", func(r chi.Router) {
			r.Get("/", inboxHandler.ListItems)
			r.Get("/{id}", inboxHandler.GetItem)
			r.Patch("/{id}/category", inboxHandler.UpdateCategory)
		})
	})

	return r
}
