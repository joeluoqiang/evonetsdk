package evonet

import (
	"encoding/json"
	"fmt"
)

// APIError represents an error returned by the Evonet API.
type APIError struct {
	// Code is the error code returned by the API.
	Code string `json:"code"`

	// Message is the human-readable error message.
	Message string `json:"message"`

	// HTTPStatus is the HTTP status code of the response.
	HTTPStatus int `json:"-"`
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.HTTPStatus > 0 {
		return fmt.Sprintf("evonet: %s - %s (HTTP %d)", e.Code, e.Message, e.HTTPStatus)
	}
	return fmt.Sprintf("evonet: %s - %s", e.Code, e.Message)
}

// Common API errors.
var (
	// ErrInvalidAPIKey is returned when the KeyID or Authorization is invalid.
	ErrInvalidAPIKey = &APIError{Code: "AUTH001", Message: "invalid KeyID or Authorization"}

	// ErrRateLimit is returned when the rate limit is exceeded.
	ErrRateLimit = &APIError{Code: "RATE001", Message: "rate limit exceeded"}

	// ErrInvalidRequest is returned when the request parameters are invalid.
	ErrInvalidRequest = &APIError{Code: "VALID001", Message: "invalid request parameters"}

	// ErrPaymentNotFound is returned when a payment is not found.
	ErrPaymentNotFound = &APIError{Code: "PAY001", Message: "payment not found"}

	// ErrInteractionNotFound is returned when an interaction is not found.
	ErrInteractionNotFound = &APIError{Code: "INT001", Message: "interaction not found"}
)

// errorResponse represents the error response structure from the API.
type errorResponse struct {
	Result struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"result"`
}

// parseAPIError parses an error response from the API.
func parseAPIError(statusCode int, body []byte) error {
	var errResp errorResponse
	if err := json.Unmarshal(body, &errResp); err != nil {
		return &APIError{
			Code:       "UNKNOWN",
			Message:    string(body),
			HTTPStatus: statusCode,
		}
	}

	return &APIError{
		Code:       errResp.Result.Code,
		Message:    errResp.Result.Message,
		HTTPStatus: statusCode,
	}
}