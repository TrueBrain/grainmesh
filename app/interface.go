package app

import "github.com/TrueBrain/grainmesh/message"

// Interface is the interface that all applications must implement.
type Interface interface {
	// OnStart is called when an instance of the application is activated.
	//
	// This can be used to restore its state from storage.
	//
	// OnStart should return in a timely manner, and should not block on
	// external communication. As such, it is advised to not use this method
	// to create connections. Instead, do this on the first message needing
	// the connection.
	OnStart(ctx Context) error

	// OnMessage processes an incoming message.
	//
	// Either return a message (in case of a reply) or return nil.
	//
	// Messages are only accepted if they are registered using message.Register().
	// They are decoded/encoded to their Go-type automatically.
	OnMessage(ctx Context, msg message.Message) (message.Message, error)

	// OnStop is called when an instance of the application is stopped.
	//
	// This is called just before passivation of the instance. It can be
	// used to clean up any resources (like connections).
	//
	// Although OnStop() is almost always called on an instance, in rare
	// circumstances it might not be called. As such, it is not advised to
	// depend on OnStop() to store any state. Instead, update state on every
	// message.
	OnStop(ctx Context) error
}
