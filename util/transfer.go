package util

import (
	"fmt"
	"strings"
	"time"

	"github.com/solomonolatunji/safehaven-go/enums"
	"github.com/solomonolatunji/safehaven-go/exceptions"
)

// NameEnquiryTTL is the maximum age allowed for a name enquiry before a transfer must re-verify.
const NameEnquiryTTL = 5 * time.Minute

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
