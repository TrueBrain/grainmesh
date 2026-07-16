package internal

import (
	"context"
	"fmt"
	"reflect"
	"sync"
	"time"

	"github.com/go-logr/logr"

	grainext "github.com/TrueBrain/grainmesh/extension"
	internalapp "github.com/TrueBrain/grainmesh/internal/app"
	internalcluster "github.com/TrueBrain/grainmesh/internal/cluster"
	"github.com/TrueBrain/grainmesh/internal/instance"
	"github.com/TrueBrain/grainmesh/internal/webserver"
)

type InstanceMap map[string]*instance.Instance

type System struct {
	logger  logr.Logger
	cluster *internalcluster.Service
	server  *webserver.Server

	gracefulTimeout time.Duration
	idleTimeout     time.Duration
	sendTimeout     time.Duration

	instancesMutex     sync.RWMutex
	instancesWaitGroup sync.WaitGroup
	instances          map[string]InstanceMap
	creationLocks      map[string]*creationLock

	apps map[string]*internalapp.Config

	extensions map[reflect.Type]grainext.Extension
}

// New creates a new System.
func New(logger logr.Logger, opts ...Option) (*System, error) {
	config := DefaultConfig()

	for _, opt := range opts {
		opt(config)
	}

	instanceMap := make(map[string]InstanceMap)
	apps := make(map[string]*internalapp.Config, len(config.Apps))
	appTypes := make([]string, 0, len(config.Apps))
	for _, appConfig := range config.Apps {
		apps[appConfig.Name] = appConfig

		instanceMap[appConfig.Name] = make(InstanceMap)
		appTypes = append(appTypes, appConfig.Name)
	}

	logger.Info("registered applications", "apps", appTypes)

	system := &System{
		logger:        logger,
		instances:     instanceMap,
		creationLocks: make(map[string]*creationLock),
		apps:          apps,

		gracefulTimeout: config.GracefulTimeout,
		idleTimeout:     config.IdleTimeout,
		sendTimeout:     config.SendTimeout,
		extensions:      config.Extensions,
	}

	if config.IsPassiveNode {
		if len(appTypes) > 0 {
			return nil, fmt.Errorf("passive node cannot introduce apps")
		}
	} else {
		if config.WebServerPort == "" {
			return nil, fmt.Errorf("web-server port is required for active node")
		}

		system.server = webserver.New(logger.WithName("webserver"), config.WebServerAddress, config.WebServerPort, system.isLocal, system.dispatch)

		internalcluster.WithApps(appTypes...)(config.ClusterConfig)
		internalcluster.WithRebalanceFn(system.Rebalance)(config.ClusterConfig)
	}

	c, err := internalcluster.New(logger.WithName("cluster"), config.ClusterConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to init cluster: %w", err)
	}

	system.cluster = c
	return system, nil
}

// Start listens on the configured address.
func (s *System) Start(ctx context.Context) error {
	s.logger.Info("starting node ...")

	if s.server != nil {
		if err := s.server.Start(ctx); err != nil {
			return fmt.Errorf("failed to start webserver: %w", err)
		}

		// The webserver might be started on port 0, meaning it gets dynamically
		// assigned. Forward the actual port used to the cluster, so the node can
		// announce it correctly to other nodes.
		s.cluster.SetNodePort(s.server.Port())
	}

	if err := s.cluster.Start(ctx); err != nil {
		return fmt.Errorf("failed to start cluster: %w", err)
	}

	return nil
}

// Shutdown stops the HTTP server.
func (s *System) Shutdown(ctx context.Context) {
	s.logger.Info("shutting down node ...")

	ctx, cancel := context.WithTimeout(ctx, s.gracefulTimeout)
	defer cancel()

	s.cluster.Shutdown(ctx)

	// Wait for all instances to stop.
	c := make(chan struct{})
	go func() {
		s.instancesWaitGroup.Wait()
		close(c)
	}()
	select {
	case <-ctx.Done():
		s.logger.Error(ctx.Err(), "timeout waiting on instances shutting down")
	case <-c:
	}

	if s.server != nil {
		s.server.Shutdown(ctx)
	}

	s.logger.Info("node stopped")
}

// ClusterPort returns the port the cluster is using for in-cluster communication.
//
// This is -not- the WebServerPort, which is used for HTTP communication. This is
// however the port that should be used for bootstrapping.
func (s *System) ClusterPort() int {
	return s.cluster.LocalPort()
}

// WaitForNodes blocks until at least n nodes are in the cluster or ctx is cancelled.
func (s *System) WaitForNodes(ctx context.Context, n int) error {
	return s.cluster.WaitForNodes(ctx, n)
}
