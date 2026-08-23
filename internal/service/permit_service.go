package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"time"
)

type PermitsService struct {
	Permits store.Permits
	Routes  store.Routes
	Fleet   store.Vehicles
}

func (s PermitsService) Issue(ctx context.Context, p store.Permit) error {
	if p.ValidTo.Before(p.ValidFrom) || p.Authority == "" || p.Reference == "" {
		return domain.ErrInvalidState
	}
	if _, e := s.Routes.Get(ctx, p.RouteID); e != nil {
		return e
	}
	if _, e := s.Fleet.Get(ctx, p.VehicleID); e != nil {
		return e
	}
	return s.Permits.Create(ctx, p)
}
func (s PermitsService) Check(ctx context.Context, route, vehicle string, at time.Time) error {
	if _, e := s.Permits.Active(ctx, route, vehicle, at); e != nil {
		return fmt.Errorf("permit check: %w", e)
	}
	return nil
}
func (s PermitsService) Window(ctx context.Context, route, vehicle string) (time.Time, time.Time, error) {
	p, e := s.Permits.Active(ctx, route, vehicle, time.Now())
	if e != nil {
		return time.Time{}, time.Time{}, e
	}
	return p.ValidFrom, p.ValidTo, nil
}
