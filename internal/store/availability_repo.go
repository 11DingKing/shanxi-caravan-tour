package store

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"time"
)

type AvailabilityRepo struct{ DB *sql.DB }

func (r AvailabilityRepo) ensure(ctx context.Context) error {
	_, err := r.DB.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS resource_windows(id TEXT PRIMARY KEY, resource_id TEXT NOT NULL, start_at TEXT NOT NULL, end_at TEXT NOT NULL, state TEXT NOT NULL, owner_id TEXT NOT NULL, reference TEXT NOT NULL, created_at TEXT NOT NULL, UNIQUE(resource_id,start_at,end_at))`)
	return err
}

func (r AvailabilityRepo) Put(ctx context.Context, window domain.ResourceWindow) error {
	if !window.Valid() {
		return domain.ErrInvalidState
	}
	if err := r.ensure(ctx); err != nil {
		return err
	}
	_, err := r.DB.ExecContext(ctx, `INSERT INTO resource_windows(id,resource_id,start_at,end_at,state,owner_id,reference,created_at) VALUES(?,?,?,?,?,?,?,?)`, fmt.Sprintf("%s-%d", window.ResourceID, window.StartAt.UnixNano()), window.ResourceID, window.StartAt.UTC().Format(time.RFC3339), window.EndAt.UTC().Format(time.RFC3339), window.State, window.OwnerID, window.Reference, time.Now().UTC().Format(time.RFC3339))
	return err
}

func (r AvailabilityRepo) List(ctx context.Context, resourceID string) ([]domain.ResourceWindow, error) {
	if err := r.ensure(ctx); err != nil {
		return nil, err
	}
	rows, err := r.DB.QueryContext(ctx, `SELECT resource_id,start_at,end_at,state,owner_id,reference FROM resource_windows WHERE resource_id=? ORDER BY start_at`, resourceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.ResourceWindow{}
	for rows.Next() {
		var w domain.ResourceWindow
		var start, end string
		if err := rows.Scan(&w.ResourceID, &start, &end, &w.State, &w.OwnerID, &w.Reference); err != nil {
			return nil, err
		}
		w.StartAt, _ = time.Parse(time.RFC3339, start)
		w.EndAt, _ = time.Parse(time.RFC3339, end)
		out = append(out, w)
	}
	return out, rows.Err()
}

func (r AvailabilityRepo) Hold(ctx context.Context, resourceID, ownerID, reference string, start, end time.Time) error {
	windows, err := r.List(ctx, resourceID)
	if err != nil {
		return err
	}
	if !domain.Available(windows, resourceID, start, end) {
		return domain.ErrConflict
	}
	return r.Put(ctx, domain.ResourceWindow{ResourceID: resourceID, OwnerID: ownerID, Reference: reference, StartAt: start, EndAt: end, State: domain.AvailabilityHeld})
}

func (r AvailabilityRepo) Book(ctx context.Context, resourceID, ownerID string, start, end time.Time) error {
	if err := r.ensure(ctx); err != nil {
		return err
	}
	res, err := r.DB.ExecContext(ctx, `UPDATE resource_windows SET state='booked' WHERE resource_id=? AND owner_id=? AND start_at=? AND end_at=? AND state='held'`, resourceID, ownerID, start.UTC().Format(time.RFC3339), end.UTC().Format(time.RFC3339))
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}

func (r AvailabilityRepo) Release(ctx context.Context, resourceID, ownerID string, start, end time.Time) error {
	if err := r.ensure(ctx); err != nil {
		return err
	}
	res, err := r.DB.ExecContext(ctx, `DELETE FROM resource_windows WHERE resource_id=? AND owner_id=? AND start_at=? AND end_at=? AND state IN ('held','booked')`, resourceID, ownerID, start.UTC().Format(time.RFC3339), end.UTC().Format(time.RFC3339))
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrNotFound
	}
	return nil
}

func (r AvailabilityRepo) Expire(ctx context.Context, now time.Time) (int64, error) {
	if err := r.ensure(ctx); err != nil {
		return 0, err
	}
	res, err := r.DB.ExecContext(ctx, `DELETE FROM resource_windows WHERE state='held' AND end_at<=?`, now.UTC().Format(time.RFC3339))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (r AvailabilityRepo) OwnerWindows(ctx context.Context, ownerID string) ([]domain.ResourceWindow, error) {
	if err := r.ensure(ctx); err != nil {
		return nil, err
	}
	rows, err := r.DB.QueryContext(ctx, `SELECT resource_id,start_at,end_at,state,owner_id,reference FROM resource_windows WHERE owner_id=? ORDER BY start_at`, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.ResourceWindow{}
	for rows.Next() {
		var w domain.ResourceWindow
		var start, end string
		if err := rows.Scan(&w.ResourceID, &start, &end, &w.State, &w.OwnerID, &w.Reference); err != nil {
			return nil, err
		}
		w.StartAt, _ = time.Parse(time.RFC3339, start)
		w.EndAt, _ = time.Parse(time.RFC3339, end)
		out = append(out, w)
	}
	return out, rows.Err()
}
