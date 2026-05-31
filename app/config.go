package app

import (
	"reflect"

	internalapp "github.com/TrueBrain/grainmesh/internal/app"
)

// Config is the resolved configuration for an application.
type Config = internalapp.Config

// NewConfig returns the configuration for an application.
func NewConfig[T Interface](opts ...Option) *Config {
	var zero T
	return internalapp.NewConfig(reflect.TypeOf(zero).Elem(), opts...)
}
