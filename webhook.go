package evonet

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/joeluoqiang/evonetsdk/models"
)

// WebhookEvent represents a generic webhook event.
type WebhookEvent struct {
	// EventCode is the type of webhook event.
	EventCode string `json:"eventCode"`

	// EventType is the category of event.
	EventType string `json:"eventType"`

	// Data contains the event data.
	Data json.RawMessage `json:"data"`

	// Timestamp is when the event occurred.
	Timestamp time.Time `json:"timestamp"`
}

// PaymentWebhook represents a payment webhook notification.
type PaymentWebhook struct {
	// EventCode is the type of webhook event.
	EventCode string `json:"eventCode"`

	// MerchantTransID is the merchant transaction ID.
	MerchantTransID string `json:"merchantTransID"`

	// PaymentID is the Evonet payment ID.
	PaymentID string `json:"paymentID"`

	// Status is the payment status.
	Status models.PaymentStatus `json:"status"`

	// Result contains the result information.
	Result models.Result `json:"result"`

	// Amount is the payment amount.
	Amount models.Amount `json:"amount"`

	// PaymentMethodType is the type of payment method used.
	PaymentMethodType models.PaymentMethodType `json:"paymentMethodType"`

	// Timestamp is when the event occurred.
	Timestamp time.Time `json:"timestamp"`
}

// InteractionWebhook represents an interaction webhook notification.
type InteractionWebhook struct {
	// EventCode is the type of webhook event.
	EventCode string `json:"eventCode"`

	// MerchantOrderID is the merchant order ID.
	MerchantOrderID string `json:"merchantOrderID"`

	// InteractionID is the Evonet interaction ID.
	InteractionID string `json:"interactionID"`

	// Status is the interaction status.
	Status models.InteractionStatus `json:"status"`

	// Result contains the result information.
	Result models.Result `json:"result"`

	// PaymentInfo contains payment information if a payment was made.
	PaymentInfo *PaymentWebhook `json:"paymentInfo,omitempty"`

	// Timestamp is when the event occurred.
	Timestamp time.Time `json:"timestamp"`
}

// WebhookHandler handles incoming webhook notifications.
type WebhookHandler struct{}

// NewWebhookHandler creates a new webhook handler.
func NewWebhookHandler() *WebhookHandler {
	return &WebhookHandler{}
}

// Parse parses a generic webhook event from an HTTP request.
func (h *WebhookHandler) Parse(r *http.Request) (*WebhookEvent, error) {
	var event WebhookEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		return nil, err
	}
	return &event, nil
}

// ParsePayment parses a payment webhook from an HTTP request.
func (h *WebhookHandler) ParsePayment(r *http.Request) (*PaymentWebhook, error) {
	var event PaymentWebhook
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		return nil, err
	}
	return &event, nil
}

// ParseInteraction parses an interaction webhook from an HTTP request.
func (h *WebhookHandler) ParseInteraction(r *http.Request) (*InteractionWebhook, error) {
	var event InteractionWebhook
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		return nil, err
	}
	return &event, nil
}

// ParseData parses the raw data from a webhook event into the provided interface.
func (h *WebhookHandler) ParseData(event *WebhookEvent, v interface{}) error {
	return json.Unmarshal(event.Data, v)
}