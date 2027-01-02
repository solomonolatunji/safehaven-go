// Package interfaces defines shared DTOs, contracts, and request/response types.
package interfaces

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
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
