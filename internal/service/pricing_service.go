package service

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"sort"
	"time"
)

type PricingService struct{}

func (PricingService) Quote(ctx context.Context, route string, guests int, start, end time.Time) (int64, error) {
	if e := domain.ValidWindow(start, end); e != nil {
		return 0, e
	}
	if e := domain.ValidateGuests(guests); e != nil {
		return 0, e
	}
	rules := domain.BuildPriceRules(route, start)
	sort.Slice(rules, func(i, j int) bool { return rules[i].EffectiveFrom.After(rules[j].EffectiveFrom) })
	for _, r := range rules {
		if r.Valid(start) {
			nights := int64(end.Sub(start) / (24 * time.Hour))
			if nights < 1 {
				nights = 1
			}
			return r.Price(start, guests) * nights, nil
		}
	}
	return 0, domain.ErrInvalidState
}
func (PricingService) Breakdown(route string, guests int, start, end time.Time) map[string]int64 {
	n := int64(end.Sub(start) / (24 * time.Hour))
	if n < 1 {
		n = 1
	}
	base := int64(guests) * 100000
	return map[string]int64{"base": base * n, "guests": int64(guests), "nights": n}
}
