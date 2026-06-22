package extension_test

import (
	"reflect"
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh/extension"
	extensioninternal "github.com/TrueBrain/grainmesh/internal/extension"
)

func TestExtensions_lifecycle(t *testing.T) {
	t.Parallel()

	singleton := &testGlobalExtension{Marker: "cluster-singleton"}
	globalType := reflect.TypeOf(singleton)

	tests := []struct {
		name           string
		appType        reflect.Type
		fieldCount     int
		eCtx           testContext
		extensions     map[reflect.Type]extension.Extension
		assertInjected func(t *testing.T, appValue reflect.Value)
		assertStopped  func(t *testing.T, appValue reflect.Value)
	}{
		{
			name:       "single instance extension",
			appType:    reflect.TypeOf(appWithExtension{}),
			fieldCount: 1,
			eCtx: testContext{
				appType:    "orders",
				instanceID: "order-1",
				logger:     logr.Discard(),
			},
			extensions: map[reflect.Type]extension.Extension{
				reflect.TypeOf((*testExtension)(nil)): &testExtension{},
			},
			assertInjected: func(t *testing.T, appValue reflect.Value) {
				app := appValue.Interface().(*appWithExtension)
				require.NotNil(t, app.MyExtension)
				assert.Equal(t, "created", app.MyExtension.Marker)
				assert.Equal(t, "orders", app.MyExtension.AppType)
				assert.Equal(t, "order-1", app.MyExtension.InstanceID)
			},
			assertStopped: func(t *testing.T, appValue reflect.Value) {
				ext := appValue.Interface().(*appWithExtension).MyExtension
				assert.Equal(t, 1, ext.stopCount())
				assert.Equal(t, "orders", ext.stops[0].AppType)
				assert.Equal(t, "order-1", ext.stops[0].InstanceID)
			},
		},
		{
			name:       "multiple instance extensions",
			appType:    reflect.TypeOf(appWithMultipleExtensions{}),
			fieldCount: 2,
			eCtx:       testContext{logger: logr.Discard()},
			extensions: map[reflect.Type]extension.Extension{
				reflect.TypeOf((*testExtension)(nil)):  &testExtension{},
				reflect.TypeOf((*otherExtension)(nil)): &otherExtension{},
			},
			assertInjected: func(t *testing.T, appValue reflect.Value) {
				app := appValue.Interface().(*appWithMultipleExtensions)
				require.NotNil(t, app.First)
				require.NotNil(t, app.Second)
				assert.Equal(t, "created", app.First.Marker)
				assert.Equal(t, "other", app.Second.Marker)
			},
			assertStopped: func(t *testing.T, appValue reflect.Value) {
				app := appValue.Interface().(*appWithMultipleExtensions)
				assert.Equal(t, 1, app.First.stopCount())
				assert.True(t, app.Second.stopped)
			},
		},
		{
			name:       "global extension",
			appType:    reflect.TypeOf(appWithGlobalExtension{}),
			fieldCount: 1,
			eCtx:       testContext{logger: logr.Discard()},
			extensions: map[reflect.Type]extension.Extension{
				globalType: singleton,
			},
			assertInjected: func(t *testing.T, appValue reflect.Value) {
				app := appValue.Interface().(*appWithGlobalExtension)
				require.NotNil(t, app.MyGlobal)
				assert.Same(t, singleton, app.MyGlobal)
				assert.Equal(t, "cluster-singleton", app.MyGlobal.Marker)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fields := extensioninternal.DiscoverExtensionFields(tt.appType)
			require.Len(t, fields, tt.fieldCount)

			appValue := reflect.New(tt.appType)
			require.NoError(t, extensioninternal.InjectExtensions(
				tt.eCtx,
				appValue.Elem(),
				fields,
				tt.extensions,
			))
			if tt.assertInjected != nil {
				tt.assertInjected(t, appValue)
			}

			require.NoError(t, extensioninternal.StopExtensions(
				tt.eCtx,
				appValue.Elem(),
				fields,
				tt.extensions,
			))
			if tt.assertStopped != nil {
				tt.assertStopped(t, appValue)
			}
		})
	}

	t.Run("empty fields", func(t *testing.T) {
		t.Parallel()

		appValue := reflect.New(reflect.TypeOf(appWithoutExtension{}))
		eCtx := testContext{logger: logr.Discard()}

		require.NoError(t, extensioninternal.InjectExtensions(eCtx, appValue.Elem(), nil, nil))
		require.NoError(t, extensioninternal.StopExtensions(eCtx, appValue.Elem(), nil, nil))
	})
}

func TestExtensions_errors(t *testing.T) {
	t.Parallel()

	t.Run("missing global registration", func(t *testing.T) {
		t.Parallel()

		fields := extensioninternal.DiscoverExtensionFields(reflect.TypeOf(appWithGlobalExtension{}))
		appValue := reflect.New(reflect.TypeOf(appWithGlobalExtension{}))

		err := extensioninternal.InjectExtensions(
			testContext{logger: logr.Discard()},
			appValue.Elem(),
			fields,
			nil,
		)
		require.ErrorIs(t, err, extensioninternal.ErrMissingExtension)
	})

	t.Run("propagates NewInstance error", func(t *testing.T) {
		t.Parallel()

		fields := []extensioninternal.ExtensionField{
			{
				Index: []int{0},
				Type:  reflect.TypeOf((*failingExtension)(nil)),
			},
		}

		appValue := reflect.New(reflect.TypeOf(struct {
			Ext *failingExtension
		}{}))

		err := extensioninternal.InjectExtensions(
			testContext{logger: logr.Discard()},
			appValue.Elem(),
			fields,
			map[reflect.Type]extension.Extension{
				reflect.TypeOf((*failingExtension)(nil)): &failingExtension{},
			},
		)
		require.ErrorIs(t, err, errTestNewInstance)
	})

	t.Run("propagates Stop error", func(t *testing.T) {
		t.Parallel()

		fields := []extensioninternal.ExtensionField{
			{
				Index: []int{0},
				Type:  reflect.TypeOf((*failingStopExtension)(nil)),
			},
		}

		appValue := reflect.New(reflect.TypeOf(struct {
			Ext *failingStopExtension
		}{}))
		appValue.Elem().Field(0).Set(reflect.ValueOf(&failingStopExtension{}))

		err := extensioninternal.StopExtensions(
			testContext{logger: logr.Discard()},
			appValue.Elem(),
			fields,
			map[reflect.Type]extension.Extension{
				reflect.TypeOf((*failingStopExtension)(nil)): &failingStopExtension{},
			},
		)
		require.ErrorIs(t, err, errTestStop)
	})
}

var _ extension.Context = testContext{}
