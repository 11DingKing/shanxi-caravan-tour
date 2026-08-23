package store

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"time"
)

type Routes struct{ DB *sql.DB }

func (r Routes) Create(ctx context.Context, x domain.Route) error {
	_, e := r.DB.ExecContext(ctx, `INSERT INTO routes(id,name,region,status,version,created_at) VALUES(?,?,?,?,?,?)`, x.ID, x.Name, x.Region, x.Status, x.Version, x.CreatedAt.UTC().Format(time.RFC3339))
	return e
}
func (r Routes) Get(ctx context.Context, id string) (domain.Route, error) {
	var x domain.Route
	var t string
	e := r.DB.QueryRowContext(ctx, `SELECT id,name,region,status,version,created_at FROM routes WHERE id=?`, id).Scan(&x.ID, &x.Name, &x.Region, &x.Status, &x.Version, &t)
	if e == sql.ErrNoRows {
		return x, domain.ErrNotFound
	}
	if e != nil {
		return x, fmt.Errorf("route: %w", e)
	}
	x.CreatedAt, _ = time.Parse(time.RFC3339, t)
	return x, nil
}
func (r Routes) UpdateStatus(ctx context.Context, id string, from, to domain.RouteStatus, version int64) error {
	res, e := r.DB.ExecContext(ctx, `UPDATE routes SET status=?,version=version+1 WHERE id=? AND status=? AND version=?`, to, id, from, version)
	if e != nil {
		return e
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrConflict
	}
	return nil
}
func (r Routes) Search(ctx context.Context, region string) ([]domain.Route, error) {
	q := `SELECT id,name,region,status,version,created_at FROM routes WHERE status!='archived'`
	args := []any{}
	if region != "" {
		q += ` AND region=?`
		args = append(args, region)
	}
	q += ` ORDER BY name`
	rows, e := r.DB.QueryContext(ctx, q, args...)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []domain.Route{}
	for rows.Next() {
		var x domain.Route
		var t string
		if e = rows.Scan(&x.ID, &x.Name, &x.Region, &x.Status, &x.Version, &t); e != nil {
			return nil, e
		}
		x.CreatedAt, _ = time.Parse(time.RFC3339, t)
		out = append(out, x)
	}
	return out, rows.Err()
}
