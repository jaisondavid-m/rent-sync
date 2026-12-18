package domain

import "time"

type Notification struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	Kind      string    `json:"kind"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	IsRead    bool      `json:"isRead"`
	CreatedAt time.Time `json:"createdAt"`
}

type TicketComment struct {
	ID           string    `json:"id"`
	RequestID    string    `json:"requestId"`
	AuthorUserID string    `json:"authorUserId"`
	AuthorName   string    `json:"authorName"`
	AuthorRole   string    `json:"authorRole"`
	Body         string    `json:"body"`
	CreatedAt    time.Time `json:"createdAt"`
}
