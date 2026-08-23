package domain

import "testing"

func TestValidation(t *testing.T) {
	if ValidateName("A") == nil {
		t.Fatal("short name")
	}
	if ValidateName("Caravan") != nil {
		t.Fatal("valid name")
	}
	if ValidateGuests(9) == nil {
		t.Fatal("too many guests")
	}
	if ValidateCapacity(0) == nil {
		t.Fatal("zero capacity")
	}
	if ValidatePlate("晋A0001") != nil {
		t.Fatal("plate")
	}
}
