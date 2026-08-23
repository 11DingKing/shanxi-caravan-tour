package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	db, e := Open(filepath.Join(t.TempDir(), "test.db"))
	if e != nil {
		t.Fatal(e)
	}
	if e = Migrate(db); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close() })
	return db
}
func TestMigrateIsIdempotent(t *testing.T) {
	db := testDB(t)
	if e := Migrate(db); e != nil {
		t.Fatal(e)
	}
	var n int
	if e := db.QueryRow(`SELECT count(*) FROM schema_migrations`).Scan(&n); e != nil || n != 1 {
		t.Fatalf("migrations %d %v", n, e)
	}
}
func TestForeignKeys(t *testing.T) {
	db := testDB(t)
	if _, e := db.ExecContext(context.Background(), `INSERT INTO camps(id,route_id,name,capacity,status,created_at) VALUES('x','missing','x',2,'open',datetime('now'))`); e == nil {
		t.Fatal("foreign key disabled")
	}
}
