package store

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"time"
)

type Vehicles struct{ DB *sql.DB }

func (r Vehicles) Create(ctx context.Context, x domain.Vehicle) error {
	_, e := r.DB.ExecContext(ctx, `INSERT INTO vehicles(id,plate,model,status,mileage,version,created_at) VALUES(?,?,?,?,?,?,?)`, x.ID, x.Plate, x.Model, x.Status, x.Mileage, x.Version, x.CreatedAt.UTC().Format(time.RFC3339))
	return e
}
func (r Vehicles) Get(ctx context.Context, id string) (domain.Vehicle, error) {
	var x domain.Vehicle
	var t string
	e := r.DB.QueryRowContext(ctx, `SELECT id,plate,model,status,mileage,version,created_at FROM vehicles WHERE id=?`, id).Scan(&x.ID, &x.Plate, &x.Model, &x.Status, &x.Mileage, &x.Version, &t)
	if e == sql.ErrNoRows {
		return x, domain.ErrNotFound
	}
	if e != nil {
		return x, fmt.Errorf("vehicle: %w", e)
	}
	x.CreatedAt, _ = time.Parse(time.RFC3339, t)
	return x, nil
}
func (r Vehicles) SetStatus(ctx context.Context, tx *sql.Tx, id string, from, to domain.VehicleStatus, version int64) error {
	res, e := tx.ExecContext(ctx, `UPDATE vehicles SET status=?,version=version+1 WHERE id=? AND status=? AND version=?`, to, id, from, version)
	if e != nil {
		return e
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrConflict
	}
	return nil
}
func (r Vehicles) SetStatusStandalone(ctx context.Context, id string, from, to domain.VehicleStatus, version int64) error {
	res, e := r.DB.ExecContext(ctx, `UPDATE vehicles SET status=?,version=version+1 WHERE id=? AND status=? AND version=?`, to, id, from, version)
	if e != nil {
		return e
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrConflict
	}
	return nil
}
func (r Vehicles) Available(ctx context.Context) ([]domain.Vehicle, error) {
	rows, e := r.DB.QueryContext(ctx, `SELECT id,plate,model,status,mileage,version,created_at FROM vehicles WHERE status='ready' ORDER BY mileage,id`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []domain.Vehicle{}
	for rows.Next() {
		var x domain.Vehicle
		var t string
		if e = rows.Scan(&x.ID, &x.Plate, &x.Model, &x.Status, &x.Mileage, &x.Version, &t); e != nil {
			return nil, e
		}
		x.CreatedAt, _ = time.Parse(time.RFC3339, t)
		out = append(out, x)
	}
	return out, rows.Err()
}
