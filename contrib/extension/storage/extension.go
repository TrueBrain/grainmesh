package storage

import (
	"github.com/TrueBrain/grainmesh/extension"
)

func New() *Extension {
	return &Extension{}
}

func (e *Extension) NewInstance(eCtx extension.Context) (extension.Extension, error) {
	return NewStorage(
		eCtx.Logger(),
		eCtx.AppType(),
		eCtx.InstanceID(),
	)
}

func (e *Extension) Stop(eCtx extension.Context) error {
	return e.Close()
}

var _ extension.Extension = (*Extension)(nil)
