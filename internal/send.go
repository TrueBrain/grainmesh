package internal

import (
	"context"
	"errors"
	"fmt"

	"github.com/TrueBrain/grainmesh/internal/message"
)

var (
	ErrSendFailed = errors.New("failed to send message")
)

// Send sends a message to another application instance.
//
// If waitForResponse is true, Send() will wait for a response.
//
// Sending a message to yourself will result in a timeout. Use the scheduler instead.
func (s *System) Send(ctx context.Context, appType string, instanceID string, waitForResponse bool, request message.Message) (message.Message, error) {
	if err := message.IsRegistered(request); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSendFailed, err)
	}

	address, isLocal, err := s.cluster.FindNode(appType, instanceID)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSendFailed, err)
	}

	ctx, cancel := context.WithTimeout(ctx, s.sendTimeout)
	defer cancel()

	if isLocal {
		// If it is a local message, it can be processed without encoding/decoding to JSON.
		return s.dispatch(ctx, appType, instanceID, waitForResponse, request)
	}

	data, err := message.ToJson(request)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSendFailed, err)
	}

	respBytes, err := s.dispatchRemote(ctx, address, appType, instanceID, waitForResponse, data)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSendFailed, err)
	}

	return message.FromJson(respBytes)
}

// SendRaw sends a raw message to another application instance.
//
// If waitForResponse is true, Send() will wait for a response.
func (s *System) SendRaw(ctx context.Context, appType string, instanceID string, waitForResponse bool, data []byte) ([]byte, error) {
	address, isLocal, err := s.cluster.FindNode(appType, instanceID)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSendFailed, err)
	}

	ctx, cancel := context.WithTimeout(ctx, s.sendTimeout)
	defer cancel()

	if isLocal {
		request, err := message.FromJson(data)
		if err != nil {
			return nil, err
		}

		response, err := s.dispatch(ctx, appType, instanceID, waitForResponse, request)
		if err != nil {
			return nil, err
		}

		return message.ToJson(response)
	}

	return s.dispatchRemote(ctx, address, appType, instanceID, waitForResponse, data)
}
