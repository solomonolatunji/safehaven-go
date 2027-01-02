package interfaces

import "github.com/solomonolatunji/safehaven-go/enums"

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
