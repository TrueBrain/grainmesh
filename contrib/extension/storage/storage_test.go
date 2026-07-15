package storage_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh/contrib/extension/storage"
)

// NewStorage creates its database file under a relative "data/<appType>"
// folder, so this test runs from a temporary working directory to avoid
// touching the repository.
func chdirToTempDir(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	cwd, err := os.Getwd()
	require.NoError(t, err)

	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() {
		require.NoError(t, os.Chdir(cwd))
	})

	return dir
}

func TestNewStorage_createsDatabaseFile(t *testing.T) {
	dir := chdirToTempDir(t)

	ext, err := storage.NewStorage(logr.Discard(), "my-app", "instance-1")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ext.Close() })

	require.NoError(t, ext.Ping())
	assert.FileExists(t, filepath.Join(dir, "data", "my-app", "instance-1.db"))
}

func TestNewStorage_separatesInstancesInSameAppType(t *testing.T) {
	chdirToTempDir(t)

	first, err := storage.NewStorage(logr.Discard(), "my-app", "instance-1")
	require.NoError(t, err)
	t.Cleanup(func() { _ = first.Close() })

	second, err := storage.NewStorage(logr.Discard(), "my-app", "instance-2")
	require.NoError(t, err)
	t.Cleanup(func() { _ = second.Close() })

	_, err = first.Exec("CREATE TABLE marker (id INTEGER)")
	require.NoError(t, err)

	// The second instance uses its own database file, so it shouldn't see
	// tables created in the first instance's database.
	_, err = second.Exec("INSERT INTO marker (id) VALUES (1)")
	assert.Error(t, err)
}
