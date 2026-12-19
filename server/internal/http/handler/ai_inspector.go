package handler

import (
	"net/http"
	"time"

	"server/internal/domain"
	"server/internal/service"
)

func (h *Handler) analyzeAIInspection(w http.ResponseWriter, r *http.Request) {
	if h.aiInspector == nil {
		writeError(w, http.StatusNotImplemented, "AI Inspector service unavailable.")
		return
	}
	user := authenticatedUser(r)
	allowed, err := h.auth.Allow(r.Context(), "ai-analyze", h.clientIP(r), user.Email, 30, 15*time.Minute)
	if !rateLimitResult(w, allowed, err, 15*time.Minute) {
		return
	}
	var request struct {
		PropertyID          string               `json:"propertyId"`
		UnitID              string               `json:"unitId"`
		RoomLocation        string               `json:"roomLocation"`
		DetectedDefect      string               `json:"detectedDefect"`
		RecommendedCategory string               `json:"recommendedCategory"`
		EstimatedSeverity   string               `json:"estimatedSeverity"`
		ConfidenceScore     float64              `json:"confidenceScore"`
		Detections          []domain.AIDetection `json:"detections"`
		ModelName           string               `json:"modelName"`
		ModelVersion        string               `json:"modelVersion"`
		InferenceRuntime    string               `json:"inferenceRuntime"`
		InferenceLatencyMs  int                  `json:"inferenceLatencyMs"`
		ImageData           string               `json:"imageData"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	result, err := h.aiInspector.Analyze(r.Context(), user, service.AnalyzeAIInput{
		PropertyID:          request.PropertyID,
		UnitID:              request.UnitID,
		RoomLocation:        request.RoomLocation,
		DetectedDefect:      request.DetectedDefect,
		RecommendedCategory: request.RecommendedCategory,
		EstimatedSeverity:   request.EstimatedSeverity,
		ConfidenceScore:     request.ConfidenceScore,
		Detections:          request.Detections,
		ModelName:           request.ModelName,
		ModelVersion:        request.ModelVersion,
		InferenceRuntime:    request.InferenceRuntime,
		InferenceLatencyMs:  request.InferenceLatencyMs,
		ImageData:           request.ImageData,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"inspection": result})
}

func (h *Handler) listAIInspections(w http.ResponseWriter, r *http.Request) {
	if h.aiInspector == nil {
		writeError(w, http.StatusNotImplemented, "AI Inspector service unavailable.")
		return
	}
	user := authenticatedUser(r)
	list, err := h.aiInspector.List(r.Context(), user)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"inspections": list})
}

func (h *Handler) confirmAIInspection(w http.ResponseWriter, r *http.Request) {
	if h.aiInspector == nil {
		writeError(w, http.StatusNotImplemented, "AI Inspector service unavailable.")
		return
	}
	user := authenticatedUser(r)
	var request struct {
		RoomLocation string `json:"roomLocation"`
		Category     string `json:"category"`
		Severity     string `json:"severity"`
		Title        string `json:"title"`
		Description  string `json:"description"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	updated, err := h.aiInspector.Confirm(r.Context(), user, r.PathValue("inspectionID"), service.ConfirmAIInput{
		RoomLocation: request.RoomLocation,
		Category:     request.Category,
		Severity:     request.Severity,
		Title:        request.Title,
		Description:  request.Description,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"inspection": updated})
}

func (h *Handler) reviewAIInspection(w http.ResponseWriter, r *http.Request) {
	if h.aiInspector == nil {
		writeError(w, http.StatusNotImplemented, "AI Inspector service unavailable.")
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
	updated, err := h.aiInspector.Review(r.Context(), user, r.PathValue("inspectionID"), service.ReviewAIInput{
		Status:     request.Status,
		ReviewNote: request.ReviewNote,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"inspection": updated})
}
