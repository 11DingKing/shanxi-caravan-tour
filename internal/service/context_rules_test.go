package service

import (
	"context"
	"errors"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"testing"
	"time"
)

func TestContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := DefaultBookingRules()
	if e := ctx.Err(); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	if e := r.ValidateWindow(time.Now().Add(time.Hour), time.Now().Add(2*time.Hour), time.Now()); e != nil {
		t.Fatal(e)
	}
}
func TestRulesReasonVariants(t *testing.T) {
	r := DefaultBookingRules()
	now := time.Now()
	cases := []struct {
		name string
		err  error
		want string
	}{{"lead", r.ValidateWindow(now.Add(time.Minute), now.Add(time.Hour), now), "lead_time"}, {"guest", r.ValidateGuests(100), "guest_limit"}, {"region", r.ValidateRoute("Mars"), "region"}, {"stay", r.ValidateWindow(now.Add(time.Hour), now.Add(20*24*time.Hour), now), "duration"}, {"key", r.ValidateKey(""), "idempotency"}}
	for _, c := range cases {
		if got := r.Reason(c.err); got != c.want {
			t.Fatalf("%s got %s", c.name, got)
		}
	}
}
func TestRulesVehicle(t *testing.T) {
	r := DefaultBookingRules()
	if e := r.ValidateVehicle("", false); e != nil {
		t.Fatal(e)
	}
	if e := r.ValidateVehicle("", true); e == nil {
		t.Fatal("required vehicle accepted")
	}
}
func TestRulesPeakAndEstimate(t *testing.T) {
	r := DefaultBookingRules()
	for _, n := range []int{1, 2, 8} {
		if e := r.ValidateGuests(n); e != nil {
			t.Fatal(e)
		}
	}
	if r.EstimateGuests(4, 4, 1) {
		t.Fatal("full camp")
	}
}
func TestRulesStatusLabels(t *testing.T) {
	r := DefaultBookingRules()
	statuses := []domain.BookingStatus{domain.BookingPending, domain.BookingConfirmed, domain.BookingCheckedIn, domain.BookingCompleted, domain.BookingCancelled, domain.BookingExpired}
	for _, s := range statuses {
		if r.StatusLabel(s) == "未知" {
			t.Fatal(s)
		}
	}
	payments := []domain.PaymentStatus{domain.PaymentPending, domain.PaymentCaptured, domain.PaymentFailed, domain.PaymentRefunded}
	for _, s := range payments {
		if r.PaymentLabel(s) == "未知" {
			t.Fatal(s)
		}
	}
}
func TestRulesWindowBoundaries(t *testing.T) {
	r := DefaultBookingRules()
	now := time.Now()
	start := now.Add(r.MinimumLead)
	if e := r.ValidateWindow(start, start.Add(time.Hour), now); e != nil {
		t.Fatal(e)
	}
	if r.NightCount(start, start.Add(48*time.Hour)) != 2 {
		t.Fatal("nights")
	}
}
func TestRulesCancelBoundary(t *testing.T) {
	r := DefaultBookingRules()
	now := time.Now()
	if r.CanCancel(domain.BookingPending, now, now.Add(r.MinimumLead-time.Nanosecond)) {
		t.Fatal("too soon")
	}
	if !r.CanCancel(domain.BookingPending, now, now.Add(r.MinimumLead+time.Nanosecond)) {
		t.Fatal("valid cancellation")
	}
}
func TestRulesTransitionCombinations(t *testing.T) {
	r := DefaultBookingRules()
	if r.CanConfirm(domain.BookingConfirmed, domain.PaymentCaptured) {
		t.Fatal("double confirm")
	}
	if r.CanCheckIn(domain.BookingPending, time.Now(), time.Now(), time.Now().Add(time.Hour)) {
		t.Fatal("pending checkin")
	}
	if r.CanComplete(domain.BookingConfirmed, time.Now(), time.Now().Add(-time.Hour)) {
		t.Fatal("confirmed complete")
	}
}
func TestRulesDescriptions(t *testing.T) {
	r := DefaultBookingRules()
	d := r.Describe()
	if d["max_guests"] != 8 {
		t.Fatal(d)
	}
	if d["regions"] != 4 {
		t.Fatal(d)
	}
}
func TestRulesNormalize(t *testing.T) {
	r := DefaultBookingRules()
	for _, in := range []string{"Shanxi", " shanxi ", "SHANXI"} {
		if r.NormalizeRegion(in) == "" {
			t.Fatal(in)
		}
	}
}
func TestRulesAllowedRegionMap(t *testing.T) {
	r := DefaultBookingRules()
	for region := range r.AllowedRegions {
		if r.ValidateRoute(region) != nil {
			t.Fatal(region)
		}
	}
}
func TestRulesDurationMaximum(t *testing.T) {
	r := DefaultBookingRules()
	now := time.Now()
	if e := r.ValidateWindow(now.Add(time.Hour), now.Add(r.MaximumStay+2*time.Hour), now); e == nil {
		t.Fatal("maximum ignored")
	}
}
func TestRulesIDLength(t *testing.T) {
	r := DefaultBookingRules()
	long := string(make([]byte, 121))
	if e := r.ValidateKey(long); e == nil {
		t.Fatal("long key")
	}
}
func TestRulesNameValidation(t *testing.T) {
	if domain.ValidateName("  Caravan  ") != nil {
		t.Fatal("trim name")
	}
	if domain.ValidateName(string(make([]rune, 81))) == nil {
		t.Fatal("long name")
	}
}
func TestRulesCapacityValidation(t *testing.T) {
	if domain.ValidateCapacity(200) != nil {
		t.Fatal("capacity")
	}
	if domain.ValidateCapacity(201) == nil {
		t.Fatal("capacity high")
	}
}
func TestRulesPlateValidation(t *testing.T) {
	if domain.ValidatePlate("晋A12345") != nil {
		t.Fatal("plate")
	}
	if domain.ValidatePlate("x") == nil {
		t.Fatal("short plate")
	}
}
func TestRulesSortStable(t *testing.T) {
	r := DefaultBookingRules()
	xs := []domain.BookingStatus{domain.BookingExpired, domain.BookingCancelled, domain.BookingPending, domain.BookingCheckedIn}
	r.SortStatuses(xs)
	if xs[0] != domain.BookingPending {
		t.Fatal(xs)
	}
}
func TestRulesAllowedAction(t *testing.T) {
	if !domain.Allowed(domain.RoleAdmin, "archive-route") {
		t.Fatal("admin")
	}
	if domain.Allowed(domain.RoleTraveler, "archive-route") {
		t.Fatal("traveler")
	}
	if !domain.Allowed(domain.RoleTraveler, "create-booking") {
		t.Fatal("traveler booking")
	}
}
func TestRulesStateMachine(t *testing.T) {
	if !domain.CanTransitionBooking(domain.BookingPending, domain.BookingConfirmed) {
		t.Fatal("confirm")
	}
	if domain.CanTransitionBooking(domain.BookingPending, domain.BookingCompleted) {
		t.Fatal("skip state")
	}
	if !domain.CanTransitionVehicle(domain.VehicleReady, domain.VehicleReserved) {
		t.Fatal("reserve")
	}
}
func TestRulesErrorIdentity(t *testing.T) {
	r := DefaultBookingRules()
	if !errors.Is(r.ValidateGuests(0), domain.ErrInvalidState) {
		t.Fatal("identity")
	}
	if !errors.Is(r.ValidateRoute(""), domain.ErrInvalidState) {
		t.Fatal("identity route")
	}
}
