package app_test

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh/extension"
	internalapp "github.com/TrueBrain/grainmesh/internal/app"
)

type configTestExtension struct{}

func (configTestExtension) NewInstance(extension.Context) (extension.Extension, error) {
	return configTestExtension{}, nil
}

func (configTestExtension) Stop(extension.Context) error {
	return nil
}

var _ extension.Extension = (*configTestExtension)(nil)

type configTestApp struct {
	Ext *configTestExtension
}

type configTestAppNoExtensions struct{}

func TestNewConfig_defaults(t *testing.T) {
	t.Parallel()

	appType := reflect.TypeFor[configTestAppNoExtensions]()
	config := internalapp.NewConfig(appType)

	assert.Equal(t, appType, config.AppType)
	assert.Equal(t, "configTestAppNoExtensions", config.Name)
	assert.True(t, config.EnablePassivation)
	assert.Empty(t, config.ExtensionFields)
}

func TestNewConfig_discoversExtensionFields(t *testing.T) {
	t.Parallel()

	appType := reflect.TypeFor[configTestApp]()
	config := internalapp.NewConfig(appType)

	require.Len(t, config.ExtensionFields, 1)
	assert.Equal(t, []int{0}, config.ExtensionFields[0].Index)
	assert.Equal(t, reflect.TypeFor[*configTestExtension](), config.ExtensionFields[0].Type)
}

func TestNewConfig_appliesOptions(t *testing.T) {
	t.Parallel()

	appType := reflect.TypeFor[configTestAppNoExtensions]()
	config := internalapp.NewConfig(appType,
		func(c *internalapp.Config) { c.Name = "custom-name" },
		func(c *internalapp.Config) { c.EnablePassivation = false },
	)

	assert.Equal(t, "custom-name", config.Name)
	assert.False(t, config.EnablePassivation)
}

func TestNewConfig_optionsAppliedInOrder(t *testing.T) {
	t.Parallel()

	appType := reflect.TypeFor[configTestAppNoExtensions]()
	config := internalapp.NewConfig(appType,
		func(c *internalapp.Config) { c.Name = "first" },
		func(c *internalapp.Config) { c.Name = "second" },
	)

	assert.Equal(t, "second", config.Name)
}
