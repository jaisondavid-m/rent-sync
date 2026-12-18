package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"server/internal/domain"
)

func (m *MySQL) CreateNotification(ctx context.Context, userID, kind, title, body string, now time.Time) error {
	id, err := newUUID()
	if err != nil {
		return err
	}
	_, err = m.db.ExecContext(ctx, `INSERT INTO notifications (id, user_id, kind, title, body, is_read, created_at)
		VALUES (?, ?, ?, ?, ?, FALSE, ?)`, id, userID, kind, title, body, now)
	return err
}

func (m *MySQL) ListNotifications(ctx context.Context, userID string) ([]domain.Notification, int, error) {
	rows, err := m.db.QueryContext(ctx, `SELECT id, user_id, kind, title, body, is_read, created_at
		FROM notifications WHERE user_id = ? ORDER BY created_at DESC LIMIT 30`, userID)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []domain.Notification{}
	unread := 0
	for rows.Next() {
		var n domain.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.Kind, &n.Title, &n.Body, &n.IsRead, &n.CreatedAt); err != nil {
			return nil, 0, err
		}
		if !n.IsRead {
			unread++
		}
		list = append(list, n)
	}
	return list, unread, rows.Err()
}

func (m *MySQL) MarkNotificationRead(ctx context.Context, userID, notificationID string) error {
	res, err := m.db.ExecContext(ctx, `UPDATE notifications SET is_read = TRUE WHERE id = ? AND user_id = ?`, notificationID, userID)
	if err != nil {
		return err
	}
	changed, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if changed == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (m *MySQL) MarkAllNotificationsRead(ctx context.Context, userID string) error {
	_, err := m.db.ExecContext(ctx, `UPDATE notifications SET is_read = TRUE WHERE user_id = ? AND is_read = FALSE`, userID)
	return err
}

func (m *MySQL) ListTicketComments(ctx context.Context, requestID string, user domain.User) ([]domain.TicketComment, error) {
	if err := m.authorizeTicketParticipant(ctx, requestID, user); err != nil {
		return nil, err
	}
	rows, err := m.db.QueryContext(ctx, `SELECT tc.id, tc.request_id, tc.author_user_id, u.full_name, u.user_role, tc.body, tc.created_at
		FROM ticket_comments tc JOIN users u ON u.id = tc.author_user_id
		WHERE tc.request_id = ? ORDER BY tc.created_at ASC`, requestID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	comments := []domain.TicketComment{}
	for rows.Next() {
		var c domain.TicketComment
		if err := rows.Scan(&c.ID, &c.RequestID, &c.AuthorUserID, &c.AuthorName, &c.AuthorRole, &c.Body, &c.CreatedAt); err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, rows.Err()
}

func (m *MySQL) AddTicketComment(ctx context.Context, requestID string, user domain.User, body string, now time.Time) (domain.TicketComment, error) {
	ownerID, reporterID, title, err := m.ticketParticipants(ctx, requestID)
	if err != nil {
		return domain.TicketComment{}, err
	}
	if user.Role == domain.RoleOwner && ownerID != user.ID {
		return domain.TicketComment{}, domain.ErrForbidden
	}
	if user.Role == domain.RoleTenant && reporterID != user.ID {
		return domain.TicketComment{}, domain.ErrForbidden
	}

	id, err := newUUID()
	if err != nil {
		return domain.TicketComment{}, err
	}
	if _, err := m.db.ExecContext(ctx, `INSERT INTO ticket_comments (id, request_id, author_user_id, body, created_at)
		VALUES (?, ?, ?, ?, ?)`, id, requestID, user.ID, body, now); err != nil {
		return domain.TicketComment{}, err
	}

	recipientID := ownerID
	if user.ID == ownerID {
		recipientID = reporterID
	}
	if recipientID != "" && recipientID != user.ID {
		_ = m.CreateNotification(ctx, recipientID, "MESSAGE", "New message on: "+title, user.FullName+": "+body, now)
	}

	return domain.TicketComment{
		ID:           id,
		RequestID:    requestID,
		AuthorUserID: user.ID,
		AuthorName:   user.FullName,
		AuthorRole:   user.Role,
		Body:         body,
		CreatedAt:    now,
	}, nil
}

func (m *MySQL) authorizeTicketParticipant(ctx context.Context, requestID string, user domain.User) error {
	ownerID, reporterID, _, err := m.ticketParticipants(ctx, requestID)
	if err != nil {
		return err
	}
	if user.Role == domain.RoleOwner && ownerID != user.ID {
		return domain.ErrForbidden
	}
	if user.Role == domain.RoleTenant && reporterID != user.ID {
		return domain.ErrForbidden
	}
	return nil
}

func (m *MySQL) ticketParticipants(ctx context.Context, requestID string) (ownerID, reporterID, title string, err error) {
	err = m.db.QueryRowContext(ctx, `SELECT p.owner_user_id, mr.reporter_user_id, mr.title
		FROM maintenance_requests mr JOIN properties p ON p.id = mr.property_id
		WHERE mr.id = ?`, requestID).Scan(&ownerID, &reporterID, &title)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", "", domain.ErrNotFound
	}
	return ownerID, reporterID, title, err
}
