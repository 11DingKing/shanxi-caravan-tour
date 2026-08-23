package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type MaintenanceRecord struct {
	ID, VehicleID, Kind, Status, Notes string
	Mileage                            int64
	DueAt, TimeCompleted               time.Time
	CreatedAt                          time.Time
}
type Maintenance struct{ DB *sql.DB }

func (r Maintenance) Create(ctx context.Context, m MaintenanceRecord) error {
	_, e := r.DB.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS maintenance(id TEXT PRIMARY KEY,vehicle_id TEXT NOT NULL,kind TEXT NOT NULL,status TEXT NOT NULL,mileage INTEGER NOT NULL,due_at TEXT NOT NULL,time_completed TEXT,notes TEXT NOT NULL,created_at TEXT NOT NULL)`)
	if e != nil {
		return e
	}
	_, e = r.DB.ExecContext(ctx, `INSERT INTO maintenance(id,vehicle_id,kind,status,mileage,due_at,notes,created_at) VALUES(?,?,?,?,?,?,?,?)`, m.ID, m.VehicleID, m.Kind, m.Status, m.Mileage, m.DueAt.UTC().Format(time.RFC3339), m.Notes, m.CreatedAt.UTC().Format(time.RFC3339))
	return e
}
func (r Maintenance) Open(ctx context.Context, vehicle string) ([]MaintenanceRecord, error) {
	rows, e := r.DB.QueryContext(ctx, `SELECT id,vehicle_id,kind,status,mileage,due_at,COALESCE(time_completed,''),notes,created_at FROM maintenance WHERE vehicle_id=? AND status!='done' ORDER BY due_at`, vehicle)
	if e != nil {
		return nil, fmt.Errorf("open maintenance: %w", e)
	}
	defer rows.Close()
	out := []MaintenanceRecord{}
	for rows.Next() {
		var m MaintenanceRecord
		var due, done, created string
		if e = rows.Scan(&m.ID, &m.VehicleID, &m.Kind, &m.Status, &m.Mileage, &due, &done, &m.Notes, &created); e != nil {
			return nil, e
		}
		m.DueAt, _ = time.Parse(time.RFC3339, due)
		m.CreatedAt, _ = time.Parse(time.RFC3339, created)
		if done != "" {
			m.TimeCompleted, _ = time.Parse(time.RFC3339, done)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
func (r Maintenance) Complete(ctx context.Context, id string, at time.Time) error {
	res, e := r.DB.ExecContext(ctx, `UPDATE maintenance SET status='done',time_completed=? WHERE id=? AND status!='done'`, at.UTC().Format(time.RFC3339), id)
	if e != nil {
		return e
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return fmt.Errorf("maintenance %s not open", id)
	}
	return nil
}

func (r Maintenance) CompleteForVehicle(ctx context.Context, id, vehicle string, at time.Time) error {
	res, e := r.DB.ExecContext(ctx, `UPDATE maintenance SET status='done',time_completed=? WHERE id=? AND status!='done'`, at.UTC().Format(time.RFC3339), id)
	if e != nil {
		return e
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return fmt.Errorf("maintenance %s not open for vehicle %s", id, vehicle)
	}
	return nil
}
