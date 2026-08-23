package domain

import (
	"fmt"
	"sort"
	"time"
)

type ScheduleStatus string

const (
	ScheduleDraft     ScheduleStatus = "draft"
	ScheduleReady     ScheduleStatus = "ready"
	ScheduleRunning   ScheduleStatus = "running"
	ScheduleDone      ScheduleStatus = "done"
	ScheduleCancelled ScheduleStatus = "cancelled"
)

type ScheduleStop struct {
	ID       string
	RouteID  string
	CampID   string
	Name     string
	Sequence int
	ArriveAt time.Time
	DepartAt time.Time
	Buffer   time.Duration
}

type TripSchedule struct {
	ID        string
	RouteID   string
	VehicleID string
	DriverID  string
	Status    ScheduleStatus
	Stops     []ScheduleStop
	StartAt   time.Time
	EndAt     time.Time
	Version   int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

func CanTransitionSchedule(from, to ScheduleStatus) bool {
	switch from {
	case ScheduleDraft:
		return to == ScheduleReady || to == ScheduleCancelled
	case ScheduleReady:
		return to == ScheduleRunning || to == ScheduleCancelled
	case ScheduleRunning:
		return to == ScheduleDone || to == ScheduleCancelled
	case ScheduleDone, ScheduleCancelled:
		return false
	default:
		return false
	}
}

func (s TripSchedule) Validate() error {
	if s.ID == "" || s.RouteID == "" || s.VehicleID == "" {
		return fmt.Errorf("schedule identity missing: %w", ErrInvalidState)
	}
	if s.EndAt.IsZero() || s.StartAt.IsZero() || !s.EndAt.After(s.StartAt) {
		return fmt.Errorf("schedule window invalid: %w", ErrInvalidState)
	}
	if len(s.Stops) == 0 {
		return fmt.Errorf("schedule stops missing: %w", ErrInvalidState)
	}
	stops := append([]ScheduleStop(nil), s.Stops...)
	sort.Slice(stops, func(i, j int) bool { return stops[i].Sequence < stops[j].Sequence })
	for i, stop := range stops {
		if stop.Sequence != i+1 {
			return fmt.Errorf("schedule sequence invalid: %w", ErrInvalidState)
		}
		if stop.ArriveAt.Before(s.StartAt) || stop.DepartAt.After(s.EndAt) || !stop.DepartAt.After(stop.ArriveAt) {
			return fmt.Errorf("schedule stop window invalid: %w", ErrInvalidState)
		}
	}
	return nil
}

func (s TripSchedule) OrderedStops() []ScheduleStop {
	stops := append([]ScheduleStop(nil), s.Stops...)
	sort.SliceStable(stops, func(i, j int) bool { return stops[i].Sequence < stops[j].Sequence })
	return stops
}

func (s TripSchedule) NextStop(now time.Time) (ScheduleStop, bool) {
	for _, stop := range s.OrderedStops() {
		if stop.DepartAt.After(now) {
			return stop, true
		}
	}
	return ScheduleStop{}, false
}

func (s TripSchedule) CompletedStops(now time.Time) int {
	n := 0
	for _, stop := range s.Stops {
		if !stop.DepartAt.After(now) {
			n++
		}
	}
	return n
}

func (s TripSchedule) Progress(now time.Time) float64 {
	if len(s.Stops) == 0 {
		return 0
	}
	return float64(s.CompletedStops(now)) / float64(len(s.Stops))
}

func (s TripSchedule) IsWithin(now time.Time) bool {
	return !now.Before(s.StartAt) && now.Before(s.EndAt)
}

func (s TripSchedule) Remaining(now time.Time) time.Duration {
	if now.After(s.EndAt) {
		return 0
	}
	return s.EndAt.Sub(now)
}

func (s TripSchedule) StopByID(id string) (ScheduleStop, error) {
	for _, stop := range s.Stops {
		if stop.ID == id {
			return stop, nil
		}
	}
	return ScheduleStop{}, ErrNotFound
}

func (s *TripSchedule) AddStop(stop ScheduleStop) error {
	if stop.ID == "" || stop.Name == "" || stop.CampID == "" {
		return ErrInvalidState
	}
	if stop.Sequence <= 0 {
		stop.Sequence = len(s.Stops) + 1
	}
	if _, err := s.StopByID(stop.ID); err == nil {
		return ErrConflict
	}
	s.Stops = append(s.Stops, stop)
	s.UpdatedAt = time.Now()
	return nil
}

func (s *TripSchedule) RemoveStop(id string) error {
	idx := -1
	for i, stop := range s.Stops {
		if stop.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return ErrNotFound
	}
	s.Stops = append(s.Stops[:idx], s.Stops[idx+1:]...)
	for i := range s.Stops {
		s.Stops[i].Sequence = i + 1
	}
	s.UpdatedAt = time.Now()
	return nil
}

func (s *TripSchedule) MoveStop(id string, sequence int) error {
	if sequence <= 0 || sequence > len(s.Stops) {
		return ErrInvalidState
	}
	stop, err := s.StopByID(id)
	if err != nil {
		return err
	}
	for i := range s.Stops {
		if s.Stops[i].ID == id {
			s.Stops[i].Sequence = sequence
		} else if s.Stops[i].Sequence >= sequence && s.Stops[i].Sequence < stop.Sequence {
			s.Stops[i].Sequence++
		} else if s.Stops[i].Sequence <= sequence && s.Stops[i].Sequence > stop.Sequence {
			s.Stops[i].Sequence--
		}
	}
	s.UpdatedAt = time.Now()
	return nil
}

func (s TripSchedule) TotalBuffer() time.Duration {
	var total time.Duration
	for _, stop := range s.Stops {
		total += stop.Buffer
	}
	return total
}

func (s TripSchedule) Summary() map[string]any {
	return map[string]any{
		"id":         s.ID,
		"route_id":   s.RouteID,
		"vehicle_id": s.VehicleID,
		"status":     s.Status,
		"stops":      len(s.Stops),
		"progress":   s.Progress(time.Now()),
		"buffer":     s.TotalBuffer().String(),
	}
}
