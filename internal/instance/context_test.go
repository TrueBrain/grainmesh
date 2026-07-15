package instance_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

const (
	targetApp      = "target-app"
	targetInstance = "target-id"
)

func TestInstanceContext_AppTypeInstanceIDAndLogger(t *testing.T) {
	t.Parallel()

	sys := newMockSystem(t)
	inst := startTestInstance(t, sys, testInstanceOptions{
		AppReflectType: reflect.TypeFor[captureContextApp](),
		AppType:        "orders",
		InstanceID:     "order-7",
	})
	ctx := waitForAppContext(t, captureAppFromInstance(t, inst))

	assert.Equal(t, "orders", ctx.AppType())
	assert.Equal(t, "order-7", ctx.InstanceID())
	assert.NotPanics(t, func() { _ = ctx.Logger() })
}

func TestInstanceContext_Ask(t *testing.T) {
	t.Parallel()

	sys := newMockSystem(t)
	inst := startTestInstance(t, sys, testInstanceOptions{
		AppReflectType: reflect.TypeFor[captureContextApp](),
	})
	ctx := waitForAppContext(t, captureAppFromInstance(t, inst))

	ping := &instTestPing{Text: "ask-me"}
	wantReply := &instTestPong{Text: "from-system"}

	sys.EXPECT().
		Send(gomock.Any(), targetApp, targetInstance, true, ping).
		Return(wantReply, nil)

	resp, err := ctx.Ask(targetApp, targetInstance, ping)
	require.NoError(t, err)
	assert.Equal(t, wantReply, resp)
}

func TestInstanceContext_Tell(t *testing.T) {
	t.Parallel()

	sys := newMockSystem(t)
	inst := startTestInstance(t, sys, testInstanceOptions{
		AppReflectType: reflect.TypeFor[captureContextApp](),
	})
	ctx := waitForAppContext(t, captureAppFromInstance(t, inst))

	ping := &instTestPing{Text: "tell-me"}

	sys.EXPECT().
		Send(gomock.Any(), targetApp, targetInstance, false, ping).
		Return(nil, nil)

	err := ctx.Tell(targetApp, targetInstance, ping)
	require.NoError(t, err)
}

func TestInstanceContext_AskRaw(t *testing.T) {
	t.Parallel()

	sys := newMockSystem(t)
	inst := startTestInstance(t, sys, testInstanceOptions{
		AppReflectType: reflect.TypeFor[captureContextApp](),
	})
	ctx := waitForAppContext(t, captureAppFromInstance(t, inst))

	const payload = "raw-ask"
	wantReply := []byte("raw-reply")

	sys.EXPECT().
		SendRaw(gomock.Any(), targetApp, targetInstance, true, []byte(payload)).
		Return(wantReply, nil)

	resp, err := ctx.AskRaw(targetApp, targetInstance, []byte(payload))
	require.NoError(t, err)
	assert.Equal(t, wantReply, resp)
}

func TestInstanceContext_TellRaw(t *testing.T) {
	t.Parallel()

	sys := newMockSystem(t)
	inst := startTestInstance(t, sys, testInstanceOptions{
		AppReflectType: reflect.TypeFor[captureContextApp](),
	})
	ctx := waitForAppContext(t, captureAppFromInstance(t, inst))

	const payload = "raw-tell"

	sys.EXPECT().
		SendRaw(gomock.Any(), targetApp, targetInstance, false, []byte(payload)).
		Return(nil, nil)

	err := ctx.TellRaw(targetApp, targetInstance, []byte(payload))
	require.NoError(t, err)
}

func TestInstanceContext_WithoutCancelSurvivesParentCancel(t *testing.T) {
	t.Parallel()

	sys := newMockSystem(t)
	inst := startTestInstance(t, sys, testInstanceOptions{
		AppReflectType: reflect.TypeFor[captureContextApp](),
	})
	ctx := waitForAppContext(t, captureAppFromInstance(t, inst))

	child, cancel := context.WithCancel(ctx)
	cancel()
	require.ErrorIs(t, child.Err(), context.Canceled)

	detached := ctx.WithoutCancel()
	select {
	case <-detached.Done():
		t.Fatal("WithoutCancel context should not be cancelled when parent is")
	default:
	}
}
