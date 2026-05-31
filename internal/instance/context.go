package instance

import (
	"context"

	"github.com/go-logr/logr"

	"github.com/TrueBrain/grainmesh/app"
	"github.com/TrueBrain/grainmesh/internal/message"
	"github.com/TrueBrain/grainmesh/internal/system"
)

type instanceContext struct {
	context.Context

	system system.System
}

func (c *instanceContext) AppType() string {
	return c.Value(cxAppType{}).(string)
}
func (c *instanceContext) InstanceID() string {
	return c.Value(cxInstanceID{}).(string)
}
func (c *instanceContext) Logger() logr.Logger {
	return c.Value(cxLogger{}).(logr.Logger)
}
func (c *instanceContext) Ask(appType string, instanceID string, request message.Message) (response message.Message, err error) {
	return c.system.Send(c, appType, instanceID, true, request)
}
func (c *instanceContext) AskRaw(appType string, instanceID string, requestPayload []byte) (responsePayload []byte, err error) {
	return c.system.SendRaw(c, appType, instanceID, true, requestPayload)
}
func (c *instanceContext) Tell(appType string, instanceID string, request message.Message) error {
	_, err := c.system.Send(c, appType, instanceID, false, request)
	return err
}
func (c *instanceContext) TellRaw(appType string, instanceID string, requestPayload []byte) error {
	_, err := c.system.SendRaw(c, appType, instanceID, false, requestPayload)
	return err
}
func (c *instanceContext) WithoutCancel() app.Context {
	return &instanceContext{
		Context: context.WithoutCancel(c.Context),
		system:  c.system,
	}
}

var _ app.Context = (*instanceContext)(nil)

type cxAppType struct{}
type cxInstanceID struct{}
type cxLogger struct{}
