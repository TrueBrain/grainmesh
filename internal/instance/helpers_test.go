package instance_test

import (
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/TrueBrain/grainmesh/app"
	internalapp "github.com/TrueBrain/grainmesh/internal/app"
	"github.com/TrueBrain/grainmesh/internal/instance"
	systemmock "github.com/TrueBrain/grainmesh/internal/system/mock"
)

// newMockSystem returns a gomock System for instance tests.
func newMockSystem(t *testing.T) *systemmock.MockSystem {
	t.Helper()
	ctrl := gomock.NewController(t)
	return systemmock.NewMockSystem(ctrl)
}

// testInstanceOptions configures how startTestInstance builds an instance.
type testInstanceOptions struct {
	AppReflectType    reflect.Type
	AppType           string
	InstanceID        string
	EnablePassivation bool
	IdleTimeout       time.Duration
	// Gate, when set, is passed to blockingMessageApp and always unblocked during cleanup.
	Gate *messageGate
	// SkipLoopReady skips the post-start ping used to wait for the mailbox loop (for apps that panic on messages).
	SkipLoopReady bool
}

func startTestInstance(t *testing.T, sys *systemmock.MockSystem, opts testInstanceOptions) *instance.Instance {
	t.Helper()

	if opts.AppReflectType == nil {
		opts.AppReflectType = reflect.TypeFor[pingPongApp]()
	}
	if opts.AppType == "" {
		opts.AppType = "instance-test-app"
	}
	if opts.InstanceID == "" {
		opts.InstanceID = "instance-test-id"
	}
	if opts.IdleTimeout == 0 {
		opts.IdleTimeout = time.Hour
	}

	sys.EXPECT().ForgetInstance(opts.AppType, opts.InstanceID).Times(1)

	var wg sync.WaitGroup
	config := &internalapp.Config{
		AppType:           opts.AppReflectType,
		Name:              opts.AppType,
		EnablePassivation: opts.EnablePassivation,
	}

	inst, err := instance.New(
		t.Context(),
		logr.Discard(),
		sys,
		config,
		opts.InstanceID,
		opts.IdleTimeout,
		&wg,
		nil,
	)
	require.NoError(t, err, "failed to start test instance")

	if opts.Gate != nil {
		app, ok := inst.Interface.(*blockingMessageApp)
		require.True(t, ok, "Gate requires blockingMessageApp, got %T", inst.Interface)
		app.gate = opts.Gate
	} else if !opts.SkipLoopReady {
		waitForInstanceLoop(t, inst)
	} else {
		time.Sleep(20 * time.Millisecond)
	}

	t.Cleanup(func() {
		if opts.Gate != nil {
			opts.Gate.unblock()
		}
		inst.Stop()
		wg.Wait()
	})

	return inst
}

// waitForInstanceLoop blocks until the instance mailbox loop is running and responsive.
func waitForInstanceLoop(t *testing.T, inst *instance.Instance) {
	t.Helper()
	_, err := inst.Dispatch(t.Context(), true, &instTestPing{Text: "loop-ready"})
	require.NoError(t, err)
}

func waitForWaitGroup(t *testing.T, wg *sync.WaitGroup, timeout time.Duration) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(timeout):
		t.Fatal("timed out waiting for instance loop to finish")
	}
}

func appFromInstance(t *testing.T, inst *instance.Instance) *pingPongApp {
	t.Helper()
	app, ok := inst.Interface.(*pingPongApp)
	require.True(t, ok, "expected *pingPongApp, got %T", inst.Interface)
	return app
}

func captureAppFromInstance(t *testing.T, inst *instance.Instance) *captureContextApp {
	t.Helper()
	app, ok := inst.Interface.(*captureContextApp)
	require.True(t, ok, "expected *captureContextApp, got %T", inst.Interface)
	return app
}

func waitForAppContext(t *testing.T, app *captureContextApp) app.Context {
	t.Helper()
	require.NotNil(t, app.ctxCh, "OnStart should have published app context")
	select {
	case ctx := <-app.ctxCh:
		return ctx
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for app context")
		return nil
	}
}
