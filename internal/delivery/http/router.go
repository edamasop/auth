package http

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/edamasop/auth/auth"
	"github.com/edamasop/observability/tracing"
)

type Probes struct {
	DB interface {
		Ping(ctx context.Context) error
	}
	Started time.Time
	Users   func(ctx context.Context) (int64, error)
}

func NewRouter(handler *AuthHandler, manager *auth.Manager, probes Probes) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /v1/auth/register", handler.Register)
	mux.HandleFunc("POST /v1/auth/login", handler.Login)
	mux.Handle("GET /v1/auth/me", manager.Middleware(nil, http.HandlerFunc(handler.Me)))

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"service":        "auth-service",
			"status":         "ok",
			"uptime_seconds": time.Since(probes.Started).Seconds(),
		})
	})
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		if probes.DB != nil {
			ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
			defer cancel()
			if err := probes.DB.Ping(ctx); err != nil {
				writeError(w, http.StatusServiceUnavailable, "database is not ready")
				return
			}
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = fmt.Fprintf(w, "# HELP auth_service_up Always 1 while the process is running.\n")
		_, _ = fmt.Fprintf(w, "# TYPE auth_service_up gauge\n")
		_, _ = fmt.Fprintf(w, "auth_service_up 1\n")
	})

	return tracing.HTTPMiddleware("auth-service", mux)
}
