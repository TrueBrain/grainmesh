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

// Extension is an extension of which a new instance is created for each instance
// of the application.
//
// Applications that have a pointer to the Extension will automatically get a
// new instance assigned to it before OnStart() is called.
type Extension interface {
	// NexContext is called every time a new App instance is started.
	//
	// The extension should create a new instance of itself. An application
	// that uses this extension will automatically get this instance assigned
	// to it before OnStart() is called.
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

// GlobalExtension is an extension of which a single instance is shared between
// all instance of the application.
//
// The singleton needs to be instantiated during the creation of the system
// with WithGlobalExtension().
//
// Applications that have a pointer to the GlobalExtension will automatically
// get the singleton assigned to it before OnStart() is called.
type GlobalExtension interface {
	IsGlobalExtension()
}
