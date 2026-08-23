package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"sync"
	"time"
)

type DispatchAssignment struct {
	ID         string
	ScheduleID string
	VehicleID  string
	DriverID   string
	State      string
	AssignedAt time.Time
	ReleasedAt time.Time
	Version    int64
}
type DispatchService struct {
	mu          sync.RWMutex
	assignments map[string]DispatchAssignment
}

func NewDispatchService() *DispatchService {
	return &DispatchService{assignments: map[string]DispatchAssignment{}}
}

func (s *DispatchService) Assign(ctx context.Context, scheduleID, vehicleID, driverID string) (DispatchAssignment, error) {
	select {
	case <-ctx.Done():
		return DispatchAssignment{}, ctx.Err()
	default:
	}
	if scheduleID == "" || vehicleID == "" || driverID == "" {
		return DispatchAssignment{}, domain.ErrInvalidState
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, assignment := range s.assignments {
		if assignment.ScheduleID == scheduleID && assignment.State == "active" {
			return DispatchAssignment{}, domain.ErrConflict
		}
		if assignment.VehicleID == vehicleID && assignment.State == "active" {
			return DispatchAssignment{}, domain.ErrConflict
		}
	}
	now := time.Now()
	assignment := DispatchAssignment{ID: fmt.Sprintf("dispatch-%d", now.UnixNano()), ScheduleID: scheduleID, VehicleID: vehicleID, DriverID: driverID, State: "active", AssignedAt: now, Version: 1}
	s.assignments[assignment.ID] = assignment
	return assignment, nil
}

func (s *DispatchService) Release(ctx context.Context, id string, version int64) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	assignment, ok := s.assignments[id]
	if !ok {
		return domain.ErrNotFound
	}
	if assignment.Version != version || assignment.State != "active" {
		return domain.ErrConflict
	}
	assignment.State = "released"
	assignment.Version++
	assignment.ReleasedAt = time.Now()
	s.assignments[id] = assignment
	return nil
}

func (s *DispatchService) Get(id string) (DispatchAssignment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.assignments[id]
	if !ok {
		return DispatchAssignment{}, domain.ErrNotFound
	}
	return x, nil
}
func (s *DispatchService) List(scheduleID string) []DispatchAssignment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []DispatchAssignment{}
	for _, x := range s.assignments {
		if scheduleID == "" || x.ScheduleID == scheduleID {
			out = append(out, x)
		}
	}
	return out
}
func (s *DispatchService) ActiveVehicle(vehicleID string) (DispatchAssignment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.assignments {
		if x.VehicleID == vehicleID && x.State == "active" {
			return x, nil
		}
	}
	return DispatchAssignment{}, domain.ErrNotFound
}
func (s *DispatchService) ActiveDriver(driverID string) (DispatchAssignment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.assignments {
		if x.DriverID == driverID && x.State == "active" {
			return x, nil
		}
	}
	return DispatchAssignment{}, domain.ErrNotFound
}
func (s *DispatchService) CountActive() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n := 0
	for _, x := range s.assignments {
		if x.State == "active" {
			n++
		}
	}
	return n
}
func (s *DispatchService) CancelAll(scheduleID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for id, x := range s.assignments {
		if x.ScheduleID == scheduleID && x.State == "active" {
			x.State = "released"
			x.Version++
			x.ReleasedAt = time.Now()
			s.assignments[id] = x
			n++
		}
	}
	return n
}
func (s *DispatchService) Snapshot() map[string]DispatchAssignment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := map[string]DispatchAssignment{}
	for id, x := range s.assignments {
		out[id] = x
	}
	return out
}
func (s *DispatchService) Restore(snapshot map[string]DispatchAssignment) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.assignments = map[string]DispatchAssignment{}
	for id, x := range snapshot {
		s.assignments[id] = x
	}
}
