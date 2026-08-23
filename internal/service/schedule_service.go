package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"time"
)

type ScheduleService struct {
	Repo     store.ScheduleRepo
	Routes   store.Routes
	Vehicles store.Vehicles
	Permits  store.Permits
}

func (s ScheduleService) Create(ctx context.Context, schedule domain.TripSchedule) error {
	if err := schedule.Validate(); err != nil {
		return err
	}
	route, err := s.Routes.Get(ctx, schedule.RouteID)
	if err != nil {
		return err
	}
	if route.Status != domain.RoutePublished {
		return fmt.Errorf("route not published: %w", domain.ErrInvalidState)
	}
	vehicle, err := s.Vehicles.Get(ctx, schedule.VehicleID)
	if err != nil {
		return err
	}
	if vehicle.Status == domain.VehicleMaintenance {
		return domain.ErrConflict
	}
	return s.Repo.Create(ctx, schedule)
}

func (s ScheduleService) Get(ctx context.Context, id string) (domain.TripSchedule, error) {
	return s.Repo.Get(ctx, id)
}

func (s ScheduleService) Ready(ctx context.Context, id string) error {
	schedule, err := s.Repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if err = schedule.Validate(); err != nil {
		return err
	}
	return s.Repo.Transition(ctx, id, schedule.Status, domain.ScheduleReady, schedule.Version)
}

func (s ScheduleService) Start(ctx context.Context, id string, now time.Time) error {
	schedule, err := s.Repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if now.Before(schedule.StartAt.Add(-2 * time.Hour)) {
		return domain.ErrInvalidState
	}
	return s.Repo.Transition(ctx, id, schedule.Status, domain.ScheduleRunning, schedule.Version)
}

func (s ScheduleService) Finish(ctx context.Context, id string, now time.Time) error {
	schedule, err := s.Repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if now.Before(schedule.EndAt) {
		return domain.ErrInvalidState
	}
	return s.Repo.Transition(ctx, id, schedule.Status, domain.ScheduleDone, schedule.Version)
}

func (s ScheduleService) Cancel(ctx context.Context, id string) error {
	schedule, err := s.Repo.Get(ctx, id)
	if err != nil {
		return err
	}
	return s.Repo.Transition(ctx, id, schedule.Status, domain.ScheduleCancelled, schedule.Version)
}

func (s ScheduleService) List(ctx context.Context, routeID string) ([]domain.TripSchedule, error) {
	return s.Repo.List(ctx, routeID)
}

func (s ScheduleService) Next(ctx context.Context, id string, now time.Time) (domain.ScheduleStop, bool, error) {
	schedule, err := s.Repo.Get(ctx, id)
	if err != nil {
		return domain.ScheduleStop{}, false, err
	}
	stop, ok := schedule.NextStop(now)
	return stop, ok, nil
}

func (s ScheduleService) Progress(ctx context.Context, id string, now time.Time) (float64, error) {
	schedule, err := s.Repo.Get(ctx, id)
	if err != nil {
		return 0, err
	}
	return schedule.Progress(now), nil
}
