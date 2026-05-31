package scheduler

import (
	"time"

	"github.com/TrueBrain/grainmesh/app"
)

func (a *App) LoadFromStorage(ctx app.Context) error {
	rows, err := a.Storage.QueryContext(ctx, "SELECT appType, instanceId, message, trigger_at FROM schedules")
	if err != nil {
		return err
	}
	defer rows.Close() //nolint:errcheck

	loaded := 0
	for rows.Next() {
		var appType string
		var instanceID string
		var message []byte
		var triggerAt time.Time
		if err := rows.Scan(&appType, &instanceID, &message, &triggerAt); err != nil {
			ctx.Logger().Error(err, "failed to scan schedule from storage; skipping entry")
			continue
		}

		a.pushItemToQueue(&Item{
			appType:    appType,
			instanceID: instanceID,
			message:    message,
			triggerAt:  triggerAt,
		})
		loaded++
	}

	ctx.Logger().Info("loaded schedules from storage", "count", loaded)
	a.scheduleNextTimer()

	return nil
}

func (a *App) persistItemToStorage(ctx app.Context, item *Item) error {
	_, err := a.Storage.ExecContext(
		ctx,
		"INSERT OR REPLACE INTO schedules (appType, instanceId, message, trigger_at) VALUES (?, ?, ?, ?)",
		item.appType,
		item.instanceID,
		item.message,
		item.triggerAt,
	)
	return err
}

func (a *App) deleteItemFromStorage(ctx app.Context, item *Item) error {
	_, err := a.Storage.ExecContext(
		ctx,
		"DELETE FROM schedules WHERE appType = ? AND instanceId = ?",
		item.appType,
		item.instanceID,
	)
	return err
}
