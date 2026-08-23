package service

import (
	"database/sql"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"path/filepath"
	"testing"
)

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	db, e := store.Open(filepath.Join(t.TempDir(), "service.db"))
	if e != nil {
		t.Fatal(e)
	}
	if e = store.Migrate(db); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close() })
	return db
}
