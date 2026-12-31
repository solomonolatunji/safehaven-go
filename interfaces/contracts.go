// Package interfaces defines shared contracts, envelope types, and DTOs for the SafeHaven Go SDK.
package interfaces

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/solomonolatunji/safehaven-go/enums"
)

// RequestOptions describes a single HTTP request executed by a Requestor.
type RequestOptions struct {
	// Operation is a short human-readable label used in error messages.
	Operation string
	// Method is the HTTP verb (GET, POST, PUT, DELETE).
	Method string
	// Path is the relative API path (with query string already encoded for GETs).
	Path string
	// Payload is JSON-encoded for non-GET requests when non-nil.
	Payload any
	// MoneyMoving disables automatic retries on timeout and HTTP 429 when true.
	MoneyMoving bool
}

// Requestor abstracts authenticated HTTP calls for all resource services.
type Requestor interface {
	DoRequest(ctx context.Context, opts RequestOptions, out any) (*http.Response, error)
	BankCode() string
	SettlementAccountNumber() string
	SettlementAccountID() string
	CallbackURL() string
	CompanyURL() string
}

// FlexInt64 unmarshals integers returned by SafeHaven as either JSON numbers or quoted strings.
type FlexInt64 int64

// UnmarshalJSON parses a numeric or quoted-numeric JSON value into FlexInt64.
func (f *FlexInt64) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		*f = 0
		return nil
	}
	if strings.HasPrefix(trimmed, `"`) {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		s = strings.TrimSpace(s)
		if s == "" {
			*f = 0
			return nil
		}
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return err
		}
		*f = FlexInt64(v)
		return nil
	}
	var v int64
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*f = FlexInt64(v)
	return nil
}

// Pagination holds normalized pagination metadata from a SafeHaven list response.
type Pagination struct {
	Total FlexInt64 `json:"total"`
	Pages FlexInt64 `json:"pages"`
	Page  FlexInt64 `json:"page"`
	Limit FlexInt64 `json:"limit"`
}

// Envelope wraps SafeHaven's standard JSON response structure.
type Envelope[T any] struct {
	StatusCode   int        `json:"statusCode"`
	ResponseCode string     `json:"responseCode"`
	Message      string     `json:"message"`
	Data         T          `json:"data"`
	Pagination   Pagination `json:"pagination"`
}

// EnvelopeStatus returns the envelope's statusCode field for transport inspection.
func (e *Envelope[T]) EnvelopeStatus() int { return e.StatusCode }

// PagedResult pairs a page of decoded items with its Pagination metadata.
type PagedResult[T any] struct {
	Data       []T
	Pagination Pagination
}

// SettlementAccount identifies the bank account credited by virtual account or USSD payments.
type SettlementAccount struct {
	BankCode      string `json:"bankCode"`
	AccountNumber string `json:"accountNumber"`
}

// StatusLookup selects a transfer or virtual account payment by SessionID or PaymentReference.
type StatusLookup struct {
	SessionID        string `json:"sessionId,omitempty"`
	PaymentReference string `json:"paymentReference,omitempty"`
}

// AccountRecord represents a SafeHaven main account or static sub-account.
type AccountRecord struct {
	ID             string  `json:"_id"`
	AccountNumber  string  `json:"accountNumber"`
	AccountName    string  `json:"accountName"`
	BankCode       string  `json:"bankCode"`
	CurrencyCode   string  `json:"currencyCode"`
	AccountBalance float64 `json:"accountBalance"`
	BookBalance    float64 `json:"bookBalance"`
	Status         string  `json:"status"`
}

// AccountBalanceDetails holds normalized available and book balances for an account.
type AccountBalanceDetails struct {
	AccountID        string  `json:"accountId"`
	AccountNumber    string  `json:"accountNumber"`
	AccountName      string  `json:"accountName"`
	CurrencyCode     string  `json:"currencyCode"`
	AvailableBalance float64 `json:"availableBalance"`
	BookBalance      float64 `json:"bookBalance"`
	Status           string  `json:"status"`
}

// StatementEntry represents a single debit, credit, or reversal entry on an account statement.
type StatementEntry struct {
	ID                string  `json:"_id"`
	IsReversal        bool    `json:"isReversal"`
	IsReversed        bool    `json:"isReversed"`
	CBATransactionID  string  `json:"cbaTransactionId"`
	Client            string  `json:"client"`
	PaymentReference  string  `json:"paymentReference"`
	Type              string  `json:"type"`
	Provider          string  `json:"provider"`
	ProviderChannel   string  `json:"providerChannel"`
	PaymentServices   string  `json:"paymentServices"`
	Narration         string  `json:"narration"`
	Amount            float64 `json:"amount"`
	RunningBalance    float64 `json:"runningBalance"`
	Fees              float64 `json:"fees"`
	Status            string  `json:"status"`
	ReversalReference string  `json:"reversalReference"`
	TransactionDate   string  `json:"transactionDate"`
	ValueDate         string  `json:"valueDate"`
	CreatedAt         string  `json:"createdAt"`
}

// Reversed reports whether this statement entry is a reversal or has been reversed.
func (e StatementEntry) Reversed() bool { return e.IsReversal || e.IsReversed }

// SubAccountRequest is the payload for creating an individual static sub-account.
type SubAccountRequest struct {
	PhoneNumber       string             `json:"phoneNumber"`
	EmailAddress      string             `json:"emailAddress"`
	ExternalReference string             `json:"externalReference"`
	IdentityType      enums.IdentityType `json:"identityType"`
	IdentityNumber    string             `json:"identityNumber,omitempty"`
	IdentityID        string             `json:"identityId,omitempty"`
	OTP               string             `json:"otp,omitempty"`
	AutoSweep         bool               `json:"autoSweep"`
	AutoSweepDetails  map[string]any     `json:"autoSweepDetails,omitempty"`
	CallbackURL       string             `json:"callbackUrl,omitempty"`
	Metadata          map[string]any     `json:"metadata,omitempty"`
}

// CorporateSubAccountRequest is the payload for creating a corporate static sub-account.
type CorporateSubAccountRequest struct {
	PhoneNumber               string         `json:"phoneNumber"`
	EmailAddress              string         `json:"emailAddress"`
	ExternalReference         string         `json:"externalReference"`
	IdentityID                string         `json:"identityId"`
	CompanyRegistrationNumber string         `json:"companyRegistrationNumber"`
	AutoSweep                 bool           `json:"autoSweep"`
	AutoSweepDetails          map[string]any `json:"autoSweepDetails,omitempty"`
	CallbackURL               string         `json:"callbackUrl,omitempty"`
}

// VirtualAccountRequest is the payload for creating a dynamic virtual account.
type VirtualAccountRequest struct {
	AccountName       string              `json:"accountName,omitempty"`
	ValidFor          int32               `json:"validFor,omitempty"`
	CallbackURL       string              `json:"callbackUrl"`
	AmountControl     enums.AmountControl `json:"amountControl"`
	Amount            float64             `json:"amount"`
	ExternalReference string              `json:"externalReference,omitempty"`
	SettlementAccount *SettlementAccount  `json:"settlementAccount,omitempty"`
}

// VirtualAccountRecord represents a created dynamic virtual account.
type VirtualAccountRecord struct {
	ID                string  `json:"_id"`
	AccountNumber     string  `json:"accountNumber"`
	AccountName       string  `json:"accountName"`
	BankCode          string  `json:"bankCode"`
	Amount            float64 `json:"amount"`
	AmountControl     string  `json:"amountControl"`
	ExternalReference string  `json:"externalReference"`
	ExpiryDate        string  `json:"expiryDate"`
	Status            string  `json:"status"`
}

// VirtualAccountTransferStatus represents a payment status record for a dynamic virtual account.
type VirtualAccountTransferStatus struct {
	ID                string  `json:"_id"`
	SessionID         string  `json:"sessionId"`
	PaymentReference  string  `json:"paymentReference"`
	ExternalReference string  `json:"externalReference"`
	Amount            float64 `json:"amount"`
	Status            string  `json:"status"`
	ResponseCode      string  `json:"responseCode"`
	ResponseMessage   string  `json:"responseMessage"`
	IsReversed        bool    `json:"isReversed"`
}

// Bank represents a Nigerian bank supported by SafeHaven transfers.
type Bank struct {
	Code       string   `json:"code"`
	Name       string   `json:"name"`
	RoutingKey string   `json:"routingKey,omitempty"`
	CategoryID string   `json:"categoryId,omitempty"`
	NubanCode  *string  `json:"nubanCode,omitempty"`
	Alias      []string `json:"alias,omitempty"`
}

// NameEnquiryResult holds the resolved beneficiary details and SessionID required for transfers.
type NameEnquiryResult struct {
	ResponseCode    string `json:"responseCode"`
	ResponseMessage string `json:"responseMessage"`
	SessionID       string `json:"sessionId"`
	BankCode        string `json:"bankCode"`
	AccountNumber   string `json:"accountNumber"`
	AccountName     string `json:"accountName"`
	KYCLevel        string `json:"kycLevel"`
	BVN             string `json:"bvn"`
}

// TransferRequest is the payload for initiating an inter- or intra-bank transfer.
type TransferRequest struct {
	NameEnquiryReference     string  `json:"nameEnquiryReference,omitempty"`
	DebitAccountNumber       string  `json:"debitAccountNumber"`
	BeneficiaryBankCode      string  `json:"beneficiaryBankCode"`
	BeneficiaryAccountNumber string  `json:"beneficiaryAccountNumber"`
	Amount                   float64 `json:"amount"`
	SaveBeneficiary          bool    `json:"saveBeneficiary"`
	Narration                string  `json:"narration"`
	PaymentReference         string  `json:"paymentReference"`
}

// TransferData holds the raw SafeHaven transfer payload returned by initiate/status endpoints.
type TransferData struct {
	ID               string  `json:"_id"`
	Status           string  `json:"status"`
	PaymentReference string  `json:"paymentReference"`
	SessionID        string  `json:"sessionId"`
	Fees             float64 `json:"fees"`
	IsReversed       bool    `json:"isReversed"`
	ResponseCode     string  `json:"responseCode"`
	ResponseMessage  string  `json:"responseMessage"`
}

// TransferResult is the normalized outcome of initiating or querying a transfer.
type TransferResult struct {
	ProviderReference string               `json:"providerReference"`
	Status            enums.TransferStatus `json:"status"`
	Fee               float64              `json:"fee"`
	Message           string               `json:"message"`
	Raw               TransferData         `json:"raw"`
}

// ListTransfersParams configures optional filters for listing historical transfers.
type ListTransfersParams struct {
	AccountID string
	FromDate  string
	ToDate    string
	Type      string
	Status    string
	Page      int
	Limit     int
}

// BeneficiaryRecord represents a saved transfer beneficiary.
type BeneficiaryRecord struct {
	ID            string `json:"_id"`
	BankCode      string `json:"bankCode"`
	AccountNumber string `json:"accountNumber"`
	AccountName   string `json:"accountName"`
}

// IdentityInitiationResult holds the identityId returned when starting a BVN/NIN OTP check.
type IdentityInitiationResult struct {
	IdentityID  string `json:"identityId"`
	Message     string `json:"message"`
	MaskedPhone string `json:"maskedPhone,omitempty"`
}

// IdentityValidationResult holds normalized KYC attributes after OTP validation succeeds.
type IdentityValidationResult struct {
	ID          string         `json:"id"`
	Status      string         `json:"status"`
	FirstName   string         `json:"firstName"`
	MiddleName  string         `json:"middleName"`
	LastName    string         `json:"lastName"`
	DOB         string         `json:"dob"`
	Phone       string         `json:"phone"`
	MaskedPhone string         `json:"maskedPhone"`
	Gender      string         `json:"gender"`
	Email       string         `json:"email"`
	Raw         map[string]any `json:"raw,omitempty"`
}

// CreditCheckRequest is the payload for running a CREDITCHECK against an 11-digit BVN or NIN.
type CreditCheckRequest struct {
	Number             string                    `json:"number"`
	DebitAccountNumber string                    `json:"debitAccountNumber,omitempty"`
	Provider           enums.CreditCheckProvider `json:"provider,omitempty"`
	Async              bool                      `json:"async"`
}

// USSDReferenceRequest is the payload for creating a USSD payment reference.
type USSDReferenceRequest struct {
	Amount            string            `json:"amount"`
	MerchantName      string            `json:"merchantName"`
	USSDBankCode      string            `json:"ussdBankCode"`
	CallbackURL       string            `json:"callbackUrl"`
	SettlementAccount SettlementAccount `json:"settlementAccount"`
}

// WebhookEvent represents a parsed incoming SafeHaven webhook notification.
type WebhookEvent struct {
	Kind      enums.WebhookEventType `json:"kind"`
	EventType string                 `json:"eventType,omitempty"`
	Type      string                 `json:"type,omitempty"`
	Data      map[string]any         `json:"data"`
}
