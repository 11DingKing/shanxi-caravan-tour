package domain

func CanTransitionBooking(from, to BookingStatus) bool {
	switch from {
	case BookingPending:
		return to == BookingConfirmed || to == BookingCancelled || to == BookingExpired
	case BookingConfirmed:
		return to == BookingCheckedIn || to == BookingCancelled
	case BookingCheckedIn:
		return to == BookingCompleted
	case BookingCompleted, BookingCancelled, BookingExpired:
		return false
	}
	return false
}

func CanTransitionRoute(from, to RouteStatus) bool {
	return (from == RouteDraft && to == RoutePublished) || (from == RoutePublished && to == RouteArchived)
}
func CanTransitionVehicle(from, to VehicleStatus) bool {
	return (from == VehicleReady && to == VehicleReserved) || (from == VehicleReserved && to == VehicleOnTrip) || (from == VehicleOnTrip && to == VehicleReady) || to == VehicleMaintenance
}
