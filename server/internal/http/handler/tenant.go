package handler

import (
	"net/http"
	"time"

	"server/internal/service"
)

func (h *Handler) listTenants(w http.ResponseWriter, r *http.Request) {
	if h.tenants == nil {
		writeError(w, http.StatusNotImplemented, "Tenant service unavailable.")
		return
	}
	user := authenticatedUser(r)
	tenants, err := h.tenants.List(r.Context(), user)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tenants": tenants})
}

func (h *Handler) redeemInvitation(w http.ResponseWriter, r *http.Request) {
	if h.tenants == nil {
		writeError(w, http.StatusNotImplemented, "Tenant service unavailable.")
		return
	}
	user := authenticatedUser(r)
	var request struct {
		Code string `json:"code"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	propertyID, err := h.tenants.RedeemInvitation(r.Context(), user, request.Code)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"propertyId": propertyID,
		"message":    "Invitation redeemed. You are now linked to this property.",
	})
}

func (h *Handler) assignTenant(w http.ResponseWriter, r *http.Request) {
	if h.tenants == nil {
		writeError(w, http.StatusNotImplemented, "Tenant service unavailable.")
		return
	}
	user := authenticatedUser(r)
	var request struct {
		PropertyID       string `json:"propertyId"`
		UnitID           string `json:"unitId"`
		TenantEmail      string `json:"tenantEmail"`
		MonthlyRentCents int64  `json:"monthlyRentCents"`
		LeaseStart       string `json:"leaseStart"`
		LeaseEnd         string `json:"leaseEnd"`
		MoveInStatus     string `json:"moveInStatus"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	var start time.Time
	if request.LeaseStart != "" {
		parsed, err := time.Parse("2006-01-02", request.LeaseStart)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid leaseStart date (use YYYY-MM-DD).")
			return
		}
		start = parsed
	}
	var end *time.Time
	if request.LeaseEnd != "" {
		parsed, err := time.Parse("2006-01-02", request.LeaseEnd)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid leaseEnd date (use YYYY-MM-DD).")
			return
		}
		end = &parsed
	}
	lease, err := h.tenants.Assign(r.Context(), user, service.AssignTenantInput{
		PropertyID:       request.PropertyID,
		UnitID:           request.UnitID,
		TenantEmail:      request.TenantEmail,
		MonthlyRentCents: request.MonthlyRentCents,
		LeaseStart:       start,
		LeaseEnd:         end,
		MoveInStatus:     request.MoveInStatus,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"lease": lease})
}

func (h *Handler) updateLease(w http.ResponseWriter, r *http.Request) {
	if h.tenants == nil {
		writeError(w, http.StatusNotImplemented, "Tenant service unavailable.")
		return
	}
	user := authenticatedUser(r)
	var request struct {
		MonthlyRentCents int64  `json:"monthlyRentCents"`
		LeaseEnd         string `json:"leaseEnd"`
		MoveInStatus     string `json:"moveInStatus"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	var end *time.Time
	if request.LeaseEnd != "" {
		parsed, err := time.Parse("2006-01-02", request.LeaseEnd)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid leaseEnd date (use YYYY-MM-DD).")
			return
		}
		end = &parsed
	}
	lease, err := h.tenants.UpdateLease(r.Context(), user, r.PathValue("leaseID"), service.UpdateLeaseInput{
		MonthlyRentCents: request.MonthlyRentCents,
		LeaseEnd:         end,
		MoveInStatus:     request.MoveInStatus,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"lease": lease})
}
