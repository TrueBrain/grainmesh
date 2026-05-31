package internal_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh/internal"
	"github.com/TrueBrain/grainmesh/internal/message"
)

// sendTestOrphan is deliberately not registered for Send validation tests.
type sendTestOrphan struct {
	Value string
}

func TestSend_unregisteredMessage(t *testing.T) {
	t.Parallel()

	sys := StartSingleNode(t)

	_, err := sys.Send(t.Context(), TestAppType, "inst-1", true, &sendTestOrphan{Value: "x"})
	require.Error(t, err)
	assert.ErrorIs(t, err, internal.ErrSendFailed)
	assert.ErrorIs(t, err, message.ErrUnknownType)
}

func TestSend_unknownApp(t *testing.T) {
	t.Parallel()

	sys := StartSingleNode(t)

	_, err := sys.Send(t.Context(), "no-such-app", "inst-1", true, &TestPing{Message: "hi"})
	require.Error(t, err)
	assert.ErrorIs(t, err, internal.ErrSendFailed)
}

func TestSendRaw_localRoundTrip(t *testing.T) {
	t.Parallel()

	sys := StartSingleNode(t)

	const (
		instanceID = "sendraw-local"
		wantText   = "raw-hello"
	)

	raw, err := message.ToJson(&TestPing{Message: wantText})
	require.NoError(t, err)

	respBytes, err := sys.SendRaw(t.Context(), TestAppType, instanceID, true, raw)
	require.NoError(t, err)

	decoded, err := message.FromJson(respBytes)
	require.NoError(t, err)

	pong, ok := decoded.(*TestPong)
	require.True(t, ok, "expected *TestPong, got %T", decoded)
	assert.Equal(t, wantText, pong.Message)
	assert.Equal(t, TestAppType, pong.AppType)
	assert.Equal(t, instanceID, pong.InstanceID)
}

func TestSendRaw_tellDoesNotReturnPayload(t *testing.T) {
	t.Parallel()

	sys := StartSingleNode(t)

	raw, err := message.ToJson(&TestPing{Message: "tell"})
	require.NoError(t, err)

	respBytes, err := sys.SendRaw(t.Context(), TestAppType, "sendraw-tell", false, raw)
	require.NoError(t, err)
	assert.Nil(t, respBytes)
}

func TestSendRaw_emptyBodyIsAccepted(t *testing.T) {
	t.Parallel()

	sys := StartSingleNode(t)

	respBytes, err := sys.SendRaw(t.Context(), TestAppType, "sendraw-empty", false, nil)
	require.NoError(t, err)
	assert.Nil(t, respBytes)
}

func TestSendRaw_remoteAsk(t *testing.T) {
	t.Parallel()

	sys1, sys2 := StartCluster(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	require.NoError(t, sys1.WaitForNodes(ctx, 2))
	require.NoError(t, sys2.WaitForNodes(ctx, 2))

	const wantText = "raw-remote-ask"
	require.NoError(t, warmInstanceOnOwner(ctx, sys2, TestAppType, RemoteInstanceID, wantText))

	raw, err := message.ToJson(&TestPing{Message: wantText})
	require.NoError(t, err)

	respBytes, err := sys1.SendRaw(ctx, TestAppType, RemoteInstanceID, true, raw)
	require.NoError(t, err)

	decoded, err := message.FromJson(respBytes)
	require.NoError(t, err)

	pong, ok := decoded.(*TestPong)
	require.True(t, ok)
	assert.Equal(t, wantText, pong.Message)
	assert.Equal(t, RemoteInstanceID, pong.InstanceID)
}

func TestSendRaw_remoteTell(t *testing.T) {
	t.Parallel()

	sys1, sys2 := StartCluster(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	require.NoError(t, sys1.WaitForNodes(ctx, 2))
	require.NoError(t, sys2.WaitForNodes(ctx, 2))

	const wantText = "raw-remote-tell"
	require.NoError(t, warmInstanceOnOwner(ctx, sys2, TestAppType, RemoteInstanceID, wantText))

	raw, err := message.ToJson(&TestPing{Message: wantText})
	require.NoError(t, err)

	respBytes, err := sys1.SendRaw(ctx, TestAppType, RemoteInstanceID, false, raw)
	require.NoError(t, err)
	assert.Empty(t, respBytes)
}

func TestSend_remoteTell(t *testing.T) {
	t.Parallel()

	sys1, sys2 := StartCluster(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	require.NoError(t, sys1.WaitForNodes(ctx, 2))
	require.NoError(t, sys2.WaitForNodes(ctx, 2))

	require.NoError(t, warmInstanceOnOwner(ctx, sys2, TestAppType, RemoteInstanceID, "send-remote-tell"))

	resp, err := sys1.Send(ctx, TestAppType, RemoteInstanceID, false, &TestPing{Message: "tell-via-send"})
	require.NoError(t, err)
	assert.Nil(t, resp)
}

// warmInstanceOnOwner creates the instance on the owning node before a remote send.
func warmInstanceOnOwner(ctx context.Context, owner *SystemTest, appType string, instanceID string, text string) error {
	_, err := owner.Send(ctx, appType, instanceID, true, &TestPing{Message: text})
	return err
}
