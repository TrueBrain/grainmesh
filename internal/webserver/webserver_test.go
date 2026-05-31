package webserver_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh/internal/message"
	"github.com/TrueBrain/grainmesh/internal/webserver"
)

// wsTestPing is a small registered message used only in webserver tests.
type wsTestPing struct {
	Text string `json:"text"`
}

// wsTestPong is the reply used in success-path handler tests.
type wsTestPong struct {
	Echo string `json:"echo"`
}

var _ = message.Register[wsTestPing]("webserver_test")
var _ = message.Register[wsTestPong]("webserver_test")

// testServerOptions configures a Server under test. Zero values pick sensible defaults.
type testServerOptions struct {
	isLocal  webserver.IsLocalFn
	dispatch webserver.DispatchFn
}

func startTestServer(t *testing.T, opts testServerOptions) *webserver.Server {
	t.Helper()

	isLocal := opts.isLocal
	if isLocal == nil {
		isLocal = func(context.Context, string, string) bool { return true }
	}

	dispatch := opts.dispatch
	if dispatch == nil {
		dispatch = func(context.Context, string, string, bool, message.Message) (message.Message, error) {
			return nil, nil
		}
	}

	srv := webserver.New(logr.Discard(), "127.0.0.1", "0", isLocal, dispatch)
	require.NoError(t, srv.Start(t.Context()), "failed to start test webserver")

	t.Cleanup(func() {
		srv.Shutdown(t.Context())
	})

	return srv
}

func serverURL(srv *webserver.Server, path string) string {
	return fmt.Sprintf("http://127.0.0.1:%s%s", srv.Port(), path)
}

func postJSON(t *testing.T, srv *webserver.Server, path string, body []byte) *http.Response {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, serverURL(srv, path), bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	return resp
}

func readResponseBody(t *testing.T, resp *http.Response) []byte {
	t.Helper()
	defer resp.Body.Close() //nolint:errcheck

	data, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return data
}

func TestServer_startAssignsListeningPort(t *testing.T) {
	t.Parallel()

	srv := startTestServer(t, testServerOptions{})

	port := srv.Port()
	require.NotEmpty(t, port)
	assert.NotEqual(t, "0", port, "ephemeral port should replace requested port 0")
}

func TestServer_shutdownAllowsCleanRestart(t *testing.T) {
	t.Parallel()

	srv := webserver.New(logr.Discard(), "127.0.0.1", "0",
		func(context.Context, string, string) bool { return true },
		func(context.Context, string, string, bool, message.Message) (message.Message, error) {
			return nil, nil
		},
	)

	require.NoError(t, srv.Start(t.Context()))
	firstPort := srv.Port()
	srv.Shutdown(t.Context())

	require.NoError(t, srv.Start(t.Context()))
	t.Cleanup(func() { srv.Shutdown(t.Context()) })

	assert.NotEmpty(t, srv.Port())
	// A new listener may reuse the same ephemeral port; we only assert Start works again.
	_ = firstPort
}
