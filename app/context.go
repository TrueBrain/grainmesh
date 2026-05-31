package app

import (
	"context"

	"github.com/go-logr/logr"

	"github.com/TrueBrain/grainmesh/message"
)

// Context provides access to utilities for the application.
type Context interface {
	// AppType returns the application type.
	AppType() string

	// InstanceID returns the application instance ID.
	InstanceID() string

	// Logger returns the logger for the application instance.
	Logger() logr.Logger

	// Ask sends a message to another application instance and waits for a response.
	Ask(appType string, instanceID string, msg message.Message) (message.Message, error)

	// Tell sends a message to another application instance without waiting for a response.
	Tell(appType string, instanceID string, msg message.Message) error

	// AskRaw sends a raw message to another application instance and waits for a response.
	//
	// For advanced use-cases only; use Ask() instead.
	AskRaw(appType string, instanceID string, payload []byte) ([]byte, error)

	// TellRaw sends a raw message to another application instance without waiting for a response.
	//
	// For advanced use-cases only; use Tell() instead.
	TellRaw(appType string, instanceID string, payload []byte) error

	// WithoutCancel returns a new context without a deadline.
	WithoutCancel() Context

	// context.Context is embedded for cancellation/deadlines, and any
	// globally registered values on the context.
	context.Context
}
