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

	fields := extension.DiscoverExtensionFields(reflect.TypeOf(appWithExtension{}))
	require.Len(t, fields, 1)
	assert.Equal(t, []int{0}, fields[0].Index)
	assert.Equal(t, reflect.TypeOf((*testExtension)(nil)), fields[0].Type)
}

func TestDiscoverExtensionFields_noExtensions(t *testing.T) {
	t.Parallel()

	fields := extension.DiscoverExtensionFields(reflect.TypeOf(appWithoutExtension{}))
	assert.Empty(t, fields)
}

func TestDiscoverExtensionFields_multipleExtensions(t *testing.T) {
	t.Parallel()

	fields := extension.DiscoverExtensionFields(reflect.TypeOf(appWithMultipleExtensions{}))
	require.Len(t, fields, 2)
	assert.Equal(t, []int{0}, fields[0].Index)
	assert.Equal(t, reflect.TypeOf((*testExtension)(nil)), fields[0].Type)
	assert.Equal(t, []int{1}, fields[1].Index)
	assert.Equal(t, reflect.TypeOf((*otherExtension)(nil)), fields[1].Type)
}

func TestDiscoverExtensionFields_embeddedStruct(t *testing.T) {
	t.Parallel()

	fields := extension.DiscoverExtensionFields(reflect.TypeOf(appWithEmbeddedStruct{}))
	require.Len(t, fields, 1)
	assert.Equal(t, []int{0, 0}, fields[0].Index)
	assert.Equal(t, reflect.TypeOf((*testExtension)(nil)), fields[0].Type)
}

func TestDiscoverExtensionFields_embeddedPointerStruct(t *testing.T) {
	t.Parallel()

	fields := extension.DiscoverExtensionFields(reflect.TypeOf(appWithEmbeddedPtr{}))
	require.Len(t, fields, 1)
	assert.Equal(t, []int{0, 0}, fields[0].Index)
	assert.Equal(t, reflect.TypeOf((*testExtension)(nil)), fields[0].Type)
}

func TestDiscoverExtensionFields_globalDirectField(t *testing.T) {
	t.Parallel()

	fields := extension.DiscoverExtensionFields(reflect.TypeOf(appWithGlobalExtension{}))
	require.Len(t, fields, 1)
	assert.Equal(t, []int{0}, fields[0].Index)
	assert.Equal(t, reflect.TypeOf((*testGlobalExtension)(nil)), fields[0].Type)
}

func TestDiscoverExtensionFields_globalMultipleFields(t *testing.T) {
	t.Parallel()

	fields := extension.DiscoverExtensionFields(reflect.TypeOf(appWithMultipleGlobalExtensions{}))
	require.Len(t, fields, 2)
	assert.Equal(t, []int{0}, fields[0].Index)
	assert.Equal(t, reflect.TypeOf((*testGlobalExtension)(nil)), fields[0].Type)
	assert.Equal(t, []int{1}, fields[1].Index)
	assert.Equal(t, reflect.TypeOf((*otherGlobalExtension)(nil)), fields[1].Type)
}

func TestDiscoverExtensionFields_globalEmbeddedStruct(t *testing.T) {
	t.Parallel()

	fields := extension.DiscoverExtensionFields(reflect.TypeOf(appWithEmbeddedGlobal{}))
	require.Len(t, fields, 1)
	assert.Equal(t, []int{0, 0}, fields[0].Index)
	assert.Equal(t, reflect.TypeOf((*testGlobalExtension)(nil)), fields[0].Type)
}
