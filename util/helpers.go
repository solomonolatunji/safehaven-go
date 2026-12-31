// Package util provides pure helper functions for phone normalization, name-enquiry freshness, and status mapping.
package util

import (
	"fmt"
	"strings"
	"time"

	"github.com/solomonolatunji/safehaven-go/enums"
	"github.com/solomonolatunji/safehaven-go/exceptions"
)

const NameEnquiryTTL = 5 * time.Minute

func NormalizeNGPhone(phone string) string {
	raw := strings.TrimSpace(phone)
	if raw == "" {
		return ""
	}
	var b strings.Builder
	for i, r := range raw {
		if (r == '+' && i == 0) || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	cleaned := b.String()
	switch {
	case cleaned == "":
		return ""
	case strings.HasPrefix(cleaned, "+234"):
		return cleaned
	case strings.HasPrefix(cleaned, "234") && len(cleaned) >= 13:
		return "+" + cleaned
	case strings.HasPrefix(cleaned, "0") && len(cleaned) == 11:
		return "+234" + cleaned[1:]
	case len(cleaned) == 10:
		return "+234" + cleaned
	case strings.HasPrefix(cleaned, "+"):
		return cleaned
	default:
		return raw
	}
}

func AssertFreshNameEnquiry(verifiedAt time.Time, expectedName, currentName string, now time.Time) error {
	if now.IsZero() {
		now = time.Now()
	}
	if now.Sub(verifiedAt) > NameEnquiryTTL {
		return fmt.Errorf("%w: account verification expired; please re-verify the recipient account", exceptions.ErrInvalidArgument)
	}
	expected := strings.ToLower(strings.TrimSpace(expectedName))
	actual := strings.ToLower(strings.TrimSpace(currentName))
	if expected == "" || expected != actual {
		return fmt.Errorf("%w: recipient account name changed during verification", exceptions.ErrInvalidArgument)
	}
	return nil
}

func MapTransferStatus(statusCode int, responseCode, rawStatus string, isReversed bool) enums.TransferStatus {
	cleanCode := enums.ResponseCode(strings.TrimSpace(responseCode))
	if isReversed || cleanCode.IsTerminalFailure() || cleanCode == enums.ResponseFailed {
		return enums.TransferStatusFailed
	}
	switch strings.ToLower(strings.TrimSpace(rawStatus)) {
	case "failed", "reversed", "declined", "cancelled":
		return enums.TransferStatusFailed
	case "completed", "successful", "success":
		return enums.TransferStatusSuccess
	case "created", "processing", "pending", "queued":
		return enums.TransferStatusPending
	}
	if statusCode == 202 || cleanCode == enums.ResponseProcessing {
		return enums.TransferStatusPending
	}
	return enums.TransferStatusPending
}

func FirstNonEmpty(values ...string) string {
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
