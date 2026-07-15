package instance_test

import (
	"context"
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	internalapp "github.com/TrueBrain/grainmesh/internal/app"
	"github.com/TrueBrain/grainmesh/internal/instance"
)

func TestNew_successStartsInstanceAndHandlesMessage(t *testing.T) {
	t.Parallel()

	sys := newMockSystem(t)
	const (
		appType    = "my-app"
		instanceID = "inst-42"
		wantText   = "hello"
	)

	inst := startTestInstance(t, sys, testInstanceOptions{
		AppType:    appType,
		InstanceID: instanceID,
	})

	app := appFromInstance(t, inst)
	assert.True(t, app.started, "OnStart should run during New")

	resp, err := inst.Dispatch(t.Context(), true, &instTestPing{Text: wantText})
	require.NoError(t, err)

	pong, ok := resp.(*instTestPong)
	require.True(t, ok, "expected *instTestPong, got %T", resp)
	assert.Equal(t, wantText, pong.Text)
	assert.Equal(t, appType, pong.AppType)
	assert.Equal(t, instanceID, pong.InstanceID)
}

func TestNew_startFailureReturnsWrappedError(t *testing.T) {
	t.Parallel()

	sys := newMockSystem(t)

	_, err := instance.New(
		t.Context(),
		logr.Discard(),
		sys,
		testAppConfig(failStartApp{}),
		"inst-1",
		time.Hour,
		&sync.WaitGroup{},
		nil,
	)
	require.Error(t, err)
	assert.ErrorIs(t, err, instance.ErrInitializeFailed)
	assert.ErrorIs(t, err, errTestStartFailed)
}

func TestNew_startPanicReturnsWrappedError(t *testing.T) {
	t.Parallel()

	sys := newMockSystem(t)

	_, err := instance.New(
		t.Context(),
		logr.Discard(),
		sys,
		testAppConfig(panicStartApp{}),
		"inst-1",
		time.Hour,
		&sync.WaitGroup{},
		nil,
	)
	require.Error(t, err)
	assert.ErrorIs(t, err, instance.ErrInitializeFailed)
	assert.ErrorIs(t, err, instance.ErrStartPanic)
	assert.ErrorIs(t, err, errTestStartPanic)
}

func TestDispatch_messagePanicReturnsWrappedError(t *testing.T) {
	t.Parallel()

	sys := newMockSystem(t)
	inst := startTestInstance(t, sys, testInstanceOptions{
		AppReflectType: reflect.TypeFor[panicMessageApp](),
		SkipLoopReady:  true,
	})

	_, err := inst.Dispatch(t.Context(), true, &instTestPing{Text: "boom"})
	require.Error(t, err)
	assert.ErrorIs(t, err, instance.ErrHandlePanic)
	assert.ErrorIs(t, err, errTestMessagePanic)
}

func TestDispatch_fireAndForgetDoesNotWaitForResponse(t *testing.T) {
	t.Parallel()

	sys := newMockSystem(t)
	inst := startTestInstance(t, sys, testInstanceOptions{})

	resp, err := inst.Dispatch(t.Context(), false, &instTestPing{Text: "tell"})
	require.NoError(t, err)
	assert.Nil(t, resp, "tell-style dispatch should not return a message")
}

func TestDispatch_cancelledContextBeforeSend(t *testing.T) {
	t.Parallel()

	sys := newMockSystem(t)
	inst := startTestInstance(t, sys, testInstanceOptions{})

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := inst.Dispatch(ctx, true, &instTestPing{Text: "late"})
	require.Error(t, err)
	assert.ErrorIs(t, err, context.Canceled)
}

func TestDispatch_cancelledContextWhileWaitingForResponse(t *testing.T) {
	t.Parallel()

	gate := newMessageGate()
	sys := newMockSystem(t)
	inst := startTestInstance(t, sys, testInstanceOptions{
		AppReflectType: reflect.TypeFor[blockingMessageApp](),
		Gate:           gate,
	})

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		_, err := inst.Dispatch(ctx, true, &instTestPing{Text: "slow"})
		done <- err
	}()

	select {
	case <-gate.entered:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for OnMessage to start")
	}

	cancel()

	select {
	case err := <-done:
		require.Error(t, err)
		assert.ErrorIs(t, err, context.Canceled)
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for cancelled dispatch")
	}
}

func TestStop_pendingRequestReceivesInstanceStopped(t *testing.T) {
	t.Parallel()

	gate := newMessageGate()
	sys := newMockSystem(t)
	inst := startTestInstance(t, sys, testInstanceOptions{
		AppReflectType:    reflect.TypeFor[blockingMessageApp](),
		Gate:              gate,
		EnablePassivation: false,
	})

	// Block the loop on the first message so a second message queues in the mailbox.
	first := make(chan error, 1)
	go func() {
		_, err := inst.Dispatch(t.Context(), true, &instTestPing{Text: "first"})
		first <- err
	}()
	select {
	case <-gate.entered:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for first message to be handled")
	}

	secondStarted := make(chan struct{})
	queued := make(chan error, 1)
	go func() {
		close(secondStarted)
		_, err := inst.Dispatch(t.Context(), true, &instTestPing{Text: "queued"})
		queued <- err
	}()
	<-secondStarted
	for range 50 {
		runtime.Gosched()
	}
	require.Eventually(t, func() bool {
		select {
		case <-queued:
			return false
		default:
			return true
		}
	}, time.Second, 5*time.Millisecond, "second dispatch should be waiting for a response")

	inst.Stop()
	// The loop must leave OnMessage before it can drain the mailbox.
	gate.unblock()

	select {
	case err := <-queued:
		require.Error(t, err)
		assert.ErrorIs(t, err, instance.ErrInstanceStopped)
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for queued message to be drained")
	}

	select {
	case err := <-first:
		require.NoError(t, err)
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for first message to finish")
	}
}

func TestInstance_idleTimeoutPassivatesInstance(t *testing.T) {
	t.Parallel()

	sys := newMockSystem(t)
	const (
		appType    = "passivate-me"
		instanceID = "idle-1"
	)

	var wg sync.WaitGroup
	config := testAppConfig(pingPongApp{})
	config.Name = appType
	config.EnablePassivation = true

	sys.EXPECT().ForgetInstance(appType, instanceID).Times(1)

	inst, err := instance.New(
		t.Context(),
		logr.Discard(),
		sys,
		config,
		instanceID,
		50*time.Millisecond,
		&wg,
		nil,
	)
	require.NoError(t, err)
	waitForInstanceLoop(t, inst)

	require.Eventually(t, func() bool {
		done := make(chan struct{})
		go func() {
			wg.Wait()
			close(done)
		}()
		select {
		case <-done:
			return true
		case <-time.After(10 * time.Millisecond):
			return false
		}
	}, 2*time.Second, 20*time.Millisecond, "instance should passivate after idle timeout")

	app, ok := inst.Interface.(*pingPongApp)
	require.True(t, ok)
	assert.True(t, app.stopped, "OnStop should run when the loop exits")
}

func TestInstance_passivationDisabledSurvivesIdleTimeout(t *testing.T) {
	t.Parallel()

	sys := newMockSystem(t)
	// EnablePassivation=false stops the idle timer until a message arrives; the instance should
	// stay alive without having received any messages yet.
	inst := startTestInstance(t, sys, testInstanceOptions{
		EnablePassivation: false,
		IdleTimeout:       20 * time.Millisecond,
		SkipLoopReady:     true,
	})

	time.Sleep(50 * time.Millisecond)

	resp, err := inst.Dispatch(t.Context(), true, &instTestPing{Text: "still-alive"})
	require.NoError(t, err)
	require.NotNil(t, resp)
}

func TestInstance_passivationIdleTimer(t *testing.T) {
	t.Parallel()

	const idleTimeout = 100 * time.Millisecond

	tests := []struct {
		name                 string
		enablePassivation    bool
		exercise             func(t *testing.T, inst *instance.Instance)
		expectForgetInstance bool
	}{
		{
			name:              "passivation",
			enablePassivation: true,
			exercise: func(t *testing.T, inst *instance.Instance) {
				time.Sleep(idleTimeout)
			},
			expectForgetInstance: true,
		},
		{
			name:              "passivation resets idle timer on activity",
			enablePassivation: true,
			exercise: func(t *testing.T, inst *instance.Instance) {
				// Let the initial idle timer elapse partly, then reset it with activity.
				time.Sleep(idleTimeout * 7 / 10)

				_, err := inst.Dispatch(t.Context(), true, &instTestPing{Text: "keep-alive"})
				require.NoError(t, err)

				// Less than idleTimeout since last activity - must still be alive.
				time.Sleep(idleTimeout * 6 / 10)
			},
			expectForgetInstance: false,
		},
		{
			name:              "without passivation survives idle timeout",
			enablePassivation: false,
			exercise: func(t *testing.T, inst *instance.Instance) {
				time.Sleep(idleTimeout * 2)
			},
			expectForgetInstance: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			sys := newMockSystem(t)
			const (
				appType    = "passivation-idle-timer"
				instanceID = "inst-1"
			)

			var wg sync.WaitGroup
			config := testAppConfig(pingPongApp{})
			config.Name = appType
			config.EnablePassivation = tt.enablePassivation

			var passivied atomic.Bool
			sys.EXPECT().ForgetInstance(appType, instanceID).Do(func(appType, instanceID string) {
				passivied.Store(true)
			})

			inst, err := instance.New(
				t.Context(),
				logr.Discard(),
				sys,
				config,
				instanceID,
				idleTimeout,
				&wg,
				nil,
			)
			require.NoError(t, err)

			time.Sleep(20 * time.Millisecond)

			tt.exercise(t, inst)

			require.Equal(t, tt.expectForgetInstance, passivied.Load())

			inst.Stop()
			wg.Wait()
		})
	}
}

func TestInstance_stopCallsOnStopAndForgetInstance(t *testing.T) {
	t.Parallel()

	sys := newMockSystem(t)
	const (
		appType    = "stop-app"
		instanceID = "stop-id"
	)

	var wg sync.WaitGroup
	config := testAppConfig(pingPongApp{})
	config.Name = appType
	config.EnablePassivation = false

	sys.EXPECT().ForgetInstance(appType, instanceID).Times(1)

	inst, err := instance.New(
		t.Context(),
		logr.Discard(),
		sys,
		config,
		instanceID,
		time.Hour,
		&wg,
		nil,
	)
	require.NoError(t, err)
	waitForInstanceLoop(t, inst)

	inst.Stop()
	waitForWaitGroup(t, &wg, 2*time.Second)

	app, ok := inst.Interface.(*pingPongApp)
	require.True(t, ok)
	assert.True(t, app.stopped, "OnStop should run when the loop exits")
}

func TestInstance_stopWithOnStopErrorStillCompletes(t *testing.T) {
	t.Parallel()

	sys := newMockSystem(t)

	var wg sync.WaitGroup
	sys.EXPECT().ForgetInstance("stop-error-app", "inst-1").Times(1)

	inst, err := instance.New(
		t.Context(),
		logr.Discard(),
		sys,
		&internalapp.Config{
			AppType:           reflect.TypeFor[stopErrorApp](),
			Name:              "stop-error-app",
			EnablePassivation: false,
		},
		"inst-1",
		time.Hour,
		&wg,
		nil,
	)
	require.NoError(t, err)
	waitForInstanceLoop(t, inst)

	inst.Stop()
	waitForWaitGroup(t, &wg, 2*time.Second)
}

func TestInstance_stopWithOnStopPanicStillCompletes(t *testing.T) {
	t.Parallel()

	sys := newMockSystem(t)

	const (
		appType    = "stop-panic-app"
		instanceID = "inst-1"
	)

	var wg sync.WaitGroup
	sys.EXPECT().ForgetInstance(appType, instanceID).Times(1)

	inst, err := instance.New(
		t.Context(),
		logr.Discard(),
		sys,
		&internalapp.Config{
			AppType:           reflect.TypeFor[panicStopApp](),
			Name:              appType,
			EnablePassivation: false,
		},
		instanceID,
		time.Hour,
		&wg,
		nil,
	)
	require.NoError(t, err)
	waitForInstanceLoop(t, inst)

	inst.Stop()
	waitForWaitGroup(t, &wg, 2*time.Second)

	app, ok := inst.Interface.(*panicStopApp)
	require.True(t, ok)
	assert.True(t, app.onStopCalled, "OnStop should run before the panic is recovered")
}

func testAppConfig(app any) *internalapp.Config {
	return &internalapp.Config{
		AppType:           reflect.TypeOf(app),
		Name:              "instance-test",
		EnablePassivation: true,
	}
}
