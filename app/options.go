package app

import (
	"github.com/TrueBrain/grainmesh/internal/app"
)

// Option represents an option for an application.
type Option = app.Option

// WithName sets the application name.
// (default: <name of Go struct>)
//
// Only use this in advanced cases. The default detection
// should be sufficient for all regular cases.
func WithName(name string) Option {
	return func(c *app.Config) {
		c.Name = name
	}
}

// WithoutPassivation disables passivation for this application.
//
// Be careful; it means every instance of this application will
// not be terminated automatically.
func WithoutPassivation() Option {
	return func(c *app.Config) {
		c.EnablePassivation = false
	}
}
