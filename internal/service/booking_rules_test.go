package service

import (
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"testing"
	"time"
)

func TestBookingRulesDefaults(t *testing.T) {
	r := DefaultBookingRules()
	if r.MaxGuests != 8 || r.MinimumLead <= 0 || r.MaximumStay <= 0 {
		t.Fatal(r.Describe())
	}
	if !r.AllowedRegions["Shanxi"] {
		t.Fatal("region missing")
	}
}
func TestBookingRulesRoute(t *testing.T) {
	r := DefaultBookingRules()
	if e := r.ValidateRoute("Shanxi"); e != nil {
		t.Fatal(e)
	}
	if e := r.ValidateRoute("Unknown"); e == nil {
		t.Fatal("unknown accepted")
	}
	if r.NormalizeRegion(" shanxi") != "Shanxi" {
		t.Fatal("normalize")
	}
}
func TestBookingRulesGuests(t *testing.T) {
	r := DefaultBookingRules()
	if e := r.ValidateGuests(1); e != nil {
		t.Fatal(e)
	}
	if e := r.ValidateGuests(9); e == nil {
		t.Fatal("too many")
	}
	if r.EstimateGuests(5, 3, 2) == false {
		t.Fatal("estimate")
	}
}
func TestBookingRulesWindow(t *testing.T) {
	r := DefaultBookingRules()
	now := time.Now()
	if e := r.ValidateWindow(now.Add(time.Hour), now.Add(2*time.Hour), now); e != nil {
		t.Fatal(e)
	}
	if e := r.ValidateWindow(now.Add(10*time.Minute), now.Add(time.Hour), now); e == nil {
		t.Fatal("lead ignored")
	}
	if e := r.ValidateWindow(now.Add(time.Hour), now.Add(20*24*time.Hour), now); e == nil {
		t.Fatal("duration ignored")
	}
}
func TestBookingRulesKey(t *testing.T) {
	r := DefaultBookingRules()
	if e := r.ValidateKey("k"); e != nil {
		t.Fatal(e)
	}
	if e := r.ValidateKey(" "); e == nil {
		t.Fatal("empty key")
	}
	if r.NormalizeKey(" x ") != "x" {
		t.Fatal("trim")
	}
}
func TestBookingRulesCombined(t *testing.T) {
	r := DefaultBookingRules()
	now := time.Now()
	if e := r.Validate("Shanxi", 2, "k", "", now.Add(time.Hour), now.Add(2*time.Hour), now); e != nil {
		t.Fatal(e)
	}
	if r.Reason(nil) != "valid" {
		t.Fatal("reason")
	}
}
func TestBookingRulesPeak(t *testing.T) {
	r := DefaultBookingRules()
	if !r.IsPeak(time.Date(2026, 8, 22, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("Saturday not peak")
	}
	if r.IsPeak(time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("Monday peak")
	}
}
func TestBookingRulesNights(t *testing.T) {
	r := DefaultBookingRules()
	now := time.Now()
	if r.NightCount(now, now.Add(24*time.Hour)) != 1 {
		t.Fatal("one night")
	}
	if r.NightCount(now, now.Add(25*time.Hour)) != 2 {
		t.Fatal("two nights")
	}
}
func TestBookingRulesCancellation(t *testing.T) {
	r := DefaultBookingRules()
	now := time.Now()
	if !r.CanCancel(domain.BookingConfirmed, now, now.Add(time.Hour)) {
		t.Fatal("cancel")
	}
	if r.CanCancel(domain.BookingCompleted, now, now.Add(time.Hour)) {
		t.Fatal("completed cancel")
	}
}
func TestBookingRulesConfirmCheckinComplete(t *testing.T) {
	r := DefaultBookingRules()
	if !r.CanConfirm(domain.BookingPending, domain.PaymentCaptured) {
		t.Fatal("confirm")
	}
	now := time.Now()
	if !r.CanCheckIn(domain.BookingConfirmed, now, now.Add(-time.Hour), now.Add(time.Hour)) {
		t.Fatal("checkin")
	}
	if !r.CanComplete(domain.BookingCheckedIn, now, now.Add(-time.Hour)) {
		t.Fatal("complete")
	}
}
func TestBookingRulesLabels(t *testing.T) {
	r := DefaultBookingRules()
	if r.StatusLabel(domain.BookingPending) == "" || r.PaymentLabel(domain.PaymentCaptured) == "" {
		t.Fatal("labels")
	}
}
func TestBookingRulesSort(t *testing.T) {
	r := DefaultBookingRules()
	xs := []domain.BookingStatus{domain.BookingCompleted, domain.BookingPending, domain.BookingConfirmed}
	r.SortStatuses(xs)
	if xs[0] != domain.BookingPending || xs[2] != domain.BookingCompleted {
		t.Fatal(xs)
	}
}
