package store

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"time"
)

type Permit struct {
	ID, RouteID, VehicleID, Status, Authority, Reference string
	ValidFrom, ValidTo                                   time.Time
}
type Permits struct{ DB *sql.DB }

func (r Permits) Create(ctx context.Context, p Permit) error {
	_, e := r.DB.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS permits(id TEXT PRIMARY KEY,route_id TEXT NOT NULL,vehicle_id TEXT NOT NULL,status TEXT NOT NULL,authority TEXT NOT NULL,reference TEXT NOT NULL,valid_from TEXT NOT NULL,valid_to TEXT NOT NULL)`)
	if e != nil {
		return e
	}
	_, e = r.DB.ExecContext(ctx, `INSERT INTO permits(id,route_id,vehicle_id,status,authority,reference,valid_from,valid_to) VALUES(?,?,?,?,?,?,?,?)`, p.ID, p.RouteID, p.VehicleID, p.Status, p.Authority, p.Reference, p.ValidFrom.UTC().Format(time.RFC3339), p.ValidTo.UTC().Format(time.RFC3339))
	return e
}
func (r Permits) Active(ctx context.Context, route, vehicle string, at time.Time) (Permit, error) {
	var p Permit
	var from, to string
	e := r.DB.QueryRowContext(ctx, `SELECT id,route_id,vehicle_id,status,authority,reference,valid_from,valid_to FROM permits WHERE route_id=? AND vehicle_id=? AND status='approved' AND valid_from<=? AND valid_to>? ORDER BY valid_to DESC LIMIT 1`, route, vehicle, at.UTC().Format(time.RFC3339), at.UTC().Format(time.RFC3339)).Scan(&p.ID, &p.RouteID, &p.VehicleID, &p.Status, &p.Authority, &p.Reference, &from, &to)
	if e == sql.ErrNoRows {
		return p, fmt.Errorf("permit missing: %w", domain.ErrNotFound)
	}
	if e != nil {
		return p, e
	}
	p.ValidFrom, _ = time.Parse(time.RFC3339, from)
	p.ValidTo, _ = time.Parse(time.RFC3339, to)
	return p, nil
}
