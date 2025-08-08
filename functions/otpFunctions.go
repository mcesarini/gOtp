package myFunctions

import (
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/zesik/otp"
	"golang.org/x/crypto/argon2"
	"gotp/models"
)

// emailToNumeric converts an email address into a numeric value using SHA-256 hashing.
// This function creates a deterministic numeric representation of an email address
// that can be used as input for cryptographic operations.
//
// The process:
// 1. Hash the email using SHA-256
// 2. Take the first 8 bytes of the hash
// 3. Convert these bytes to an integer
// 4. Ensure the result is positive by masking the sign bit
//
// Parameters:
//   - email: The email address to convert
//
// Returns:
//   - int: A positive integer derived from the email address
func emailToNumeric(email string) int {
	// Generate SHA-256 hash of the email address
	hash := sha256.Sum256([]byte(email))

	// Initialize value to store the numeric result
	value := 0

	// Take the first 8 bytes of the hash and convert to integer
	// Each byte is shifted left by 8 bits and OR'd with the current value
	for i := 0; i < 8; i++ {
		value = (value << 8) | int(hash[i])
	}

	// Ensure the number is positive by clearing the sign bit
	// 0x7FFFFFFF masks the most significant bit to ensure positive result
	return value & 0x7FFFFFFF
}

// deriveSecretFromEmailWithArgon2 creates a cryptographically strong secret key
// from an email address using the Argon2id key derivation function.
//
// This function provides several security benefits:
// 1. Uses Argon2id, a memory-hard function resistant to GPU attacks
// 2. Incorporates application-specific salt to prevent rainbow table attacks
// 3. Creates deterministic but secure secrets for TOTP generation
//
// Parameters:
//   - email: The user's email address
//   - applicationSecret: Application-specific secret used as salt
//   - config: Configuration parameters for Argon2id (iterations, memory, threads, key length)
//
// Returns:
//   - []byte: The derived cryptographic key
func deriveSecretFromEmailWithArgon2(email string, applicationSecret string, config models.ConfParams) []byte {
	// Convert email to a numeric representation for consistent input
	numericValue := emailToNumeric(email)

	// Convert the numeric value to string for use as Argon2 input
	valueStr := strconv.Itoa(numericValue)

	// Use application secret as salt to prevent rainbow table attacks
	// and ensure different applications generate different keys for the same email
	salt := []byte(applicationSecret)

	// Generate the derived key using Argon2id with configured parameters:
	// - valueStr: The password (derived from email)
	// - salt: Application-specific salt
	// - time: Number of iterations (CPU cost)
	// - memory: Memory cost in KiB
	// - threads: Number of parallel threads
	// - keyLen: Length of the output key in bytes
	derivedKey := argon2.IDKey(
		[]byte(valueStr),
		salt,
		config.HashIterations, // Time cost (iterations)
		config.HashMemory,     // Memory cost (KiB)
		config.HashThreads,    // Parallelism (threads)
		config.HashKeyLen,     // Output key length (bytes)
	)

	return derivedKey
}

// generateTOTP creates a Time-based One-Time Password for a given email address.
// This function generates a TOTP code that expires after a specified time window.
//
// The TOTP generation process:
// 1. Derive a unique secret key from the email address
// 2. Create a TOTP generator with specified parameters
// 3. Generate the current time-based code
// 4. Calculate when the code expires
//
// Parameters:
//   - email: The user's email address
//   - config: TOTP configuration (code length, time window, etc.)
//
// Returns:
//   - string: The generated TOTP code
//   - time.Time: When the code expires
//   - error: Any error that occurred during generation
func generateTOTP(email string, config models.ConfParams) (string, time.Time, error) {
	// Derive a unique secret key from the user's email address
	// This ensures each user has a different TOTP secret
	derivedSecret := deriveSecretFromEmailWithArgon2(email, config.AppSecret, config)

	// Create a new TOTP generator with the following parameters:
	// - SHA1 hash algorithm (standard for TOTP)
	// - Derived secret as the key
	// - Code length (usually 6 digits)
	// - Time window in seconds (usually 30 seconds)
	// - No counter offset or skew tolerance
	otp, err := otp.NewTOTP(otp.HashAlgorithmSHA1, derivedSecret, config.CodeLenght, config.Seconds, 0, 0)
	if err != nil {
		return "", time.Time{}, err
	}

	// Get the current Unix timestamp
	now := time.Now()

	// Generate the TOTP code for the current time window
	currentCode := otp.Generate(now.Unix())

	// Calculate when the current code expires
	// This truncates to the current time window and adds one full window duration
	expiresAt := now.Truncate(time.Duration(config.Seconds) * time.Second).Add(time.Duration(config.Seconds) * time.Second)

	return currentCode, expiresAt, nil
}

// verifyTOTP validates a TOTP code against the expected value for a given email.
// This function checks if the provided code matches the current valid TOTP
// for the specified email address.
//
// Parameters:
//   - email: The user's email address
//   - code: The TOTP code to verify
//   - config: TOTP configuration parameters
//
// Returns:
//   - bool: true if the code is valid, false otherwise
//   - error: Any error that occurred during verification
func verifyTOTP(email, code string, config models.ConfParams) (bool, error) {
	// Derive the same secret that was used for generation
	// This must match exactly for verification to work
	derivedSecret := deriveSecretFromEmailWithArgon2(email, config.AppSecret, config)

	// Create TOTP generator with identical parameters to generation
	totp, err := otp.NewTOTP(otp.HashAlgorithmSHA1, derivedSecret, config.CodeLenght, config.Seconds, 0, 0)
	if err != nil {
		return false, err
	}

	// Get current Unix timestamp for validation
	now := time.Now().Unix()

	// Validate the provided code against the current time window
	// Returns true if the code matches the expected value for this time period
	return totp.Validate(now, code), nil
}

// HandleGenerateTOTP is an HTTP handler that generates and emails a TOTP code to a user.
// This endpoint:
// 1. Validates the email parameter
// 2. Generates a TOTP code
// 3. Sends the code via email
// 4. Returns success response (without exposing the actual code)
//
// HTTP Method: GET
// Parameters: email (query parameter)
// Response: JSON with email and expiration time
func HandleGenerateTOTP(w http.ResponseWriter, r *http.Request, config models.ConfParams) {
	// Set JSON response content type
	w.Header().Set("Content-Type", "application/json")

	// Extract email from query parameters
	email := r.URL.Query().Get("email")
	if email == "" {
		// Return 400 Bad Request if email is missing
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "email parameter is required"})
		return
	}

	// Generate TOTP code for the provided email
	code, expiresAt, err := generateTOTP(email, config)
	if err != nil {
		// Return 500 Internal Server Error if generation fails
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "failed to generate TOTP"})
		return
	}

	// Send the TOTP code via email using HTML template
	// Parameters: template path, subject, code, sender details, SMTP config, recipient, expiry, app name, user name
	OtpMailFromHTMLFile(config.HtmlTemplate, config.Mailsubjectok, code, config.Mailsenderaddress, config.Mailsenderaddress, config.MailUser, config.MailPw, config.Mailhost, config.Mailport, email, expiresAt.Format(time.RFC3339), config.ApplicationName, config.AppUser)

	// Alternative plain text email method (commented out)
	//OtpMail(config.Mailsubjectok, code, config.Mailsenderaddress, config.Mailsenderaddress, config.MailUser, config.MailPw, config.Mailhost, config.Mailport, email, expiresAt.Format(time.RFC3339))

	// Create response object (note: TOTP code is intentionally not included for security)
	response := models.TOTPResponse{
		Email: email,
		//TOTPCode:  code, // Commented out for security - don't expose code in API response
		ExpiresAt: expiresAt.Format(time.RFC3339), // ISO 8601 formatted expiration time
	}

	// Return success response
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// HandleVerifyTOTP is an HTTP handler that verifies a TOTP code submitted by a user.
// This endpoint:
// 1. Parses the JSON request body
// 2. Validates required fields
// 3. Verifies the TOTP code
// 4. Returns validation result
//
// HTTP Method: POST
// Body: JSON with email and totp_code fields
// Response: JSON with validation result
func HandleVerifyTOTP(w http.ResponseWriter, r *http.Request, config models.ConfParams) {
	// Set JSON response content type
	w.Header().Set("Content-Type", "application/json")

	// Parse the JSON request body into a struct
	var request models.TOTPVerifyRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		// Return 400 Bad Request if JSON is malformed
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "invalid request format"})
		return
	}

	// Validate that both required fields are present
	if request.Email == "" || request.TOTPCode == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "email and totp_code are required"})
		return
	}

	// Verify the TOTP code against the expected value
	valid, err := verifyTOTP(request.Email, request.TOTPCode, config)
	if err != nil {
		// Return 500 Internal Server Error if verification process fails
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "failed to verify TOTP"})
		return
	}

	// Determine status string based on validation result
	status := "invalid"
	if valid {
		status = "valid"
	}

	// Create response with validation results
	response := models.TOTPVerifyResponse{
		Valid:  valid,         // Boolean indicating if code is valid
		Email:  request.Email, // Echo back the email that was verified
		Status: status,        // Human-readable status
	}

	// Return success response with validation results
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
