package domain

import (
	"fmt"
	"strings"
)

func ValidateName(name string) error {
	n := strings.TrimSpace(name)
	if len([]rune(n)) < 2 {
		return fmt.Errorf("name too short: %w", ErrInvalidState)
	}
	if len([]rune(n)) > 80 {
		return fmt.Errorf("name too long: %w", ErrInvalidState)
	}
	return nil
}
func ValidateGuests(guests int) error {
	if guests < 1 || guests > 8 {
		return fmt.Errorf("guests must be between 1 and 8: %w", ErrInvalidState)
	}
	return nil
}
func ValidateCapacity(capacity int64) error {
	if capacity < 1 || capacity > 200 {
		return fmt.Errorf("capacity outside range: %w", ErrInvalidState)
	}
	return nil
}
func ValidatePlate(plate string) error {
	p := strings.TrimSpace(plate)
	if len([]rune(p)) < 5 {
		return fmt.Errorf("plate too short: %w", ErrInvalidState)
	}
	return nil
}
