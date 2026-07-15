package scheduler_test

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	scheduler "github.com/TrueBrain/grainmesh/contrib/app/scheduler"
	extscheduler "github.com/TrueBrain/grainmesh/contrib/extension/scheduler"
	"github.com/TrueBrain/grainmesh/contrib/extension/storage"
)

func TestNew_returnsConfig(t *testing.T) {
	t.Parallel()

	config := scheduler.New()

	assert.Equal(t, "scheduler", config.Name)
	assert.False(t, config.EnablePassivation)
}

func TestOnStart_migratesSchema(t *testing.T) {
	t.Parallel()

	a := &scheduler.App{Storage: newTestStorage(t)}
	ctx := newFakeContext()

	require.NoError(t, a.OnStart(ctx))
	t.Cleanup(func() { require.NoError(t, a.OnStop(ctx)) })

	assert.Equal(t, 0, scheduleCount(t, a.Storage))
}

func TestOnMessage_returnsErrorForUnknownMessage(t *testing.T) {
	t.Parallel()

	a := &scheduler.App{Storage: newTestStorage(t)}
	ctx := newFakeContext()

	require.NoError(t, a.OnStart(ctx))
	t.Cleanup(func() { require.NoError(t, a.OnStop(ctx)) })

	_, err := a.OnMessage(ctx, nil)
	assert.Error(t, err)
}

func TestOnMessage_startupIsNoop(t *testing.T) {
	t.Parallel()

	a := &scheduler.App{Storage: newTestStorage(t)}
	ctx := newFakeContext()

	require.NoError(t, a.OnStart(ctx))
	t.Cleanup(func() { require.NoError(t, a.OnStop(ctx)) })

	resp, err := a.OnMessage(ctx, &extscheduler.Startup{})
	require.NoError(t, err)
	assert.Nil(t, resp)
}

func TestOnMessage_scheduleThenClear_removesPersistedSchedule(t *testing.T) {
	t.Parallel()

	a := &scheduler.App{Storage: newTestStorage(t)}
	ctx := newFakeContext()

	require.NoError(t, a.OnStart(ctx))
	t.Cleanup(func() { require.NoError(t, a.OnStop(ctx)) })

	resp, err := a.OnMessage(ctx, &extscheduler.Schedule{
		AppType:    "my-app",
		InstanceID: "instance-1",
		Data:       []byte("payload"),
		TriggerAt:  time.Now().Add(time.Hour),
	})
	require.NoError(t, err)
	assert.Nil(t, resp)
	assert.Equal(t, 1, scheduleCount(t, a.Storage))

	resp, err = a.OnMessage(ctx, &extscheduler.Clear{AppType: "my-app", InstanceID: "instance-1"})
	require.NoError(t, err)
	assert.Nil(t, resp)
	assert.Equal(t, 0, scheduleCount(t, a.Storage))

	// A schedule that was cleared before it triggered should never dispatch.
	assert.Equal(t, 0, ctx.callCount())
}

func TestOnMessage_scheduleInThePast_dispatchesAndCleansUpStorage(t *testing.T) {
	t.Parallel()

	a := &scheduler.App{Storage: newTestStorage(t)}
	ctx := newFakeContext()

	require.NoError(t, a.OnStart(ctx))
	t.Cleanup(func() { require.NoError(t, a.OnStop(ctx)) })

	resp, err := a.OnMessage(ctx, &extscheduler.Schedule{
		AppType:    "due-app",
		InstanceID: "instance-1",
		Data:       []byte("payload"),
		TriggerAt:  time.Now().Add(-time.Minute),
	})
	require.NoError(t, err)
	assert.Nil(t, resp)

	// Overdue items are still subject to the scheduler's minimum 1s timer
	// delay (see scheduleNextTimer), so allow comfortably more than that.
	require.Eventually(t, func() bool {
		return ctx.callCount() == 1
	}, 3*time.Second, 10*time.Millisecond)
	assert.Equal(t, "due-app", ctx.tellCalls[0].AppType)

	require.Eventually(t, func() bool {
		return scheduleCount(t, a.Storage) == 0
	}, 3*time.Second, 10*time.Millisecond)
}

func TestOnStart_loadsSchedulesPersistedByAPreviousInstance(t *testing.T) {
	t.Parallel()

	dbPath := filepath.Join(t.TempDir(), "scheduler.db")
	ctx := newFakeContext()

	// Start a first instance, schedule a message, then stop it -- simulating
	// a process restart while a schedule is still pending.
	first := &scheduler.App{Storage: openFileStorage(t, dbPath)}
	require.NoError(t, first.OnStart(ctx))

	_, err := first.OnMessage(ctx, &extscheduler.Schedule{
		AppType:    "my-app",
		InstanceID: "instance-1",
		Data:       []byte("payload"),
		TriggerAt:  time.Now().Add(time.Hour),
	})
	require.NoError(t, err)
	require.Equal(t, 1, scheduleCount(t, first.Storage))
	require.NoError(t, first.OnStop(ctx))
	require.NoError(t, first.Storage.Close())

	// A second instance, backed by the same database file, should pick up
	// the previously persisted schedule on start.
	second := &scheduler.App{Storage: openFileStorage(t, dbPath)}
	require.NoError(t, second.OnStart(ctx))
	t.Cleanup(func() { require.NoError(t, second.OnStop(ctx)) })
	t.Cleanup(func() { require.NoError(t, second.Storage.Close()) })

	assert.Equal(t, 1, scheduleCount(t, second.Storage))

	_, err = second.OnMessage(ctx, &extscheduler.Clear{AppType: "my-app", InstanceID: "instance-1"})
	require.NoError(t, err)
	assert.Equal(t, 0, scheduleCount(t, second.Storage))
}

func openFileStorage(t *testing.T, path string) *storage.Extension {
	t.Helper()

	db, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	db.SetMaxOpenConns(1)

	return &storage.Extension{DB: db}
}
