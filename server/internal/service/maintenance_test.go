package service

import (
	"testing"

	"server/internal/domain"
)

func TestMaintenanceTransitionsAndValidation(t *testing.T) {
	if !IsValidMaintenanceTransition(domain.RoleOwner, "OPEN", "IN_PROGRESS") {
		t.Fatal("owner should transition OPEN -> IN_PROGRESS")
	}
	if !IsValidMaintenanceTransition(domain.RoleOwner, "IN_PROGRESS", "RESOLVED") {
		t.Fatal("owner should transition IN_PROGRESS -> RESOLVED")
	}
	if !IsValidMaintenanceTransition(domain.RoleTenant, "OPEN", "CANCELLED") {
		t.Fatal("tenant should cancel own OPEN request")
	}
	if IsValidMaintenanceTransition(domain.RoleTenant, "OPEN", "RESOLVED") {
		t.Fatal("tenant must not resolve request")
	}
	if IsValidMaintenanceTransition(domain.RoleTenant, "IN_PROGRESS", "CANCELLED") {
		t.Fatal("tenant must not cancel IN_PROGRESS request")
	}
}
