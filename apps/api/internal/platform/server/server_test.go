package server

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"
)

/**
 * TestServerRunAndGracefulShutdown verifies server startup, error handling, and graceful shutdown timeout.
 */
func TestServerRunAndGracefulShutdown(t *testing.T) {
	t.Parallel()
	srv := NewServer("127.0.0.1:0", http.NotFoundHandler())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := srv.Run(ctx); err != nil {
		t.Fatalf("expected clean shutdown error=nil, got %v", err)
	}
	if err := ignoreClosed(http.ErrServerClosed); err != nil {
		t.Fatalf("expected nil for ErrServerClosed, got %v", err)
	}
	boom := errors.New("listen failed")
	if !errors.Is(ignoreClosed(boom), boom) {
		t.Fatalf("expected non-close error to pass through")
	}
	badSrv := NewServer("127.0.0.1:99999", http.NotFoundHandler())
	if err := badSrv.Run(context.Background()); err == nil {
		t.Fatalf("expected listen error for invalid port")
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen temp port: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	started := make(chan struct{})
	release := make(chan struct{})
	defer close(release)
	busySrv := NewServer(addr, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		w.WriteHeader(http.StatusOK)
	}))
	busySrv.shutdownTimeout = 20 * time.Millisecond
	runCtx, cancelRun := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() { errCh <- busySrv.Run(runCtx) }()
	go func() {
		for i := 0; i < 20; i++ {
			resp, reqErr := http.Get("http://" + addr + "/")
			if reqErr == nil {
				_ = resp.Body.Close()
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
	<-started
	cancelRun()
	if err := <-errCh; !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded on shutdown timeout, got %v", err)
	}
}
