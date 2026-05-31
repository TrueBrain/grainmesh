package storage

import (
	"database/sql"
	"embed"
	"errors"
	"sort"
	"strconv"
	"strings"
)

func (e *Extension) Migrate(dbSchemas embed.FS) error {
	// Ensure the _meta table exists.
	_, _ = e.Exec("CREATE TABLE IF NOT EXISTS _meta (dbVersion INTEGER NOT NULL)")

	// Check in the _meta table what the last verison is applied to this database.
	row := e.QueryRow("SELECT dbVersion FROM _meta")
	lastVersion := 0
	if err := row.Scan(&lastVersion); err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		_, _ = e.Exec("INSERT INTO _meta (dbVersion) VALUES (0)")
	}

	// Check the embedFS for migration scripts.
	schemas, err := dbSchemas.ReadDir("db")
	if err != nil {
		return err
	}

	// Sort the files by version number.
	sort.Slice(schemas, func(i, j int) bool {
		return schemas[i].Name() < schemas[j].Name()
	})

	// Apply migration scripts.
	for _, schema := range schemas {
		// The filenames are always like 0001.sql, 0002.sql, ... 9999.sql.
		fileVersion, err := strconv.Atoi(strings.TrimSuffix(schema.Name(), ".sql"))
		if err != nil {
			return err
		}

		// Skip everything already applied.
		if fileVersion <= lastVersion {
			continue
		}

		script, err := dbSchemas.ReadFile("db/" + schema.Name())
		if err != nil {
			return err
		}
		if _, err := e.Exec(string(script)); err != nil {
			return err
		}

		// Update the _meta table with the last version applied.
		if _, err := e.Exec("UPDATE _meta SET dbVersion = ?", fileVersion); err != nil {
			return err
		}
	}

	return nil
}
