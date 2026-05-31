package cluster_test

import (
	"context"
	"fmt"
	"net"
	"sync"
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh/internal/cluster"
)

// runningNode is a started cluster.Service for integration tests.
type runningNode struct {
	*cluster.Service
	name string

	stopOnce sync.Once
}

func (n *runningNode) stop(ctx context.Context) {
	n.stopOnce.Do(func() {
		n.Shutdown(ctx)
	})
}

func newRunningNode(t *testing.T, name string, bootstrap []string, opts ...cluster.Option) *runningNode {
	t.Helper()

	options := []cluster.Option{
		cluster.WithNodePort("18080"),
		cluster.WithApps("test-app"),
	}
	options = append(options, opts...)

	cfg := cluster.NewConfig(options...)
	cfg.Memberlist.Name = name
	cfg.Memberlist.BindAddr = "127.0.0.1"
	cfg.Memberlist.BindPort = 0
	cfg.Memberlist.AdvertiseAddr = "127.0.0.1"
	cfg.BootstrapPeers = bootstrap

	svc, err := cluster.New(logr.Discard(), cfg)
	require.NoError(t, err, "failed to create cluster node %q", name)

	err = svc.Start(t.Context())
	require.NoError(t, err, "failed to start cluster node %q", name)

	node := &runningNode{Service: svc, name: name}
	t.Cleanup(func() {
		node.stop(t.Context())
	})

	return node
}

func (n *runningNode) advertiseAddress() string {
	return net.JoinHostPort("127.0.0.1", fmt.Sprintf("%d", n.LocalPort()))
}

func startClusterNodes(t *testing.T) (*runningNode, *runningNode) {
	t.Helper()

	node1 := newRunningNode(t, "cluster-node-1", nil)
	node2 := newRunningNode(t, "cluster-node-2", []string{node1.advertiseAddress()})

	return node1, node2
}
