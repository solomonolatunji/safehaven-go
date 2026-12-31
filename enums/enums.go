// Package enums defines strongly typed constants for SafeHaven MFB API values.
package enums

// Environment identifies the target SafeHaven API environment.
type Environment string

const (
	// EnvironmentSandbox targets SafeHaven's sandbox API (https://api.sandbox.safehavenmfb.com).
	EnvironmentSandbox Environment = "sandbox"
	// EnvironmentProduction targets SafeHaven's live API (https://api.safehavenmfb.com).
	EnvironmentProduction Environment = "production"
)

// ResponseCode represents a SafeHaven / NIBSS response code returned inside API envelopes.
type ResponseCode string

const (
	// ResponseApproved ("00") indicates the operation completed successfully.
	ResponseApproved ResponseCode = "00"
	// ResponseRecordNotFound ("25") indicates the requested record could not be located.
	ResponseRecordNotFound ResponseCode = "25"
	// ResponseProcessing ("30") indicates the transaction is still being processed asynchronously.
	ResponseProcessing ResponseCode = "30"
	// ResponseInsufficientFunds ("51") indicates insufficient balance in the debit account.
	ResponseInsufficientFunds ResponseCode = "51"
	// ResponseTransferLimitExceeded ("61") indicates a transfer or account limit was exceeded.
	ResponseTransferLimitExceeded ResponseCode = "61"
	// ResponseBeneficiaryBankUnavailable ("91") indicates the destination bank is unavailable.
	ResponseBeneficiaryBankUnavailable ResponseCode = "91"
	// ResponseSystemMalfunction ("96") indicates an upstream system malfunction.
	ResponseSystemMalfunction ResponseCode = "96"
	// ResponseTimeout ("97") indicates a timeout waiting for the destination institution.
	ResponseTimeout ResponseCode = "97"
	// ResponseFailed ("99") indicates a generic failed transaction.
	ResponseFailed ResponseCode = "99"
)

// Message returns the human-readable description for this response code, or "" if unknown.
func (c ResponseCode) Message() string {
	switch c {
	case ResponseApproved:
		return "Approved or completed successfully"
	case ResponseRecordNotFound:
		return "Unable to locate record"
	case ResponseProcessing:
		return "Processing"
	case ResponseInsufficientFunds:
		return "No sufficient funds"
	case ResponseTransferLimitExceeded:
		return "Transfer limit exceeded"
	case ResponseBeneficiaryBankUnavailable:
		return "Beneficiary bank not available"
	case ResponseSystemMalfunction:
		return "System malfunction"
	case ResponseTimeout:
		return "Timeout waiting for response from destination"
	case ResponseFailed:
		return "Transaction failed"
	default:
		return ""
	}
}

// IsEnvelopeFailure reports whether this code denotes failure even when HTTP status is 200/201.
func (c ResponseCode) IsEnvelopeFailure() bool {
	switch c {
	case ResponseRecordNotFound, ResponseInsufficientFunds, ResponseTransferLimitExceeded,
		ResponseBeneficiaryBankUnavailable, ResponseSystemMalfunction, ResponseTimeout, ResponseFailed:
		return true
	default:
		return false
	}
}

// IsTerminalFailure reports whether this code indicates a terminal transfer failure.
func (c ResponseCode) IsTerminalFailure() bool {
	switch c {
	case ResponseInsufficientFunds, ResponseTransferLimitExceeded,
		ResponseBeneficiaryBankUnavailable, ResponseSystemMalfunction, ResponseTimeout:
		return true
	default:
		return false
	}
}

// TransferStatus is the normalized lifecycle status of a SafeHaven transfer.
type TransferStatus string

const (
	// TransferStatusSuccess indicates the transfer settled successfully.
	TransferStatusSuccess TransferStatus = "SUCCESS"
	// TransferStatusFailed indicates the transfer failed or was reversed.
	TransferStatusFailed TransferStatus = "FAILED"
	// TransferStatusPending indicates the transfer is still processing.
	TransferStatusPending TransferStatus = "PENDING"
)

// IdentityType specifies the identity document or check type sent to /identity/v2.
type IdentityType string

const (
	// IdentityBVN verifies a Bank Verification Number via OTP.
	IdentityBVN IdentityType = "BVN"
	// IdentityNIN verifies a National Identification Number via OTP.
	IdentityNIN IdentityType = "NIN"
	// IdentityVNIN verifies a virtual National Identification Number.
	IdentityVNIN IdentityType = "vNIN"
	// IdentityVID references an existing verified identity ID (e.g. corporate sub-accounts).
	IdentityVID IdentityType = "vID"
	// IdentityBVNUSSD verifies a BVN via USSD flow.
	IdentityBVNUSSD IdentityType = "BVNUSSD"
	// IdentityCreditCheck triggers a credit bureau check for an 11-digit BVN or NIN.
	IdentityCreditCheck IdentityType = "CREDITCHECK"
)

// CreditCheckProvider selects the credit bureau used by CREDITCHECK requests.
type CreditCheckProvider string

const (
	// CreditProviderFirstCentral queries FirstCentral Credit Bureau.
	CreditProviderFirstCentral CreditCheckProvider = "firstCentral"
	// CreditProviderCreditRegistry queries CreditRegistry Bureau.
	CreditProviderCreditRegistry CreditCheckProvider = "creditRegistry"
)

// AmountControl determines how a dynamic virtual account validates incoming payment amounts.
type AmountControl string

const (
	// AmountControlFixed requires the exact configured amount.
	AmountControlFixed AmountControl = "Fixed"
	// AmountControlOverPayment allows payments equal to or greater than the configured amount.
	AmountControlOverPayment AmountControl = "OverPayment"
	// AmountControlUnderPayment allows payments equal to or less than the configured amount.
	AmountControlUnderPayment AmountControl = "UnderPayment"
)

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
