package scheduler

import (
	"context"

	"github.com/TrueBrain/grainmesh"
	"github.com/TrueBrain/grainmesh/extension"
)

const (
	DefaultAppName    = "scheduler"
	DefaultInstanceID = "default"
)

func New() *Extension {
	return &Extension{}
}

func (e *Extension) NewInstance(eCtx extension.Context) (extension.Extension, error) {
	return &Extension{
		scheduler:  DefaultInstanceID,
		appType:    eCtx.AppType(),
		instanceID: eCtx.InstanceID(),
	}, nil
}

func (e *Extension) Stop(eCtx extension.Context) error {
	return nil
}

// Startup ensures the default scheduler is started.
//
// If the scheduler isn't running in the cluster yet, this will make sure it
// is started. And otherwise this is a no-op.
func StartDefaultScheduler(ctx context.Context, system grainmesh.System) error {
	return system.Tell(ctx, DefaultAppName, DefaultInstanceID, &Startup{})
}

var _ extension.Extension = (*Extension)(nil)
