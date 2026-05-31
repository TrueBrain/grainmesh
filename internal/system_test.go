package internal_test

import (
	"context"
	"testing"
	"time"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh"
	"github.com/TrueBrain/grainmesh/app"
	"github.com/TrueBrain/grainmesh/internal"
)

func TestSystem(t *testing.T) {
	t.Parallel()

	sys1, sys2 := StartCluster(t)

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	require.NoError(t, sys1.WaitForNodes(ctx, 2))
	require.NoError(t, sys2.WaitForNodes(ctx, 2))

	appType := TestAppType
	instanceID := RemoteInstanceID
	pingMsg := &TestPing{Message: "hello"}

	for _, sys := range []*SystemTest{sys1, sys2} {
		response, err := sys.Send(t.Context(), appType, instanceID, true, pingMsg)
		require.NoError(t, err, "failed to send message from node")
		require.NotNil(t, response, "response should not be nil")

		pong, ok := response.(*TestPong)
		require.True(t, ok, "expected TestPong response, got %T", response)

		assert.Equal(t, pingMsg.Message, pong.Message)
		assert.Equal(t, appType, pong.AppType)
		assert.Equal(t, instanceID, pong.InstanceID)
	}
}

func TestNew_passiveNodeCannotHostRegisteredApps(t *testing.T) {
	t.Parallel()

	// internaltest init registers test-1 and test-2; passive nodes must not host apps.
	_, err := internal.New(logr.Discard(),
		grainmesh.WithBindAddress("127.0.0.1"),
		grainmesh.WithPassiveNode(),
		grainmesh.WithClusterPort("0"),
		grainmesh.WithApp(app.NewConfig[*TestApp]()),
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "passive node cannot introduce apps")
}

func TestNew_activeNodeRequiresWebServerPort(t *testing.T) {
	t.Parallel()

	_, err := internal.New(logr.Discard(),
		grainmesh.WithBindAddress("127.0.0.1"),
		grainmesh.WithPort(""),
		grainmesh.WithClusterPort("0"),
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "web-server port is required")
}
