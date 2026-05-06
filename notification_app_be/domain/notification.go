// Package domain defines the core data types for the notification platform.
package domain

import (
	"strings"
	"time"
)

// NotificationType represents the category of a notification.
type NotificationType string

const (
	TypePlacement NotificationType = "Placement"
	TypeResult    NotificationType = "Result"
	TypeEvent     NotificationType = "Event"
)

// TypeWeight returns the priority weight for a notification type.
// Placement > Result > Event as per the evaluation spec.
func (t NotificationType) TypeWeight() float64 {
	switch t {
	case TypePlacement:
		return 100.0
	case TypeResult:
		return 60.0
	case TypeEvent:
		return 20.0
	default:
		return 0.0
	}
}

// ExternalNotification matches the exact JSON shape returned by the
// AffordMed evaluation API:
//
//	{"ID":"...","Type":"Placement","Message":"...","Timestamp":"2026-04-22 17:51:30"}
type ExternalNotification struct {
	ID        string `json:"ID"`
	Type      string `json:"Type"`
	Message   string `json:"Message"`
	Timestamp string `json:"Timestamp"`
}

// ToNotification converts an ExternalNotification to our internal Notification type.
// Timestamp format from API: "2026-04-22 17:51:30"
func (e ExternalNotification) ToNotification() Notification {
	// Parse timestamp — API uses "2006-01-02 15:04:05" layout
	var createdAt time.Time
	layouts := []string{
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05Z",
		time.RFC3339,
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, strings.TrimSpace(e.Timestamp)); err == nil {
			createdAt = t
			break
		}
	}
	if createdAt.IsZero() {
		createdAt = time.Now()
	}

	return Notification{
		ID:               e.ID,
		StudentID:        "",
		Title:            e.Message, // API has no separate title — use message as title
		Message:          e.Message,
		NotificationType: NotificationType(e.Type),
		IsRead:           false,
		CreatedAt:        createdAt,
	}
}

// Notification is the internal representation of a notification.
// This is what we return to the frontend.
type Notification struct {
	ID               string           `json:"id"`
	StudentID        string           `json:"studentId"`
	Title            string           `json:"title"`
	Message          string           `json:"message"`
	NotificationType NotificationType `json:"notificationType"`
	IsRead           bool             `json:"isRead"`
	CreatedAt        time.Time        `json:"createdAt"`
}

// PrioritisedNotification wraps a Notification with its computed priority score.
type PrioritisedNotification struct {
	Notification
	PriorityScore float64 `json:"priorityScore"`
}

// PriorityResponse is the JSON response body for the priority inbox endpoint.
type PriorityResponse struct {
	Success bool `json:"success"`
	Data    struct {
		TopN          int                       `json:"topN"`
		Notifications []PrioritisedNotification `json:"notifications"`
	} `json:"data"`
}

// ExternalAPIResponse wraps the external API response which may be:
//   - A top-level array: [ {...}, {...} ]
//   - A wrapped object:  { "notifications": [...] }  or  { "data": [...] }
type ExternalAPIResponse struct {
	Notifications []ExternalNotification `json:"notifications"`
	Data          []ExternalNotification `json:"data"`
}

// APIResponse wraps a generic success/error response sent to the frontend.
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}
