package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"time"
)

type AvailabilityService struct {
	Repo     store.AvailabilityRepo
	Camps    store.Camps
	Vehicles store.Vehicles
}

func (s AvailabilityService) HoldCamp(ctx context.Context, campID, ownerID, reference string, start, end time.Time, guests int) error {
	if guests < 1 {
		return domain.ErrInvalidState
	}
	camp, err := s.Camps.Get(ctx, campID)
	if err != nil {
		return err
	}
	if camp.Status != domain.CampOpen || camp.Capacity-camp.Occupied < int64(guests) {
		return domain.ErrCapacity
	}
	return s.Repo.Hold(ctx, campID, ownerID, fmt.Sprintf("%s:%d", reference, guests), start, end)
}

func (s AvailabilityService) HoldVehicle(ctx context.Context, vehicleID, ownerID, reference string, start, end time.Time) error {
	vehicle, err := s.Vehicles.Get(ctx, vehicleID)
	if err != nil {
		return err
	}
	if vehicle.Status != domain.VehicleReady {
		return domain.ErrConflict
	}
	return s.Repo.Hold(ctx, vehicleID, ownerID, reference, start, end)
}

func (s AvailabilityService) Confirm(ctx context.Context, resourceID, ownerID string, start, end time.Time) error {
	return s.Repo.Book(ctx, resourceID, ownerID, start, end)
}

func (s AvailabilityService) Release(ctx context.Context, resourceID, ownerID string, start, end time.Time) error {
	return s.Repo.Release(ctx, resourceID, ownerID, start, end)
}

func (s AvailabilityService) IsFree(ctx context.Context, resourceID string, start, end time.Time) (bool, error) {
	windows, err := s.Repo.List(ctx, resourceID)
	if err != nil {
		return false, err
	}
	return domain.Available(windows, resourceID, start, end), nil
}

func (s AvailabilityService) OwnerReservations(ctx context.Context, ownerID string) ([]domain.ResourceWindow, error) {
	return s.Repo.OwnerWindows(ctx, ownerID)
}

func (s AvailabilityService) Expire(ctx context.Context, now time.Time) (int64, error) {
	return s.Repo.Expire(ctx, now)
}

func (s AvailabilityService) ValidateResource(ctx context.Context, resourceID string) error {
	windows, err := s.Repo.List(ctx, resourceID)
	if err != nil {
		return err
	}
	return domain.ValidateWindows(windows)
}

func (s AvailabilityService) Active(ctx context.Context, resourceID string, at time.Time) ([]domain.ResourceWindow, error) {
	windows, err := s.Repo.List(ctx, resourceID)
	if err != nil {
		return nil, err
	}
	return domain.ActiveWindows(windows, at), nil
}
