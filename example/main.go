// Example application demonstrating the Evonet Go SDK.
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	evonet "github.com/joeluoqiang/evonetsdk"
	"github.com/joeluoqiang/evonetsdk/interaction"
	"github.com/joeluoqiang/evonetsdk/models"
	"github.com/joeluoqiang/evonetsdk/payment"
)

func main() {
	// Initialize the client with your API credentials
	client, err := evonet.NewClient(
		evonet.WithKeyID("your-key-id"),
		evonet.WithAuthorization("your-authorization"),
		evonet.WithSandbox(), // Use evonet.WithProduction() for production
	)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	ctx := context.Background()

	// Example 1: Create an Interaction (for Drop-in or LinkPay)
	createInteractionExample(ctx, client)

	// Example 2: Create a Payment (Direct API)
	createPaymentExample(ctx, client)

	// Example 3: Query a payment
	getPaymentExample(ctx, client, "your-merchant-trans-id")

	// Example 4: Refund a payment
	refundPaymentExample(ctx, client, "your-merchant-trans-id")
}

func createInteractionExample(ctx context.Context, client *evonet.Client) {
	orderTime := time.Now()

	resp, err := client.Interaction.Create(ctx, &interaction.CreateRequest{
		MerchantOrderID: "order-" + orderTime.Format("20060102150405"),
		OrderInfo: models.OrderInfo{
			MerchantOrderID:   "order-" + orderTime.Format("20060102150405"),
			MerchantOrderTime: orderTime,
			OrderAmount: models.Amount{
				Currency: string(models.CurrencyJPY),
				Value:    1000.00,
			},
		},
		PaymentMethod: &interaction.PaymentMethodConfig{
			EnabledPaymentMethods: []models.PaymentMethodType{
				models.PaymentMethodCard,
				models.PaymentMethodAlipay,
				models.PaymentMethodWeChatPay,
			},
		},
		ValidTime:  60, // 60 minutes
		WebhookURL: "https://your-server.com/webhook",
	})
	if err != nil {
		log.Printf("Failed to create interaction: %v", err)
		return
	}

	fmt.Printf("Interaction created:\n")
	fmt.Printf("  Interaction ID: %s\n", resp.InteractionID)
	fmt.Printf("  Drop-in URL: %s\n", resp.DropinURL)
	fmt.Printf("  Status: %s\n", resp.Status)
}

func createPaymentExample(ctx context.Context, client *evonet.Client) {
	transTime := time.Now()

	resp, err := client.Payment.Create(ctx, &payment.CreateRequest{
		MerchantTransID: "trans-" + transTime.Format("20060102150405"),
		Amount: models.Amount{
			Currency: string(models.CurrencyJPY),
			Value:    1000.00,
		},
		PaymentMethod: models.PaymentMethod{
			Type: models.PaymentMethodCard,
			Card: &models.CardInfo{
				Number:     "4111111111111111",
				ExpMonth:   "12",
				ExpYear:    "2025",
				CVV:        "123",
				HolderName: "Test User",
			},
		},
		WebhookURL: "https://your-server.com/webhook",
	})
	if err != nil {
		log.Printf("Failed to create payment: %v", err)
		return
	}

	fmt.Printf("Payment created:\n")
	fmt.Printf("  Payment ID: %s\n", resp.PaymentID)
	fmt.Printf("  Merchant Trans ID: %s\n", resp.MerchantTransInfo.MerchantTransID)
	fmt.Printf("  Status: %s\n", resp.Status)

	// For redirect-based payment methods
	if resp.RedirectURL != "" {
		fmt.Printf("  Redirect URL: %s\n", resp.RedirectURL)
	}
}

func getPaymentExample(ctx context.Context, client *evonet.Client, merchantTransID string) {
	resp, err := client.Payment.Get(ctx, merchantTransID)
	if err != nil {
		log.Printf("Failed to get payment: %v", err)
		return
	}

	fmt.Printf("Payment status:\n")
	fmt.Printf("  Payment ID: %s\n", resp.PaymentID)
	fmt.Printf("  Status: %s\n", resp.Status)
	fmt.Printf("  Amount: %.2f %s\n", resp.Amount.Value, resp.Amount.Currency)

	if resp.RefundedAmount != nil {
		fmt.Printf("  Refunded: %.2f %s\n", resp.RefundedAmount.Value, resp.RefundedAmount.Currency)
	}
}

func refundPaymentExample(ctx context.Context, client *evonet.Client, merchantTransID string) {
	// Partial refund
	resp, err := client.Payment.Refund(ctx, merchantTransID, &payment.RefundRequest{
		RefundAmount: models.Amount{
			Currency: string(models.CurrencyJPY),
			Value:    500.00, // Refund half
		},
		Reason: "Customer request",
	})
	if err != nil {
		log.Printf("Failed to refund payment: %v", err)
		return
	}

	fmt.Printf("Refund processed:\n")
	fmt.Printf("  Refund ID: %s\n", resp.RefundID)
	fmt.Printf("  Status: %s\n", resp.Status)
}