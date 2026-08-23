package domain

import (
	"fmt"
	"sort"
	"time"
)

type AvailabilityState string

const (
	AvailabilityOpen    AvailabilityState = "open"
	AvailabilityHeld    AvailabilityState = "held"
	AvailabilityBooked  AvailabilityState = "booked"
	AvailabilityBlocked AvailabilityState = "blocked"
)

type ResourceWindow struct {
	ResourceID string
	StartAt    time.Time
	EndAt      time.Time
	State      AvailabilityState
	OwnerID    string
	Reference  string
}

func (w ResourceWindow) Valid() bool {
	return w.ResourceID != "" && !w.StartAt.IsZero() && w.EndAt.After(w.StartAt)
}

func (w ResourceWindow) Overlaps(other ResourceWindow) bool {
	return w.Valid() && other.Valid() && w.StartAt.Before(other.EndAt) && other.StartAt.Before(w.EndAt)
}

func (w ResourceWindow) Active() bool {
	return w.State == AvailabilityHeld || w.State == AvailabilityBooked
}

func (w ResourceWindow) Contains(at time.Time) bool {
	return !at.Before(w.StartAt) && at.Before(w.EndAt)
}

func ValidateWindows(windows []ResourceWindow) error {
	byResource := map[string][]ResourceWindow{}
	for _, window := range windows {
		if !window.Valid() {
			return fmt.Errorf("invalid resource window: %w", ErrInvalidState)
		}
		byResource[window.ResourceID] = append(byResource[window.ResourceID], window)
	}
	for _, list := range byResource {
		sort.Slice(list, func(i, j int) bool { return list[i].StartAt.Before(list[j].StartAt) })
		for i := 1; i < len(list); i++ {
			if list[i-1].Active() && list[i].Active() && list[i-1].Overlaps(list[i]) {
				return fmt.Errorf("resource windows overlap: %w", ErrConflict)
			}
		}
	}
	return nil
}

func Available(windows []ResourceWindow, resourceID string, start, end time.Time) bool {
	candidate := ResourceWindow{ResourceID: resourceID, StartAt: start, EndAt: end, State: AvailabilityOpen}
	for _, window := range windows {
		if window.ResourceID == resourceID && window.Active() && window.Overlaps(candidate) {
			return false
		}
	}
	return candidate.Valid()
}

func FindWindow(windows []ResourceWindow, resourceID, ownerID string) (ResourceWindow, error) {
	for _, window := range windows {
		if window.ResourceID == resourceID && window.OwnerID == ownerID {
			return window, nil
		}
	}
	return ResourceWindow{}, ErrNotFound
}

func ReleaseOwner(windows []ResourceWindow, ownerID string) []ResourceWindow {
	out := make([]ResourceWindow, 0, len(windows))
	for _, window := range windows {
		if window.OwnerID != ownerID {
			out = append(out, window)
		}
	}
	return out
}

func ActiveWindows(windows []ResourceWindow, at time.Time) []ResourceWindow {
	out := []ResourceWindow{}
	for _, window := range windows {
		if window.Active() && window.Contains(at) {
			out = append(out, window)
		}
	}
	return out
}

func WindowDuration(window ResourceWindow) time.Duration {
	if !window.Valid() {
		return 0
	}
	return window.EndAt.Sub(window.StartAt)
}
