package webserver

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-logr/logr"

	"github.com/TrueBrain/grainmesh/internal/message"
)

const (
	// maxRequestBodySize bounds how much of a /tell or /ask request body is read
	// into memory, to protect the node against being OOM-killed by an oversized
	// payload from a peer.
	maxRequestBodySize = 10 * 1024 * 1024 // 10 MiB
)

type IsLocalFn func(ctx context.Context, appType string, instanceID string) bool
type DispatchFn func(ctx context.Context, appType string, instanceID string, waitForResponse bool, request message.Message) (response message.Message, err error)

type Server struct {
	logger     logr.Logger
	address    string
	isLocalFn  IsLocalFn
	dispatchFn DispatchFn

	httpServer *http.Server
	waitGroup  sync.WaitGroup
}

func New(logger logr.Logger, webServerAddress string, webServerPort string, isLocalFn IsLocalFn, dispatchFn DispatchFn) *Server {
	r := chi.NewRouter()

	server := &Server{
		logger:     logger,
		address:    net.JoinHostPort(webServerAddress, webServerPort),
		isLocalFn:  isLocalFn,
		dispatchFn: dispatchFn,

		httpServer: &http.Server{
			Handler:           r,
			ReadHeaderTimeout: 10 * time.Second,
		},
	}

	r.Post("/tell/{appType}/{instanceID}", server.handleTell)
	r.Post("/ask/{appType}/{instanceID}", server.handleAsk)
	return server
}

func (s *Server) Start(ctx context.Context) error {
	listener, err := net.Listen("tcp", s.address)
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}
	s.httpServer.Addr = listener.Addr().String()

	baseCtx := context.WithoutCancel(ctx)
	s.httpServer.BaseContext = func(net.Listener) context.Context {
		// Inherit the parent context, to give application instances access to any
		// value on the context.
		return baseCtx
	}

	s.waitGroup.Go(func() {

		// Forcefully close the server if the context is done.
		context.AfterFunc(ctx, func() {
			_ = s.httpServer.Close()
		})

		s.logger.Info("node webserver started", "address", s.httpServer.Addr)

		if err := s.httpServer.Serve(listener); err != nil && err != http.ErrServerClosed {
			s.logger.Error(err, "node webserver failed")
		}
	})

	return nil
}

func (s *Server) Shutdown(ctx context.Context) {
	// Only if all instances are gone, shut down the HTTP server.
	// This gives other nodes time to detect the change in network topology,
	// and start redirecting traffic to other nodes.
	if err := s.httpServer.Shutdown(ctx); err != nil {
		s.logger.Error(err, "failed to gracefully shutdown node webserver; forcing the shutdown")
		_ = s.httpServer.Close()
	}
	s.waitGroup.Wait()
}

// Port returns the port the webserver is listening on.
func (s *Server) Port() string {
	_, port, _ := net.SplitHostPort(s.httpServer.Addr)
	return port
}
