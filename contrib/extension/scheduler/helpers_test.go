package scheduler_test

import (
	"context"
	"sync"

	"github.com/go-logr/logr"

	appctx "github.com/TrueBrain/grainmesh/app"
	extctx "github.com/TrueBrain/grainmesh/extension"
	"github.com/TrueBrain/grainmesh/message"
)

// fakeExtensionContext is a minimal extension.Context for testing NewInstance.
type fakeExtensionContext struct {
	appType    string
	instanceID string
}

func (c *fakeExtensionContext) AppType() string     { return c.appType }
func (c *fakeExtensionContext) InstanceID() string  { return c.instanceID }
func (c *fakeExtensionContext) Logger() logr.Logger { return logr.Discard() }

var _ extctx.Context = (*fakeExtensionContext)(nil)

// fakeAppContext is a minimal app.Context that records Tell() calls.
type fakeAppContext struct {
	context.Context

	mu        sync.Mutex
	tellCalls []fakeTellCall
	tellErr   error
}

type fakeTellCall struct {
	AppType    string
	InstanceID string
	Message    message.Message
}

func newFakeAppContext() *fakeAppContext {
	return &fakeAppContext{Context: context.Background()}
}

func (c *fakeAppContext) AppType() string     { return "caller-app" }
func (c *fakeAppContext) InstanceID() string  { return "caller-instance" }
func (c *fakeAppContext) Logger() logr.Logger { return logr.Discard() }

func (c *fakeAppContext) Ask(string, string, message.Message) (message.Message, error) {
	return nil, nil
}

func (c *fakeAppContext) Tell(appType string, instanceID string, msg message.Message) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.tellCalls = append(c.tellCalls, fakeTellCall{AppType: appType, InstanceID: instanceID, Message: msg})
	return c.tellErr
}

func (c *fakeAppContext) AskRaw(string, string, []byte) ([]byte, error) {
	return nil, nil
}

func (c *fakeAppContext) TellRaw(string, string, []byte) error {
	return nil
}

func (c *fakeAppContext) WithoutCancel() appctx.Context {
	return c
}

var _ appctx.Context = (*fakeAppContext)(nil)
