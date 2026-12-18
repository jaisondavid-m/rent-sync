package handler

import (
	"net/http"

	"server/internal/service"
)

func (h *Handler) listMaintenance(w http.ResponseWriter, r *http.Request) {
	if h.maintenance == nil {
		writeError(w, http.StatusNotImplemented, "Maintenance service unavailable.")
		return
	}
	user := authenticatedUser(r)
	q := r.URL.Query()
	list, err := h.maintenance.List(r.Context(), user, service.MaintenanceFilter{
		PropertyID: q.Get("propertyId"),
		Status:     q.Get("status"),
		Priority:   q.Get("priority"),
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"requests": list})
}

func (h *Handler) createMaintenance(w http.ResponseWriter, r *http.Request) {
	if h.maintenance == nil {
		writeError(w, http.StatusNotImplemented, "Maintenance service unavailable.")
		return
	}
	user := authenticatedUser(r)
	var request struct {
		PropertyID   string `json:"propertyId"`
		UnitID       string `json:"unitId"`
		RoomLocation string `json:"roomLocation"`
		Category     string `json:"category"`
		Priority     string `json:"priority"`
		Title        string `json:"title"`
		Description  string `json:"description"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	created, err := h.maintenance.Create(r.Context(), user, service.CreateMaintenanceInput{
		PropertyID:   request.PropertyID,
		UnitID:       request.UnitID,
		RoomLocation: request.RoomLocation,
		Category:     request.Category,
		Priority:     request.Priority,
		Title:        request.Title,
		Description:  request.Description,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"request": created})
}

func (h *Handler) getMaintenance(w http.ResponseWriter, r *http.Request) {
	if h.maintenance == nil {
		writeError(w, http.StatusNotImplemented, "Maintenance service unavailable.")
		return
	}
	user := authenticatedUser(r)
	detail, err := h.maintenance.Get(r.Context(), user, r.PathValue("requestID"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (h *Handler) updateMaintenance(w http.ResponseWriter, r *http.Request) {
	if h.maintenance == nil {
		writeError(w, http.StatusNotImplemented, "Maintenance service unavailable.")
		return
	}
	user := authenticatedUser(r)
	var request struct {
		Status     string `json:"status"`
		AssignedTo string `json:"assignedTo"`
		Note       string `json:"note"`
		IsInternal bool   `json:"isInternal"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	updated, err := h.maintenance.Update(r.Context(), user, r.PathValue("requestID"), service.UpdateMaintenanceInput{
		Status:     request.Status,
		AssignedTo: request.AssignedTo,
		Note:       request.Note,
		IsInternal: request.IsInternal,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"request": updated})
}
