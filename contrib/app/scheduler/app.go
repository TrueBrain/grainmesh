package scheduler

import (
	"embed"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/TrueBrain/grainmesh/app"
	"github.com/TrueBrain/grainmesh/contrib/app/scheduler/queue"
	"github.com/TrueBrain/grainmesh/contrib/extension/scheduler"
	"github.com/TrueBrain/grainmesh/contrib/extension/storage"
	"github.com/TrueBrain/grainmesh/message"
)

//go:embed db
var dbSchemas embed.FS

type App struct {
	Storage *storage.Extension

	queue   queue.PriorityQueue
	mutex   sync.Mutex
	timer   *time.Timer
	stopped atomic.Bool
}

func (a *App) OnStart(ctx app.Context) error {
	ctx.Logger().Info("scheduler started")

	if err := a.Storage.Migrate(dbSchemas); err != nil {
		return err
	}

	a.queue = make(queue.PriorityQueue, 0)
	a.timer = time.AfterFunc(time.Second, func() {
		a.dispatchScheduledMessages(ctx.WithoutCancel())
	})
	a.timer.Stop()

	if err := a.LoadFromStorage(ctx); err != nil {
		ctx.Logger().Error(err, "failed to load schedules from storage; starting without schedules")
	}
	return nil
}

func (a *App) OnMessage(ctx app.Context, msg message.Message) (message.Message, error) {
	switch m := msg.(type) {
	case *scheduler.Startup:
		return nil, nil
	case *scheduler.Schedule:
		a.scheduleMessage(ctx, m)
		return nil, nil
	case *scheduler.Clear:
		a.clearScheduledMessages(ctx, m)
		return nil, nil
	default:
		return nil, fmt.Errorf("unknown message type")
	}
}

func (a *App) OnStop(ctx app.Context) error {
	ctx.Logger().Info("scheduler stopped")

	a.stopped.Store(true)

	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.timer.Stop()
	return nil
}

func New() *app.Config {
	return app.NewConfig[*App](
		app.WithName(scheduler.DefaultAppName),
		app.WithoutPassivation(),
	)
}
