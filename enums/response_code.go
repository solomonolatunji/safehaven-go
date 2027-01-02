package enums

// ResponseCode represents a SafeHaven / NIBSS response code returned inside API envelopes.
type ResponseCode string

const (
	// ResponseApproved ("00") indicates the operation completed successfully.
	ResponseApproved ResponseCode = "00"
	// ResponseRecordNotFound ("25") indicates the requested record could not be located.
	ResponseRecordNotFound ResponseCode = "25"
	// ResponseProcessing ("30") indicates the transaction is still being processed asynchronously.
	ResponseProcessing ResponseCode = "30"
	// ResponseInsufficientFunds ("51") indicates insufficient balance in the debit account.
	ResponseInsufficientFunds ResponseCode = "51"
	// ResponseTransferLimitExceeded ("61") indicates a transfer or account limit was exceeded.
	ResponseTransferLimitExceeded ResponseCode = "61"
	// ResponseBeneficiaryBankUnavailable ("91") indicates the destination bank is unavailable.
	ResponseBeneficiaryBankUnavailable ResponseCode = "91"
	// ResponseSystemMalfunction ("96") indicates an upstream system malfunction.
	ResponseSystemMalfunction ResponseCode = "96"
	// ResponseTimeout ("97") indicates a timeout waiting for the destination institution.
	ResponseTimeout ResponseCode = "97"
	// ResponseFailed ("99") indicates a generic failed transaction.
	ResponseFailed ResponseCode = "99"
)

// Message returns the human-readable description for this response code, or "" if unknown.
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

// IsEnvelopeFailure reports whether this code denotes failure even when HTTP status is 200/201.
func (c ResponseCode) IsEnvelopeFailure() bool {
	switch c {
	case ResponseRecordNotFound, ResponseInsufficientFunds, ResponseTransferLimitExceeded,
		ResponseBeneficiaryBankUnavailable, ResponseSystemMalfunction, ResponseTimeout, ResponseFailed:
		return true
	default:
		return false
	}
}

// IsTerminalFailure reports whether this code indicates a terminal transfer failure.
func (c ResponseCode) IsTerminalFailure() bool {
	switch c {
	case ResponseInsufficientFunds, ResponseTransferLimitExceeded,
		ResponseBeneficiaryBankUnavailable, ResponseSystemMalfunction, ResponseTimeout:
		return true
	default:
		return false
	}
}
