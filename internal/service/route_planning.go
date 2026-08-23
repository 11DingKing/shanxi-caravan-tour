package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"math"
	"sort"
	"strings"
	"time"
)

type Stop struct {
	ID, Name, Region    string
	Latitude, Longitude float64
	Arrive, Depart      time.Time
	Duration            time.Duration
	Sequence            int
}
type RoutePlan struct {
	RouteID         string
	Stops           []Stop
	TotalDistanceKM float64
	TotalDuration   time.Duration
	GeneratedAt     time.Time
	Warnings        []string
}
type RoutePlanner struct {
	Routes store.Routes
	Camps  store.Camps
}

func (p RoutePlanner) Build(ctx context.Context, routeID string, stops []Stop) (RoutePlan, error) {
	r, e := p.Routes.Get(ctx, routeID)
	if e != nil {
		return RoutePlan{}, e
	}
	if r.Status != domain.RoutePublished {
		return RoutePlan{}, domain.ErrInvalidState
	}
	if len(stops) == 0 {
		return RoutePlan{}, fmt.Errorf("stops required: %w", domain.ErrInvalidState)
	}
	sort.SliceStable(stops, func(i, j int) bool { return stops[i].Sequence < stops[j].Sequence })
	plan := RoutePlan{RouteID: routeID, Stops: append([]Stop(nil), stops...), GeneratedAt: time.Now()}
	for i := range plan.Stops {
		if strings.TrimSpace(plan.Stops[i].Name) == "" {
			plan.Warnings = append(plan.Warnings, "stop without name")
		}
		if i > 0 {
			d := distance(plan.Stops[i-1], plan.Stops[i])
			plan.TotalDistanceKM += d
			plan.TotalDuration += time.Duration(d/45*float64(time.Hour)) + plan.Stops[i].Duration
		}
	}
	return plan, nil
}
func distance(a, b Stop) float64 {
	lat := math.Abs(a.Latitude - b.Latitude)
	lon := math.Abs(a.Longitude - b.Longitude)
	return math.Sqrt(lat*lat+lon*lon) * 111
}
func (p RoutePlanner) Validate(plan RoutePlan) error {
	if plan.RouteID == "" || len(plan.Stops) == 0 {
		return domain.ErrInvalidState
	}
	for i, s := range plan.Stops {
		if s.Sequence != i+1 {
			return fmt.Errorf("sequence %d invalid", s.Sequence)
		}
		if s.Depart.Before(s.Arrive) {
			return domain.ErrInvalidState
		}
	}
	return nil
}
func (p RoutePlanner) NextStop(plan RoutePlan, now time.Time) (Stop, bool) {
	for _, s := range plan.Stops {
		if s.Arrive.After(now) {
			return s, true
		}
	}
	return Stop{}, false
}
func (p RoutePlanner) CompletedStops(plan RoutePlan, now time.Time) int {
	n := 0
	for _, s := range plan.Stops {
		if !s.Depart.After(now) {
			n++
		}
	}
	return n
}
func (p RoutePlanner) Progress(plan RoutePlan, now time.Time) float64 {
	if len(plan.Stops) == 0 {
		return 0
	}
	return float64(p.CompletedStops(plan, now)) / float64(len(plan.Stops))
}
func (p RoutePlanner) EstimateArrival(plan RoutePlan, start time.Time) []time.Time {
	out := make([]time.Time, len(plan.Stops))
	at := start
	for i, s := range plan.Stops {
		if i > 0 {
			d := distance(plan.Stops[i-1], s)
			at = at.Add(time.Duration(d / 45 * float64(time.Hour)))
		}
		out[i] = at
		at = at.Add(s.Duration)
	}
	return out
}
func (p RoutePlanner) Summary(plan RoutePlan) map[string]any {
	return map[string]any{"route_id": plan.RouteID, "stops": len(plan.Stops), "distance_km": plan.TotalDistanceKM, "duration": plan.TotalDuration.String(), "warnings": len(plan.Warnings)}
}
