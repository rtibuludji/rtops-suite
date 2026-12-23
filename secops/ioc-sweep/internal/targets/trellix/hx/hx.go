package hx

import (
	"context"
	"database/sql"
	"fmt"
	"sync"

	_ "modernc.org/sqlite"

	"retlinx/secops/ioc-sweep/internal/targets"
)

var _ targets.Target = (*Target)(nil)

type Target struct {
	mu   sync.Mutex
	init bool
}

const name = "trellix-hx"

func New() *Target {
	return &Target{}
}

func (t *Target) Name() string {
	return name
}

func (t *Target) Init(ctx context.Context, db *sql.DB) error {
	schema := `
		CREATE TABLE IF NOT EXISTS trellix_hx (
			id              INTEGER PRIMARY KEY AUTOINCREMENT,
			ioc_id          INTEGER NOT NULL UNIQUE,
			status          INTEGER NOT NULL DEFAULT 0, 
			hits            INTEGER NOT NULL DEFAULT 0,
			sweep_at        DATETIME DEFAULT NULL,
			FOREIGN KEY(ioc_id) REFERENCES iocs(id) ON DELETE CASCADE
		);
	`

	if t.init {
		return nil
	}

	if db == nil {
		return fmt.Errorf("store is nil")
	}

	if _, err := db.Exec(schema); err != nil {
		return err
	}

	t.init = true
	return nil
}

func (t *Target) Close(ctx context.Context) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.init {
		return nil
	}

	// Release module-specific resources here (workers, listeners, prepared stmts).
	t.init = false
	return nil
}

func (t *Target) InsertIOC(ctx context.Context, tx *sql.Tx, iocID int64) error {
	_, err := tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO trellix_hx (ioc_id) VALUES (?)
	`, iocID)
	return err
}
