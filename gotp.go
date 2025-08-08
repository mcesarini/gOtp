// Package main implements a TOTP (Time-based One-Time Password) API server
// that provides endpoints for generating and verifying OTP codes via email.
package main

import (
	"fmt"
	"github.com/gorilla/mux"
	"gopkg.in/yaml.v2"
	"gotp/functions"
	"gotp/models"
	"io/ioutil"
	"log"
	"net/http"
)

// config holds the global application configuration loaded from YAML file
// This includes SMTP settings, TOTP parameters, and server configuration
var config models.ConfParams

// main is the entry point of the application.
// It performs the following operations:
// 1. Loads configuration from YAML file
// 2. Sets up HTTP routes using Gorilla Mux router
// 3. Configures middleware for request logging
// 4. Starts the HTTP server on the configured port
func main() {
	// Load application configuration from YAML file
	getConfUrl(&config)

	// Create a new HTTP router using Gorilla Mux
	// Mux provides more features than the standard HTTP router
	router := mux.NewRouter()

	// Register API endpoints for TOTP operations

	// GET /api/totp/generate - Generates and emails a TOTP code
	// Query parameter: email (required)
	// Response: JSON with email and expiration time
	router.HandleFunc("/api/totp/generate", generateTOTP).Methods("GET")

	// POST /api/totp/verify - Verifies a submitted TOTP code
	// Request body: JSON with email and totp_code fields
	// Response: JSON with validation result
	router.HandleFunc("/api/totp/verify", verifyTOTP).Methods("POST")

	// Add middleware for request logging
	// This logs every incoming HTTP request with client IP, method, and URL
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Log request details: IP address, HTTP method, and requested URL
			log.Printf("%s %s %s", r.RemoteAddr, r.Method, r.URL)
			// Continue processing the request
			next.ServeHTTP(w, r)
		})
	})

	// Start the HTTP server
	fmt.Printf("Starting server on port %s...\n", config.Port)

	// ListenAndServe starts the server and blocks until it fails
	// log.Fatal ensures the application exits if the server fails to start
	log.Fatal(http.ListenAndServe(":"+config.Port, router))
}

// getConfUrl loads application configuration from a YAML file.
// This function reads the configuration file and unmarshals it into the provided struct.
//
// Configuration file location: ./conf/conf.yaml
// Expected configuration includes:
// - Server port
// - SMTP settings (host, port, credentials)
// - TOTP parameters (code length, time window)
// - Argon2 parameters (iterations, memory, threads)
// - Application secrets and branding
//
// Parameters:
//   - c: Pointer to ConfParams struct to populate with configuration
//
// Returns:
//   - *models.ConfParams: Pointer to the populated configuration struct
//
// Note: This function uses the deprecated ioutil.ReadFile function.
// Consider updating to use os.ReadFile for Go 1.16+
func getConfUrl(c *models.ConfParams) *models.ConfParams {
	// Read the YAML configuration file from disk
	// Note: ioutil.ReadFile is deprecated as of Go 1.16, consider using os.ReadFile
	yamlFile, err := ioutil.ReadFile("./conf/conf.yaml")
	if err != nil {
		// Log error but don't exit - allows for graceful degradation
		// In production, you might want to exit here if config is critical
		log.Printf("yamlFile.Get err   #%v ", err)
	}

	// Unmarshal the YAML content into the configuration struct
	err = yaml.Unmarshal(yamlFile, c)
	if err != nil {
		// Log unmarshaling errors
		// This could happen if YAML format is invalid or doesn't match struct
		log.Printf("Unmarshal: %v", err)
	}

	// Return pointer to the populated configuration
	return c
}

// generateTOTP is an HTTP handler wrapper for the TOTP generation endpoint.
// This function serves as an adapter between the HTTP router and the business logic,
// passing the global configuration to the actual handler function.
//
// HTTP Method: GET
// Endpoint: /api/totp/generate
// Query Parameters: email (required)
//
// This wrapper pattern allows:
// 1. Clean separation between routing and business logic
// 2. Easy injection of configuration into handlers
// 3. Consistent error handling and response formatting
//
// Parameters:
//   - w: HTTP response writer for sending responses
//   - r: HTTP request containing query parameters and headers
func generateTOTP(w http.ResponseWriter, r *http.Request) {
	// Delegate to the actual business logic handler with configuration
	myFunctions.HandleGenerateTOTP(w, r, config)
}

// verifyTOTP is an HTTP handler wrapper for the TOTP verification endpoint.
// This function serves as an adapter between the HTTP router and the business logic,
// passing the global configuration to the actual handler function.
//
// HTTP Method: POST
// Endpoint: /api/totp/verify
// Request Body: JSON with email and totp_code fields
//
// This wrapper pattern provides the same benefits as generateTOTP:
// - Clean separation of concerns
// - Configuration injection
// - Consistent handler interface
//
// Parameters:
//   - w: HTTP response writer for sending responses
//   - r: HTTP request containing JSON body with verification data
func verifyTOTP(w http.ResponseWriter, r *http.Request) {
	// Delegate to the actual business logic handler with configuration
	myFunctions.HandleVerifyTOTP(w, r, config)
}
