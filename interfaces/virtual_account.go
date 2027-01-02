package interfaces

import "github.com/solomonolatunji/safehaven-go/enums"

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
