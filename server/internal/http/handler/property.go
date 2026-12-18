package handler

import (
	"net/http"

	"server/internal/domain"
	"server/internal/service"
)

func (h *Handler) listProperties(w http.ResponseWriter, r *http.Request) {
	if h.properties == nil {
		writeError(w, http.StatusNotImplemented, "Property service unavailable.")
		return
	}
	user := authenticatedUser(r)
	properties, err := h.properties.List(r.Context(), user)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"properties": properties})
}

func (h *Handler) createPropertyV2(w http.ResponseWriter, r *http.Request) {
	if h.properties == nil {
		h.createProperty(w, r)
		return
	}
	user := authenticatedUser(r)
	var request struct {
		Name             string `json:"name"`
		Address          string `json:"address"`
		PropertyType     string `json:"propertyType"`
		Floors           int    `json:"floors"`
		UnitsPerFloor    int    `json:"unitsPerFloor"`
		DefaultRentCents int64  `json:"defaultRentCents"`
		Description      string `json:"description"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	property, err := h.properties.Create(r.Context(), user, service.CreatePropertyInput{
		Name:             request.Name,
		Address:          request.Address,
		PropertyType:     request.PropertyType,
		Floors:           request.Floors,
		UnitsPerFloor:    request.UnitsPerFloor,
		DefaultRentCents: request.DefaultRentCents,
		Description:      request.Description,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"property": property})
}

func (h *Handler) getProperty(w http.ResponseWriter, r *http.Request) {
	if h.properties == nil {
		writeError(w, http.StatusNotImplemented, "Property service unavailable.")
		return
	}
	user := authenticatedUser(r)
	detail, err := h.properties.Get(r.Context(), user, r.PathValue("propertyID"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (h *Handler) updateProperty(w http.ResponseWriter, r *http.Request) {
	if h.properties == nil {
		writeError(w, http.StatusNotImplemented, "Property service unavailable.")
		return
	}
	user := authenticatedUser(r)
	var request struct {
		Name         string `json:"name"`
		Address      string `json:"address"`
		PropertyType string `json:"propertyType"`
		Floors       int    `json:"floors"`
		Description  string `json:"description"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	property, err := h.properties.Update(r.Context(), user, r.PathValue("propertyID"), service.UpdatePropertyInput{
		Name:         request.Name,
		Address:      request.Address,
		PropertyType: request.PropertyType,
		Floors:       request.Floors,
		Description:  request.Description,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"property": property})
}

func (h *Handler) deleteProperty(w http.ResponseWriter, r *http.Request) {
	if h.properties == nil {
		writeError(w, http.StatusNotImplemented, "Property service unavailable.")
		return
	}
	user := authenticatedUser(r)
	if err := h.properties.Delete(r.Context(), user, r.PathValue("propertyID")); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) createUnit(w http.ResponseWriter, r *http.Request) {
	if h.properties == nil {
		writeError(w, http.StatusNotImplemented, "Property service unavailable.")
		return
	}
	user := authenticatedUser(r)
	var request struct {
		UnitNumber       string  `json:"unitNumber"`
		FloorNumber      int     `json:"floorNumber"`
		Bedrooms         int     `json:"bedrooms"`
		Bathrooms        float64 `json:"bathrooms"`
		MonthlyRentCents int64   `json:"monthlyRentCents"`
		Status           string  `json:"status"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	unit, err := h.properties.CreateUnit(r.Context(), user, r.PathValue("propertyID"), service.UnitInput{
		UnitNumber:       request.UnitNumber,
		FloorNumber:      request.FloorNumber,
		Bedrooms:         request.Bedrooms,
		Bathrooms:        request.Bathrooms,
		MonthlyRentCents: request.MonthlyRentCents,
		Status:           request.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"unit": unit})
}

func (h *Handler) updateUnit(w http.ResponseWriter, r *http.Request) {
	if h.properties == nil {
		writeError(w, http.StatusNotImplemented, "Property service unavailable.")
		return
	}
	user := authenticatedUser(r)
	var request struct {
		UnitNumber       string  `json:"unitNumber"`
		FloorNumber      int     `json:"floorNumber"`
		Bedrooms         int     `json:"bedrooms"`
		Bathrooms        float64 `json:"bathrooms"`
		MonthlyRentCents int64   `json:"monthlyRentCents"`
		Status           string  `json:"status"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	unit, err := h.properties.UpdateUnit(r.Context(), user, r.PathValue("propertyID"), r.PathValue("unitID"), service.UnitInput{
		UnitNumber:       request.UnitNumber,
		FloorNumber:      request.FloorNumber,
		Bedrooms:         request.Bedrooms,
		Bathrooms:        request.Bathrooms,
		MonthlyRentCents: request.MonthlyRentCents,
		Status:           request.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unit": unit})
}

func (h *Handler) deleteUnit(w http.ResponseWriter, r *http.Request) {
	if h.properties == nil {
		writeError(w, http.StatusNotImplemented, "Property service unavailable.")
		return
	}
	user := authenticatedUser(r)
	if err := h.properties.DeleteUnit(r.Context(), user, r.PathValue("propertyID"), r.PathValue("unitID")); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

var _ = domain.RoleOwner
