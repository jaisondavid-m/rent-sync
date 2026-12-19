package handler

import (
	"net/http"

	"server/internal/service"
)

func (h *Handler) listVendors(w http.ResponseWriter, r *http.Request) {
	if h.vendors == nil {
		writeError(w, http.StatusNotImplemented, "Vendor service unavailable.")
		return
	}
	user := authenticatedUser(r)
	vendors, err := h.vendors.ListVendors(r.Context(), user)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"vendors": vendors})
}

func (h *Handler) assignVendor(w http.ResponseWriter, r *http.Request) {
	if h.vendors == nil {
		writeError(w, http.StatusNotImplemented, "Vendor service unavailable.")
		return
	}
	user := authenticatedUser(r)
	var request struct {
		VendorUserID string `json:"vendorUserId"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	if err := h.vendors.AssignVendor(r.Context(), user, r.PathValue("requestID"), request.VendorUserID); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Vendor assigned."})
}

func (h *Handler) listQuotations(w http.ResponseWriter, r *http.Request) {
	if h.vendors == nil {
		writeError(w, http.StatusNotImplemented, "Vendor service unavailable.")
		return
	}
	user := authenticatedUser(r)
	list, err := h.vendors.ListQuotations(r.Context(), user, r.PathValue("requestID"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"quotations": list})
}

func (h *Handler) submitQuotation(w http.ResponseWriter, r *http.Request) {
	if h.vendors == nil {
		writeError(w, http.StatusNotImplemented, "Vendor service unavailable.")
		return
	}
	user := authenticatedUser(r)
	var request struct {
		AmountCents   int64  `json:"amountCents"`
		EstimatedDays int    `json:"estimatedDays"`
		ScopeNotes    string `json:"scopeNotes"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	created, err := h.vendors.SubmitQuotation(r.Context(), user, r.PathValue("requestID"), service.SubmitQuotationInput{
		AmountCents:   request.AmountCents,
		EstimatedDays: request.EstimatedDays,
		ScopeNotes:    request.ScopeNotes,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"quotation": created})
}

func (h *Handler) reviewQuotation(w http.ResponseWriter, r *http.Request) {
	if h.vendors == nil {
		writeError(w, http.StatusNotImplemented, "Vendor service unavailable.")
		return
	}
	user := authenticatedUser(r)
	var request struct {
		Status     string `json:"status"`
		ReviewNote string `json:"reviewNote"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	updated, err := h.vendors.ReviewQuotation(r.Context(), user, r.PathValue("quotationID"), service.ReviewQuotationInput{
		Status:     request.Status,
		ReviewNote: request.ReviewNote,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"quotation": updated})
}

func (h *Handler) listPhotos(w http.ResponseWriter, r *http.Request) {
	if h.vendors == nil {
		writeError(w, http.StatusNotImplemented, "Vendor service unavailable.")
		return
	}
	user := authenticatedUser(r)
	list, err := h.vendors.ListPhotos(r.Context(), user, r.PathValue("requestID"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"photos": list})
}

func (h *Handler) addPhoto(w http.ResponseWriter, r *http.Request) {
	if h.vendors == nil {
		writeError(w, http.StatusNotImplemented, "Vendor service unavailable.")
		return
	}
	user := authenticatedUser(r)
	var request struct {
		Stage     string `json:"stage"`
		Caption   string `json:"caption"`
		ImageData string `json:"imageData"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	created, err := h.vendors.AddPhoto(r.Context(), user, r.PathValue("requestID"), service.AddPhotoInput{
		Stage:     request.Stage,
		Caption:   request.Caption,
		ImageData: request.ImageData,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"photo": created})
}

func (h *Handler) verifyCompletion(w http.ResponseWriter, r *http.Request) {
	if h.vendors == nil {
		writeError(w, http.StatusNotImplemented, "Vendor service unavailable.")
		return
	}
	user := authenticatedUser(r)
	var request struct {
		Note string `json:"note"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	updated, err := h.vendors.VerifyCompletion(r.Context(), user, r.PathValue("requestID"), request.Note)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"request": updated})
}
