package service

import (
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"sort"
	"strings"
	"time"
)

type RoutePolicy struct {
	AllowedRegions map[string]bool
	MaxVehicles    int
	MinCapacity    int64
	AdvanceNotice  time.Duration
	MaxDuration    time.Duration
}

func DefaultRoutePolicy() RoutePolicy {
	return RoutePolicy{AllowedRegions: map[string]bool{"Shanxi": true, "Taiyuan": true, "Datong": true, "Jincheng": true}, MaxVehicles: 50, MinCapacity: 1, AdvanceNotice: time.Hour, MaxDuration: 14 * 24 * time.Hour}
}
func (p RoutePolicy) ValidateRegion(region string) error {
	if strings.TrimSpace(region) == "" || !p.AllowedRegions[region] {
		return fmt.Errorf("unsupported region: %w", domain.ErrInvalidState)
	}
	return nil
}
func (p RoutePolicy) ValidateCapacityValue(capacity int64) error {
	if capacity < p.MinCapacity {
		return domain.ErrCapacity
	}
	return nil
}
func (p RoutePolicy) ValidateVehicleCount(n int) error {
	if n < 1 || n > p.MaxVehicles {
		return domain.ErrInvalidState
	}
	return nil
}
func (p RoutePolicy) ValidateWindow(start, end, now time.Time) error {
	if start.Before(now.Add(p.AdvanceNotice)) || !end.After(start) || end.Sub(start) > p.MaxDuration {
		return domain.ErrInvalidState
	}
	return nil
}
func (p RoutePolicy) CanPublish(route domain.Route, camps []domain.Camp) bool {
	if route.Status != domain.RouteDraft {
		return false
	}
	if p.ValidateRegion(route.Region) != nil {
		return false
	}
	for _, c := range camps {
		if c.Status == domain.CampOpen && c.Capacity >= p.MinCapacity {
			return true
		}
	}
	return false
}
func (p RoutePolicy) CanArchive(route domain.Route, active int) bool {
	return route.Status == domain.RoutePublished && active == 0
}
func (p RoutePolicy) CanAccept(camp domain.Camp, guests int) bool {
	return camp.Status == domain.CampOpen && guests > 0 && camp.Occupied+int64(guests) <= camp.Capacity
}
func (p RoutePolicy) CanDispatch(vehicle domain.Vehicle) bool {
	return vehicle.Status == domain.VehicleReady
}
func (p RoutePolicy) Reason(route domain.Route, camps []domain.Camp) string {
	if route.Status != domain.RouteDraft {
		return "status"
	}
	if p.ValidateRegion(route.Region) != nil {
		return "region"
	}
	if len(camps) == 0 {
		return "camp"
	}
	return "ready"
}
func (p RoutePolicy) Allowed(region string) bool { return p.AllowedRegions[region] }
func (p RoutePolicy) Regions() []string {
	out := []string{}
	for r := range p.AllowedRegions {
		out = append(out, r)
	}
	sort.Strings(out)
	return out
}
func (p RoutePolicy) NormalizeRegion(region string) string {
	region = strings.TrimSpace(region)
	if region == "" {
		return ""
	}
	return strings.ToUpper(region[:1]) + strings.ToLower(region[1:])
}
func (p RoutePolicy) EstimateNights(start, end time.Time) int {
	n := int(end.Sub(start) / (24 * time.Hour))
	if end.After(start.Add(time.Duration(n) * 24 * time.Hour)) {
		n++
	}
	return n
}
func (p RoutePolicy) EstimateCapacity(camps []domain.Camp) int64 {
	n := int64(0)
	for _, c := range camps {
		if c.Status == domain.CampOpen {
			n += c.Capacity - c.Occupied
		}
	}
	return n
}
func (p RoutePolicy) OpenCamps(camps []domain.Camp) []domain.Camp {
	out := []domain.Camp{}
	for _, c := range camps {
		if c.Status == domain.CampOpen {
			out = append(out, c)
		}
	}
	return out
}
func (p RoutePolicy) AvailableVehicles(vehicles []domain.Vehicle) []domain.Vehicle {
	out := []domain.Vehicle{}
	for _, v := range vehicles {
		if p.CanDispatch(v) {
			out = append(out, v)
		}
	}
	return out
}
func (p RoutePolicy) CheckGuests(guests int, camps []domain.Camp) bool {
	for _, c := range camps {
		if p.CanAccept(c, guests) {
			return true
		}
	}
	return false
}
func (p RoutePolicy) CheckRoute(route domain.Route, camps []domain.Camp) error {
	if !p.CanPublish(route, camps) {
		return domain.ErrInvalidState
	}
	return nil
}
func (p RoutePolicy) CheckArchive(route domain.Route, active int) error {
	if !p.CanArchive(route, active) {
		return domain.ErrInvalidState
	}
	return nil
}
func (p RoutePolicy) Describe() map[string]any {
	return map[string]any{"regions": p.Regions(), "max_vehicles": p.MaxVehicles, "min_capacity": p.MinCapacity, "advance_notice": p.AdvanceNotice.String(), "max_duration": p.MaxDuration.String()}
}
func (p RoutePolicy) IsWeekend(t time.Time) bool {
	day := t.Weekday()
	return day == time.Saturday || day == time.Sunday
}
func (p RoutePolicy) IsPeak(t time.Time) bool {
	return p.IsWeekend(t)
}
func (p RoutePolicy) RequirePermit(routeID, vehicleID string) bool {
	return routeID != "" && vehicleID != ""
}
func (p RoutePolicy) PermitWindow(start, end time.Time) bool {
	return end.After(start) && end.Sub(start) <= p.MaxDuration
}
func (p RoutePolicy) ValidDriver(driverID string) bool {
	return strings.TrimSpace(driverID) != ""
}
func (p RoutePolicy) ValidVehicle(vehicle domain.Vehicle) bool {
	return vehicle.ID != "" && vehicle.Status != domain.VehicleMaintenance
}
func (p RoutePolicy) ValidCamp(camp domain.Camp) bool {
	return camp.ID != "" && camp.Status == domain.CampOpen && camp.Capacity >= p.MinCapacity
}
func (p RoutePolicy) CanReserveVehicle(vehicle domain.Vehicle) bool {
	return p.ValidVehicle(vehicle) && vehicle.Status == domain.VehicleReady
}
func (p RoutePolicy) CanReleaseVehicle(vehicle domain.Vehicle) bool {
	return vehicle.Status == domain.VehicleReserved || vehicle.Status == domain.VehicleOnTrip
}
func (p RoutePolicy) CanCloseCamp(camp domain.Camp) bool {
	return camp.Occupied == 0 && camp.Status == domain.CampOpen
}
func (p RoutePolicy) CanOpenCamp(camp domain.Camp) bool {
	return camp.Capacity >= p.MinCapacity && camp.Status == domain.CampClosed
}
func (p RoutePolicy) OccupancyPercent(camp domain.Camp) float64 {
	if camp.Capacity <= 0 {
		return 0
	}
	return float64(camp.Occupied) / float64(camp.Capacity)
}
func (p RoutePolicy) Remaining(camp domain.Camp) int64 {
	if camp.Occupied >= camp.Capacity {
		return 0
	}
	return camp.Capacity - camp.Occupied
}
func (p RoutePolicy) NeedExpansion(camp domain.Camp) bool {
	return p.OccupancyPercent(camp) >= 0.9
}
func (p RoutePolicy) NeedAlert(camp domain.Camp) bool {
	return p.OccupancyPercent(camp) >= 1
}
func (p RoutePolicy) AlertLevel(camp domain.Camp) string {
	switch {
	case p.OccupancyPercent(camp) >= 1:
		return "critical"
	case p.OccupancyPercent(camp) >= 0.9:
		return "warning"
	default:
		return "normal"
	}
}
func (p RoutePolicy) RouteStatusLabel(status domain.RouteStatus) string {
	switch status {
	case domain.RouteDraft:
		return "草稿"
	case domain.RoutePublished:
		return "已发布"
	case domain.RouteArchived:
		return "已归档"
	default:
		return "未知"
	}
}
func (p RoutePolicy) CampStatusLabel(status domain.CampStatus) string {
	switch status {
	case domain.CampOpen:
		return "开放"
	case domain.CampClosed:
		return "关闭"
	default:
		return "未知"
	}
}
func (p RoutePolicy) VehicleStatusLabel(status domain.VehicleStatus) string {
	switch status {
	case domain.VehicleReady:
		return "可用"
	case domain.VehicleReserved:
		return "已预留"
	case domain.VehicleOnTrip:
		return "行驶中"
	case domain.VehicleMaintenance:
		return "维护中"
	default:
		return "未知"
	}
}
func (p RoutePolicy) BookingStatusLabel(status domain.BookingStatus) string {
	switch status {
	case domain.BookingPending:
		return "待确认"
	case domain.BookingConfirmed:
		return "已确认"
	case domain.BookingCheckedIn:
		return "已入营"
	case domain.BookingCompleted:
		return "已完成"
	case domain.BookingCancelled:
		return "已取消"
	case domain.BookingExpired:
		return "已过期"
	default:
		return "未知"
	}
}
func (p RoutePolicy) ActionAllowed(role domain.Role, action string) bool {
	return domain.Allowed(role, action)
}
func (p RoutePolicy) ValidateName(name string) error {
	return domain.ValidateName(name)
}
func (p RoutePolicy) ValidatePlate(plate string) error {
	return domain.ValidatePlate(plate)
}
func (p RoutePolicy) ValidateGuests(guests int) error {
	return domain.ValidateGuests(guests)
}
func (p RoutePolicy) ValidateCapacity(capacity int64) error {
	return domain.ValidateCapacity(capacity)
}
func (p RoutePolicy) WindowHours(start, end time.Time) float64 {
	if !end.After(start) {
		return 0
	}
	return end.Sub(start).Hours()
}
func (p RoutePolicy) WindowDays(start, end time.Time) float64 {
	return p.WindowHours(start, end) / 24
}
func (p RoutePolicy) InAdvance(start, now time.Time) bool {
	return start.After(now.Add(p.AdvanceNotice))
}
func (p RoutePolicy) WithinMaximum(start, end time.Time) bool {
	return end.After(start) && end.Sub(start) <= p.MaxDuration
}
func (p RoutePolicy) SameRegion(a, b domain.Route) bool {
	return strings.EqualFold(a.Region, b.Region)
}
func (p RoutePolicy) SameVehicle(a, b domain.Vehicle) bool {
	return a.ID != "" && a.ID == b.ID
}
func (p RoutePolicy) SameCamp(a, b domain.Camp) bool {
	return a.ID != "" && a.ID == b.ID
}
func (p RoutePolicy) RouteReady(route domain.Route, camps []domain.Camp) bool {
	return route.Status == domain.RoutePublished && p.EstimateCapacity(camps) >= p.MinCapacity
}
func (p RoutePolicy) RouteClosed(route domain.Route) bool {
	return route.Status == domain.RouteArchived
}
func (p RoutePolicy) CampAvailable(camp domain.Camp) bool {
	return p.ValidCamp(camp) && p.Remaining(camp) > 0
}
func (p RoutePolicy) VehicleAvailable(vehicle domain.Vehicle) bool {
	return p.CanDispatch(vehicle)
}
func (p RoutePolicy) RouteWindow(start, end, now time.Time) error {
	if !p.InAdvance(start, now) {
		return domain.ErrInvalidState
	}
	if !p.WithinMaximum(start, end) {
		return domain.ErrInvalidState
	}
	return nil
}
func (p RoutePolicy) CampWindow(camp domain.Camp, start, end time.Time) error {
	if !p.ValidCamp(camp) {
		return domain.ErrInvalidState
	}
	if !end.After(start) {
		return domain.ErrInvalidState
	}
	return nil
}
func (p RoutePolicy) VehicleWindow(vehicle domain.Vehicle, start, end time.Time) error {
	if !p.ValidVehicle(vehicle) {
		return domain.ErrConflict
	}
	if !end.After(start) {
		return domain.ErrInvalidState
	}
	return nil
}
