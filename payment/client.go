// Package payment provides the Payment API client for Evonet.
package payment

import (
	"context"

	"github.com/joeluoqiang/evonetsdk/internal/httpclient"
	"github.com/joeluoqiang/evonetsdk/models"
)

// Client is the Payment API client.
type Client struct {
	http *httpclient.Client
}

// NewClient creates a new Payment API client.
func NewClient(http *httpclient.Client) *Client {
	return &Client{http: http}
}

// CreateRequest represents a payment creation request.
type CreateRequest struct {
	// MerchantTransID is the unique transaction ID assigned by the merchant.
	MerchantTransID string `json:"merchantTransID"`

	// Amount is the payment amount.
	Amount models.Amount `json:"amount"`

	// PaymentMethod is the payment method to use.
	PaymentMethod models.PaymentMethod `json:"paymentMethod"`

	// CustomerInfo contains customer information.
	CustomerInfo *models.CustomerInfo `json:"customerInfo,omitempty"`

	// WebhookURL is the URL to receive payment result notifications.
	WebhookURL string `json:"webhookUrl,omitempty"`

	// Description is a description of the payment.
	Description string `json:"description,omitempty"`

	// Metadata contains additional data for the payment.
	Metadata map[string]string `json:"metadata,omitempty"`
}

// CreateResponse represents the response from creating a payment.
type CreateResponse struct {
	// Result contains the result of the operation.
	Result models.Result `json:"result"`

	// MerchantTransInfo contains the merchant transaction information.
	MerchantTransInfo models.TransInfo `json:"merchantTransInfo"`

	// PaymentID is the Evonet payment ID.
	PaymentID string `json:"paymentID,omitempty"`

	// Status is the current payment status.
	Status models.PaymentStatus `json:"status"`

	// RedirectURL is the URL to redirect the customer for payment.
	RedirectURL string `json:"redirectUrl,omitempty"`
}

// GetResponse represents the response from getting a payment.
type GetResponse struct {
	// Result contains the result of the operation.
	Result models.Result `json:"result"`

	// MerchantTransInfo contains the merchant transaction information.
	MerchantTransInfo models.TransInfo `json:"merchantTransInfo"`

	// PaymentID is the Evonet payment ID.
	PaymentID string `json:"paymentID"`

	// Status is the current payment status.
	Status models.PaymentStatus `json:"status"`

	// Amount is the payment amount.
	Amount models.Amount `json:"amount"`

	// RefundedAmount is the total refunded amount.
	RefundedAmount *models.Amount `json:"refundedAmount,omitempty"`
}

// CancelResponse represents the response from cancelling a payment.
type CancelResponse struct {
	// Result contains the result of the operation.
	Result models.Result `json:"result"`

	// MerchantTransInfo contains the merchant transaction information.
	MerchantTransInfo models.TransInfo `json:"merchantTransInfo"`

	// Status is the current payment status.
	Status models.PaymentStatus `json:"status"`
}

// CaptureRequest represents a payment capture request.
type CaptureRequest struct {
	// Amount is the amount to capture. If nil, captures the full amount.
	Amount *models.Amount `json:"amount,omitempty"`
}

// CaptureResponse represents the response from capturing a payment.
type CaptureResponse struct {
	// Result contains the result of the operation.
	Result models.Result `json:"result"`

	// MerchantTransInfo contains the merchant transaction information.
	MerchantTransInfo models.TransInfo `json:"merchantTransInfo"`

	// Status is the current payment status.
	Status models.PaymentStatus `json:"status"`
}

// RefundRequest represents a refund request.
type RefundRequest struct {
	// RefundAmount is the amount to refund.
	RefundAmount models.Amount `json:"refundAmount"`

	// Reason is the reason for the refund.
	Reason string `json:"reason,omitempty"`
}

// RefundResponse represents the response from refunding a payment.
type RefundResponse struct {
	// Result contains the result of the operation.
	Result models.Result `json:"result"`

	// MerchantTransInfo contains the merchant transaction information.
	MerchantTransInfo models.TransInfo `json:"merchantTransInfo"`

	// RefundID is the Evonet refund ID.
	RefundID string `json:"refundID,omitempty"`

	// Status is the current payment status.
	Status models.PaymentStatus `json:"status"`
}

// Create creates a new payment.
func (c *Client) Create(ctx context.Context, req *CreateRequest) (*CreateResponse, error) {
	var resp CreateResponse
	err := c.http.Post(ctx, "/payment", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a payment by merchant transaction ID.
func (c *Client) Get(ctx context.Context, merchantTransID string) (*GetResponse, error) {
	var resp GetResponse
	err := c.http.Get(ctx, "/payment/"+merchantTransID, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// Cancel cancels a payment.
func (c *Client) Cancel(ctx context.Context, merchantTransID string) (*CancelResponse, error) {
	var resp CancelResponse
	err := c.http.Post(ctx, "/payment/"+merchantTransID+"/cancel", nil, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// Capture captures a payment.
func (c *Client) Capture(ctx context.Context, merchantTransID string, req *CaptureRequest) (*CaptureResponse, error) {
	var resp CaptureResponse
	err := c.http.Post(ctx, "/payment/"+merchantTransID+"/capture", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// Refund refunds a payment.
func (c *Client) Refund(ctx context.Context, merchantTransID string, req *RefundRequest) (*RefundResponse, error) {
	var resp RefundResponse
	err := c.http.Post(ctx, "/payment/"+merchantTransID+"/refund", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}