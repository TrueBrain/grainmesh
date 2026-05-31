package cluster

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/buraksezer/consistent"
	"github.com/go-logr/logr"
	"github.com/hashicorp/memberlist"
)

type Node struct {
	*memberlist.Node

	meta Metadata
}

// Service manages the cluster membership and consistent hash ring.
type Service struct {
	logger logr.Logger
	config *Config

	memberlist *memberlist.Memberlist

	nodeAppTypesMutex sync.RWMutex
	nodeAppTypes      map[string]*consistent.Consistent

	membersMutex sync.Mutex
	members      map[string]*Node

	clusterSizeCh chan struct{}

	localName   string
	rebalanceFn func(appType string)
}

// New creates a new Cluster Service.
func New(logger logr.Logger, config *Config) (*Service, error) {
	config.Memberlist.Logger = slog.NewLogLogger(logr.ToSlogHandler(logr.Discard()), slog.LevelInfo)

	s := &Service{
		logger:        logger,
		config:        config,
		nodeAppTypes:  make(map[string]*consistent.Consistent),
		members:       make(map[string]*Node),
		clusterSizeCh: make(chan struct{}, 1),
		rebalanceFn:   config.RebalanceFn,
	}

	config.Memberlist.Events = &eventDelegate{service: s}
	config.Memberlist.Delegate = config.Delegate

	return s, nil
}

// SetNodePort sets the port to announce to the rest of the cluster
// to use for HTTP communication.
func (s *Service) SetNodePort(nodePort string) {
	s.config.Delegate.NodePort = nodePort
}

// Start joins the cluster and begins participation.
func (s *Service) Start(ctx context.Context) error {
	memberlist, err := memberlist.Create(s.config.Memberlist)
	if err != nil {
		return fmt.Errorf("failed to create memberlist: %w", err)
	}
	s.memberlist = memberlist
	s.localName = memberlist.LocalNode().Name

	if len(s.config.BootstrapPeers) > 0 {
		_, err := memberlist.Join(s.config.BootstrapPeers)
		if err != nil {
			s.logger.Error(err, "failed to join bootstrap peers")
		}
	} else {
		s.logger.Info("no bootstrap peers provided, starting as standalone/bootstrap node")
	}

	s.logger.Info("cluster service started", "name", memberlist.LocalNode().Name, "address", memberlist.LocalNode().Address())
	s.notifyClusterSize()
	return nil
}

// Shutdown stops the cluster service.
func (s *Service) Shutdown(ctx context.Context) {
	if s.memberlist == nil {
		return
	}

	if err := s.memberlist.Leave(s.config.GracefulTimeout); err != nil {
		s.logger.Error(err, "failed to leave cluster gracefully")
	}
	if err := s.memberlist.Shutdown(); err != nil {
		s.logger.Error(err, "failed to shutdown memberlist")
	}
}

// LocalAddress returns the address of the local node as announced to other nodes.
func (s *Service) LocalAddress() string {
	return s.memberlist.LocalNode().Address()
}

// LocalPort returns the port of the local node as announced to other nodes.
func (s *Service) LocalPort() int {
	return int(s.memberlist.LocalNode().Port)
}

// ClusterSize returns the number of nodes currently in the cluster.
func (s *Service) ClusterSize() int {
	if s.memberlist == nil {
		return 0
	}
	return s.memberlist.NumMembers()
}

// WaitForNodes blocks until at least n nodes are in the cluster or ctx is cancelled.
func (s *Service) WaitForNodes(ctx context.Context, n int) error {
	for {
		if s.ClusterSize() >= n {
			return nil
		}

		select {
		case <-ctx.Done():
			return fmt.Errorf("context cancelled while waiting for %d cluster nodes (have %d): %w", n, s.ClusterSize(), ctx.Err())
		case <-s.clusterSizeCh:
		}
	}
}

func (s *Service) notifyClusterSize() {
	select {
	case s.clusterSizeCh <- struct{}{}:
	default:
	}
}
