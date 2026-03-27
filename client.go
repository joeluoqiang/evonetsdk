package evonet

import (
	"errors"
	"net/http"

	"github.com/joeluoqiang/evonetsdk/event"
	"github.com/joeluoqiang/evonetsdk/interaction"
	"github.com/joeluoqiang/evonetsdk/internal/httpclient"
	"github.com/joeluoqiang/evonetsdk/payment"
)

// Client is the main Evonet API client.
type Client struct {
	config *Config
	http   *httpclient.Client

	// Payment provides access to the Payment API.
	Payment *payment.Client

	// Interaction provides access to the Interaction API.
	Interaction *interaction.Client

	// Event provides access to the Event API.
	Event *event.Client
}

// NewClient creates a new Evonet API client.
func NewClient(opts ...Option) (*Client, error) {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(cfg)
	}

	if cfg.KeyID == "" {
		return nil, errors.New("evonet: KeyID is required")
	}
	if cfg.Authorization == "" {
		return nil, errors.New("evonet: Authorization is required")
	}

	// Create HTTP client with custom timeout
	var hc *http.Client
	if cfg.HTTPClient != nil {
		hc = cfg.HTTPClient
	} else {
		hc = &http.Client{
			Timeout: cfg.Timeout,
		}
	}

	http := httpclient.New(cfg.KeyID, cfg.Authorization, cfg.BaseURL, hc)

	return &Client{
		config:      cfg,
		http:        http,
		Payment:     payment.NewClient(http),
		Interaction: interaction.NewClient(http),
		Event:       event.NewClient(http),
	}, nil
}

// SetBaseURL changes the base URL for the client.
// This is useful for testing or using custom endpoints.
func (c *Client) SetBaseURL(url string) {
	c.config.BaseURL = url
	c.http = httpclient.New(c.config.KeyID, c.config.Authorization, url, nil)
	c.Payment = payment.NewClient(c.http)
	c.Interaction = interaction.NewClient(c.http)
	c.Event = event.NewClient(c.http)
}