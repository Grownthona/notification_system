package domain

import (
	"time"
)

// NotificationType represents the type of notification
type NotificationType string

const (
	NotificationTypeEmail NotificationType = "email"
	NotificationTypeSMS   NotificationType = "sms"
)

// NotificationStatus represents the current status of a notification
type NotificationStatus string

const (
	StatusPending    NotificationStatus = "pending"
	StatusProcessing NotificationStatus = "processing"
	StatusSent       NotificationStatus = "sent"
	StatusFailed     NotificationStatus = "failed"
)

// Notification represents a notification entity
type Notification struct {
	ID           string             `json:"id" db:"id"`
	Type         NotificationType   `json:"type" db:"type"`
	Recipient    string             `json:"recipient" db:"recipient"`
	Subject      string             `json:"subject,omitempty" db:"subject"`
	Message      string             `json:"message" db:"message"`
	Status       NotificationStatus `json:"status" db:"status"`
	RetryCount   int                `json:"retry_count" db:"retry_count"`
	ErrorMessage string             `json:"error_message,omitempty" db:"error_message"`
	SentAt       *time.Time         `json:"sent_at,omitempty" db:"sent_at"`
	CreatedAt    time.Time          `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at" db:"updated_at"`
}

// CreateNotificationRequest represents the request to create a notification
type CreateNotificationRequest struct {
	Type      NotificationType `json:"type" binding:"required"`
	Recipient string           `json:"recipient" binding:"required"`
	Subject   string           `json:"subject,omitempty"`
	Message   string           `json:"message" binding:"required"`
}

// NotificationMessage represents a message sent to the queue
type NotificationMessage struct {
	NotificationID string `json:"id"`
	Type           string `json:"type"`
	Recipient      string `json:"recipient"`
	Subject        string `json:"subject,omitempty"`
	Message        string `json:"message"`
	RetryCount     int    `json:"retry_count"`
}

// IsValid checks if the notification type is valid
func (t NotificationType) IsValid() bool {
	return t == NotificationTypeEmail || t == NotificationTypeSMS
}
