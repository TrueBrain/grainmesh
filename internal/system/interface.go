package system

//go:generate go run go.uber.org/mock/mockgen -typed -destination=mock/system_mock.go -package=systemmock . System

import (
	"context"

	"github.com/TrueBrain/grainmesh/internal/message"
)

type System interface {
	Send(ctx context.Context, appType string, instanceID string, waitForAnswer bool, request message.Message) (response message.Message, err error)
	SendRaw(ctx context.Context, appType string, instanceID string, waitForAnswer bool, data []byte) ([]byte, error)

	ForgetInstance(appType string, instanceID string)
}
