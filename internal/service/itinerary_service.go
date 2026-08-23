package service

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"time"
)

type Itineraries struct {
	Routes store.Routes
	Camps  store.Camps
}
type Itinerary struct {
	Route       domain.Route
	Camps       []domain.Camp
	GeneratedAt time.Time
}

func (s Itineraries) Build(ctx context.Context, route string) (Itinerary, error) {
	r, e := s.Routes.Get(ctx, route)
	if e != nil {
		return Itinerary{}, e
	}
	c, e := s.Camps.ForRoute(ctx, route)
	if e != nil {
		return Itinerary{}, e
	}
	return Itinerary{Route: r, Camps: c, GeneratedAt: time.Now()}, nil
}
func (s Itineraries) CanTravel(x Itinerary) bool {
	return x.Route.Status == domain.RoutePublished && len(x.Camps) > 0
}
