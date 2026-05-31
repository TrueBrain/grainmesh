package instance_test

import (
	"errors"
	"sync"

	"github.com/TrueBrain/grainmesh/app"
	"github.com/TrueBrain/grainmesh/internal/message"
)

// Sentinel errors used only in instance tests (not exported).
var (
	errTestStartFailed  = errors.New("test: OnStart failed")
	errTestStartPanic   = errors.New("test: OnStart panic")
	errTestMessagePanic = errors.New("test: OnMessage panic")
	errTestStopFailed   = errors.New("test: OnStop failed")
	errTestStopPanic    = errors.New("test: OnStop panic")
)

// instTestPing and instTestPong are small message types used only in instance tests.
type instTestPing struct {
	Text string `json:"text"`
}

type instTestPong struct {
	AppType    string `json:"appType"`
	InstanceID string `json:"instanceId"`
	Text       string `json:"text"`
}

var _ = message.Register[instTestPing]("instance_test")
var _ = message.Register[instTestPong]("instance_test")

// pingPongApp replies to instTestPing with instTestPong and records lifecycle calls.
type pingPongApp struct {
	started bool
	stopped bool
}

func (a *pingPongApp) OnStart(ctx app.Context) error {
	a.started = true
	return nil
}

func (a *pingPongApp) OnMessage(ctx app.Context, msg message.Message) (message.Message, error) {
	ping, ok := msg.(*instTestPing)
	if !ok {
		return nil, nil
	}
	return &instTestPong{
		AppType:    ctx.AppType(),
		InstanceID: ctx.InstanceID(),
		Text:       ping.Text,
	}, nil
}

func (a *pingPongApp) OnStop(ctx app.Context) error {
	a.stopped = true
	return nil
}

// captureContextApp exposes the app.Context passed to OnStart for interface-only tests.
type captureContextApp struct {
	ctxCh chan app.Context
}

func (a *captureContextApp) OnStart(ctx app.Context) error {
	if a.ctxCh == nil {
		a.ctxCh = make(chan app.Context, 1)
	}
	a.ctxCh <- ctx
	return nil
}

func (a *captureContextApp) OnMessage(app.Context, message.Message) (message.Message, error) {
	return nil, nil
}

func (a *captureContextApp) OnStop(app.Context) error { return nil }

type failStartApp struct{}

func (failStartApp) OnStart(app.Context) error { return errTestStartFailed }
func (failStartApp) OnMessage(app.Context, message.Message) (message.Message, error) {
	return nil, nil
}
func (failStartApp) OnStop(app.Context) error { return nil }

type panicStartApp struct{}

func (panicStartApp) OnStart(app.Context) error { panic(errTestStartPanic) }
func (panicStartApp) OnMessage(app.Context, message.Message) (message.Message, error) {
	return nil, nil
}
func (panicStartApp) OnStop(app.Context) error { return nil }

type panicMessageApp struct{}

func (panicMessageApp) OnStart(app.Context) error { return nil }
func (panicMessageApp) OnMessage(app.Context, message.Message) (message.Message, error) {
	panic(errTestMessagePanic)
}
func (panicMessageApp) OnStop(app.Context) error { return nil }

type stopErrorApp struct{}

func (stopErrorApp) OnStart(app.Context) error { return nil }
func (stopErrorApp) OnMessage(app.Context, message.Message) (message.Message, error) {
	return nil, nil
}
func (stopErrorApp) OnStop(app.Context) error { return errTestStopFailed }

// panicStopApp panics in OnStop to exercise shutdown recovery.
type panicStopApp struct {
	onStopCalled bool
}

func (panicStopApp) OnStart(app.Context) error { return nil }
func (panicStopApp) OnMessage(app.Context, message.Message) (message.Message, error) {
	return nil, nil
}
func (a *panicStopApp) OnStop(app.Context) error {
	a.onStopCalled = true
	panic(errTestStopPanic)
}

// messageGate lets tests block OnMessage and release it safely (including from t.Cleanup).
type messageGate struct {
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func newMessageGate() *messageGate {
	return &messageGate{
		entered: make(chan struct{}, 1),
		release: make(chan struct{}),
	}
}

func (g *messageGate) signalEntered() {
	select {
	case g.entered <- struct{}{}:
	default:
	}
}

func (g *messageGate) unblock() {
	g.once.Do(func() { close(g.release) })
}

// blockingMessageApp blocks in OnMessage until its gate is unblocked.
type blockingMessageApp struct {
	gate *messageGate
}

func (a *blockingMessageApp) OnStart(app.Context) error { return nil }
func (a *blockingMessageApp) OnMessage(app.Context, message.Message) (message.Message, error) {
	if a.gate != nil {
		a.gate.signalEntered()
		<-a.gate.release
	}
	return nil, nil
}
func (a *blockingMessageApp) OnStop(app.Context) error { return nil }
