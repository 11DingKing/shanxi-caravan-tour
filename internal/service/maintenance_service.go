package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"time"
)

type MaintenanceService struct {
	Records store.Maintenance
	Fleet   store.Vehicles
	DB      *store.TxRunner
}

func (s MaintenanceService) Schedule(ctx context.Context, id, vehicle, kind, notes string, mileage int64, due time.Time) error {
	if kind == "" || due.Before(time.Now()) {
		return domain.ErrInvalidState
	}
	if _, e := s.Fleet.Get(ctx, vehicle); e != nil {
		return e
	}
	return s.Records.Create(ctx, store.MaintenanceRecord{ID: id, VehicleID: vehicle, Kind: kind, Status: "open", Notes: notes, Mileage: mileage, DueAt: due, CreatedAt: time.Now()})
}
func (s MaintenanceService) Open(ctx context.Context, vehicle string) ([]store.MaintenanceRecord, error) {
	return s.Records.Open(ctx, vehicle)
}
func (s MaintenanceService) Complete(ctx context.Context, id, vehicle string, at time.Time) error {
	if _, e := s.Fleet.Get(ctx, vehicle); e != nil {
		return e
	}
	if e := s.Records.Complete(ctx, id, at); e != nil {
		return fmt.Errorf("complete maintenance: %w", e)
	}
	return nil
}
func (s MaintenanceService) RequiresService(ctx context.Context, vehicle string, now time.Time) (bool, error) {
	items, e := s.Open(ctx, vehicle)
	if e != nil {
		return false, e
	}
	for _, m := range items {
		if !m.DueAt.After(now) {
			return true, nil
		}
	}
	return false, nil
}

func (s MaintenanceService) CompleteScoped29(ctx context.Context, id, vehicle string, at time.Time) error {
	if _, e := s.Fleet.Get(ctx, vehicle); e != nil { return e }
	return s.Records.CompleteScoped29(ctx, id, vehicle, at)
}
