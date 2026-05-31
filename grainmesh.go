package grainmesh

import (
	"context"

	"github.com/go-logr/logr"

	"github.com/TrueBrain/grainmesh/internal"
	"github.com/TrueBrain/grainmesh/internal/message"
)

// System represents a grainmesh system.
type System struct {
	system *internal.System
}

// New creates a new grainmesh system.
func New(logger logr.Logger, opts ...Option) (System, error) {
	internalSystem, err := internal.New(logger, opts...)
	if err != nil {
		return System{}, err
	}
	return System{
		system: internalSystem,
	}, nil
}

// Start starts the grainmesh system.
func (s *System) Start(ctx context.Context) error {
	return s.system.Start(ctx)
}

// Shutdown shuts down the grainmesh system.
//
// Initially a graceful shutdown is attempted. If after
// timeouts (as configured by Options) the grainmesh system is not
// shut down, it will be forcefully shut down.
func (s *System) Shutdown(ctx context.Context) {
	s.system.Shutdown(ctx)
}

// Ask sends a message to an application instance and waits for a response.
func (s *System) Ask(ctx context.Context, appType string, instanceID string, request message.Message) (message.Message, error) {
	return s.system.Send(ctx, appType, instanceID, true, request)
}

// Tell sends a message to an application instance without waiting for a response.
func (s *System) Tell(ctx context.Context, appType string, instanceID string, request message.Message) error {
	_, err := s.system.Send(ctx, appType, instanceID, false, request)
	return err
}
