package store

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"time"
)

type ScheduleRepo struct{ DB *sql.DB }

func (r ScheduleRepo) ensure(ctx context.Context) error {
	_, err := r.DB.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS trip_schedules(id TEXT PRIMARY KEY,route_id TEXT NOT NULL,vehicle_id TEXT NOT NULL,driver_id TEXT NOT NULL,status TEXT NOT NULL,start_at TEXT NOT NULL,end_at TEXT NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL)`)
	return err
}

func (r ScheduleRepo) Create(ctx context.Context, s domain.TripSchedule) error {
	if err := s.Validate(); err != nil {
		return err
	}
	if err := r.ensure(ctx); err != nil {
		return err
	}
	_, err := r.DB.ExecContext(ctx, `INSERT INTO trip_schedules(id,route_id,vehicle_id,driver_id,status,start_at,end_at,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?)`, s.ID, s.RouteID, s.VehicleID, s.DriverID, s.Status, s.StartAt.UTC().Format(time.RFC3339), s.EndAt.UTC().Format(time.RFC3339), s.Version, s.CreatedAt.UTC().Format(time.RFC3339), s.UpdatedAt.UTC().Format(time.RFC3339))
	return err
}

func (r ScheduleRepo) Get(ctx context.Context, id string) (domain.TripSchedule, error) {
	if err := r.ensure(ctx); err != nil {
		return domain.TripSchedule{}, err
	}
	var s domain.TripSchedule
	var start, end, created, updated string
	err := r.DB.QueryRowContext(ctx, `SELECT id,route_id,vehicle_id,driver_id,status,start_at,end_at,version,created_at,updated_at FROM trip_schedules WHERE id=?`, id).Scan(&s.ID, &s.RouteID, &s.VehicleID, &s.DriverID, &s.Status, &start, &end, &s.Version, &created, &updated)
	if err == sql.ErrNoRows {
		return s, domain.ErrNotFound
	}
	if err != nil {
		return s, err
	}
	s.StartAt, _ = time.Parse(time.RFC3339, start)
	s.EndAt, _ = time.Parse(time.RFC3339, end)
	s.CreatedAt, _ = time.Parse(time.RFC3339, created)
	s.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
	return s, nil
}

func (r ScheduleRepo) Transition(ctx context.Context, id string, from, to domain.ScheduleStatus, version int64) error {
	if !domain.CanTransitionSchedule(from, to) {
		return domain.ErrInvalidState
	}
	if err := r.ensure(ctx); err != nil {
		return err
	}
	var current domain.ScheduleStatus
	if err := r.DB.QueryRowContext(ctx, `SELECT status FROM trip_schedules WHERE id=?`, id).Scan(&current); err != nil {
		return err
	}
	if current != from {
		return domain.ErrConflict
	}
	res, err := r.DB.ExecContext(ctx, `UPDATE trip_schedules SET status=?,version=version+1,updated_at=? WHERE id=?`, to, time.Now().UTC().Format(time.RFC3339), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}

func (r ScheduleRepo) List(ctx context.Context, routeID string) ([]domain.TripSchedule, error) {
	if err := r.ensure(ctx); err != nil {
		return nil, err
	}
	rows, err := r.DB.QueryContext(ctx, `SELECT id,route_id,vehicle_id,driver_id,status,start_at,end_at,version,created_at,updated_at FROM trip_schedules WHERE route_id=? ORDER BY start_at`, routeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.TripSchedule{}
	for rows.Next() {
		var s domain.TripSchedule
		var start, end, created, updated string
		if err := rows.Scan(&s.ID, &s.RouteID, &s.VehicleID, &s.DriverID, &s.Status, &start, &end, &s.Version, &created, &updated); err != nil {
			return nil, err
		}
		s.StartAt, _ = time.Parse(time.RFC3339, start)
		s.EndAt, _ = time.Parse(time.RFC3339, end)
		s.CreatedAt, _ = time.Parse(time.RFC3339, created)
		s.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r ScheduleRepo) Delete(ctx context.Context, id string, version int64) error {
	if err := r.ensure(ctx); err != nil {
		return err
	}
	res, err := r.DB.ExecContext(ctx, `DELETE FROM trip_schedules WHERE id=? AND status IN ('draft','cancelled') AND version=?`, id, version)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return fmt.Errorf("schedule cannot delete: %w", domain.ErrConflict)
	}
	return nil
}
