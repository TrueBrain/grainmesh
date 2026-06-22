package storage

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/go-logr/logr"
	_ "github.com/mattn/go-sqlite3"
)

type Extension struct {
	*sql.DB

	logger logr.Logger
}

func NewStorage(logger logr.Logger, appType string, instanceID string) (*Extension, error) {
	folder := fmt.Sprintf("data/%s", appType)
	err := os.MkdirAll(folder, 0755)
	if err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite3", fmt.Sprintf("%s/%s.db", folder, instanceID))
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	_, err = db.Exec(`
        PRAGMA journal_mode = MEMORY;
        PRAGMA synchronous = NORMAL;
        PRAGMA temp_store = MEMORY;
        PRAGMA locking_mode = EXCLUSIVE;
        `)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &Extension{
		DB:     db,
		logger: logger,
	}, nil
}
