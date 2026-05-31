package cluster_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh/internal/cluster"
)

func TestDecodeMetadata_empty(t *testing.T) {
	t.Parallel()

	meta, err := cluster.DecodeMetadata(nil)
	require.NoError(t, err)
	assert.Empty(t, meta.NodePort)
	assert.Empty(t, meta.AppTypes)
}

func TestDecodeMetadata_validJSON(t *testing.T) {
	t.Parallel()

	raw, err := json.Marshal(struct {
		NodePort string   `json:"node_port"`
		AppTypes []string `json:"app_types"`
	}{
		NodePort: "9090",
		AppTypes: []string{"scheduler", "ingress"},
	})
	require.NoError(t, err)

	meta, err := cluster.DecodeMetadata(raw)
	require.NoError(t, err)
	assert.Equal(t, "9090", meta.NodePort)
	assert.Equal(t, []string{"scheduler", "ingress"}, meta.AppTypes)
}

func TestDecodeMetadata_invalidJSON(t *testing.T) {
	t.Parallel()

	_, err := cluster.DecodeMetadata([]byte("{not json"))
	require.Error(t, err)
}
