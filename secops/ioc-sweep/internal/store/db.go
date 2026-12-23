package store

import (
	"context"
	"database/sql"
	"time"

	_ "modernc.org/sqlite"

	"retlinx/secops/ioc-sweep/internal/parser"
	"retlinx/secops/ioc-sweep/internal/targets"
)

type Store struct {
	DB *sql.DB
}

func Open(ctx context.Context, path string, targetRegistry *targets.Registry) (*Store, error) {
	// _busy_timeout prevents "database is locked" if QRadar and Trellix workers run concurrently
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_fk=1")
	if err != nil {
		return nil, err
	}

	store := &Store{DB: db}

	schema := `
		CREATE TABLE IF NOT EXISTS advisories (
			id              INTEGER PRIMARY KEY AUTOINCREMENT,
			advisory_name   TEXT NOT NULL UNIQUE,
			load_at         DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP
		);

		CREATE TABLE IF NOT EXISTS iocs (
			id              INTEGER PRIMARY KEY AUTOINCREMENT,
			advisory_id     INTEGER,
			ioc_type        TEXT NOT NULL,
			ioc_value       TEXT NOT NULL,
			updated_at      DATETIME DEFAULT NULL,
			UNIQUE(advisory_id, ioc_type, ioc_value),
			FOREIGN KEY(advisory_id) REFERENCES advisories(id) ON DELETE CASCADE
		);
		CREATE UNIQUE INDEX IF NOT EXISTS idx_iocs_value on iocs(advisory_id, ioc_value);
	`
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}

	if targetRegistry != nil {
		started, err := targetRegistry.Init(ctx, db)
		if err != nil {
			return nil, err
		}
		defer func() {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			_ = targets.CloseAllTargets(shutdownCtx, started)
		}()
	}

	return store, nil
}

func (s *Store) Close() error { return s.DB.Close() }

func (s *Store) InsertIOCs(ctx context.Context, targetRegistry *targets.Registry, advisoryName string, items []parser.ParsedIOC) (int, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var advisoryId int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO advisories(advisory_name) VALUES(?)
		ON CONFLICT(advisory_name)
		DO UPDATE SET updated_at = CURRENT_TIMESTAMP
		RETURNING id
	`, advisoryName).Scan(&advisoryId)

	if err != nil {
		return 0, err
	}

	iocStmt, err := tx.PrepareContext(ctx, `
		INSERT INTO iocs (advisory_id, ioc_value, ioc_type, updated_at)
		VALUES (?, ?, ?, NULL)
		ON CONFLICT(advisory_id, ioc_type, ioc_value)
		DO UPDATE SET updated_at = CURRENT_TIMESTAMP
		RETURNING id, (updated_at IS NULL) AS is_new
	`)
	if err != nil {
		return 0, err
	}
	defer iocStmt.Close()

	inserted := 0
	for _, item := range items {
		var iocId int64
		var isIocNew bool

		if err := iocStmt.QueryRowContext(ctx, advisoryId, item.Value, string(item.Type)).Scan(&iocId, &isIocNew); err != nil {
			return inserted, err
		}

		if isIocNew {
			inserted++
		}

		if targetRegistry != nil {
			if err := targetRegistry.InsertIOC(ctx, tx, iocId); err != nil {
				return inserted, err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return inserted, err
	}

	return inserted, nil
}
