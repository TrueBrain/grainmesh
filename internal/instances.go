package internal

import (
	"context"
	"fmt"
	"sync"

	"github.com/TrueBrain/grainmesh/internal/instance"
	"github.com/TrueBrain/grainmesh/internal/registries"
)

// creationLock guards concurrent creation of a single instance.
//
// refCount tracks how many callers currently hold or are waiting on mu, so
// the map entry is only removed once nobody references it anymore. Without
// this, the entry could be deleted while a waiter still holds a reference to
// it, letting a new caller create a fresh lock and race past the waiter.
type creationLock struct {
	mu       sync.Mutex
	refCount int
}

func (s *System) getInstance(ctx context.Context, appType string, instanceID string) *instance.Instance {
	s.instancesMutex.RLock()
	defer s.instancesMutex.RUnlock()

	return s.instances[appType][instanceID]
}

func (s *System) acquireCreationLock(creationKey string) *creationLock {
	s.instancesMutex.Lock()
	defer s.instancesMutex.Unlock()

	cl, ok := s.creationLocks[creationKey]
	if !ok {
		cl = &creationLock{}
		s.creationLocks[creationKey] = cl
	}
	cl.refCount++

	return cl
}

func (s *System) releaseCreationLock(creationKey string, cl *creationLock) {
	s.instancesMutex.Lock()
	defer s.instancesMutex.Unlock()

	cl.refCount--
	if cl.refCount == 0 {
		delete(s.creationLocks, creationKey)
	}
}

func (s *System) createInstance(ctx context.Context, appType string, instanceID string) (*instance.Instance, error) {
	appConfig, ok := s.apps[appType]
	if !ok {
		return nil, fmt.Errorf("%w: %q", registries.ErrUnknownApp, appType)
	}

	creationKey := appType + "/" + instanceID
	creationLock := s.acquireCreationLock(creationKey)
	creationLock.mu.Lock()
	defer func() {
		creationLock.mu.Unlock()
		s.releaseCreationLock(creationKey, creationLock)
	}()

	// Check first if nobody else created the instance in the meantime.
	s.instancesMutex.RLock()
	if instance, ok := s.instances[appType][instanceID]; ok {
		s.instancesMutex.RUnlock()
		return instance, nil
	}
	s.instancesMutex.RUnlock()

	instance, err := instance.New(ctx, s.logger, s, appConfig, instanceID, s.idleTimeout, &s.instancesWaitGroup, s.extensions)
	if err != nil {
		return nil, err
	}

	s.instancesMutex.Lock()
	defer s.instancesMutex.Unlock()
	s.instances[appType][instanceID] = instance

	return instance, nil
}

func (s *System) ForgetInstance(appType string, instanceID string) {
	s.instancesMutex.Lock()
	defer s.instancesMutex.Unlock()

	delete(s.instances[appType], instanceID)
}

func (s *System) isLocal(ctx context.Context, appType string, instanceID string) bool {
	_, isLocal, err := s.cluster.FindNode(appType, instanceID)
	if err != nil {
		return false
	}

	return isLocal
}
