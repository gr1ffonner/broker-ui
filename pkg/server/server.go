package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"broker-ui/pkg/config"
)

// Server holds both HTTP and gRPC servers with their configurations
type Server struct {
	HTTP         *http.Server
	ServerConfig ServerConfig
}

// ServerConfig holds server-specific configuration
type ServerConfig struct {
	HTTPPort string
}

// NewServer creates a new server instance with both HTTP and gRPC servers
func NewServer(cfg *config.Config, httpHandler http.Handler) (*Server, error) {
	// Create HTTP server with metrics middleware
	httpServer := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.HTTPPort),
		Handler:      httpHandler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &Server{
		HTTP: httpServer,
		ServerConfig: ServerConfig{
			HTTPPort: cfg.Server.HTTPPort,
		},
	}, nil
}

// Start starts both HTTP and gRPC servers
func (s *Server) Start(ctx context.Context) error {
	// Start HTTP server
	go func() {
		slog.Info("Starting HTTP server", "port", s.ServerConfig.HTTPPort)
		if err := s.HTTP.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("HTTP server error", "error", err)
		}
	}()

	slog.Info("All servers started successfully")
	return nil
}

// Shutdown gracefully shuts down both servers
func (s *Server) Shutdown(ctx context.Context) error {
	slog.Info("Starting graceful shutdown")

	// Create shutdown context with timeout
	shutdownCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Shutdown HTTP server
	if err := s.HTTP.Shutdown(shutdownCtx); err != nil {
		slog.Error("HTTP server shutdown error", "error", err)
	}

	slog.Info("All servers shut down successfully")
	return nil
}
