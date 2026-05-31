package scheduler

import (
	"time"

	"github.com/TrueBrain/grainmesh/app"
	"github.com/TrueBrain/grainmesh/message"
)

type Extension struct {
	scheduler  string
	appType    string
	instanceID string
}

// Schedule schedules a message to be sent to the application instance after a delay.
//
// The msg can be any message that is registered, and will be delivered to the
// OnMessage() method of the application instance.
//
// An application instance can only have a single scheduled message pending; calling
// this function again before the previous message has been delivered will
// cancel the previous message and schedule the new message.
func (e *Extension) Schedule(ctx app.Context, delay time.Duration, msg message.Message) {
	data, err := message.ToJson(msg)
	if err != nil {
		ctx.Logger().Error(err, "failed to serialize message")
		return
	}

	// TODO -- Retry if scheduling is failing.
	err = ctx.Tell(DefaultAppName, e.scheduler, &Schedule{
		AppType:    e.appType,
		InstanceID: e.instanceID,
		Data:       data,
		TriggerAt:  time.Now().Add(delay),
	})
	if err != nil {
		ctx.Logger().Error(err, "failed to schedule message")
	}
}

// Clear clears the scheduled message for the application instance.
//
// If no message is scheduled, this is a no-op.
func (e *Extension) Clear(ctx app.Context) {
	err := ctx.Tell(DefaultAppName, e.scheduler, &Clear{
		AppType:    e.appType,
		InstanceID: e.instanceID,
	})
	if err != nil {
		ctx.Logger().Error(err, "failed to clear scheduled message")
	}
}
