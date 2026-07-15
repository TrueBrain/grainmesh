package scheduler_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh/contrib/extension/scheduler"
)

func TestNewInstance_wiresUpCallerIdentity(t *testing.T) {
	t.Parallel()

	ext := scheduler.New()
	instance, err := ext.NewInstance(&fakeExtensionContext{appType: "my-app", instanceID: "instance-1"})
	require.NoError(t, err)

	schedulerExt, ok := instance.(*scheduler.Extension)
	require.True(t, ok, "expected *scheduler.Extension, got %T", instance)

	ctx := newFakeAppContext()
	schedulerExt.Clear(ctx)

	require.Len(t, ctx.tellCalls, 1)
	call := ctx.tellCalls[0]
	assert.Equal(t, scheduler.DefaultAppName, call.AppType)
	assert.Equal(t, scheduler.DefaultInstanceID, call.InstanceID)

	clearMsg, ok := call.Message.(*scheduler.Clear)
	require.True(t, ok, "expected *scheduler.Clear, got %T", call.Message)
	assert.Equal(t, "my-app", clearMsg.AppType)
	assert.Equal(t, "instance-1", clearMsg.InstanceID)
}

func TestStop_returnsNil(t *testing.T) {
	t.Parallel()

	ext := scheduler.New()
	assert.NoError(t, ext.Stop(&fakeExtensionContext{}))
}
