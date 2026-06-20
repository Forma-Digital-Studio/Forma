package server

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

type HTTPServer struct {
	router chi.Router
}

func NewHTTPServer(router chi.Router) *HTTPServer {
	return &HTTPServer{
		router: router,
	}
}

func (h *HTTPServer) Run(ctx context.Context) error {
	log.Println("server starting")

	server := &http.Server{
		Addr:    ":8080",
		Handler: h.router,
	}

	ch := make(chan error, 1)

	go func() {
		defer close(ch)

		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			ch <- err
		}
	}()

	log.Println("server started")

	select {
	case err := <-ch:
		if err != nil {
			return fmt.Errorf("failed to start server: %w", err)
		}
	case <-ctx.Done():
		log.Println("server stopping")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return fmt.Errorf("failed to stop server: %w", err)
		}
	}

	log.Println("server stopped")

	return nil
}
