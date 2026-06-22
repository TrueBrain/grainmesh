package instance

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"time"

	"github.com/go-logr/logr"

	"github.com/TrueBrain/grainmesh/app"
	grainext "github.com/TrueBrain/grainmesh/extension"
	internalapp "github.com/TrueBrain/grainmesh/internal/app"
	"github.com/TrueBrain/grainmesh/internal/extension"
	"github.com/TrueBrain/grainmesh/internal/message"
	"github.com/TrueBrain/grainmesh/internal/system"
)

// Instance represents a running application Instance.
type Instance struct {
	app.Interface

	config      *internalapp.Config
	system      system.System
	idleTimeout time.Duration
	waitGroup   *sync.WaitGroup

	cancel     context.CancelFunc
	mailbox    chan envelope
	extensions []extension.ExtensionField
	registeredExtensions map[reflect.Type]grainext.Extension
}

// envelope wraps a request to an application instance.
type envelope struct {
	Request  message.Message
	Response chan<- responseType
}

// response from the application instance.
type responseType struct {
	Response message.Message
	Error    error
}

var (
	ErrStartPanic       = errors.New("OnStart() panicked")
	ErrHandlePanic      = errors.New("OnMessage() panicked")
	ErrInitializeFailed = errors.New("failed to initialize instance")
	ErrExtensionFailed  = errors.New("failed to initialize extension")
	ErrInstanceStopped  = errors.New("instance stopped")
	ErrUnknownAction    = errors.New("unknown action")
	ErrInvalidPayload   = errors.New("invalid payload")
)

func New(
	ctx context.Context,
	logger logr.Logger,
	system system.System,
	config *internalapp.Config,
	id string,
	idleTimeout time.Duration,
	waitGroup *sync.WaitGroup,
	globalExtensions map[reflect.Type]grainext.Extension,
) (*Instance, error) {
	ctx, cancel := context.WithCancel(context.WithoutCancel(ctx))

	ctx = context.WithValue(ctx, cxAppType{}, config.Name)
	ctx = context.WithValue(ctx, cxInstanceID{}, id)
	ctx = context.WithValue(ctx, cxLogger{}, logger.WithName(config.Name).WithValues("id", id))

	aCtx := &instanceContext{
		Context: ctx,
		system:  system,
	}

	appValue := reflect.New(config.AppType)
	if err := extension.InjectExtensions(aCtx, appValue.Elem(), config.ExtensionFields, globalExtensions); err != nil {
		cancel()
		return nil, fmt.Errorf("%w: %w", ErrExtensionFailed, err)
	}

	instance := &Instance{
		Interface: appValue.Interface().(app.Interface),

		config:      config,
		system:      system,
		idleTimeout: idleTimeout,
		waitGroup:   waitGroup,

		cancel:     cancel,
		mailbox:    make(chan envelope, 100),
		extensions: config.ExtensionFields,
		registeredExtensions: globalExtensions,
	}

	if err := instance.Start(aCtx); err != nil {
		cancel()
		return nil, fmt.Errorf("%w: %w", ErrInitializeFailed, err)
	}

	go instance.loop(aCtx)
	return instance, nil
}

func (i *Instance) Start(ctx *instanceContext) (err error) {
	defer func() {
		if r := recover(); r != nil {
			if recoverErr, ok := r.(error); ok {
				err = fmt.Errorf("%w: %w", ErrStartPanic, recoverErr)
			} else {
				err = fmt.Errorf("%w: %v", ErrStartPanic, r)
			}
		}
	}()

	err = i.OnStart(ctx)
	return
}

func (i *Instance) Stop() {
	i.cancel()
}

func (i *Instance) Handle(ctx *instanceContext, msg message.Message) (response message.Message, err error) {
	defer func() {
		if r := recover(); r != nil {
			if recoverErr, ok := r.(error); ok {
				err = fmt.Errorf("%w: %w", ErrHandlePanic, recoverErr)
			} else {
				err = fmt.Errorf("%w: %v", ErrHandlePanic, r)
			}
		}
	}()

	response, err = i.OnMessage(ctx, msg)
	return
}

func (i *Instance) loop(ctx *instanceContext) {
	i.waitGroup.Add(1)
	defer i.waitGroup.Done()

	defer func() {
		for env := range i.mailbox {
			env.Response <- responseType{
				Error: ErrInstanceStopped,
			}
			close(env.Response)
		}
	}()
	defer func() {
		if err := extension.StopExtensions(ctx, reflect.ValueOf(i.Interface).Elem(), i.extensions, i.registeredExtensions); err != nil {
			ctx.Logger().Error(err, "failed to stop extensions")
		}
	}()
	defer func() {
		defer func() {
			if r := recover(); r != nil {
				if recoverErr, ok := r.(error); ok {
					ctx.Logger().Error(recoverErr, "OnStop() panicked")
				} else {
					ctx.Logger().Error(fmt.Errorf("%v", r), "OnStop() panicked")
				}
			}
		}()

		close(i.mailbox)
		if err := i.OnStop(ctx); err != nil {
			ctx.Logger().Error(err, "application instance failed to stop")
		}
	}()
	defer i.system.ForgetInstance(ctx.AppType(), ctx.InstanceID())

	timer := time.NewTimer(i.idleTimeout)
	defer timer.Stop()

	if !i.config.EnablePassivation {
		timer.Stop()
	}

	for {
		// After Stop(), finish the current message but do not start another one.
		if ctx.Err() != nil {
			return
		}

		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			return
		case env := <-i.mailbox:
			if i.config.EnablePassivation {
				timer.Reset(i.idleTimeout)
			}

			resp, err := i.Handle(ctx, env.Request)
			if env.Response != nil {
				env.Response <- responseType{
					Response: resp,
					Error:    err,
				}
				close(env.Response)
			}
		}
	}
}

func (i *Instance) Dispatch(ctx context.Context, waitForResponse bool, request message.Message) (response message.Message, err error) {
	var respCh chan responseType
	if waitForResponse {
		respCh = make(chan responseType, 1)
	} else {
		respCh = nil
	}

	select {
	case i.mailbox <- envelope{
		Request:  request,
		Response: respCh,
	}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	if respCh == nil {
		return nil, nil
	}

	select {
	case res := <-respCh:
		return res.Response, res.Error
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
