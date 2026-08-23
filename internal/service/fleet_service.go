package service

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"time"
)

type Fleet struct {
	Repo store.Vehicles
	DB   *store.TxRunner
}

func (s Fleet) Register(ctx context.Context, id, plate, model string) (domain.Vehicle, error) {
	v := domain.Vehicle{ID: id, Plate: plate, Model: model, Status: domain.VehicleReady, Version: 1, CreatedAt: time.Now()}
	if e := s.Repo.Create(ctx, v); e != nil {
		return v, fmt.Errorf("register vehicle: %w", e)
	}
	return v, nil
}
func (s Fleet) Reserve(ctx context.Context, id string) (domain.Vehicle, error) {
	v, e := s.Repo.Get(ctx, id)
	if e != nil {
		return v, e
	}
	if !domain.CanTransitionVehicle(v.Status, domain.VehicleReserved) {
		return v, domain.ErrInvalidState
	}
	e = s.DB.With(ctx, func(tx *sql.Tx) error {
		return s.Repo.SetStatus(ctx, tx, id, v.Status, domain.VehicleReserved, v.Version)
	})
	if e != nil {
		return v, e
	}
	v.Status = domain.VehicleReserved
	v.Version++
	return v, nil
}
func (s Fleet) Release(ctx context.Context, id string) error {
	v, e := s.Repo.Get(ctx, id)
	if e != nil {
		return e
	}
	return s.DB.With(ctx, func(tx *sql.Tx) error { return s.Repo.SetStatus(ctx, tx, id, v.Status, domain.VehicleReady, v.Version) })
}
func (s Fleet) Available(ctx context.Context) ([]domain.Vehicle, error) { return s.Repo.Available(ctx) }
