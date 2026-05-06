// Package route registers all HTTP routes for the notification platform API.
package route

import (
	"net/http"

	"notification_app_be/handler"
	"notification_app_be/middleware"
)

// corsMiddleware adds CORS headers to allow the React frontend on
// localhost:3000 to call this backend on localhost:8080.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// requestLoggerMiddleware logs every incoming HTTP request.
func requestLoggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		middleware.Log("backend", "info", "route",
			r.Method+" "+r.URL.Path+r.URL.RawQuery)
		next.ServeHTTP(w, r)
	})
}

// NewRouter creates and returns the configured HTTP router.
func NewRouter() http.Handler {
	mux := http.NewServeMux()

	// ── Notification endpoints ──────────────────────────────────────────────

	// GET /api/v1/notifications — paginated list
	mux.HandleFunc("/api/v1/notifications", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		handler.GetNotifications(w, r)
	})

	// GET /api/v1/notifications/priority — top-n priority inbox
	mux.HandleFunc("/api/v1/notifications/priority", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		handler.GetPriorityNotifications(w, r)
	})

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Apply middleware chain: CORS → request logger → handler
	return corsMiddleware(requestLoggerMiddleware(mux))
}
