// Package migratetest exercises storage.Extension.Migrate against a real
// embed.FS, which must live alongside a directory literally named "db" to
// mirror how applications embed their own schema (see contrib/app/scheduler).
package migratetest

import (
	"database/sql"
	"embed"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh/contrib/extension/storage"
)

//go:embed db
var dbSchemas embed.FS

func newExtension(t *testing.T) *storage.Extension {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	// An in-memory sqlite database is scoped to a single connection.
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })

	return &storage.Extension{DB: db}
}

func TestMigrate_appliesAllScriptsInOrder(t *testing.T) {
	t.Parallel()

	ext := newExtension(t)
	require.NoError(t, ext.Migrate(dbSchemas))

	_, err := ext.Exec("INSERT INTO items (id, name, description) VALUES (1, 'foo', 'bar')")
	assert.NoError(t, err, "expected both migrations to have been applied")

	row := ext.QueryRow("SELECT dbVersion FROM _meta")
	var version int
	require.NoError(t, row.Scan(&version))
	assert.Equal(t, 2, version)
}

func TestMigrate_isIdempotent(t *testing.T) {
	t.Parallel()

	ext := newExtension(t)
	require.NoError(t, ext.Migrate(dbSchemas))
	require.NoError(t, ext.Migrate(dbSchemas), "re-running Migrate on an up-to-date database should be a no-op")

	row := ext.QueryRow("SELECT dbVersion FROM _meta")
	var version int
	require.NoError(t, row.Scan(&version))
	assert.Equal(t, 2, version)
}
