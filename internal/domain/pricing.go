package domain

import "time"

type PriceRule struct {
	ID, RouteID                           string
	BaseCents, WeekendCents, HolidayCents int64
	EffectiveFrom, EffectiveTo            time.Time
	Active                                bool
}

func (p PriceRule) Valid(at time.Time) bool {
	return p.Active && !at.Before(p.EffectiveFrom) && at.Before(p.EffectiveTo)
}
func (p PriceRule) Price(at time.Time, guests int) int64 {
	if guests < 1 {
		return 0
	}
	unit := p.BaseCents
	if at.Weekday() == time.Saturday || at.Weekday() == time.Sunday {
		unit = p.WeekendCents
	}
	return unit * int64(guests)
}
func BuildPriceRules(route string, now time.Time) []PriceRule {
	return []PriceRule{{ID: route + "-standard", RouteID: route, BaseCents: 100000, WeekendCents: 120000, HolidayCents: 150000, EffectiveFrom: now.Add(-24 * time.Hour), EffectiveTo: now.AddDate(1, 0, 0), Active: true}}
}
