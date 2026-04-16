package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// Request structures
type NetworkInfo struct {
	IP  string `json:"IP"`
	MAC string `json:"MAC"`
}

type SendTextRequest struct {
	Message       string        `json:"Message"`
	Username      string        `json:"Username"`
	WindowsDomain string        `json:"WindowsDomain"`
	Starttime     float64       `json:"Starttime"`
	ProcessName   string        `json:"ProcessName"`
	ExeName       string        `json:"ExeName"`
	OrgID         string        `json:"OrgID"`
	Hostname      string        `json:"Hostname"`
	WindowTitle   string        `json:"WindowTitle"`
	ClientVersion string        `json:"ClientVersion"`
	Trigger       string        `json:"Trigger"`
	IPs           []NetworkInfo `json:"IPs"`
	OSVersion     string        `json:"OSVersion"`
}

type SendTextAndFileRequest struct {
	SendTextRequest
	File            string `json:"File"`            // base64 encoded image
	FileContentType string `json:"FileContentType"` // "image/jpg"
}

type CheckSoftwareUpdateRequest struct {
	OrgID                string        `json:"OrgID"`
	HostName             string        `json:"HostName"`
	WindowsDomain        string        `json:"WindowsDomain"`
	OSVersion            string        `json:"OSVersion"`
	LastSuccessfulSignal float64       `json:"LastSuccessfulSignal"`
	IPs                  []NetworkInfo `json:"IPs"`
	ClientVersion        string        `json:"ClientVersion"`
}

type SoftwareUpdateResponse struct {
	UpdateAvailable bool   `json:"UpdateAvailable,omitempty"`
	Version         string `json:"Version,omitempty"`
	DownloadURL     string `json:"DownloadURL,omitempty"`
	FileHash        string `json:"FileHash,omitempty"`
	Message         string `json:"Message,omitempty"`
}

// Server configuration
type ServerConfig struct {
	Port             string
	RequireAPIKey    bool
	ValidAPIKey      string
	SimulateErrors   bool
	ErrorRate        float64 // 0.0 to 1.0
	UnlicensedOrgIDs []string
	MaxPayloadSize   int64 // in bytes
	SkipRedirect     bool  // If true, sendText returns 200 instead of 302 redirect
}

var config ServerConfig

func main() {
	// Default configuration
	config = ServerConfig{
		Port:             getEnv("PORT", "8080"),
		RequireAPIKey:    getEnvBool("REQUIRE_API_KEY", true),
		ValidAPIKey:      getEnv("API_KEY", "AIzaSyBfxsdTLe2VFd_KZGXv_ueAOULWY-KV22w"),
		SimulateErrors:   getEnvBool("SIMULATE_ERRORS", false),
		ErrorRate:        getEnvFloat("ERROR_RATE", 0.0),
		UnlicensedOrgIDs: []string{},
		MaxPayloadSize:   10 * 1024 * 1024,                   // 10MB default
		SkipRedirect:     getEnvBool("SKIP_REDIRECT", false), // If true, sendText returns 200 instead of 302
	}

	// Parse unlicensed org IDs from environment
	if unlicensed := os.Getenv("UNLICENSED_ORG_IDS"); unlicensed != "" {
		config.UnlicensedOrgIDs = strings.Split(unlicensed, ",")
	}

	// Create a new mux to ensure proper routing
	mux := http.NewServeMux()

	// Setup routes - specific routes first, then root as catch-all
	mux.HandleFunc("/api/screening/v1/signal/sendText", handleSendText)
	mux.HandleFunc("/api/screening/v1/signal/sendTextAndFile", handleSendTextAndFile)
	mux.HandleFunc("/api/client/v1/update/check", handleCheckSoftwareUpdate)
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/", handleRoot) // Root handler as catch-all

	// Start server
	addr := fmt.Sprintf(":%s", config.Port)
	log.Printf("Mock API Server starting on port %s", config.Port)
	log.Printf("API Key: %s", config.ValidAPIKey)
	log.Printf("Require API Key: %v", config.RequireAPIKey)
	if config.RequireAPIKey {
		log.Printf("  → Use query parameter: ?key=%s", config.ValidAPIKey)
		log.Printf("  → Or set REQUIRE_API_KEY=false to disable validation")
	}
	log.Printf("Simulate Errors: %v", config.SimulateErrors)
	log.Printf("Skip Redirect: %v (sendText will return 200 instead of 302)", config.SkipRedirect)
	log.Printf("Root endpoint available at: http://localhost:%s/", config.Port)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

// Health check endpoint
func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// Root/catch-all handler for debugging
func handleRoot(w http.ResponseWriter, r *http.Request) {
	log.Printf("[ROOT] Received %s request to: %s", r.Method, r.URL.Path)
	log.Printf("[ROOT] Full URL: %s", r.URL.String())
	log.Printf("[ROOT] Query params: %v", r.URL.Query())

	// Handle root path
	if r.URL.Path == "/" || r.URL.Path == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "Mock API Server is running",
			"version": "1.0.0",
			"endpoints": map[string]string{
				"sendText":        "POST /api/screening/v1/signal/sendText?key=YOUR_API_KEY",
				"sendTextAndFile": "POST /api/screening/v1/signal/sendTextAndFile?key=YOUR_API_KEY",
				"checkUpdate":     "POST /api/client/v1/update/check?key=YOUR_API_KEY",
				"health":          "GET /health",
			},
			"config": map[string]interface{}{
				"port":          config.Port,
				"requireApiKey": config.RequireAPIKey,
				"apiKey":        config.ValidAPIKey,
			},
		})
		return
	}

	// This should not be reached for registered routes, but handle it anyway
	// If path doesn't match any registered route, return 404 with helpful message
	log.Printf("[ROOT] Path '%s' not matched by any specific handler, returning 404", r.URL.Path)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error":   "Endpoint not found",
		"path":    r.URL.Path,
		"method":  r.Method,
		"message": "The requested endpoint does not exist",
		"availableEndpoints": []string{
			"POST /api/screening/v1/signal/sendText?key=YOUR_API_KEY",
			"POST /api/screening/v1/signal/sendTextAndFile?key=YOUR_API_KEY",
			"POST /api/client/v1/update/check?key=YOUR_API_KEY",
			"GET /health",
			"GET /",
		},
	})
}

// Handle sendText endpoint
func handleSendText(w http.ResponseWriter, r *http.Request) {
	providedKey := getAPIKey(r)
	log.Printf("[sendText] Received %s request to %s", r.Method, r.URL.Path)
	log.Printf("[sendText] API key provided: '%s' (expected: '%s')", providedKey, config.ValidAPIKey)
	log.Printf("[sendText] Query params: %v", r.URL.Query())

	if r.Method != http.MethodPost {
		log.Printf("[sendText] ERROR: Method %s not allowed, expected POST", r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{
			"error":    "Method not allowed",
			"method":   r.Method,
			"expected": "POST",
		})
		return
	}

	// Check API key
	if !validateAPIKey(r) {
		providedKey := getAPIKey(r)
		log.Printf("[sendText] ERROR: API key validation failed. Provided: '%s', Expected: '%s'",
			providedKey, config.ValidAPIKey)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error":   "Unauthorized",
			"message": "Invalid or missing API key",
			"hint":    fmt.Sprintf("Provide API key as query parameter: ?key=%s", config.ValidAPIKey),
		})
		return
	}

	// Simulate errors if configured
	if config.SimulateErrors && shouldReturnError() {
		http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
		return
	}

	// Check payload size
	if r.ContentLength > config.MaxPayloadSize {
		http.Error(w, "Payload Too Large", http.StatusRequestEntityTooLarge)
		return
	}

	// Parse request body
	var req SendTextRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Error decoding request: %v", err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	// Check if unlicensed
	if isUnlicensed(req.OrgID) {
		w.WriteHeader(http.StatusPaymentRequired)
		w.Write([]byte(`{"error": "License expired or invalid"}`))
		return
	}

	// Log the request
	log.Printf("[sendText] Received capture from %s@%s (%s) - Process: %s, Window: %s, Message length: %d",
		req.Username, req.WindowsDomain, req.Hostname, req.ProcessName, req.WindowTitle, len(req.Message))

	// Check if message contains keywords that require screenshot (return 302 to let client decide)
	keywords := []string{"bullying", "terrorism", "porn", "suicide"}
	messageLower := strings.ToLower(req.Message)
	requiresScreenshot := false
	var matchedKeyword string

	for _, keyword := range keywords {
		if strings.Contains(messageLower, strings.ToLower(keyword)) {
			requiresScreenshot = true
			matchedKeyword = keyword
			break
		}
	}

	// Return 302 status code when keywords are found - client will decide what to do
	if requiresScreenshot {
		log.Printf("[sendText] Message contains flagged keyword '%s', returning 302 status code", matchedKeyword)
		w.WriteHeader(http.StatusFound) // 302 Found - no Location header, client decides
		// Return empty body - client will see 302 and handle it
	} else {
		log.Printf("[sendText] Message does not contain flagged keywords, returning 200 OK")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "success",
			"message": "Text capture received",
			"note":    "No screenshot required - message does not contain flagged keywords",
		})
	}
}

// Handle sendTextAndFile endpoint
func handleSendTextAndFile(w http.ResponseWriter, r *http.Request) {
	providedKey := getAPIKey(r)
	log.Printf("[sendTextAndFile] Received %s request to %s", r.Method, r.URL.Path)
	log.Printf("[sendTextAndFile] API key provided: '%s' (expected: '%s')", providedKey, config.ValidAPIKey)
	log.Printf("[sendTextAndFile] Query params: %v", r.URL.Query())

	if r.Method != http.MethodPost {
		log.Printf("[sendTextAndFile] ERROR: Method %s not allowed, expected POST", r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{
			"error":    "Method not allowed",
			"method":   r.Method,
			"expected": "POST",
		})
		return
	}

	// Check API key
	if !validateAPIKey(r) {
		providedKey := getAPIKey(r)
		log.Printf("[sendTextAndFile] ERROR: API key validation failed. Provided: '%s', Expected: '%s'",
			providedKey, config.ValidAPIKey)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error":   "Unauthorized",
			"message": "Invalid or missing API key",
			"hint":    fmt.Sprintf("Provide API key as query parameter: ?key=%s", config.ValidAPIKey),
		})
		return
	}

	// Simulate errors if configured
	if config.SimulateErrors && shouldReturnError() {
		http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
		return
	}

	// Check payload size
	if r.ContentLength > config.MaxPayloadSize {
		http.Error(w, "Payload Too Large", http.StatusRequestEntityTooLarge)
		return
	}

	// Parse request body
	var req SendTextAndFileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Error decoding request: %v", err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	// Check if unlicensed
	if isUnlicensed(req.OrgID) {
		w.WriteHeader(http.StatusPaymentRequired)
		w.Write([]byte(`{"error": "License expired or invalid"}`))
		return
	}

	// Decode and validate image
	var imageSize int
	if req.File != "" {
		decoded, err := base64.StdEncoding.DecodeString(req.File)
		if err != nil {
			log.Printf("Error decoding base64 image: %v", err)
			http.Error(w, "Bad Request: Invalid base64 image", http.StatusBadRequest)
			return
		}
		imageSize = len(decoded)
	}

	// Log the request
	log.Printf("[sendTextAndFile] Received capture from %s@%s (%s) - Process: %s, Window: %s, Message: %d chars, Image: %d bytes",
		req.Username, req.WindowsDomain, req.Hostname, req.ProcessName, req.WindowTitle, len(req.Message), imageSize)

	// Log network info
	if len(req.IPs) > 0 {
		log.Printf("  Network Info:")
		for _, ip := range req.IPs {
			log.Printf("    IP: %s, MAC: %s", ip.IP, ip.MAC)
		}
	}

	// Return success
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "success", "message": "Capture received"}`))
}

// Handle checkSoftwareUpdate endpoint
func handleCheckSoftwareUpdate(w http.ResponseWriter, r *http.Request) {
	providedKey := getAPIKey(r)
	log.Printf("[checkSoftwareUpdate] Received %s request to %s", r.Method, r.URL.Path)
	log.Printf("[checkSoftwareUpdate] API key provided: '%s' (expected: '%s')", providedKey, config.ValidAPIKey)
	log.Printf("[checkSoftwareUpdate] Query params: %v", r.URL.Query())

	if r.Method != http.MethodPost {
		log.Printf("[checkSoftwareUpdate] ERROR: Method %s not allowed, expected POST", r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{
			"error":    "Method not allowed",
			"method":   r.Method,
			"expected": "POST",
		})
		return
	}

	// Check API key
	if !validateAPIKey(r) {
		providedKey := getAPIKey(r)
		log.Printf("[checkSoftwareUpdate] ERROR: API key validation failed. Provided: '%s', Expected: '%s'",
			providedKey, config.ValidAPIKey)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error":   "Unauthorized",
			"message": "Invalid or missing API key",
			"hint":    fmt.Sprintf("Provide API key as query parameter: ?key=%s", config.ValidAPIKey),
		})
		return
	}

	// Simulate errors if configured
	if config.SimulateErrors && shouldReturnError() {
		http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
		return
	}

	// Parse request body
	var req CheckSoftwareUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Error decoding request: %v", err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	// Check if unlicensed
	if isUnlicensed(req.OrgID) {
		w.WriteHeader(http.StatusPaymentRequired)
		w.Write([]byte(`{"error": "License expired or invalid"}`))
		return
	}

	// Log the request
	log.Printf("[checkSoftwareUpdate] Check from %s (%s) - Client Version: %s, Last Signal: %f",
		req.HostName, req.OrgID, req.ClientVersion, req.LastSuccessfulSignal)

	// Mock response - no update available
	response := SoftwareUpdateResponse{
		UpdateAvailable: false,
		Message:         "No updates available",
	}

	// You can customize this to return an update if needed
	// Example: if req.ClientVersion < "2.0.0" {
	//     response.UpdateAvailable = true
	//     response.Version = "2.0.0"
	//     response.DownloadURL = "https://example.com/update.exe"
	//     response.FileHash = "abc123..."
	// }

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// Helper functions

func validateAPIKey(r *http.Request) bool {
	if !config.RequireAPIKey {
		return true
	}

	apiKey := getAPIKey(r)
	if apiKey == "" {
		log.Printf("[validateAPIKey] No API key provided in request")
		return false
	}

	isValid := apiKey == config.ValidAPIKey
	if !isValid {
		log.Printf("[validateAPIKey] API key mismatch. Provided: '%s', Expected: '%s'", apiKey, config.ValidAPIKey)
	}
	return isValid
}

func getAPIKey(r *http.Request) string {
	// Get API key from query parameter (preferred)
	key := r.URL.Query().Get("key")
	if key != "" {
		return key
	}

	// Try to get from header
	headerKey := r.Header.Get("X-API-Key")
	if headerKey != "" {
		return headerKey
	}

	// Try Authorization header (Bearer token format)
	authHeader := r.Header.Get("Authorization")
	if strings.HasPrefix(authHeader, "Bearer ") {
		return strings.TrimPrefix(authHeader, "Bearer ")
	}

	return ""
}

func getEndpointName(path string) string {
	if strings.Contains(path, "sendTextAndFile") {
		return "sendTextAndFile"
	} else if strings.Contains(path, "sendText") {
		return "sendText"
	} else if strings.Contains(path, "check") {
		return "checkSoftwareUpdate"
	}
	return "unknown"
}

func isUnlicensed(orgID string) bool {
	for _, id := range config.UnlicensedOrgIDs {
		if strings.TrimSpace(id) == orgID {
			return true
		}
	}
	return false
}

func shouldReturnError() bool {
	// Simple random error simulation
	// In production, you might want to use a more sophisticated approach
	return time.Now().UnixNano()%100 < int64(config.ErrorRate*100)
}

// Environment variable helpers

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseBool(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}

func getEnvFloat(key string, defaultValue float64) float64 {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseFloat(value, 64); err == nil {
			return parsed
		}
	}
	return defaultValue
}
