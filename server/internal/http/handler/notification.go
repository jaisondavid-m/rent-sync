package handler

import (
	"context"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"server/internal/domain"
	"server/internal/service"
)

type NotificationStore interface {
	ListNotifications(context.Context, string) ([]domain.Notification, int, error)
	MarkNotificationRead(context.Context, string, string) error
	MarkAllNotificationsRead(context.Context, string) error
	ListTicketComments(context.Context, string, domain.User) ([]domain.TicketComment, error)
	AddTicketComment(context.Context, string, domain.User, string, time.Time) (domain.TicketComment, error)
}

func (h *Handler) listNotifications(w http.ResponseWriter, r *http.Request) {
	if h.notifications == nil {
		writeError(w, http.StatusNotImplemented, "Notification service unavailable.")
		return
	}
	user := authenticatedUser(r)
	list, unread, err := h.notifications.ListNotifications(r.Context(), user.ID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"notifications": list,
		"unreadCount":   unread,
	})
}

func (h *Handler) markNotificationRead(w http.ResponseWriter, r *http.Request) {
	if h.notifications == nil {
		writeError(w, http.StatusNotImplemented, "Notification service unavailable.")
		return
	}
	user := authenticatedUser(r)
	if err := h.notifications.MarkNotificationRead(r.Context(), user.ID, r.PathValue("notificationID")); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) markAllNotificationsRead(w http.ResponseWriter, r *http.Request) {
	if h.notifications == nil {
		writeError(w, http.StatusNotImplemented, "Notification service unavailable.")
		return
	}
	user := authenticatedUser(r)
	if err := h.notifications.MarkAllNotificationsRead(r.Context(), user.ID); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listTicketComments(w http.ResponseWriter, r *http.Request) {
	if h.notifications == nil {
		writeError(w, http.StatusNotImplemented, "Comment service unavailable.")
		return
	}
	user := authenticatedUser(r)
	comments, err := h.notifications.ListTicketComments(r.Context(), r.PathValue("requestID"), user)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"comments": comments})
}

func (h *Handler) addTicketComment(w http.ResponseWriter, r *http.Request) {
	if h.notifications == nil {
		writeError(w, http.StatusNotImplemented, "Comment service unavailable.")
		return
	}
	user := authenticatedUser(r)
	var request struct {
		Body string `json:"body"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	body := strings.TrimSpace(request.Body)
	if utf8.RuneCountInString(body) < 1 || utf8.RuneCountInString(body) > 1000 {
		writeServiceError(w, service.ErrInvalidInput)
		return
	}
	comment, err := h.notifications.AddTicketComment(r.Context(), r.PathValue("requestID"), user, body, time.Now().UTC())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"comment": comment})
}
