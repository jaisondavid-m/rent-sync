package handler

import (
	"net/http"

	"server/internal/service"
)

func (h *Handler) listInspections(w http.ResponseWriter, r *http.Request) {
	if h.inspections == nil {
		writeError(w, http.StatusNotImplemented, "Inspection service unavailable.")
		return
	}
	user := authenticatedUser(r)
	list, err := h.inspections.List(r.Context(), user, r.URL.Query().Get("propertyId"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"inspections": list})
}

func (h *Handler) createInspection(w http.ResponseWriter, r *http.Request) {
	if h.inspections == nil {
		writeError(w, http.StatusNotImplemented, "Inspection service unavailable.")
		return
	}
	user := authenticatedUser(r)
	var request struct {
		PropertyID     string `json:"propertyId"`
		UnitID         string `json:"unitId"`
		Notes          string `json:"notes"`
		CreateFollowUp bool   `json:"createFollowUp"`
		Items          []struct {
			RoomArea string `json:"roomArea"`
			Rating   string `json:"rating"`
			Notes    string `json:"notes"`
		} `json:"items"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	items := make([]service.InspectionItemInput, 0, len(request.Items))
	for _, item := range request.Items {
		items = append(items, service.InspectionItemInput{
			RoomArea: item.RoomArea,
			Rating:   item.Rating,
			Notes:    item.Notes,
		})
	}
	created, err := h.inspections.Create(r.Context(), user, service.CreateInspectionInput{
		PropertyID:     request.PropertyID,
		UnitID:         request.UnitID,
		Notes:          request.Notes,
		CreateFollowUp: request.CreateFollowUp,
		Items:          items,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"inspection": created})
}
