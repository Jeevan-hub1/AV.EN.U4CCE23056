// main.go — entry point for the AffordMed Campus Notification Platform backend.
// Starts the HTTP server on port 8080.
package main

import (
	"fmt"
	"net/http"
	"os"

	"notification_app_be/middleware"
	"notification_app_be/route"
)

func main() {
	port := "8080"
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}

	middleware.Log("backend", "info", "config",
		fmt.Sprintf("Starting notification platform backend on port %s", port))

	router := route.NewRouter()

	middleware.Log("backend", "info", "config", "Routes registered — server ready")

	if err := http.ListenAndServe(":"+port, router); err != nil {
		middleware.Log("backend", "fatal", "config",
			fmt.Sprintf("Server failed to start: %v", err))
		os.Exit(1)
	}
}
