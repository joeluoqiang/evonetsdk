// Package evonet provides a Go SDK for the Evonet Payment API.
//
// Evonet is a cross-border payment service that supports multiple payment methods
// across Asia, including cards, Alipay, WeChat Pay, LINE Pay, and more.
//
// # Getting Started
//
// Create a client with your API credentials:
//
//	client, err := evonet.NewClient(
//	    evonet.WithKeyID("your-key-id"),
//	    evonet.WithAuthorization("your-authorization"),
//	    evonet.WithProduction(), // or evonet.WithSandbox()
//	)
//
// # Integration Methods
//
// Evonet supports three integration methods:
//   - Drop-in: An embedded, customizable UI for accepting payments
//   - LinkPay: Payment links for email/SMS payment requests
//   - Direct API: Full control over the payment flow
//
// # API Endpoints
//
// The SDK provides access to three main API groups:
//   - Payment API: Create, query, cancel, capture, and refund payments
//   - Interaction API: Create and query payment interactions
//   - Event API: Create and query events
//
// # Webhooks
//
// Use the WebhookHandler to parse and validate incoming webhook notifications.
package evonet