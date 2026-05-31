package internal

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/TrueBrain/grainmesh/internal/message"
)

func (s *System) dispatch(ctx context.Context, appType string, instanceID string, waitForResponse bool, request message.Message) (response message.Message, err error) {
	instance := s.getInstance(ctx, appType, instanceID)
	if instance == nil {
		var err error
		instance, err = s.createInstance(ctx, appType, instanceID)
		if err != nil {
			return nil, err
		}
	}

	return instance.Dispatch(ctx, waitForResponse, request)
}

func (s *System) dispatchRemote(ctx context.Context, address string, appType string, instanceID string, waitForResponse bool, data []byte) ([]byte, error) {
	var url string
	if waitForResponse {
		url = fmt.Sprintf("http://%s/ask/%s/%s", address, appType, instanceID)
	} else {
		url = fmt.Sprintf("http://%s/tell/%s/%s", address, appType, instanceID)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSendFailed, err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSendFailed, err)
	}
	defer resp.Body.Close() //nolint:errcheck

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: remote node returned status: %v", ErrSendFailed, resp.Status)
	}

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSendFailed, err)
	}

	return respBytes, nil
}
