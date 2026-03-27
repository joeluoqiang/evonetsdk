// Package models contains common types used across the Evonet API.
package models

import (
	"encoding/json"
	"time"
)

// Amount represents a monetary amount with currency.
type Amount struct {
	// Currency is the three-letter ISO 4217 currency code (e.g., "JPY", "CNY", "USD").
	Currency string `json:"currency"`

	// Value is the amount in major units (e.g., 123.45).
	Value float64 `json:"value"`
}

// Result represents the result of an API operation.
type Result struct {
	// Code is the result code.
	Code string `json:"code"`

	// Message is the human-readable result message.
	Message string `json:"message"`
}

// OrderInfo contains merchant order information.
type OrderInfo struct {
	// MerchantOrderID is the unique order ID assigned by the merchant.
	MerchantOrderID string `json:"merchantOrderID"`

	// MerchantOrderTime is the time when the order was created.
	MerchantOrderTime time.Time `json:"merchantOrderTime"`

	// MerchantOrderReference is an optional reference for the order.
	MerchantOrderReference string `json:"merchantOrderReference,omitempty"`

	// OrderAmount is the total amount of the order.
	OrderAmount Amount `json:"orderAmount"`
}

// TransInfo contains merchant transaction information.
type TransInfo struct {
	// MerchantTransID is the unique transaction ID assigned by the merchant.
	MerchantTransID string `json:"merchantTransID"`

	// MerchantTransTime is the time when the transaction was created.
	MerchantTransTime time.Time `json:"merchantTransTime"`

	// Amount is the transaction amount.
	Amount Amount `json:"amount"`
}

// Address represents a postal address.
type Address struct {
	// Country is the country code in ISO-3166-1 alpha-3 format (e.g., "JPN", "CHN").
	Country string `json:"country,omitempty"`

	// State is the state or province.
	State string `json:"state,omitempty"`

	// City is the city name.
	City string `json:"city,omitempty"`

	// Street is the first line of the street address.
	Street string `json:"street,omitempty"`

	// Street2 is the second line of the street address.
	Street2 string `json:"street2,omitempty"`

	// PostalCode is the postal or ZIP code.
	PostalCode string `json:"postalCode,omitempty"`
}

// CustomerInfo contains customer information.
type CustomerInfo struct {
	// Name is the customer's full name.
	Name string `json:"name,omitempty"`

	// Email is the customer's email address.
	Email string `json:"email,omitempty"`

	// Phone is the customer's phone number.
	Phone string `json:"phone,omitempty"`

	// PhoneCountry is the country code for the phone number.
	PhoneCountry string `json:"phoneCountry,omitempty"`

	// BillingAddress is the customer's billing address.
	BillingAddress *Address `json:"billingAddress,omitempty"`

	// ShippingAddress is the customer's shipping address.
	ShippingAddress *Address `json:"shippingAddress,omitempty"`
}

// CardInfo contains credit card information.
type CardInfo struct {
	// Number is the card number (PAN).
	Number string `json:"number"`

	// ExpMonth is the expiration month (MM).
	ExpMonth string `json:"expMonth"`

	// ExpYear is the expiration year (YYYY).
	ExpYear string `json:"expYear"`

	// CVV is the card verification value.
	CVV string `json:"cvv,omitempty"`

	// HolderName is the cardholder's name.
	HolderName string `json:"holderName,omitempty"`
}

// PaymentMethod represents a payment method.
type PaymentMethod struct {
	// Type is the payment method type.
	Type PaymentMethodType `json:"type"`

	// Card contains card details for card payments.
	Card *CardInfo `json:"card,omitempty"`

	// Additional fields for other payment methods can be added here.
	// For example: Alipay, WeChat Pay, LINE Pay, etc.
}

// MarshalJSON implements custom JSON marshaling for PaymentMethod.
func (pm *PaymentMethod) MarshalJSON() ([]byte, error) {
	type Alias PaymentMethod
	return json.Marshal(struct {
		*Alias
	}{
		Alias: (*Alias)(pm),
	})
}