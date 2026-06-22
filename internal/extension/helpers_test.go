package extension_test

import (
	"errors"
	"sync"

	"github.com/go-logr/logr"

	"github.com/TrueBrain/grainmesh/extension"
)

var (
	errTestNewInstance = errors.New("test: NewInstance failed")
	errTestStop        = errors.New("test: Stop failed")
)

type testContext struct {
	appType    string
	instanceID string
	logger     logr.Logger
}

func (c testContext) AppType() string     { return c.appType }
func (c testContext) InstanceID() string  { return c.instanceID }
func (c testContext) Logger() logr.Logger { return c.logger }

type testExtension struct {
	Marker     string
	AppType    string
	InstanceID string

	mu    sync.Mutex
	stops []stopRecord
}

func (e *testExtension) NewInstance(eCtx extension.Context) (extension.Extension, error) {
	return &testExtension{
		Marker:     "created",
		AppType:    eCtx.AppType(),
		InstanceID: eCtx.InstanceID(),
	}, nil
}

func (e *testExtension) Stop(eCtx extension.Context) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.stops = append(e.stops, stopRecord{
		AppType:    eCtx.AppType(),
		InstanceID: eCtx.InstanceID(),
	})
	return nil
}

func (e *testExtension) stopCount() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.stops)
}

var _ extension.Extension = (*testExtension)(nil)

type otherExtension struct {
	Marker  string
	stopped bool
}

func (e *otherExtension) NewInstance(extension.Context) (extension.Extension, error) {
	return &otherExtension{Marker: "other"}, nil
}

func (e *otherExtension) Stop(extension.Context) error {
	e.stopped = true
	return nil
}

var _ extension.Extension = (*otherExtension)(nil)

type failingExtension struct{}

func (failingExtension) NewInstance(extension.Context) (extension.Extension, error) {
	return nil, errTestNewInstance
}

func (failingExtension) Stop(extension.Context) error {
	return nil
}

var _ extension.Extension = (*failingExtension)(nil)

type stopRecord struct {
	AppType    string
	InstanceID string
}

type failingStopExtension struct {
	dummy int
}

func (e *failingStopExtension) NewInstance(extension.Context) (extension.Extension, error) {
	return &failingStopExtension{}, nil
}

func (e *failingStopExtension) Stop(extension.Context) error {
	return errTestStop
}

var _ extension.Extension = (*failingStopExtension)(nil)

type testGlobalExtension struct {
	Marker string
}

func (e *testGlobalExtension) NewInstance(extension.Context) (extension.Extension, error) {
	return e, nil
}

func (e *testGlobalExtension) Stop(extension.Context) error {
	return nil
}

var _ extension.Extension = (*testGlobalExtension)(nil)

type otherGlobalExtension struct {
	Marker string
}

func (e *otherGlobalExtension) NewInstance(extension.Context) (extension.Extension, error) {
	return e, nil
}

func (e *otherGlobalExtension) Stop(extension.Context) error {
	return nil
}

var _ extension.Extension = (*otherGlobalExtension)(nil)
