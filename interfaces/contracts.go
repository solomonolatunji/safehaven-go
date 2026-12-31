// Package interfaces defines shared contracts, envelope types, and DTOs for the SafeHaven Go SDK.
package interfaces

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/viardex/safehaven-go/enums"
)

type RequestOptions struct {
	Operation   string
	Method      string
	Path        string
	Payload     any
	MoneyMoving bool
}

type Requestor interface {
	DoRequest(ctx context.Context, opts RequestOptions, out any) (*http.Response, error)
	BankCode() string
	SettlementAccountNumber() string
	SettlementAccountID() string
	CallbackURL() string
	CompanyURL() string
}

type FlexInt64 int64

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

type Pagination struct {
	Total FlexInt64 `json:"total"`
	Pages FlexInt64 `json:"pages"`
	Page  FlexInt64 `json:"page"`
	Limit FlexInt64 `json:"limit"`
}

type Envelope[T any] struct {
	StatusCode   int        `json:"statusCode"`
	ResponseCode string     `json:"responseCode"`
	Message      string     `json:"message"`
	Data         T          `json:"data"`
	Pagination   Pagination `json:"pagination"`
}

func (e *Envelope[T]) EnvelopeStatus() int { return e.StatusCode }

type PagedResult[T any] struct {
	Data       []T
	Pagination Pagination
}

type SettlementAccount struct {
	BankCode      string `json:"bankCode"`
	AccountNumber string `json:"accountNumber"`
}

type StatusLookup struct {
	SessionID        string `json:"sessionId,omitempty"`
	PaymentReference string `json:"paymentReference,omitempty"`
}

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

type AccountBalanceDetails struct {
	AccountID        string  `json:"accountId"`
	AccountNumber    string  `json:"accountNumber"`
	AccountName      string  `json:"accountName"`
	CurrencyCode     string  `json:"currencyCode"`
	AvailableBalance float64 `json:"availableBalance"`
	BookBalance      float64 `json:"bookBalance"`
	Status           string  `json:"status"`
}

type StatementEntry struct {
	ID               string  `json:"_id"`
	IsReversal       bool    `json:"isReversal"`
	IsReversed       bool    `json:"isReversed"`
	CBATransactionID string  `json:"cbaTransactionId"`
	PaymentReference string  `json:"paymentReference"`
	Type             string  `json:"type"`
	Narration        string  `json:"narration"`
	Amount           float64 `json:"amount"`
	RunningBalance   float64 `json:"runningBalance"`
	Fees             float64 `json:"fees"`
	Status           string  `json:"status"`
	TransactionDate  string  `json:"transactionDate"`
	CreatedAt        string  `json:"createdAt"`
}

func (e StatementEntry) Reversed() bool { return e.IsReversal || e.IsReversed }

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

type VirtualAccountRequest struct {
	AccountName       string              `json:"accountName,omitempty"`
	ValidFor          int32               `json:"validFor,omitempty"`
	CallbackURL       string              `json:"callbackUrl"`
	AmountControl     enums.AmountControl `json:"amountControl"`
	Amount            float64             `json:"amount"`
	ExternalReference string              `json:"externalReference,omitempty"`
	SettlementAccount *SettlementAccount  `json:"settlementAccount,omitempty"`
}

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

type Bank struct {
	Code       string   `json:"code"`
	Name       string   `json:"name"`
	RoutingKey string   `json:"routingKey,omitempty"`
	CategoryID string   `json:"categoryId,omitempty"`
	NubanCode  *string  `json:"nubanCode,omitempty"`
	Alias      []string `json:"alias,omitempty"`
}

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

type TransferResult struct {
	ProviderReference string               `json:"providerReference"`
	Status            enums.TransferStatus `json:"status"`
	Fee               float64              `json:"fee"`
	Message           string               `json:"message"`
	Raw               TransferData         `json:"raw"`
}

type ListTransfersParams struct {
	AccountID string
	FromDate  string
	ToDate    string
	Type      string
	Status    string
	Page      int
	Limit     int
}

type BeneficiaryRecord struct {
	ID            string `json:"_id"`
	BankCode      string `json:"bankCode"`
	AccountNumber string `json:"accountNumber"`
	AccountName   string `json:"accountName"`
}

type IdentityInitiationResult struct {
	IdentityID  string `json:"identityId"`
	Message     string `json:"message"`
	MaskedPhone string `json:"maskedPhone,omitempty"`
}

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

type CreditCheckRequest struct {
	Number             string                    `json:"number"`
	DebitAccountNumber string                    `json:"debitAccountNumber,omitempty"`
	Provider           enums.CreditCheckProvider `json:"provider,omitempty"`
	Async              bool                      `json:"async"`
}

type USSDReferenceRequest struct {
	Amount            string            `json:"amount"`
	MerchantName      string            `json:"merchantName"`
	USSDBankCode      string            `json:"ussdBankCode"`
	CallbackURL       string            `json:"callbackUrl"`
	SettlementAccount SettlementAccount `json:"settlementAccount"`
}

type WebhookEvent struct {
	Kind      enums.WebhookEventType `json:"kind"`
	EventType string                 `json:"eventType,omitempty"`
	Type      string                 `json:"type,omitempty"`
	Data      map[string]any         `json:"data"`
}
