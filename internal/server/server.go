package server

import (
	"context"
	httpapi "eth_offchain_lab/internal/http"
	service "eth_offchain_lab/internal/service/event"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

type Server struct {
	httpSrv *http.Server
	router  *chi.Mux
	svc     service.EventService
}

func New(svc service.EventService, addr string) *Server {
	router := chi.NewRouter()

	h := httpapi.NewEventHandler(svc)
	httpapi.RegisterEventRoutes(router, h)

	s := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	return &Server{
		httpSrv: s,
		router:  router,
		svc:     svc,
	}
}

func (s *Server) Start() error {
	log.Printf("Starting http server on %s", s.httpSrv.Addr)
	return s.httpSrv.ListenAndServe()
}

func (s *Server) StartAsync() {
	go func() {
		if err := s.Start(); err != nil && err != http.ErrServerClosed {
			log.Fatal("http server failed: %v", err)
		}
	}()
}

func (s *Server) Shutdown(ctx context.Context) error {
	log.Printf("Shutting down http server...")
	return s.httpSrv.Shutdown(ctx)
}
