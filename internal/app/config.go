package app

import (
	"reflect"

	"github.com/TrueBrain/grainmesh/internal/extension"
)

type Config struct {
	AppType           reflect.Type
	Name              string
	EnablePassivation bool
	ExtensionFields   []extension.ExtensionField
}

type Option func(*Config)

// NewConfig builds an application config from its type and options.
func NewConfig(appType reflect.Type, opts ...Option) *Config {
	config := &Config{
		AppType:           appType,
		Name:              appType.Name(),
		EnablePassivation: true,
		ExtensionFields:   extension.DiscoverExtensionFields(appType),
	}
	for _, opt := range opts {
		opt(config)
	}
	return config
}
