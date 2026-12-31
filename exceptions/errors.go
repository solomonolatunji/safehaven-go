// Package exceptions defines sentinel errors, APIError, and SafeHaven envelope/transport error mapping.
package exceptions

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/solomonolatunji/safehaven-go/enums"
)

var (
	ErrProviderDisabled      = errors.New("safehaven provider is disabled or missing credentials")
	ErrInvalidArgument       = errors.New("safehaven invalid argument")
	ErrInvalidResponse       = errors.New("safehaven invalid response")
	ErrRecordNotFound        = errors.New("safehaven record not found")
	ErrInsufficientFunds     = errors.New("safehaven insufficient funds")
	ErrTransferLimitExceeded = errors.New("safehaven transfer limit exceeded")
	ErrAccessRestricted      = errors.New("safehaven access restricted")
	ErrRateLimited           = errors.New("safehaven rate limit exceeded")
	ErrAuthFailed            = errors.New("safehaven authentication failed")
	ErrUpstreamUnavailable   = errors.New("safehaven upstream unavailable")
	ErrConnectTimeout        = errors.New("safehaven connect timeout")
	ErrReadTimeout           = errors.New("safehaven read timeout")
)

type APIError struct {
	Operation      string
	StatusCode     int
	ResponseCode   string
	Message        string
	OutcomeUnknown bool
	Cause          error
}

func (e *APIError) Error() string {
	msg := strings.TrimSpace(e.Message)
	if msg == "" {
		msg = enums.ResponseCode(strings.TrimSpace(e.ResponseCode)).Message()
	}
	switch {
	case e.ResponseCode != "" && msg != "":
		return fmt.Sprintf("safehaven %s failed (status=%d responseCode=%s): %s", e.Operation, e.StatusCode, e.ResponseCode, msg)
	case msg != "":
		return fmt.Sprintf("safehaven %s failed (%d): %s", e.Operation, e.StatusCode, msg)
	default:
		return fmt.Sprintf("safehaven %s failed (%d)", e.Operation, e.StatusCode)
	}
}

func (e *APIError) Unwrap() error { return e.Cause }

func EffectiveStatus(bodyStatus int, httpResp *http.Response) int {
	if bodyStatus >= 100 && bodyStatus <= 599 {
		return bodyStatus
	}
	if httpResp != nil {
		return httpResp.StatusCode
	}
	return 0
}

func AssertEnvelopeOK(op string, statusCode int, responseCode, message string) error {
	clean := enums.ResponseCode(strings.TrimSpace(responseCode))
	if statusCode == http.StatusAccepted || clean == enums.ResponseProcessing {
		return nil
	}
	if statusCode >= 400 || (clean != "" && clean != enums.ResponseApproved && clean != "200" && clean.IsEnvelopeFailure()) {
		return &APIError{
			Operation:    op,
			StatusCode:   statusCode,
			ResponseCode: string(clean),
			Message:      strings.TrimSpace(message),
			Cause:        MapCause(statusCode, clean, message),
		}
	}
	return nil
}

func MapCause(statusCode int, code enums.ResponseCode, message string) error {
	switch code {
	case enums.ResponseRecordNotFound:
		return ErrRecordNotFound
	case enums.ResponseInsufficientFunds:
		return ErrInsufficientFunds
	case enums.ResponseTransferLimitExceeded:
		return ErrTransferLimitExceeded
	case enums.ResponseBeneficiaryBankUnavailable, enums.ResponseSystemMalfunction, enums.ResponseTimeout:
		return ErrUpstreamUnavailable
	case enums.ResponseFailed:
		return nil
	}
	switch statusCode {
	case http.StatusUnauthorized:
		return ErrAuthFailed
	case http.StatusForbidden:
		return ErrAccessRestricted
	case http.StatusNotFound:
		return ErrRecordNotFound
	case http.StatusTooManyRequests:
		return ErrRateLimited
	}
	if statusCode >= 500 {
		return ErrUpstreamUnavailable
	}
	lower := strings.ToLower(strings.TrimSpace(message))
	switch {
	case strings.Contains(lower, "insufficient"):
		return ErrInsufficientFunds
	case strings.Contains(lower, "not found"), strings.Contains(lower, "no transaction found"):
		return ErrRecordNotFound
	case strings.Contains(lower, "limit exceeded"):
		return ErrTransferLimitExceeded
	default:
		return nil
	}
}

func ClassifyTransportError(op string, err error, moneyMoving bool) error {
	if err == nil {
		return nil
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) && opErr.Timeout() {
		switch strings.ToLower(opErr.Op) {
		case "dial":
			return &APIError{Operation: op, Message: err.Error(), Cause: fmt.Errorf("%w: %w", ErrConnectTimeout, err)}
		case "read":
			return &APIError{Operation: op, Message: err.Error(), OutcomeUnknown: moneyMoving, Cause: fmt.Errorf("%w: %w", ErrReadTimeout, err)}
		}
	}
	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
		lower := strings.ToLower(err.Error())
		if strings.Contains(lower, "dial ") || strings.Contains(lower, "connect") {
			return &APIError{Operation: op, Message: err.Error(), Cause: fmt.Errorf("%w: %w", ErrConnectTimeout, err)}
		}
		return &APIError{Operation: op, Message: err.Error(), OutcomeUnknown: moneyMoving, Cause: fmt.Errorf("%w: %w", ErrReadTimeout, err)}
	}
	return &APIError{Operation: op, Message: err.Error(), OutcomeUnknown: moneyMoving, Cause: fmt.Errorf("%w: %w", ErrUpstreamUnavailable, err)}
}
