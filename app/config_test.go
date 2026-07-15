package app_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh/app"
	"github.com/TrueBrain/grainmesh/message"
)

// registryAppDefault is only used to exercise app registration in these tests.
type registryAppDefault struct{}

// registryAppCustom is only used to exercise app registration with a custom name.
type registryAppCustom struct{}

func (registryAppDefault) OnStart(app.Context) error { return nil }
func (registryAppDefault) OnMessage(app.Context, message.Message) (message.Message, error) {
	return nil, nil
}
func (registryAppDefault) OnStop(app.Context) error { return nil }

func (registryAppCustom) OnStart(app.Context) error { return nil }
func (registryAppCustom) OnMessage(app.Context, message.Message) (message.Message, error) {
	return nil, nil
}
func (registryAppCustom) OnStop(app.Context) error { return nil }

func TestOf_defaultNameAndPassivation(t *testing.T) {
	t.Parallel()

	cfg := app.NewConfig[*registryAppDefault]()

	assert.Equal(t, reflect.TypeFor[registryAppDefault](), cfg.AppType)
	assert.Equal(t, "registryAppDefault", cfg.Name)
	assert.True(t, cfg.EnablePassivation, "passivation should be enabled by default")
}

func TestOf_withCustomName(t *testing.T) {
	t.Parallel()

	const customName = "my-custom-app"
	cfg := app.NewConfig[*registryAppCustom](app.WithName(customName))

	assert.Equal(t, reflect.TypeFor[registryAppCustom](), cfg.AppType)
	assert.Equal(t, customName, cfg.Name)
	assert.True(t, cfg.EnablePassivation)
}

func TestOf_withoutPassivation(t *testing.T) {
	t.Parallel()

	name := uniqueAppType(t, "no-passivation")
	cfg := app.NewConfig[*registryAppDefault](app.WithName(name), app.WithoutPassivation())

	assert.False(t, cfg.EnablePassivation)
}

func TestOf_sameNameDifferentTypes(t *testing.T) {
	t.Parallel()

	name := uniqueAppType(t, "overwrite")
	firstCfg := app.NewConfig[*registryAppDefault](app.WithName(name))
	secondCfg := app.NewConfig[*registryAppCustom](app.WithName(name))

	require.Equal(t, name, firstCfg.Name)
	require.Equal(t, name, secondCfg.Name)
	assert.Equal(t, reflect.TypeFor[registryAppCustom](), secondCfg.AppType)
}

func uniqueAppType(t *testing.T, label string) string {
	t.Helper()
	return "app_test_" + label + "_" + strings.ReplaceAll(t.Name(), "/", "_")
}
