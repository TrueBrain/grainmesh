package scheduler_test

import (
	"context"
	"database/sql"
	"sync"
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/require"

	appctx "github.com/TrueBrain/grainmesh/app"
	"github.com/TrueBrain/grainmesh/contrib/extension/storage"
	"github.com/TrueBrain/grainmesh/message"
)

// fakeContext is a minimal app.Context implementation for testing.
type fakeContext struct {
	context.Context

	appType    string
	instanceID string

	mu        sync.Mutex
	tellCalls []fakeTellCall
	tellErr   error
}

type fakeTellCall struct {
	AppType    string
	InstanceID string
	Payload    []byte
}

func newFakeContext() *fakeContext {
	return &fakeContext{
		Context:    context.Background(),
		appType:    "scheduler-test",
		instanceID: "default",
	}
}

func (c *fakeContext) AppType() string     { return c.appType }
func (c *fakeContext) InstanceID() string  { return c.instanceID }
func (c *fakeContext) Logger() logr.Logger { return logr.Discard() }

func (c *fakeContext) Ask(string, string, message.Message) (message.Message, error) {
	return nil, nil
}

func (c *fakeContext) Tell(string, string, message.Message) error {
	return nil
}

func (c *fakeContext) AskRaw(string, string, []byte) ([]byte, error) {
	return nil, nil
}

func (c *fakeContext) TellRaw(appType string, instanceID string, payload []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.tellCalls = append(c.tellCalls, fakeTellCall{AppType: appType, InstanceID: instanceID, Payload: payload})
	return c.tellErr
}

func (c *fakeContext) WithoutCancel() appctx.Context {
	return c
}

func (c *fakeContext) callCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return len(c.tellCalls)
}

var _ appctx.Context = (*fakeContext)(nil)

// newTestStorage returns an in-memory storage.Extension without any schema
// applied, so OnStart() can run its own embedded migration against it.
func newTestStorage(t *testing.T) *storage.Extension {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	// An in-memory sqlite database is scoped to a single connection, so the
	// pool must never hand out more than one (mirrors NewStorage in production).
	db.SetMaxOpenConns(1)

	t.Cleanup(func() {
		_ = db.Close()
	})

	return &storage.Extension{DB: db}
}

func scheduleCount(t *testing.T, ext *storage.Extension) int {
	t.Helper()

	row := ext.QueryRow("SELECT COUNT(*) FROM schedules")
	var count int
	require.NoError(t, row.Scan(&count))
	return count
}
