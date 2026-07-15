package grainmesh_test

import (
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh"
	"github.com/TrueBrain/grainmesh/app"
	"github.com/TrueBrain/grainmesh/message"
)

type grainmeshTestPing struct {
	Text string
}

type grainmeshTestPong struct {
	Text string
}

type grainmeshTestApp struct{}

func (a *grainmeshTestApp) OnStart(app.Context) error { return nil }

func (a *grainmeshTestApp) OnMessage(ctx app.Context, msg message.Message) (message.Message, error) {
	switch m := msg.(type) {
	case *grainmeshTestPing:
		return &grainmeshTestPong{Text: m.Text}, nil
	}
	return nil, nil
}

func (a *grainmeshTestApp) OnStop(app.Context) error { return nil }

func init() {
	message.Register[grainmeshTestPing]("grainmeshtest")
	message.Register[grainmeshTestPong]("grainmeshtest")
}

func newTestSystem(t *testing.T) grainmesh.System {
	t.Helper()

	sys, err := grainmesh.New(logr.Discard(),
		grainmesh.WithBindAddress("127.0.0.1"),
		grainmesh.WithPort("0"),
		grainmesh.WithClusterPort("0"),
		grainmesh.WithApp(app.NewConfig[*grainmeshTestApp]()),
	)
	require.NoError(t, err)
	require.NoError(t, sys.Start(t.Context()))
	t.Cleanup(func() {
		sys.Shutdown(t.Context())
	})

	return sys
}

func TestSystem_askRoundTrip(t *testing.T) {
	t.Parallel()

	sys := newTestSystem(t)

	response, err := sys.Ask(t.Context(), "grainmeshTestApp", "instance-1", &grainmeshTestPing{Text: "hello"})
	require.NoError(t, err)

	pong, ok := response.(*grainmeshTestPong)
	require.True(t, ok, "expected *grainmeshTestPong, got %T", response)
	assert.Equal(t, "hello", pong.Text)
}

func TestSystem_tell(t *testing.T) {
	t.Parallel()

	sys := newTestSystem(t)

	err := sys.Tell(t.Context(), "grainmeshTestApp", "instance-2", &grainmeshTestPing{Text: "fire-and-forget"})
	require.NoError(t, err)
}

func TestSystem_askUnknownApp(t *testing.T) {
	t.Parallel()

	sys := newTestSystem(t)

	_, err := sys.Ask(t.Context(), "no-such-app", "instance-1", &grainmeshTestPing{Text: "hello"})
	require.Error(t, err)
}

func TestNew_invalidOptionPropagatesError(t *testing.T) {
	t.Parallel()

	_, err := grainmesh.New(logr.Discard(),
		grainmesh.WithPassiveNode(),
		grainmesh.WithApp(app.NewConfig[*grainmeshTestApp]()),
	)
	require.Error(t, err)
}
