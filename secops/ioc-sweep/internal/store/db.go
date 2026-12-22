package store

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	// _busy_timeout prevents "database is locked" if QRadar and Trellix workers run concurrently
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}

	schema := `
		CREATE TABLE IF NOT EXISTS iocs (
			id              INTEGER PRIMARY KEY AUTOINCREMENT,
			advisory_name   TEXT NOT NULL,
			ioc_type        TEXT NOT NULL,
			ioc_value       TEXT NOT NULL,
			load_at         DATETIME DEFAULT CURRENT_TIMESTAMP
			updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(advisory_name, ioc_type, ioc_value)
		);
		CREATE UNIQUE INDEX IF NOT EXISTS idx_ioc_value on iocs(advisory_name, ioc_value);

		CREATE TABLE IF NOT EXISTS iocs_trellix_hx (
			id              INTEGER PRIMARY KEY AUTOINCREMENT,
			ioc_id          INTEGER,
			status          INTEGER DEFAULT 0,
			found           INTEGER DEFAULT 0,
			sweep_at        DATETIME DEFAULT CURRENT_TIMESTAMP
			last_found      INTEGER DEFAULT 0,
			last_sweep      DATETIME DEFAULT CURRENT_TIMESTAMP
			UNIQUE(id, ioc_id)
		);

		CREATE TABLE IF NOT EXISTS iocs_qradar (
			id              INTEGER PRIMARY KEY AUTOINCREMENT,
			ioc_id          INTEGER,
			status          INTEGER DEFAULT 0,
			found           INTEGER DEFAULT 0,
			sweep_at        DATETIME DEFAULT CURRENT_TIMESTAMP
			last_found      INTEGER DEFAULT 0,
			last_sweep      DATETIME DEFAULT CURRENT_TIMESTAMP
			UNIQUE(id, ioc_id)
		);
	`

	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}

	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }
