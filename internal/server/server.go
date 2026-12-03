package server

import (
	"context"
	"net/http"
	"time"

	"github.com/edamasop/auth/internal/config"
)

type Server struct {
	server *http.Server
}

func New(cfg *config.Config, handler http.Handler) *Server {
	return &Server{server: &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}}
}

func (s *Server) Run() error {
	return s.server.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}
