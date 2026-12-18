package handler

import (
	"context"
	"net/http"

	"server/internal/domain"
)

type DashboardStore interface {
	GetOwnerDashboard(context.Context, string) (domain.OwnerDashboard, error)
	GetTenantDashboard(context.Context, string) (domain.TenantDashboard, error)
}

func (h *Handler) getDashboard(w http.ResponseWriter, r *http.Request) {
	if h.dashboard == nil {
		writeError(w, http.StatusNotImplemented, "Dashboard service unavailable.")
		return
	}
	user := authenticatedUser(r)
	if user.Role == domain.RoleOwner {
		data, err := h.dashboard.GetOwnerDashboard(r.Context(), user.ID)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"role": user.Role, "owner": data})
		return
	}
	data, err := h.dashboard.GetTenantDashboard(r.Context(), user.ID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"role": user.Role, "tenant": data})
}
