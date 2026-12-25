// Package server runs the HTTP server with graceful shutdown.
package server

import (
	"context"
	"errors"
	"net/http"
	"time"
)

const SHUTDOWN_TIMEOUT = 10 * time.Second

/**
 * Server wraps http.Server with graceful shutdown on context cancellation.
 */
type Server struct {
	httpServer      *http.Server
	shutdownTimeout time.Duration
}

/**
 * ignoreClosed treats http.ErrServerClosed as a clean shutdown rather than a failure.
 */
func ignoreClosed(err error) error {
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

/**
 * NewServer builds a server with bounded header read time.
 */
func NewServer(addr string, handler http.Handler) *Server {
	return &Server{
		httpServer: &http.Server{
			Addr:              addr,
			Handler:           handler,
			ReadHeaderTimeout: 5 * time.Second,
		},
		shutdownTimeout: SHUTDOWN_TIMEOUT,
	}
}

/**
 * Run serves until the context is cancelled, then drains active requests.
 */
func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		errCh <- s.httpServer.ListenAndServe()
	}()
	select {
	case err := <-errCh:
		return ignoreClosed(err)
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
		defer cancel()
		if err := s.httpServer.Shutdown(shutdownCtx); err != nil {
			return err
		}
		return ignoreClosed(<-errCh)
	}
}
