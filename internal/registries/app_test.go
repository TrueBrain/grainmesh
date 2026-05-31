package registries_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/TrueBrain/grainmesh/internal/registries"
)

func TestErrUnknownApp(t *testing.T) {
	t.Parallel()

	err := errors.New("wrapped")
	wrapped := errors.Join(err, registries.ErrUnknownApp)

	assert.ErrorIs(t, wrapped, registries.ErrUnknownApp)
	assert.Equal(t, "unknown application type", registries.ErrUnknownApp.Error())
}
