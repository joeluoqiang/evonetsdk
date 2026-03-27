// Package event provides the Event API client for Evonet.
package event

import (
	"context"

	"github.com/joeluoqiang/evonetsdk/internal/httpclient"
	"github.com/joeluoqiang/evonetsdk/models"
)

// Client is the Event API client.
type Client struct {
	http *httpclient.Client
}

// NewClient creates a new Event API client.
func NewClient(http *httpclient.Client) *Client {
	return &Client{http: http}
}

// EventType represents the type of event.
type EventType string

const (
	// EventTypePayment is for payment events.
	EventTypePayment EventType = "payment"

	// EventTypeInteraction is for interaction events.
	EventTypeInteraction EventType = "interaction"

	// EventTypeRefund is for refund events.
	EventTypeRefund EventType = "refund"
)

// CreateRequest represents an event creation request.
type CreateRequest struct {
	// EventCode is the type of event (e.g., "LinkPay", "Drop-in").
	EventCode string `json:"eventCode"`

	// EVOEventID is the Evonet event ID to trigger notification for.
	EVOEventID string `json:"evoEventID,omitempty"`

	// MerchantOrderID is the merchant order ID for interaction events.
	MerchantOrderID string `json:"merchantOrderID,omitempty"`

	// MerchantTransID is the merchant transaction ID for payment events.
	MerchantTransID string `json:"merchantTransID,omitempty"`
}

// CreateResponse represents the response from creating an event.
type CreateResponse struct {
	// Result contains the result of the operation.
	Result models.Result `json:"result"`

	// EVOEventID is the Evonet event ID.
	EVOEventID string `json:"evoEventID,omitempty"`
}

// GetResponse represents the response from getting an event.
type GetResponse struct {
	// Result contains the result of the operation.
	Result models.Result `json:"result"`

	// EVOEventID is the Evonet event ID.
	EVOEventID string `json:"evoEventID"`

	// EventCode is the type of event.
	EventCode string `json:"eventCode"`

	// EventTime is when the event occurred.
	EventTime string `json:"eventTime"`

	// EventType is the category of event.
	EventType EventType `json:"eventType"`

	// Status is the event status.
	Status string `json:"status"`
}

// Create creates a new event (triggers a notification).
func (c *Client) Create(ctx context.Context, req *CreateRequest) (*CreateResponse, error) {
	var resp CreateResponse
	err := c.http.Post(ctx, "/event", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves an event by Evonet event ID.
func (c *Client) Get(ctx context.Context, evoEventID string) (*GetResponse, error) {
	var resp GetResponse
	err := c.http.Get(ctx, "/event/"+evoEventID, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// Trigger triggers an event notification for the given event ID.
func (c *Client) Trigger(ctx context.Context, evoEventID string) (*CreateResponse, error) {
	var resp CreateResponse
	err := c.http.Post(ctx, "/event/"+evoEventID, nil, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}