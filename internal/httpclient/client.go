// Package httpclient provides an internal HTTP client for the Evonet SDK.
package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client wraps an HTTP client with Evonet-specific configuration.
type Client struct {
	keyID         string
	authorization string
	baseURL       string
	httpClient    *http.Client
}

// New creates a new HTTP client.
func New(keyID, authorization, baseURL string, hc *http.Client) *Client {
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	return &Client{
		keyID:         keyID,
		authorization: authorization,
		baseURL:       baseURL,
		httpClient:    hc,
	}
}

// Do sends an HTTP request and parses the response.
func (c *Client) Do(ctx context.Context, method, path string, reqBody, respBody interface{}) error {
	var body io.Reader
	if reqBody != nil {
		b, err := json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("failed to marshal request: %w", err)
		}
		body = bytes.NewReader(b)
	}

	url := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("KeyID", c.keyID)
	req.Header.Set("Authorization", c.authorization)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return parseAPIError(resp.StatusCode, respBytes)
	}

	if respBody != nil {
		if err := json.Unmarshal(respBytes, respBody); err != nil {
			return fmt.Errorf("failed to parse response: %w", err)
		}
	}
	return nil
}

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
		return fmt.Errorf("evonet: UNKNOWN - %s (HTTP %d)", string(body), statusCode)
	}

	return fmt.Errorf("evonet: %s - %s (HTTP %d)", errResp.Result.Code, errResp.Result.Message, statusCode)
}

// Get sends a GET request.
func (c *Client) Get(ctx context.Context, path string, resp interface{}) error {
	return c.Do(ctx, http.MethodGet, path, nil, resp)
}

// Post sends a POST request.
func (c *Client) Post(ctx context.Context, path string, req, resp interface{}) error {
	return c.Do(ctx, http.MethodPost, path, req, resp)
}