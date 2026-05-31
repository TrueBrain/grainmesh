package webserver_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh/internal/message"
	"github.com/TrueBrain/grainmesh/internal/registries"
)

func TestHandleAsk_successReturnsJSONResponse(t *testing.T) {
	t.Parallel()

	const wantEcho = "hello from ask"

	srv := startTestServer(t, testServerOptions{
		dispatch: func(_ context.Context, appType string, instanceID string, waitForResponse bool, req message.Message) (message.Message, error) {
			assert.Equal(t, "my-app", appType)
			assert.Equal(t, "instance-1", instanceID)
			assert.True(t, waitForResponse, "ask should wait for a response")

			ping, ok := req.(*wsTestPing)
			require.True(t, ok, "expected *wsTestPing, got %T", req)
			assert.Equal(t, "ping", ping.Text)

			return &wsTestPong{Echo: wantEcho}, nil
		},
	})

	requestBody, err := message.ToJson(&wsTestPing{Text: "ping"})
	require.NoError(t, err)

	resp := postJSON(t, srv, "/ask/my-app/instance-1", requestBody)
	defer resp.Body.Close() //nolint:errcheck

	require.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "application/json", resp.Header.Get("Content-Type"))

	decoded, err := message.FromJson(readResponseBody(t, resp))
	require.NoError(t, err)

	pong, ok := decoded.(*wsTestPong)
	require.True(t, ok)
	assert.Equal(t, wantEcho, pong.Echo)
}

func TestHandleTell_successAndDoesNotWaitForResponse(t *testing.T) {
	t.Parallel()

	srv := startTestServer(t, testServerOptions{
		dispatch: func(_ context.Context, _, _ string, waitForResponse bool, _ message.Message) (message.Message, error) {
			assert.False(t, waitForResponse, "tell should not wait for a response")
			return &wsTestPong{Echo: "tell-ok"}, nil
		},
	})

	requestBody, err := message.ToJson(&wsTestPing{Text: "ping"})
	require.NoError(t, err)

	resp := postJSON(t, srv, "/tell/my-app/instance-1", requestBody)
	defer resp.Body.Close() //nolint:errcheck

	require.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestHandle_rejectsWhenInstanceIsNotLocal(t *testing.T) {
	t.Parallel()

	srv := startTestServer(t, testServerOptions{
		isLocal: func(context.Context, string, string) bool { return false },
	})

	resp := postJSON(t, srv, "/tell/my-app/instance-1", []byte(`{}`))
	defer resp.Body.Close() //nolint:errcheck

	assert.Equal(t, http.StatusMisdirectedRequest, resp.StatusCode)
}

func TestHandle_rejectsEmptyRouteParameter(t *testing.T) {
	t.Parallel()

	srv := startTestServer(t, testServerOptions{})

	// Chi still matches the route, but appType is empty between the slashes.
	// The handler uses the same guard for an empty instance id.
	resp := postJSON(t, srv, "/tell//instance-1", []byte(`{}`))
	defer resp.Body.Close() //nolint:errcheck

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestHandle_rejectsInvalidMessageJSON(t *testing.T) {
	t.Parallel()

	srv := startTestServer(t, testServerOptions{})

	resp := postJSON(t, srv, "/tell/my-app/instance-1", []byte(`{not json`))
	defer resp.Body.Close() //nolint:errcheck

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestHandle_unknownAppReturnsNotFound(t *testing.T) {
	t.Parallel()

	srv := startTestServer(t, testServerOptions{
		dispatch: func(context.Context, string, string, bool, message.Message) (message.Message, error) {
			return nil, registries.ErrUnknownApp
		},
	})

	requestBody, err := message.ToJson(&wsTestPing{Text: "ping"})
	require.NoError(t, err)

	resp := postJSON(t, srv, "/tell/my-app/instance-1", requestBody)
	defer resp.Body.Close() //nolint:errcheck

	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestHandle_dispatchErrorReturnsInternalServerError(t *testing.T) {
	t.Parallel()

	srv := startTestServer(t, testServerOptions{
		dispatch: func(context.Context, string, string, bool, message.Message) (message.Message, error) {
			return nil, fmt.Errorf("dispatch failed: %w", errors.New("boom"))
		},
	})

	requestBody, err := message.ToJson(&wsTestPing{Text: "ping"})
	require.NoError(t, err)

	resp := postJSON(t, srv, "/tell/my-app/instance-1", requestBody)
	defer resp.Body.Close() //nolint:errcheck

	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestHandle_emptyBodyIsAccepted(t *testing.T) {
	t.Parallel()

	var gotRequest message.Message

	srv := startTestServer(t, testServerOptions{
		dispatch: func(_ context.Context, _, _ string, _ bool, req message.Message) (message.Message, error) {
			gotRequest = req
			return nil, nil
		},
	})

	resp := postJSON(t, srv, "/tell/my-app/instance-1", nil)
	defer resp.Body.Close() //nolint:errcheck

	require.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Nil(t, gotRequest)
}
