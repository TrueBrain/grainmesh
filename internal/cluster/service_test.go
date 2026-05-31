package cluster_test

import (
	"context"
	"fmt"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh/internal/cluster"
)

func TestService_twoNodesJoin(t *testing.T) {
	t.Parallel()

	node1, node2 := startClusterNodes(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	require.NoError(t, node1.WaitForNodes(ctx, 2))
	require.NoError(t, node2.WaitForNodes(ctx, 2))

	assert.Equal(t, 2, node1.ClusterSize())
	assert.Equal(t, 2, node2.ClusterSize())
}

func TestService_findNodeAfterJoin(t *testing.T) {
	t.Parallel()

	node1, node2 := startClusterNodes(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	require.NoError(t, node1.WaitForNodes(ctx, 2))

	address, isLocal, err := node1.FindNode("test-app", "instance-1")
	require.NoError(t, err)
	assert.NotEmpty(t, address)

	_, otherIsLocal, err := node2.FindNode("test-app", "instance-1")
	require.NoError(t, err)

	// Exactly one node should consider itself the owner for a given key.
	assert.NotEqual(t, isLocal, otherIsLocal)
}

func TestService_findNodeAfterLeave(t *testing.T) {
	t.Parallel()

	node1, node2 := startClusterNodes(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	require.NoError(t, node1.WaitForNodes(ctx, 2))

	_, _, err := node1.FindNode("test-app", "instance-1")
	require.NoError(t, err)

	node2.stop(t.Context())

	require.Eventually(t, func() bool {
		return node1.ClusterSize() == 1
	}, 5*time.Second, 100*time.Millisecond)

	_, _, err = node1.FindNode("test-app", "instance-1")
	require.NoError(t, err)
}

func TestService_rebalanceOnJoin(t *testing.T) {
	t.Parallel()

	var (
		mu          sync.Mutex
		rebalanced  []string
		rebalanceCh = make(chan struct{}, 1)
	)

	node1 := newRunningNode(t, "rebalance-1", nil,
		cluster.WithApps("rebalance-app"),
		cluster.WithRebalanceFn(func(appType string) {
			mu.Lock()
			rebalanced = append(rebalanced, appType)
			mu.Unlock()
			select {
			case rebalanceCh <- struct{}{}:
			default:
			}
		}),
	)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	_ = newRunningNode(t, "rebalance-2", []string{node1.advertiseAddress()},
		cluster.WithApps("rebalance-app"),
	)

	require.NoError(t, node1.WaitForNodes(ctx, 2))

	select {
	case <-rebalanceCh:
	case <-ctx.Done():
		t.Fatal("timed out waiting for rebalance callback after second node joined")
	}

	mu.Lock()
	defer mu.Unlock()
	assert.Contains(t, rebalanced, "rebalance-app")
}

func TestService_clusterSizeBeforeStart(t *testing.T) {
	t.Parallel()

	cfg := cluster.DefaultConfig()
	svc, err := cluster.New(logr.Discard(), cfg)
	require.NoError(t, err)

	assert.Equal(t, 0, svc.ClusterSize())
}

func TestService_waitForNodesCancelled(t *testing.T) {
	t.Parallel()

	cfg := cluster.DefaultConfig()
	svc, err := cluster.New(logr.Discard(), cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err = svc.WaitForNodes(ctx, 2)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "context cancelled")
}

func TestService_localAddressAndPort(t *testing.T) {
	t.Parallel()

	node := newRunningNode(t, "local-addr-test", nil)

	port := node.LocalPort()
	require.Greater(t, port, 0, "cluster should bind to a non-zero port")

	address := node.LocalAddress()
	host, portStr, err := net.SplitHostPort(address)
	require.NoError(t, err, "LocalAddress should be host:port, got %q", address)
	assert.Equal(t, "127.0.0.1", host)
	assert.Equal(t, fmt.Sprintf("%d", port), portStr)
	assert.Equal(t, node.advertiseAddress(), address)
}

func TestService_setNodePort(t *testing.T) {
	t.Parallel()

	cfg := cluster.NewConfig(
		cluster.WithApps("port-app"),
	)
	svc, err := cluster.New(logr.Discard(), cfg)
	require.NoError(t, err)

	svc.SetNodePort("4242")

	cfg.Memberlist.Name = "set-port-test"
	cfg.Memberlist.BindAddr = "127.0.0.1"
	cfg.Memberlist.BindPort = 0
	cfg.Memberlist.AdvertiseAddr = "127.0.0.1"

	require.NoError(t, svc.Start(t.Context()))
	t.Cleanup(func() {
		svc.Shutdown(t.Context())
	})

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	require.NoError(t, svc.WaitForNodes(ctx, 1))

	address, isLocal, err := svc.FindNode("port-app", "any-id")
	require.NoError(t, err)
	assert.True(t, isLocal)
	assert.Equal(t, "127.0.0.1:4242", address)
}

func TestFindNode_unknownAppType(t *testing.T) {
	t.Parallel()

	cfg := cluster.NewConfig(cluster.WithApps("my-app"))
	svc, err := cluster.New(logr.Discard(), cfg)
	require.NoError(t, err)

	_, _, err = svc.FindNode("other-app", "instance-1")
	require.ErrorIs(t, err, cluster.ErrUnknownAppType)
}
