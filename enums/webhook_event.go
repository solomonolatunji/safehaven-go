package enums

// WebhookEventType is the normalized kind of an incoming SafeHaven webhook event.
type WebhookEventType string

const (
	// WebhookAccountCredit represents an inbound credit to an account or sub-account.
	WebhookAccountCredit WebhookEventType = "account.credit"
	// WebhookAccountDebit represents a debit from an account or sub-account.
	WebhookAccountDebit WebhookEventType = "account.debit"
	// WebhookOutwardTransfer represents an outward NIP/intra-bank transfer update.
	WebhookOutwardTransfer WebhookEventType = "outward.transfer"
	// WebhookVirtualAccountTransfer represents an incoming payment to a dynamic virtual account.
	WebhookVirtualAccountTransfer WebhookEventType = "virtualAccount.transfer"
	// WebhookUnknown represents an unrecognized webhook payload shape.
	WebhookUnknown WebhookEventType = "unknown"
)
