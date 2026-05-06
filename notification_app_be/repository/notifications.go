// Package repository handles all communication with the external
// AffordMed Notification API.
package repository

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"notification_app_be/auth"
	"notification_app_be/domain"
	"notification_app_be/middleware"
)

const externalAPIBase = "http://20.207.122.201/evaluation-service/notifications"

// FetchAllNotifications fetches ALL notifications from the external API
// by paginating through all pages. Used by the priority inbox which needs the
// full dataset to rank correctly.
//
// Parameters:
//   - notifType: optional filter ("Placement", "Result", "Event", or "" for all)
func FetchAllNotifications(notifType string) ([]domain.Notification, error) {
	middleware.Log("backend", "info", "repository",
		fmt.Sprintf("Starting full fetch from external API, type=%q", notifType))

	token, err := auth.GetToken()
	if err != nil {
		middleware.Log("backend", "error", "repository",
			fmt.Sprintf("Failed to get auth token: %v", err))
		return nil, fmt.Errorf("get auth token: %w", err)
	}

	var all []domain.Notification
	page := 1
	limit := 10 // external API max limit is 10

	client := &http.Client{Timeout: 15 * time.Second}

	for {
		params := url.Values{}
		params.Set("page", strconv.Itoa(page))
		params.Set("limit", strconv.Itoa(limit))
		if notifType != "" {
			params.Set("notification_type", notifType)
		}

		reqURL := externalAPIBase + "?" + params.Encode()

		middleware.Log("backend", "debug", "repository",
			fmt.Sprintf("Fetching page %d from external API: %s", page, reqURL))

		req, err := http.NewRequest(http.MethodGet, reqURL, nil)
		if err != nil {
			middleware.Log("backend", "error", "repository",
				fmt.Sprintf("Failed to create request for page %d: %v", page, err))
			return nil, fmt.Errorf("create request page %d: %w", page, err)
		}

		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")

		notifications, err := doRequest(client, req, page)
		if err != nil {
			return nil, err
		}

		middleware.Log("backend", "debug", "repository",
			fmt.Sprintf("Page %d returned %d notifications", page, len(notifications)))

		all = append(all, notifications...)

		// Stop paginating when we get fewer results than the page size
		if len(notifications) < limit {
			break
		}

		page++
	}

	middleware.Log("backend", "info", "repository",
		fmt.Sprintf("Full fetch complete: %d total notifications fetched across %d pages",
			len(all), page))

	return all, nil
}

// FetchNotificationPage fetches a single page of notifications from the external API.
// Used by the All Notifications list endpoint.
func FetchNotificationPage(page, limit int, notifType string) ([]domain.Notification, error) {
	middleware.Log("backend", "info", "repository",
		fmt.Sprintf("Fetching page=%d limit=%d type=%q from external API", page, limit, notifType))

	token, err := auth.GetToken()
	if err != nil {
		middleware.Log("backend", "error", "repository",
			fmt.Sprintf("Failed to get auth token: %v", err))
		return nil, fmt.Errorf("get auth token: %w", err)
	}

	params := url.Values{}
	params.Set("page", strconv.Itoa(page))
	params.Set("limit", strconv.Itoa(limit))
	if notifType != "" {
		params.Set("notification_type", notifType)
	}

	reqURL := externalAPIBase + "?" + params.Encode()

	req, err := http.NewRequest(http.MethodGet, reqURL, nil)
	if err != nil {
		middleware.Log("backend", "error", "repository",
			fmt.Sprintf("Failed to create request: %v", err))
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 15 * time.Second}
	return doRequest(client, req, page)
}

// doRequest executes an HTTP request, reads the body, closes it properly,
// and returns the parsed notifications. Avoids defer-in-loop issues.
func doRequest(client *http.Client, req *http.Request, page int) ([]domain.Notification, error) {
	resp, err := client.Do(req)
	if err != nil {
		middleware.Log("backend", "error", "repository",
			fmt.Sprintf("HTTP request failed for page %d: %v", page, err))
		return nil, fmt.Errorf("http request page %d: %w", page, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		middleware.Log("backend", "error", "repository",
			fmt.Sprintf("External API returned status %d on page %d", resp.StatusCode, page))
		return nil, fmt.Errorf("external API status %d on page %d", resp.StatusCode, page)
	}

	var raw json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		middleware.Log("backend", "error", "repository",
			fmt.Sprintf("Failed to decode response body on page %d: %v", page, err))
		return nil, fmt.Errorf("decode response page %d: %w", page, err)
	}

	notifications, err := parseExternalResponse(raw)
	if err != nil {
		middleware.Log("backend", "error", "repository",
			fmt.Sprintf("Failed to parse notifications on page %d: %v", page, err))
		return nil, fmt.Errorf("parse notifications page %d: %w", page, err)
	}
	return notifications, nil
}
//  1. Top-level array of ExternalNotification:  [ {"ID":...,"Type":...}, ... ]
//  2. Wrapped object: { "notifications": [...] } or { "data": [...] }
//
// All shapes are normalised to []domain.Notification using ToNotification().
func parseExternalResponse(raw json.RawMessage) ([]domain.Notification, error) {
	// Try 1: top-level array of external format {"ID","Type","Message","Timestamp"}
	var extArray []domain.ExternalNotification
	if err := json.Unmarshal(raw, &extArray); err == nil && len(extArray) > 0 {
		return convertExternal(extArray), nil
	}

	// Try 2: wrapped object { "notifications": [...] } or { "data": [...] }
	var wrapped domain.ExternalAPIResponse
	if err := json.Unmarshal(raw, &wrapped); err == nil {
		if len(wrapped.Notifications) > 0 {
			return convertExternal(wrapped.Notifications), nil
		}
		if len(wrapped.Data) > 0 {
			return convertExternal(wrapped.Data), nil
		}
		// Wrapped object parsed but empty — valid empty response
		return []domain.Notification{}, nil
	}

	// Try 3: top-level array already in internal format (fallback)
	var internal []domain.Notification
	if err := json.Unmarshal(raw, &internal); err == nil {
		return internal, nil
	}

	maxLen := 200
	if len(raw) < maxLen {
		maxLen = len(raw)
	}
	return nil, fmt.Errorf("unrecognised response shape: %s", string(raw[:maxLen]))
}

// convertExternal converts a slice of ExternalNotification to []domain.Notification.
func convertExternal(ext []domain.ExternalNotification) []domain.Notification {
	result := make([]domain.Notification, 0, len(ext))
	for _, e := range ext {
		result = append(result, e.ToNotification())
	}
	return result
}
