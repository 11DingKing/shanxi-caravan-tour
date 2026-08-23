package store

import (
	"database/sql"
	"embed"
	"fmt"
	"strings"
)

//go:embed migration.sql
var migrationFS embed.FS

func Migrate(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations(version TEXT PRIMARY KEY, applied_at TEXT NOT NULL)`); err != nil {
		return err
	}
	data, err := migrationFS.ReadFile("migration.sql")
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version string
	_ = tx.QueryRow(`SELECT version FROM schema_migrations WHERE version='001'`).Scan(&version)
	if version == "" {
		if _, err = tx.Exec(string(data)); err != nil {
			return fmt.Errorf("apply migration: %w", err)
		}
		if _, err = tx.Exec(`INSERT INTO schema_migrations(version,applied_at) VALUES('001',datetime('now'))`); err != nil {
			return err
		}
	}
	return tx.Commit()
}
func migrationStatements(sqlText string) []string {
	out := make([]string, 0)
	for _, part := range strings.Split(sqlText, ";") {
		if s := strings.TrimSpace(part); s != "" {
			out = append(out, s)
		}
	}
	return out
}
