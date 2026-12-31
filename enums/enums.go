// Package enums defines strongly typed constants for SafeHaven MFB API values.
package enums

type Environment string

const (
	EnvironmentSandbox    Environment = "sandbox"
	EnvironmentProduction Environment = "production"
)

type ResponseCode string

const (
	ResponseApproved                   ResponseCode = "00"
	ResponseRecordNotFound             ResponseCode = "25"
	ResponseProcessing                 ResponseCode = "30"
	ResponseInsufficientFunds          ResponseCode = "51"
	ResponseTransferLimitExceeded      ResponseCode = "61"
	ResponseBeneficiaryBankUnavailable ResponseCode = "91"
	ResponseSystemMalfunction          ResponseCode = "96"
	ResponseTimeout                    ResponseCode = "97"
	ResponseFailed                     ResponseCode = "99"
)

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

func (c ResponseCode) IsEnvelopeFailure() bool {
	switch c {
	case ResponseRecordNotFound, ResponseInsufficientFunds, ResponseTransferLimitExceeded,
		ResponseBeneficiaryBankUnavailable, ResponseSystemMalfunction, ResponseTimeout, ResponseFailed:
		return true
	default:
		return false
	}
}

func (c ResponseCode) IsTerminalFailure() bool {
	switch c {
	case ResponseInsufficientFunds, ResponseTransferLimitExceeded,
		ResponseBeneficiaryBankUnavailable, ResponseSystemMalfunction, ResponseTimeout:
		return true
	default:
		return false
	}
}

type TransferStatus string

const (
	TransferStatusSuccess TransferStatus = "SUCCESS"
	TransferStatusFailed  TransferStatus = "FAILED"
	TransferStatusPending TransferStatus = "PENDING"
)

type IdentityType string

const (
	IdentityBVN         IdentityType = "BVN"
	IdentityNIN         IdentityType = "NIN"
	IdentityVNIN        IdentityType = "vNIN"
	IdentityVID         IdentityType = "vID"
	IdentityBVNUSSD     IdentityType = "BVNUSSD"
	IdentityCreditCheck IdentityType = "CREDITCHECK"
)

type CreditCheckProvider string

const (
	CreditProviderFirstCentral   CreditCheckProvider = "firstCentral"
	CreditProviderCreditRegistry CreditCheckProvider = "creditRegistry"
)

type AmountControl string

const (
	AmountControlFixed        AmountControl = "Fixed"
	AmountControlOverPayment  AmountControl = "OverPayment"
	AmountControlUnderPayment AmountControl = "UnderPayment"
)

type WebhookEventType string

const (
	WebhookAccountCredit          WebhookEventType = "account.credit"
	WebhookAccountDebit           WebhookEventType = "account.debit"
	WebhookOutwardTransfer        WebhookEventType = "outward.transfer"
	WebhookVirtualAccountTransfer WebhookEventType = "virtualAccount.transfer"
	WebhookUnknown                WebhookEventType = "unknown"
)
