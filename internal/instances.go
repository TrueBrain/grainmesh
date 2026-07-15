package internal

import (
	"context"
	"fmt"
	"sync"

	"github.com/TrueBrain/grainmesh/internal/instance"
	"github.com/TrueBrain/grainmesh/internal/registries"
)

func (s *System) getInstance(ctx context.Context, appType string, instanceID string) *instance.Instance {
	s.instancesMutex.RLock()
	defer s.instancesMutex.RUnlock()

	return s.instances[appType][instanceID]
}

func (s *System) getCreationLock(creationKey string) *sync.Mutex {
	s.instancesMutex.Lock()
	defer s.instancesMutex.Unlock()

	creationLock, ok := s.creationLocks[creationKey]
	if !ok {
		creationLock = &sync.Mutex{}
		s.creationLocks[creationKey] = creationLock
	}

	return creationLock
}

func (s *System) createInstance(ctx context.Context, appType string, instanceID string) (*instance.Instance, error) {
	appConfig, ok := s.apps[appType]
	if !ok {
		return nil, fmt.Errorf("%w: %q", registries.ErrUnknownApp, appType)
	}

	creationKey := appType + "/" + instanceID
	creationLock := s.getCreationLock(creationKey)
	creationLock.Lock()
	defer creationLock.Unlock()
	defer func() {
		s.instancesMutex.Lock()
		defer s.instancesMutex.Unlock()

		delete(s.creationLocks, creationKey)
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
