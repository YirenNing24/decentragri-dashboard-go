package http

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
)

// Logger defines the interface for logging
type Logger interface {
	Debugf(format string, args ...any)
	Errorf(format string, args ...any)
}

// DefaultLogger is a simple logger that prints to console
type DefaultLogger struct{}

func (l *DefaultLogger) Debugf(format string, args ...any) {
	fmt.Printf("[%s] DEBUG: %s\n", time.Now().Format(time.RFC3339), fmt.Sprintf(format, args...))
}

func (l *DefaultLogger) Errorf(format string, args ...any) {
	fmt.Printf("[%s] ERROR: %s\n", time.Now().Format(time.RFC3339), fmt.Sprintf(format, args...))
}

var logger Logger = &DefaultLogger{}

// SetLogger sets a custom logger
func SetLogger(l Logger) {
	logger = l
}

const HostIp string = "localhost:9085"
const Host string = "http://" + HostIp

// SendPostRequest sends a POST request using Fiber's Agent with JSON payload and optional JWT token
// If target is not nil, the response will be unmarshaled into it
// Returns the HTTP status code, response body, and any error that occurred
func SendPostRequest(url string, payload any, target any) (int, []byte, error) {
	// Log request
	logger.Debugf("Sending POST request to: %s", url)
	logger.Debugf("Request payload: %+v", payload)

	// Marshal the payload to JSON
	jsonData, err := json.Marshal(payload)
	if err != nil {
		logger.Errorf("Failed to marshal payload: %v", err)
		return 0, nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	start := time.Now()

	// Create Fiber Agent and build request
	agent := fiber.Post(url).
		Set("Content-Type", "application/json").
		Body(jsonData)

	jwtToken := addJWTTokenHeaders()
	if jwtToken != "" {
		agent = agent.Set("Authorization", "Bearer "+jwtToken)
	}

	// Send request
	status, body, errs := agent.Bytes()
	duration := time.Since(start)

	// Log response
	logger.Debugf("Request completed in %v", duration)
	logger.Debugf("Response status: %d", status)

	if len(errs) > 0 {
		logger.Errorf("Request failed: %v", errs[0])
		return status, nil, fmt.Errorf("request failed: %w", errs[0])
	}

	logger.Debugf("Response body: %s", string(body))

	// If target is provided, unmarshal into it
	if target != nil {
		if err := json.Unmarshal(body, target); err != nil {
			logger.Errorf("Failed to unmarshal response: %v", err)
			return status, nil, fmt.Errorf("failed to parse response: %w", err)
		}
	}

	return status, body, nil
}

// SendGetRequest sends a GET request using Fiber's Agent
// If target is not nil, the response will be unmarshaled into it
func SendGetRequest(url string, target any) ([]byte, error) {
	// Log request
	logger.Debugf("Sending GET request to: %s", url)
	start := time.Now()

	// Create Fiber Agent and build GET request
	agent := fiber.Get(url).
		Set("Content-Type", "application/json")

	jwtToken := addJWTTokenHeaders()
	if jwtToken != "" {
		agent = agent.Set("Authorization", "Bearer "+jwtToken)
	}

	// Send request
	status, body, errs := agent.Bytes()
	duration := time.Since(start)

	// Log response
	logger.Debugf("Request completed in %v", duration)
	logger.Debugf("Response status: %d", status)

	if len(errs) > 0 {
		logger.Errorf("Request failed: %v", errs[0])
		return nil, fmt.Errorf("request failed: %w", errs[0])
	}

	logger.Debugf("Response body: %s", string(body))

	// If target is provided, unmarshal into it
	if target != nil {
		if err := json.Unmarshal(body, target); err != nil {
			logger.Errorf("Failed to unmarshal response: %v", err)
			return nil, fmt.Errorf("failed to parse response: %w", err)
		}
	}

	return body, nil
}

func addJWTTokenHeaders() string {
	return AccessToken
}



