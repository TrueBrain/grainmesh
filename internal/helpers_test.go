package internal_test

import (
	"fmt"
	"net"
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh"
	"github.com/TrueBrain/grainmesh/app"
	"github.com/TrueBrain/grainmesh/internal"
	"github.com/TrueBrain/grainmesh/message"
)

// TestPing is a message to check connectivity.
type TestPing struct {
	Message string
}

// TestPong is the response to a Ping message.
type TestPong struct {
	AppType    string
	InstanceID string
	Message    string
}

// TestApp is a simple application that replies to Ping messages with a Pong message.
type TestApp struct{}

func (a *TestApp) OnStart(ctx app.Context) error {
	return nil
}

func (a *TestApp) OnMessage(ctx app.Context, msg message.Message) (message.Message, error) {
	switch m := msg.(type) {
	case *TestPing:
		return &TestPong{
			AppType:    ctx.AppType(),
			InstanceID: ctx.InstanceID(),
			Message:    m.Message,
		}, nil
	}
	return nil, nil
}

func (a *TestApp) OnStop(ctx app.Context) error {
	return nil
}

func init() {
	message.Register[TestPing]("test")
	message.Register[TestPong]("test")
}

var testApps = []*app.Config{
	app.NewConfig[*TestApp](app.WithName("test-1")),
	app.NewConfig[*TestApp](app.WithName("test-2")),
}

// TestAppType is the primary app name registered by init for cluster tests.
const TestAppType = "test-1"

// RemoteInstanceID is owned by node "test-2" (not "test-1") for app TestAppType.
// Routing is stable as long as the two-node test cluster uses those member names
// and the default consistent-hash settings.
const RemoteInstanceID = "instance-1"

// SystemTest wraps *internal.System with helpers for integration-style tests.
type SystemTest struct {
	*internal.System
	logger logr.Logger
}

// NewSystem creates a single-node system for tests.
func NewSystem(logger logr.Logger) (*SystemTest, error) {
	sys, err := internal.New(logger,
		grainmesh.WithBindAddress("127.0.0.1"),
		grainmesh.WithPort("0"),
		grainmesh.WithName("test-1"),
		grainmesh.WithClusterPort("0"),
		grainmesh.WithApp(testApps...),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create system: %w", err)
	}

	return &SystemTest{
		System: sys,
		logger: logger,
	}, nil
}

// NewSystemJoin creates a system that joins an existing test cluster node.
func NewSystemJoin(logger logr.Logger, seed *SystemTest) (*SystemTest, error) {
	sys, err := internal.New(logger,
		grainmesh.WithBindAddress("127.0.0.1"),
		grainmesh.WithPort("0"),
		grainmesh.WithName("test-2"),
		grainmesh.WithClusterPort("0"),
		grainmesh.WithBootstrapPeers([]string{
			net.JoinHostPort("127.0.0.1", fmt.Sprintf("%d", seed.ClusterPort())),
		}),
		grainmesh.WithApp(testApps...),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create system: %w", err)
	}

	return &SystemTest{
		System: sys,
		logger: logger,
	}, nil
}

// StartSingleNode starts one system node and registers cleanup.
func StartSingleNode(t *testing.T) *SystemTest {
	t.Helper()

	logger := logr.Discard()
	sys, err := NewSystem(logger)
	require.NoError(t, err, "failed to create node")
	require.NoError(t, sys.Start(t.Context()), "failed to start node")
	t.Cleanup(func() {
		sys.Shutdown(t.Context())
	})
	return sys
}

// StartCluster starts two joined nodes and registers cleanup.
func StartCluster(t *testing.T) (*SystemTest, *SystemTest) {
	t.Helper()

	logger := logr.Discard()

	sys1, err := NewSystem(logger)
	require.NoError(t, err, "failed to create node 1")
	require.NoError(t, sys1.Start(t.Context()), "failed to start node 1")
	t.Cleanup(func() {
		sys1.Shutdown(t.Context())
	})

	sys2, err := NewSystemJoin(logger, sys1)
	require.NoError(t, err, "failed to create node 2")
	require.NoError(t, sys2.Start(t.Context()), "failed to start node 2")
	t.Cleanup(func() {
		sys2.Shutdown(t.Context())
	})

	return sys1, sys2
}
