package scheduler_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh/contrib/extension/scheduler"
)

func newSchedulerExtension(t *testing.T, appType, instanceID string) *scheduler.Extension {
	t.Helper()

	instance, err := scheduler.New().NewInstance(&fakeExtensionContext{appType: appType, instanceID: instanceID})
	require.NoError(t, err)

	schedulerExt, ok := instance.(*scheduler.Extension)
	require.True(t, ok, "expected *scheduler.Extension, got %T", instance)
	return schedulerExt
}

func TestSchedule_sendsScheduleMessageToDefaultScheduler(t *testing.T) {
	t.Parallel()

	ext := newSchedulerExtension(t, "my-app", "instance-1")
	ctx := newFakeAppContext()

	before := time.Now()
	ext.Schedule(ctx, time.Hour, &scheduler.Startup{})
	after := time.Now()

	require.Len(t, ctx.tellCalls, 1)
	call := ctx.tellCalls[0]
	assert.Equal(t, scheduler.DefaultAppName, call.AppType)
	assert.Equal(t, scheduler.DefaultInstanceID, call.InstanceID)

	scheduleMsg, ok := call.Message.(*scheduler.Schedule)
	require.True(t, ok, "expected *scheduler.Schedule, got %T", call.Message)
	assert.Equal(t, "my-app", scheduleMsg.AppType)
	assert.Equal(t, "instance-1", scheduleMsg.InstanceID)
	assert.True(t, !scheduleMsg.TriggerAt.Before(before.Add(time.Hour)))
	assert.True(t, !scheduleMsg.TriggerAt.After(after.Add(time.Hour)))
}

func TestClear_sendsClearMessageToDefaultScheduler(t *testing.T) {
	t.Parallel()

	ext := newSchedulerExtension(t, "my-app", "instance-1")
	ctx := newFakeAppContext()

	ext.Clear(ctx)

	require.Len(t, ctx.tellCalls, 1)
	call := ctx.tellCalls[0]
	assert.Equal(t, scheduler.DefaultAppName, call.AppType)
	assert.Equal(t, scheduler.DefaultInstanceID, call.InstanceID)

	clearMsg, ok := call.Message.(*scheduler.Clear)
	require.True(t, ok, "expected *scheduler.Clear, got %T", call.Message)
	assert.Equal(t, "my-app", clearMsg.AppType)
	assert.Equal(t, "instance-1", clearMsg.InstanceID)
}

func TestSchedule_logsButDoesNotPanicOnTellError(t *testing.T) {
	t.Parallel()

	ext := newSchedulerExtension(t, "my-app", "instance-1")
	ctx := newFakeAppContext()
	ctx.tellErr = assert.AnError

	assert.NotPanics(t, func() {
		ext.Schedule(ctx, time.Hour, &scheduler.Startup{})
	})
}
