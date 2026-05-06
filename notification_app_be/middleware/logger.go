// Package middleware provides the logging middleware that posts structured
// log entries to the AffordMed evaluation logging service.
// Usage: middleware.Log("backend", "info", "handler", "message here")
package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const logEndpoint = "http://20.207.122.201/evaluation-service/logs"

// logPayload matches the request body expected by the logging service.
type logPayload struct {
	Stack   string `json:"stack"`
	Level   string `json:"level"`
	Package string `json:"package"`
	Message string `json:"message"`
}

// Log posts a structured log entry to the AffordMed logging service.
//
//   - stack:   "backend" | "frontend"
//   - level:   "debug" | "info" | "warn" | "error" | "fatal"
//   - pkg:     "handler" | "service" | "repository" | "db" | "cache" |
//              "controller" | "route" | "domain" | "cron_job" |
//              "auth" | "config" | "middleware" | "utils"
//   - message: human-readable log message
func Log(stack, level, pkg, message string) {
	payload := logPayload{
		Stack:   stack,
		Level:   level,
		Package: pkg,
		Message: message,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		// Cannot use Log here (would recurse) — print to stderr as last resort
		fmt.Printf("[logger] failed to marshal log payload: %v\n", err)
		return
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Post(logEndpoint, "application/json", bytes.NewBuffer(body))
	if err != nil {
		fmt.Printf("[logger] failed to post log: %v\n", err)
		return
	}
	defer resp.Body.Close()
}
