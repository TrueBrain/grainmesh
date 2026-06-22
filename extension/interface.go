package extension

import (
	"github.com/go-logr/logr"
)

type Context interface {
	// AppType returns the application name.
	AppType() string

	// InstanceID returns the application instance ID.
	InstanceID() string

	// Logger returns the logger for the application instance.
	Logger() logr.Logger
}

// Extension allows applications to easily reuse premade functionality.
//
// An extension can either return a new instance of itself for every new application
// instance, or can return itself in case of a shared singleton.
//
// Each extension much be registered with WithExtension() on cluster startup.
//
// Applications that have a pointer to the Extension type will automatically get an
// instance assigned to it before OnStart() is called.
type Extension interface {
	// NewInstance is called every time a new App instance is started.
	//
	// The extension should create a new instance of itself (or return itself
	// if it is a shared extension). An application that uses this extension
	// will automatically get this instance assigned to it before OnStart() is called.
	//
	// The Context is initialized with information about the application
	// that is being started. Commonly, extensions use this information to
	// prefill the instance. This way the extension is ready to use from the
	// start, without further initialization.
	NewInstance(eCtx Context) (Extension, error)

	// Stop is called after the App Instance has stopped. It is safe to clean
	// up any resources here.
	Stop(eCtx Context) error
}
