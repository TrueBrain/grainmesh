package webserver

import (
	"context"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-logr/logr"

	"github.com/TrueBrain/grainmesh"
)

const (
	gracefulTimeout = 5 * time.Second
)

// Server forwards incoming requests to the right application node.
type Server struct {
	logger    logr.Logger
	system    *grainmesh.System
	server    *http.Server
	waitGroup sync.WaitGroup
}

// New creates a webserver.
func New(logger logr.Logger, system *grainmesh.System, bindAddress string, httpPort string) *Server {
	r := chi.NewRouter()

	server := &Server{
		logger: logger,
		system: system,
		server: &http.Server{
			Handler: r,
			Addr:    net.JoinHostPort(bindAddress, httpPort),
		},
	}

	r.Get("/", server.handleIndex)
	return server
}

func (s *Server) Start(ctx context.Context) error {
	s.waitGroup.Add(1)
	go func() {
		defer s.waitGroup.Done()

		// Forcefully close the server if the context is done.
		context.AfterFunc(ctx, func() {
			_ = s.server.Close()
		})

		s.logger.Info("webserver started", "address", s.server.Addr)

		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logger.Error(err, "HTTP server failed")
		}
	}()
	return nil
}

func (s *Server) Shutdown(ctx context.Context) {
	s.logger.Info("shutting down webserver ...")

	ctx, cancel := context.WithTimeout(ctx, gracefulTimeout)
	defer cancel()

	if err := s.server.Shutdown(ctx); err != nil {
		s.logger.Error(err, "failed to gracefully shutdown webserver; forcing the shutdown")
		_ = s.server.Close()
	}

	s.waitGroup.Wait()

	s.logger.Info("webserver stopped")
}
