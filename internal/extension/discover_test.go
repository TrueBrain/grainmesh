package extension_test

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh/internal/extension"
)

type appWithExtension struct {
	MyExtension *testExtension
}

type appWithoutExtension struct {
	Name  string
	Count int
}

type appWithMultipleExtensions struct {
	First  *testExtension
	Second *otherExtension
}

type appWithEmbeddedStruct struct {
	appWithExtension
}

type appWithEmbeddedPtr struct {
	*appWithExtension
}

type appWithGlobalExtension struct {
	MyGlobal *testGlobalExtension
}

type appWithMultipleGlobalExtensions struct {
	First  *testGlobalExtension
	Second *otherGlobalExtension
}

type appWithEmbeddedGlobal struct {
	appWithGlobalExtension
}

func TestDiscoverExtensionFields_directField(t *testing.T) {
	t.Parallel()

	fields := extension.DiscoverExtensionFields(reflect.TypeFor[appWithExtension]())
	require.Len(t, fields, 1)
	assert.Equal(t, []int{0}, fields[0].Index)
	assert.Equal(t, reflect.TypeFor[*testExtension](), fields[0].Type)
}

func TestDiscoverExtensionFields_noExtensions(t *testing.T) {
	t.Parallel()

	fields := extension.DiscoverExtensionFields(reflect.TypeFor[appWithoutExtension]())
	assert.Empty(t, fields)
}

func TestDiscoverExtensionFields_multipleExtensions(t *testing.T) {
	t.Parallel()

	fields := extension.DiscoverExtensionFields(reflect.TypeFor[appWithMultipleExtensions]())
	require.Len(t, fields, 2)
	assert.Equal(t, []int{0}, fields[0].Index)
	assert.Equal(t, reflect.TypeFor[*testExtension](), fields[0].Type)
	assert.Equal(t, []int{1}, fields[1].Index)
	assert.Equal(t, reflect.TypeFor[*otherExtension](), fields[1].Type)
}

func TestDiscoverExtensionFields_embeddedStruct(t *testing.T) {
	t.Parallel()

	fields := extension.DiscoverExtensionFields(reflect.TypeFor[appWithEmbeddedStruct]())
	require.Len(t, fields, 1)
	assert.Equal(t, []int{0, 0}, fields[0].Index)
	assert.Equal(t, reflect.TypeFor[*testExtension](), fields[0].Type)
}

func TestDiscoverExtensionFields_embeddedPointerStruct(t *testing.T) {
	t.Parallel()

	fields := extension.DiscoverExtensionFields(reflect.TypeFor[appWithEmbeddedPtr]())
	require.Len(t, fields, 1)
	assert.Equal(t, []int{0, 0}, fields[0].Index)
	assert.Equal(t, reflect.TypeFor[*testExtension](), fields[0].Type)
}

func TestDiscoverExtensionFields_globalDirectField(t *testing.T) {
	t.Parallel()

	fields := extension.DiscoverExtensionFields(reflect.TypeFor[appWithGlobalExtension]())
	require.Len(t, fields, 1)
	assert.Equal(t, []int{0}, fields[0].Index)
	assert.Equal(t, reflect.TypeFor[*testGlobalExtension](), fields[0].Type)
}

func TestDiscoverExtensionFields_globalMultipleFields(t *testing.T) {
	t.Parallel()

	fields := extension.DiscoverExtensionFields(reflect.TypeFor[appWithMultipleGlobalExtensions]())
	require.Len(t, fields, 2)
	assert.Equal(t, []int{0}, fields[0].Index)
	assert.Equal(t, reflect.TypeFor[*testGlobalExtension](), fields[0].Type)
	assert.Equal(t, []int{1}, fields[1].Index)
	assert.Equal(t, reflect.TypeFor[*otherGlobalExtension](), fields[1].Type)
}

func TestDiscoverExtensionFields_globalEmbeddedStruct(t *testing.T) {
	t.Parallel()

	fields := extension.DiscoverExtensionFields(reflect.TypeFor[appWithEmbeddedGlobal]())
	require.Len(t, fields, 1)
	assert.Equal(t, []int{0, 0}, fields[0].Index)
	assert.Equal(t, reflect.TypeFor[*testGlobalExtension](), fields[0].Type)
}
