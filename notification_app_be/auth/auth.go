// Package auth handles token acquisition and caching for the AffordMed
// evaluation service. Tokens are fetched once and reused until expiry.
package auth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"notification_app_be/middleware"
)

const authEndpoint = "http://20.207.122.201/evaluation-service/auth"

// credentials holds all fields required by the auth endpoint.
type credentials struct {
	Email        string `json:"email"`
	Name         string `json:"name"`
	RollNo       string `json:"rollNo"`
	AccessCode   string `json:"accessCode"`
	ClientID     string `json:"clientID"`
	ClientSecret string `json:"clientSecret"`
}

// authResponse is the response body from the auth endpoint.
// NOTE: expires_in is a Unix timestamp (not a duration in seconds).
type authResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"` // Unix timestamp of expiry
}

// tokenCache holds the cached token and its expiry time.
var (
	mu          sync.RWMutex
	cachedToken string
	tokenExpiry time.Time
)

// Registered credentials for AV.EN.U4CCE23056.
var (
	Email        = "nandakumarponnala@gmail.com"
	Name         = "Jeevan"
	RollNo       = "av.en.u4cce23056"
	AccessCode   = "PTBMmQ"
	ClientID     = "7e8df6e6-9e14-4c24-a96e-ff5995cd3e97"
	ClientSecret = "fuZPqrjyXDBZBajw"
)

// GetToken returns a valid Bearer token, fetching a new one if the cached
// token is missing or within 60 seconds of expiry.
func GetToken() (string, error) {
	mu.RLock()
	if cachedToken != "" && time.Now().Before(tokenExpiry.Add(-60*time.Second)) {
		token := cachedToken
		mu.RUnlock()
		return token, nil
	}
	mu.RUnlock()

	return fetchNewToken()
}

// fetchNewToken calls the auth endpoint and caches the returned token.
func fetchNewToken() (string, error) {
	mu.Lock()
	defer mu.Unlock()

	// Double-check after acquiring write lock
	if cachedToken != "" && time.Now().Before(tokenExpiry.Add(-60*time.Second)) {
		return cachedToken, nil
	}

	middleware.Log("backend", "info", "auth", "Fetching new access token from auth service")

	creds := credentials{
		Email:        Email,
		Name:         Name,
		RollNo:       RollNo,
		AccessCode:   AccessCode,
		ClientID:     ClientID,
		ClientSecret: ClientSecret,
	}

	body, err := json.Marshal(creds)
	if err != nil {
		middleware.Log("backend", "error", "auth", fmt.Sprintf("Failed to marshal credentials: %v", err))
		return "", fmt.Errorf("marshal credentials: %w", err)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(authEndpoint, "application/json", bytes.NewBuffer(body))
	if err != nil {
		middleware.Log("backend", "error", "auth", fmt.Sprintf("Auth request failed: %v", err))
		return "", fmt.Errorf("auth request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		middleware.Log("backend", "error", "auth", fmt.Sprintf("Auth service returned status %d", resp.StatusCode))
		return "", fmt.Errorf("auth service returned status %d", resp.StatusCode)
	}

	var authResp authResponse
	if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
		middleware.Log("backend", "error", "auth", fmt.Sprintf("Failed to decode auth response: %v", err))
		return "", fmt.Errorf("decode auth response: %w", err)
	}

	cachedToken = authResp.AccessToken

	// expires_in is a Unix timestamp — convert to time.Time directly
	if authResp.ExpiresIn > 0 {
		tokenExpiry = time.Unix(authResp.ExpiresIn, 0)
	} else {
		tokenExpiry = time.Now().Add(15 * time.Minute) // safe fallback
	}

	middleware.Log("backend", "info", "auth", "Access token acquired and cached successfully")
	return cachedToken, nil
}
