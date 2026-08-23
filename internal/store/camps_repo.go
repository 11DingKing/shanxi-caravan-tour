package store

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"time"
)

type Camps struct{ DB *sql.DB }

func (r Camps) Create(ctx context.Context, x domain.Camp) error {
	_, e := r.DB.ExecContext(ctx, `INSERT INTO camps(id,route_id,name,capacity,occupied,status,version,created_at) VALUES(?,?,?,?,?,?,?,?)`, x.ID, x.RouteID, x.Name, x.Capacity, x.Occupied, x.Status, x.Version, x.CreatedAt.UTC().Format(time.RFC3339))
	return e
}
func (r Camps) Get(ctx context.Context, id string) (domain.Camp, error) {
	var x domain.Camp
	var t string
	e := r.DB.QueryRowContext(ctx, `SELECT id,route_id,name,capacity,occupied,status,version,created_at FROM camps WHERE id=?`, id).Scan(&x.ID, &x.RouteID, &x.Name, &x.Capacity, &x.Occupied, &x.Status, &x.Version, &t)
	if e == sql.ErrNoRows {
		return x, domain.ErrNotFound
	}
	if e != nil {
		return x, fmt.Errorf("camp: %w", e)
	}
	x.CreatedAt, _ = time.Parse(time.RFC3339, t)
	return x, nil
}
func (r Camps) Reserve(ctx context.Context, tx *sql.Tx, id string, guests int) error {
	res, e := tx.ExecContext(ctx, `UPDATE camps SET occupied=occupied+?,version=version+1 WHERE id=? AND status='open' AND occupied+?<=capacity`, guests, id, guests)
	if e != nil {
		return e
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrCapacity
	}
	return nil
}
func (r Camps) Release(ctx context.Context, tx *sql.Tx, id string, guests int) error {
	_, e := tx.ExecContext(ctx, `UPDATE camps SET occupied=CASE WHEN occupied>=? THEN occupied-? ELSE 0 END,version=version+1 WHERE id=?`, guests, guests, id)
	return e
}
func (r Camps) ForRoute(ctx context.Context, route string) ([]domain.Camp, error) {
	rows, e := r.DB.QueryContext(ctx, `SELECT id,route_id,name,capacity,occupied,status,version,created_at FROM camps WHERE route_id=? ORDER BY name`, route)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []domain.Camp{}
	for rows.Next() {
		var x domain.Camp
		var t string
		if e = rows.Scan(&x.ID, &x.RouteID, &x.Name, &x.Capacity, &x.Occupied, &x.Status, &x.Version, &t); e != nil {
			return nil, e
		}
		x.CreatedAt, _ = time.Parse(time.RFC3339, t)
		out = append(out, x)
	}
	return out, rows.Err()
}
