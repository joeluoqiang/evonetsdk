package evonet

import (
	"net/http"
	"time"
)

// Config holds the client configuration.
type Config struct {
	// KeyID is the API key identifier provided by Evonet.
	KeyID string

	// Authorization is the authorization token provided by Evonet.
	Authorization string

	// BaseURL is the API base URL.
	// Default: https://sandbox.evonetonline.com
	BaseURL string

	// Timeout is the HTTP request timeout.
	// Default: 30 seconds
	Timeout time.Duration

	// HTTPClient is an optional custom HTTP client.
	// If nil, a default client with the configured timeout is used.
	HTTPClient *http.Client
}

// defaultConfig returns a Config with default values.
func defaultConfig() *Config {
	return &Config{
		BaseURL: "https://sandbox.evonetonline.com",
		Timeout: 30 * time.Second,
	}
}

// Option is a function that modifies the Config.
type Option func(*Config)

// WithKeyID sets the API key ID.
func WithKeyID(keyID string) Option {
	return func(c *Config) { c.KeyID = keyID }
}

// WithAuthorization sets the authorization token.
func WithAuthorization(auth string) Option {
	return func(c *Config) { c.Authorization = auth }
}

// WithSandbox configures the client to use the sandbox environment.
func WithSandbox() Option {
	return func(c *Config) { c.BaseURL = "https://sandbox.evonetonline.com" }
}

// WithProduction configures the client to use the production environment.
func WithProduction() Option {
	return func(c *Config) { c.BaseURL = "https://api.evonetonline.com" }
}

// WithBaseURL sets a custom base URL.
func WithBaseURL(url string) Option {
	return func(c *Config) { c.BaseURL = url }
}

// WithTimeout sets the HTTP request timeout.
func WithTimeout(d time.Duration) Option {
	return func(c *Config) { c.Timeout = d }
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(client *http.Client) Option {
	return func(c *Config) { c.HTTPClient = client }
}