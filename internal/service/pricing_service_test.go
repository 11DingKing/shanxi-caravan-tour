package service

import (
	"context"
	"testing"
	"time"
)

func TestPricingQuote(t *testing.T) {
	s := PricingService{}
	now := time.Now().Add(time.Hour)
	got, e := s.Quote(context.Background(), "r", 2, now, now.Add(48*time.Hour))
	if e != nil || got <= 0 {
		t.Fatalf("%d %v", got, e)
	}
	if _, e = s.Quote(context.Background(), "r", 0, now, now.Add(time.Hour)); e == nil {
		t.Fatal("zero guests accepted")
	}
	parts := s.Breakdown("r", 2, now, now.Add(24*time.Hour))
	if parts["base"] != 200000 {
		t.Fatal(parts)
	}
}
