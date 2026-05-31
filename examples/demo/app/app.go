package app

import (
	"fmt"
	"time"

	"github.com/TrueBrain/grainmesh/app"
	"github.com/TrueBrain/grainmesh/contrib/extension/scheduler"
	"github.com/TrueBrain/grainmesh/examples/demo/messages"
	"github.com/TrueBrain/grainmesh/message"
)

type App struct {
	Scheduler *scheduler.Extension
}

func (a *App) OnStart(ctx app.Context) error {
	// Do any setup here.

	ctx.Logger().Info("DemoApp started", "id", ctx.InstanceID())

	return nil
}

func (a *App) OnMessage(ctx app.Context, msg message.Message) (message.Message, error) {
	// Here is where you handle incoming messages. Each message needs to be registered (see messages/hello.go).

	switch m := msg.(type) {
	case *messages.HelloRequest:
		// Show that we received the message.
		ctx.Logger().Info("DemoApp handling Hello", "id", ctx.InstanceID(), "text", m.Text)

		// Schedule the same message back to our self with another text.
		a.Scheduler.Schedule(ctx, time.Second*5, messages.ScheduledMessage{Text: "Scheduled!"})

		// And respond to the request.
		return messages.HelloResponse{Text: "Hello response!"}, nil

	case *messages.ScheduledMessage:
		// Show that we received the scheduled message.
		ctx.Logger().Info("DemoApp handling Scheduled", "id", ctx.InstanceID(), "text", m.Text)
		return nil, nil

	default:
		return nil, fmt.Errorf("unknown message type")
	}
}

func (a *App) OnStop(ctx app.Context) error {
	// Do any cleanup here.

	ctx.Logger().Info("DemoApp stopped", "id", ctx.InstanceID())

	// Note: t is not advised to wait with storing your state in the `OnStop()`,
	// as a process can (however unlikely) terminated unexpectedly.
	// It is better to store the state on state change in OnMessage().
	return nil
}

func New() *app.Config {
	return app.NewConfig[*App](
		app.WithName("demo"),
	)
}
