// Package handler contains the HTTP handlers for the notification platform API.
package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"notification_app_be/domain"
	"notification_app_be/middleware"
	"notification_app_be/repository"
	"notification_app_be/service"
)

// writeJSON writes a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		middleware.Log("backend", "error", "handler",
			fmt.Sprintf("Failed to encode JSON response: %v", err))
	}
}

// GetNotifications handles GET /api/v1/notifications
// Returns a paginated list of notifications from the external API.
func GetNotifications(w http.ResponseWriter, r *http.Request) {
	middleware.Log("backend", "info", "handler", "GET /api/v1/notifications called")

	// Parse query params
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")
	notifType := r.URL.Query().Get("notification_type")

	page := 1
	limit := 10

	if pageStr != "" {
		p, err := strconv.Atoi(pageStr)
		if err != nil || p < 1 {
			middleware.Log("backend", "warn", "handler",
				fmt.Sprintf("Invalid page param: %q", pageStr))
			writeJSON(w, http.StatusBadRequest, domain.APIResponse{
				Success: false,
				Error:   "invalid page parameter — must be a positive integer",
			})
			return
		}
		page = p
	}

	if limitStr != "" {
		l, err := strconv.Atoi(limitStr)
		if err != nil || l < 1 || l > 100 {
			middleware.Log("backend", "warn", "handler",
				fmt.Sprintf("Invalid limit param: %q", limitStr))
			writeJSON(w, http.StatusBadRequest, domain.APIResponse{
				Success: false,
				Error:   "invalid limit parameter — must be between 1 and 100",
			})
			return
		}
		limit = l
	}

	// Validate notification_type if provided
	if notifType != "" &&
		notifType != string(domain.TypePlacement) &&
		notifType != string(domain.TypeResult) &&
		notifType != string(domain.TypeEvent) {
		middleware.Log("backend", "warn", "handler",
			fmt.Sprintf("Invalid notification_type param: %q", notifType))
		writeJSON(w, http.StatusBadRequest, domain.APIResponse{
			Success: false,
			Error:   "invalid notification_type — must be Placement, Result, or Event",
		})
		return
	}

	notifications, err := repository.FetchNotificationPage(page, limit, notifType)
	if err != nil {
		middleware.Log("backend", "error", "handler",
			fmt.Sprintf("Failed to fetch notifications: %v", err))
		writeJSON(w, http.StatusBadGateway, domain.APIResponse{
			Success: false,
			Error:   "failed to fetch notifications from upstream API",
		})
		return
	}

	middleware.Log("backend", "info", "handler",
		fmt.Sprintf("Returning %d notifications for page=%d limit=%d", len(notifications), page, limit))

	writeJSON(w, http.StatusOK, domain.APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"notifications": notifications,
			"pagination": map[string]interface{}{
				"page":  page,
				"limit": limit,
			},
		},
	})
}

// GetPriorityNotifications handles GET /api/v1/notifications/priority
// Returns the top-n priority unread notifications, scored by type weight and recency.
func GetPriorityNotifications(w http.ResponseWriter, r *http.Request) {
	middleware.Log("backend", "info", "handler", "GET /api/v1/notifications/priority called")

	// Parse n (top-n count)
	nStr := r.URL.Query().Get("n")
	n := 10 // default

	if nStr != "" {
		parsed, err := strconv.Atoi(nStr)
		if err != nil || parsed < 1 {
			middleware.Log("backend", "warn", "handler",
				fmt.Sprintf("Invalid n param: %q", nStr))
			writeJSON(w, http.StatusBadRequest, domain.APIResponse{
				Success: false,
				Error:   "invalid n parameter — must be a positive integer",
			})
			return
		}
		n = parsed
	}

	// Parse optional type filter
	notifTypeStr := r.URL.Query().Get("notification_type")
	var typeFilter domain.NotificationType

	if notifTypeStr != "" {
		t := domain.NotificationType(notifTypeStr)
		if t != domain.TypePlacement && t != domain.TypeResult && t != domain.TypeEvent {
			middleware.Log("backend", "warn", "handler",
				fmt.Sprintf("Invalid notification_type filter: %q", notifTypeStr))
			writeJSON(w, http.StatusBadRequest, domain.APIResponse{
				Success: false,
				Error:   "invalid notification_type — must be Placement, Result, or Event",
			})
			return
		}
		typeFilter = t
	}

	// Fetch ALL notifications from external API (paginated internally)
	notifications, err := repository.FetchAllNotifications(notifTypeStr)
	if err != nil {
		middleware.Log("backend", "error", "handler",
			fmt.Sprintf("Failed to fetch notifications for priority ranking: %v", err))
		writeJSON(w, http.StatusBadGateway, domain.APIResponse{
			Success: false,
			Error:   fmt.Sprintf("failed to fetch notifications from upstream API: %v", err),
		})
		return
	}

	// Compute priority scores and return top-n
	topN := service.GetTopNPriority(notifications, n, typeFilter)

	middleware.Log("backend", "info", "handler",
		fmt.Sprintf("Priority inbox: returning top %d of %d notifications", len(topN), len(notifications)))

	resp := map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"topN":          n,
			"notifications": topN,
		},
	}

	writeJSON(w, http.StatusOK, resp)
}
