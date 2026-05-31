package cluster_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh/internal/cluster"
)

func TestNewConfig_rebalanceFn(t *testing.T) {
	t.Parallel()

	var appTypes []string
	cfg := cluster.NewConfig(
		cluster.WithNodePort("3000"),
		cluster.WithApps("app-a", "app-b"),
		cluster.WithRebalanceFn(func(appType string) {
			appTypes = append(appTypes, appType)
		}),
	)

	require.NotNil(t, cfg.RebalanceFn)
	cfg.RebalanceFn("app-a")
	assert.Equal(t, []string{"app-a"}, appTypes)
}

func TestNewConfig_nodePortAndApps(t *testing.T) {
	t.Parallel()

	node := newRunningNode(t, "config-apps", nil,
		cluster.WithNodePort("3000"),
		cluster.WithApps("app-a", "app-b"),
	)

	ctx := t.Context()
	require.NoError(t, node.WaitForNodes(ctx, 1))

	address, isLocal, err := node.FindNode("app-a", "instance-1")
	require.NoError(t, err)
	assert.True(t, isLocal)
	assert.Equal(t, "127.0.0.1:3000", address)
}
