// Package service contains the business logic for the notification platform.
// The priority inbox scoring logic lives here.
package service

import (
	"fmt"
	"math"
	"sort"
	"time"

	"notification_app_be/domain"
	"notification_app_be/middleware"
)

// ComputePriorityScore calculates the final priority score for a notification.
//
// Formula:
//
//	typeWeight  = Placement:100 | Result:60 | Event:20
//	recency     = 1 / (1 + hoursElapsed)   → decays from 1.0 toward 0 as time passes
//	finalScore  = typeWeight * recency
//
// A brand-new Placement notification scores ~100.
// A 24-hour-old Event notification scores ~20/25 ≈ 0.8.
func ComputePriorityScore(n domain.Notification) float64 {
	typeWeight := n.NotificationType.TypeWeight()
	hoursElapsed := time.Since(n.CreatedAt).Hours()
	recency := 1.0 / (1.0 + hoursElapsed)
	score := typeWeight * recency
	return math.Round(score*100) / 100 // round to 2 decimal places
}

// GetTopNPriority takes a slice of notifications, scores each one, optionally
// filters by notification type, and returns the top n by priority score.
//
// Parameters:
//   - notifications: raw list fetched from the external API
//   - n:             number of top results to return
//   - typeFilter:    if non-empty, only include notifications of this type
func GetTopNPriority(
	notifications []domain.Notification,
	n int,
	typeFilter domain.NotificationType,
) []domain.PrioritisedNotification {

	middleware.Log("backend", "info", "service",
		fmt.Sprintf("Scoring %d notifications, topN=%d, typeFilter=%q",
			len(notifications), n, typeFilter))

	// Score and optionally filter
	scored := make([]domain.PrioritisedNotification, 0, len(notifications))
	for _, notif := range notifications {
		// Skip read notifications — priority inbox shows unread only
		if notif.IsRead {
			continue
		}

		// Apply type filter if specified
		if typeFilter != "" && notif.NotificationType != typeFilter {
			continue
		}

		score := ComputePriorityScore(notif)
		scored = append(scored, domain.PrioritisedNotification{
			Notification:  notif,
			PriorityScore: score,
		})
	}

	middleware.Log("backend", "info", "service",
		fmt.Sprintf("After filter: %d unread notifications to rank", len(scored)))

	// Sort descending by priority score
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].PriorityScore > scored[j].PriorityScore
	})

	// Return top n (or all if fewer than n exist)
	if n > len(scored) {
		n = len(scored)
	}

	middleware.Log("backend", "info", "service",
		fmt.Sprintf("Returning top %d priority notifications", n))

	return scored[:n]
}
