package http

import (
	"github.com/go-chi/chi/v5"
)

func RegisterEventRoutes(r chi.Router, handle *EventHandle) {
	r.Route("/v1/events", func(rr chi.Router) {
		rr.Get("/", handle.ListEvents)
		rr.Get("/{id}", handle.GetEvent)
		rr.Post("/", handle.CreateEvent)
		rr.Post("/mark-removed", handle.MarkRemoved)
	})
}
