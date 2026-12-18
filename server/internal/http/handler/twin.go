package handler

import (
	"context"
	"net/http"

	"server/internal/domain"
)

type TwinStore interface {
	GetPropertyTwin(context.Context, string, domain.User) (domain.PropertyTwin, error)
}

func (h *Handler) getPropertyTwin(w http.ResponseWriter, r *http.Request) {
	if h.twin == nil {
		writeError(w, http.StatusNotImplemented, "3D Twin service unavailable.")
		return
	}
	user := authenticatedUser(r)
	twin, err := h.twin.GetPropertyTwin(r.Context(), r.PathValue("propertyID"), user)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, twin)
}
