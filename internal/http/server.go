// HTTP-слой веб-интерфейса
package http

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"exelpa-v2/internal/run"
)

const (
	staticDir       = "internal/http/static"
	shutdownTimeout = 8 * time.Second
)

// Server оборачивает http.Server с graceful shutdown
type Server struct {
	addr    string
	httpSrv *http.Server
}

// NewServer собирает сервер поверх готового App
func NewServer(app *run.App) *Server {
	return &Server{
		addr: app.ServerAddr,
		httpSrv: &http.Server{
			Addr:    app.ServerAddr,
			Handler: newRouter(app),
		},
	}
}

// Run блокирует выполнение до завершения работы сервера (graceful shutdown по SIGINT/SIGTERM)
func (s *Server) Run(ctx context.Context) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Printf("http: starting server on %s", s.addr)
		if err := s.httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		if err != nil {
			log.Printf("http: ListenAndServe error: %v", err)
		}
		return err
	case <-ctx.Done():
	}

	log.Printf("http: shutting down server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := s.httpSrv.Shutdown(shutdownCtx); err != nil {
		log.Printf("http: shutdown error: %v", err)
		return err
	}

	<-errCh
	log.Printf("http: server stopped")
	return nil
}
