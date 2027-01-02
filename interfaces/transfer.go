package interfaces

import "github.com/solomonolatunji/safehaven-go/enums"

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
