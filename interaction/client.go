// Package interaction provides the Interaction API client for Evonet.
package interaction

import (
	"context"

	"github.com/joeluoqiang/evonetsdk/internal/httpclient"
	"github.com/joeluoqiang/evonetsdk/models"
)

// Client is the Interaction API client.
type Client struct {
	http *httpclient.Client
}

// NewClient creates a new Interaction API client.
func NewClient(http *httpclient.Client) *Client {
	return &Client{http: http}
}

// CreateRequest represents an interaction creation request.
type CreateRequest struct {
	// MerchantOrderID is the unique order ID assigned by the merchant.
	MerchantOrderID string `json:"merchantOrderID"`

	// OrderInfo contains the order information.
	OrderInfo models.OrderInfo `json:"orderInfo"`

	// PaymentMethod specifies the payment method configuration.
	PaymentMethod *PaymentMethodConfig `json:"paymentMethod,omitempty"`

	// WebhookURL is the URL to receive payment result notifications.
	WebhookURL string `json:"webhookUrl,omitempty"`

	// ValidTime is the validity time of the interaction in minutes (5-43200).
	// Default is 60 minutes if not specified.
	ValidTime int `json:"validTime,omitempty"`

	// CustomerInfo contains customer information.
	CustomerInfo *models.CustomerInfo `json:"customerInfo,omitempty"`

	// CollectCustomerInfo indicates whether to collect customer info on the Drop-in page.
	CollectCustomerInfo *CollectCustomerInfo `json:"collectCustomerInfo,omitempty"`

	// Metadata contains additional data for the interaction.
	Metadata map[string]string `json:"metadata,omitempty"`
}

// PaymentMethodConfig specifies payment method configuration for an interaction.
type PaymentMethodConfig struct {
	// EnabledPaymentMethods is a list of enabled payment method types.
	EnabledPaymentMethods []models.PaymentMethodType `json:"enabledPaymentMethods,omitempty"`

	// DefaultPaymentMethod is the default payment method type.
	DefaultPaymentMethod models.PaymentMethodType `json:"defaultPaymentMethod,omitempty"`
}

// CollectCustomerInfo specifies which customer information to collect.
type CollectCustomerInfo struct {
	// Name indicates whether to collect the customer's name.
	Name bool `json:"name,omitempty"`

	// Email indicates whether to collect the customer's email.
	Email bool `json:"email,omitempty"`

	// Phone indicates whether to collect the customer's phone number.
	Phone bool `json:"phone,omitempty"`

	// BillingAddress indicates whether to collect the billing address.
	BillingAddress bool `json:"billingAddress,omitempty"`

	// ShippingAddress indicates whether to collect the shipping address.
	ShippingAddress bool `json:"shippingAddress,omitempty"`
}

// CreateResponse represents the response from creating an interaction.
type CreateResponse struct {
	// Result contains the result of the operation.
	Result models.Result `json:"result"`

	// MerchantOrderInfo contains the merchant order information.
	MerchantOrderInfo models.OrderInfo `json:"merchantOrderInfo"`

	// InteractionID is the Evonet interaction ID.
	InteractionID string `json:"interactionID,omitempty"`

	// DropinURL is the URL for the Drop-in payment page.
	DropinURL string `json:"dropinUrl,omitempty"`

	// LinkPayURL is the URL for the LinkPay payment page.
	LinkPayURL string `json:"linkpayUrl,omitempty"`

	// QRCodeURL is the URL for the QR code image.
	QRCodeURL string `json:"qrcodeUrl,omitempty"`

	// Status is the current interaction status.
	Status models.InteractionStatus `json:"status"`
}

// GetResponse represents the response from getting an interaction.
type GetResponse struct {
	// Result contains the result of the operation.
	Result models.Result `json:"result"`

	// MerchantOrderInfo contains the merchant order information.
	MerchantOrderInfo models.OrderInfo `json:"merchantOrderInfo"`

	// InteractionID is the Evonet interaction ID.
	InteractionID string `json:"interactionID"`

	// Status is the current interaction status.
	Status models.InteractionStatus `json:"status"`

	// PaymentInfo contains payment information if a payment was made.
	PaymentInfo *PaymentInfo `json:"paymentInfo,omitempty"`
}

// PaymentInfo contains payment information from an interaction.
type PaymentInfo struct {
	// MerchantTransID is the merchant transaction ID.
	MerchantTransID string `json:"merchantTransID"`

	// PaymentID is the Evonet payment ID.
	PaymentID string `json:"paymentID"`

	// Status is the payment status.
	Status models.PaymentStatus `json:"status"`

	// PaymentMethodType is the type of payment method used.
	PaymentMethodType models.PaymentMethodType `json:"paymentMethodType"`
}

// Create creates a new interaction.
func (c *Client) Create(ctx context.Context, req *CreateRequest) (*CreateResponse, error) {
	var resp CreateResponse
	err := c.http.Post(ctx, "/interaction", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves an interaction by merchant order ID.
func (c *Client) Get(ctx context.Context, merchantOrderID string) (*GetResponse, error) {
	var resp GetResponse
	err := c.http.Get(ctx, "/interaction/"+merchantOrderID, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}