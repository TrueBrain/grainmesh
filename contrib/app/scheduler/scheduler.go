package scheduler

import (
	"container/heap"
	"time"

	"github.com/cenkalti/backoff/v5"

	"github.com/TrueBrain/grainmesh/app"
	"github.com/TrueBrain/grainmesh/contrib/app/scheduler/queue"
	"github.com/TrueBrain/grainmesh/contrib/extension/scheduler"
)

func (a *App) scheduleMessage(ctx app.Context, msg *scheduler.Schedule) {
	item := &queue.Item{
		AppType:    msg.AppType,
		InstanceID: msg.InstanceID,
		Message:    msg.Data,
		TriggerAt:  msg.TriggerAt,
	}

	if err := a.persistItemToStorage(ctx, item); err != nil {
		ctx.Logger().Error(err, "failed to persist schedule to storage")
	}

	a.pushItemToQueue(item)
	a.scheduleNextTimer()
}

func (a *App) clearScheduledMessages(ctx app.Context, msg *scheduler.Clear) {
	item := a.removeItemFromQueue(msg.AppType, msg.InstanceID)
	if item == nil {
		return
	}

	if err := a.deleteItemFromStorage(ctx, item); err != nil {
		ctx.Logger().Error(err, "failed to delete schedule from storage")
	}

	a.scheduleNextTimer()
}

func (a *App) removeItemFromQueue(appType, instanceID string) *queue.Item {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	for i, existing := range a.queue {
		if existing.AppType == appType && existing.InstanceID == instanceID {
			return heap.Remove(&a.queue, i).(*queue.Item)
		}
	}
	return nil
}

func (a *App) dispatchScheduledMessages(ctx app.Context) {
	if a.stopped.Load() {
		return
	}

	now := time.Now()

	for a.queueLength() > 0 {
		item := a.popItemFromQueue(now)
		if item == nil {
			break
		}

		go func() {
			a.dispatch(ctx, item)
		}()
	}

	a.scheduleNextTimer()
}

func (a *App) dispatch(ctx app.Context, item *queue.Item) {
	ctx = ctx.WithoutCancel()

	// During node failure, it could be that the application is not available.
	// This should be a short-lived issue, and should restore on its own.
	_, err := backoff.Retry(ctx, func() (bool, error) {
		err := ctx.TellRaw(item.AppType, item.InstanceID, item.Message)
		return true, err
	}, backoff.WithBackOff(backoff.NewExponentialBackOff()), backoff.WithMaxElapsedTime(time.Minute))
	if err != nil {
		ctx.Logger().Error(err, "failed to dispatch scheduled message to instance", "appType", item.AppType, "instanceID", item.InstanceID)
	}

	if err := a.deleteItemFromStorage(ctx, item); err != nil {
		ctx.Logger().Error(err, "failed to delete schedule from storage")
	}
}

func (a *App) scheduleNextTimer() {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.timer.Stop()

	if a.stopped.Load() || len(a.queue) == 0 {
		return
	}

	delay := time.Until(a.queue[0].TriggerAt)
	if delay < 0 {
		// In theory this shouldn't happen, but to ensure the timer always work,
		// make sure the delay is never negative.
		delay = time.Second
	}

	a.timer.Reset(delay)
}

func (a *App) pushItemToQueue(item *queue.Item) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	// Remove any existing entry from the heap.
	for i, existing := range a.queue {
		if existing.AppType == item.AppType && existing.InstanceID == item.InstanceID {
			heap.Remove(&a.queue, i)
			break
		}
	}

	heap.Push(&a.queue, item)
}

func (a *App) popItemFromQueue(now time.Time) *queue.Item {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	if len(a.queue) == 0 {
		return nil
	}

	item := a.queue[0]
	if item.TriggerAt.After(now) {
		return nil
	}

	heap.Pop(&a.queue)
	return item
}

func (a *App) queueLength() int {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	return len(a.queue)
}
