package handler

import (
	"net/http"
	"time"

	"server/internal/service"
)

func (h *Handler) listPayments(w http.ResponseWriter, r *http.Request) {
	if h.payments == nil {
		writeError(w, http.StatusNotImplemented, "Payment service unavailable.")
		return
	}
	user := authenticatedUser(r)
	q := r.URL.Query()
	list, summary, err := h.payments.List(r.Context(), user, service.PaymentFilter{
		PropertyID: q.Get("propertyId"),
		Status:     q.Get("status"),
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"payments": list,
		"summary":  summary,
	})
}

func (h *Handler) createPaymentCharge(w http.ResponseWriter, r *http.Request) {
	if h.payments == nil {
		writeError(w, http.StatusNotImplemented, "Payment service unavailable.")
		return
	}
	user := authenticatedUser(r)
	var request struct {
		LeaseID       string `json:"leaseId"`
		BillingPeriod string `json:"billingPeriod"`
		DueDate       string `json:"dueDate"`
		ExpectedCents int64  `json:"expectedCents"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	dueDate, err := time.Parse("2006-01-02", request.DueDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid dueDate (use YYYY-MM-DD).")
		return
	}
	created, err := h.payments.CreateCharge(r.Context(), user, service.CreatePaymentInput{
		LeaseID:       request.LeaseID,
		BillingPeriod: request.BillingPeriod,
		DueDate:       dueDate,
		ExpectedCents: request.ExpectedCents,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"payment": created})
}

func (h *Handler) recordPayment(w http.ResponseWriter, r *http.Request) {
	if h.payments == nil {
		writeError(w, http.StatusNotImplemented, "Payment service unavailable.")
		return
	}
	user := authenticatedUser(r)
	var request struct {
		PaidCents     int64  `json:"paidCents"`
		Status        string `json:"status"`
		PaymentMethod string `json:"paymentMethod"`
		ReferenceCode string `json:"referenceCode"`
		Notes         string `json:"notes"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	updated, err := h.payments.Record(r.Context(), user, r.PathValue("paymentID"), service.RecordPaymentInput{
		PaidCents:     request.PaidCents,
		Status:        request.Status,
		PaymentMethod: request.PaymentMethod,
		ReferenceCode: request.ReferenceCode,
		Notes:         request.Notes,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"payment": updated})
}
