// Package models contains common types used across the Evonet API.
package models

// PaymentStatus represents the status of a payment.
type PaymentStatus string

const (
	// PaymentStatusCreated indicates the payment has been created.
	PaymentStatusCreated PaymentStatus = "created"

	// PaymentStatusPending indicates the payment is pending.
	PaymentStatusPending PaymentStatus = "pending"

	// PaymentStatusSuccess indicates the payment was successful.
	PaymentStatusSuccess PaymentStatus = "success"

	// PaymentStatusFailed indicates the payment failed.
	PaymentStatusFailed PaymentStatus = "failed"

	// PaymentStatusCancelled indicates the payment was cancelled.
	PaymentStatusCancelled PaymentStatus = "cancelled"

	// PaymentStatusRefunded indicates the payment was refunded.
	PaymentStatusRefunded PaymentStatus = "refunded"

	// PaymentStatusPartiallyRefunded indicates the payment was partially refunded.
	PaymentStatusPartiallyRefunded PaymentStatus = "partially_refunded"
)

// PaymentMethodType represents the type of payment method.
type PaymentMethodType string

const (
	// PaymentMethodCard is for credit/debit card payments.
	PaymentMethodCard PaymentMethodType = "card"

	// PaymentMethodAlipay is for Alipay payments.
	PaymentMethodAlipay PaymentMethodType = "alipay"

	// PaymentMethodWeChatPay is for WeChat Pay payments.
	PaymentMethodWeChatPay PaymentMethodType = "wechatpay"

	// PaymentMethodLinePay is for LINE Pay payments.
	PaymentMethodLinePay PaymentMethodType = "linepay"

	// PaymentMethodGrabPay is for GrabPay payments.
	PaymentMethodGrabPay PaymentMethodType = "grabpay"

	// PaymentMethodPayPay is for PayPay payments.
	PaymentMethodPayPay PaymentMethodType = "paypay"

	// PaymentMethodMerpay is for Merpay payments.
	PaymentMethodMerpay PaymentMethodType = "merpay"

	// PaymentMethodRakutenPay is for Rakuten Pay payments.
	PaymentMethodRakutenPay PaymentMethodType = "rakutenpay"

	// PaymentMethodAuPay is for au Pay payments.
	PaymentMethodAuPay PaymentMethodType = "aupay"

	// PaymentMethodDBarai is for d Barai payments.
	PaymentMethodDBarai PaymentMethodType = "dbarai"

	// PaymentMethodKonbini is for convenience store payments.
	PaymentMethodKonbini PaymentMethodType = "konbini"

	// PaymentMethodBankTransfer is for bank transfer payments.
	PaymentMethodBankTransfer PaymentMethodType = "banktransfer"
)

// Currency represents an ISO 4217 currency code.
type Currency string

const (
	// CurrencyJPY is Japanese Yen.
	CurrencyJPY Currency = "JPY"

	// CurrencyCNY is Chinese Yuan.
	CurrencyCNY Currency = "CNY"

	// CurrencyHKD is Hong Kong Dollar.
	CurrencyHKD Currency = "HKD"

	// CurrencyUSD is US Dollar.
	CurrencyUSD Currency = "USD"

	// CurrencySGD is Singapore Dollar.
	CurrencySGD Currency = "SGD"

	// CurrencyKRW is South Korean Won.
	CurrencyKRW Currency = "KRW"

	// CurrencyTWD is New Taiwan Dollar.
	CurrencyTWD Currency = "TWD"

	// CurrencyTHB is Thai Baht.
	CurrencyTHB Currency = "THB"

	// CurrencyMYR is Malaysian Ringgit.
	CurrencyMYR Currency = "MYR"

	// CurrencyPHP is Philippine Peso.
	CurrencyPHP Currency = "PHP"

	// CurrencyIDR is Indonesian Rupiah.
	CurrencyIDR Currency = "IDR"

	// CurrencyVND is Vietnamese Dong.
	CurrencyVND Currency = "VND"
)

// InteractionStatus represents the status of an interaction.
type InteractionStatus string

const (
	// InteractionStatusPending indicates the interaction is pending.
	InteractionStatusPending InteractionStatus = "pending"

	// InteractionStatusProcessing indicates the interaction is being processed.
	InteractionStatusProcessing InteractionStatus = "processing"

	// InteractionStatusSuccess indicates the interaction was successful.
	InteractionStatusSuccess InteractionStatus = "success"

	// InteractionStatusFailed indicates the interaction failed.
	InteractionStatusFailed InteractionStatus = "failed"

	// InteractionStatusExpired indicates the interaction has expired.
	InteractionStatusExpired InteractionStatus = "expired"

	// InteractionStatusCancelled indicates the interaction was cancelled.
	InteractionStatusCancelled InteractionStatus = "cancelled"
)