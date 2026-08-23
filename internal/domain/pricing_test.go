package domain

import (
	"testing"
	"time"
)

func TestPriceRuleWeekend(t *testing.T) {
	now := time.Date(2026, 8, 22, 10, 0, 0, 0, time.UTC)
	r := PriceRule{BaseCents: 100, WeekendCents: 200, EffectiveFrom: now.Add(-time.Hour), EffectiveTo: now.Add(time.Hour), Active: true}
	if r.Price(now, 2) != 400 {
		t.Fatal(r.Price(now, 2))
	}
	if !r.Valid(now) {
		t.Fatal("rule invalid")
	}
}
func TestPriceRuleInactive(t *testing.T) {
	r := PriceRule{Active: false, EffectiveFrom: time.Now().Add(-time.Hour), EffectiveTo: time.Now().Add(time.Hour)}
	if r.Valid(time.Now()) {
		t.Fatal("inactive rule")
	}
}
