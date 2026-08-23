package domain

import "time"

type Role string

const (
	RoleAdmin    Role = "admin"
	RoleOperator Role = "operator"
	RoleTraveler Role = "traveler"
)

type RouteStatus string

const (
	RouteDraft     RouteStatus = "draft"
	RoutePublished RouteStatus = "published"
	RouteArchived  RouteStatus = "archived"
)

type CampStatus string

const (
	CampOpen   CampStatus = "open"
	CampClosed CampStatus = "closed"
)

type VehicleStatus string

const (
	VehicleReady       VehicleStatus = "ready"
	VehicleReserved    VehicleStatus = "reserved"
	VehicleOnTrip      VehicleStatus = "on_trip"
	VehicleMaintenance VehicleStatus = "maintenance"
)

type BookingStatus string

const (
	BookingPending   BookingStatus = "pending"
	BookingConfirmed BookingStatus = "confirmed"
	BookingCheckedIn BookingStatus = "checked_in"
	BookingCompleted BookingStatus = "completed"
	BookingCancelled BookingStatus = "cancelled"
	BookingExpired   BookingStatus = "expired"
)

type PaymentStatus string

const (
	PaymentPending  PaymentStatus = "pending"
	PaymentCaptured PaymentStatus = "captured"
	PaymentFailed   PaymentStatus = "failed"
	PaymentRefunded PaymentStatus = "refunded"
)

type User struct {
	ID, Name  string
	Role      Role
	CreatedAt time.Time
}
type Route struct {
	ID, Name, Region string
	Status           RouteStatus
	Version          int64
	CreatedAt        time.Time
}
type Camp struct {
	ID, RouteID, Name           string
	Capacity, Occupied, Version int64
	Status                      CampStatus
	CreatedAt                   time.Time
}
type Vehicle struct {
	ID, Plate, Model string
	Status           VehicleStatus
	Mileage, Version int64
	CreatedAt        time.Time
}
type Booking struct {
	ID, UserID, RouteID, CampID, VehicleID, IdempotencyKey string
	Status                                                 BookingStatus
	Guests                                                 int
	StartAt, EndAt, CreatedAt, UpdatedAt                   time.Time
	Version                                                int64
}
type Payment struct {
	ID, BookingID, ProviderRef string
	AmountCents                int64
	Status                     PaymentStatus
	CreatedAt, UpdatedAt       time.Time
}
type Checkin struct {
	ID, BookingID, OperatorID, Status, Notes string
	CheckedAt                                time.Time
}
type Audit struct {
	ID                                                                int64
	ActorID, EntityType, EntityID, Action, Outcome, RequestID, Detail string
	CreatedAt                                                         time.Time
}
type Job struct {
	ID, Kind, Payload, Status, LastError string
	Attempts                             int
	RunAfter, CreatedAt, UpdatedAt       time.Time
}
