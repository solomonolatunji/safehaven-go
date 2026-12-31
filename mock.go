package safehaven

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/solomonolatunji/safehaven-go/enums"
	"github.com/solomonolatunji/safehaven-go/exceptions"
	"github.com/solomonolatunji/safehaven-go/interfaces"
)

// MockOTP is the fixed OTP accepted by MockClient verification flows.
const MockOTP = "123456"

// MockClient is an opt-in offline stand-in client for local development and tests.
// Account "0000000000" returns ErrRecordNotFound; accounts ending "9999" fail; "8888" stay pending.
type MockClient struct {
	mu       sync.Mutex
	accounts map[string]string
	pending  map[string]interfaces.TransferResult
}

// NewMockClient creates a new offline MockClient instance.
func NewMockClient() *MockClient {
	return &MockClient{accounts: map[string]string{}, pending: map[string]interfaces.TransferResult{}}
}

func (m *MockClient) RegisterAccount(accountNumber, accountName string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.accounts[strings.TrimSpace(accountNumber)] = strings.ToUpper(strings.TrimSpace(accountName))
}

func (m *MockClient) GetBanks(context.Context) ([]interfaces.Bank, error) {
	return []interfaces.Bank{
		{Code: "999240", Name: "Safe Haven Sandbox Bank"},
		{Code: DefaultBankCode, Name: "Safe Haven MFB"},
		{Code: "100004", Name: "OPay"},
		{Code: "090405", Name: "Moniepoint MFB"},
	}, nil
}

func (m *MockClient) NameEnquiry(_ context.Context, bankCode, accountNumber string) (*interfaces.NameEnquiryResult, error) {
	clean := strings.TrimSpace(accountNumber)
	if clean == "0000000000" {
		return nil, &exceptions.APIError{Operation: "name enquiry", StatusCode: 404, ResponseCode: string(enums.ResponseRecordNotFound), Message: "Account not found", Cause: exceptions.ErrRecordNotFound}
	}
	m.mu.Lock()
	name := m.accounts[clean]
	m.mu.Unlock()
	if name == "" {
		suffix := clean
		if len(clean) > 4 {
			suffix = clean[len(clean)-4:]
		}
		name = "MOCK ACCOUNT " + suffix
	}
	return &interfaces.NameEnquiryResult{
		ResponseCode:    string(enums.ResponseApproved),
		ResponseMessage: "Approved or completed successfully",
		SessionID:       fmt.Sprintf("MOCKNE%d", time.Now().UnixMilli()),
		BankCode:        strings.TrimSpace(bankCode),
		AccountNumber:   clean,
		AccountName:     name,
	}, nil
}

func (m *MockClient) InitiateTransfer(_ context.Context, req interfaces.TransferRequest) (*interfaces.TransferResult, error) {
	sessionID := "MOCK" + req.PaymentReference
	if strings.HasSuffix(req.BeneficiaryAccountNumber, "9999") {
		return &interfaces.TransferResult{
			ProviderReference: sessionID, Status: enums.TransferStatusFailed, Message: "Mock: beneficiary bank declined",
			Raw: interfaces.TransferData{SessionID: sessionID, Status: "Failed", ResponseCode: string(enums.ResponseBeneficiaryBankUnavailable), IsReversed: true},
		}, nil
	}
	if strings.HasSuffix(req.BeneficiaryAccountNumber, "8888") {
		res := interfaces.TransferResult{
			ProviderReference: sessionID, Status: enums.TransferStatusPending, Fee: 10, Message: "Mock: processing",
			Raw: interfaces.TransferData{SessionID: sessionID, Status: "Created", ResponseCode: string(enums.ResponseProcessing), Fees: 10},
		}
		m.mu.Lock()
		m.pending[sessionID] = res
		m.mu.Unlock()
		return &res, nil
	}
	return &interfaces.TransferResult{
		ProviderReference: sessionID, Status: enums.TransferStatusSuccess, Fee: 10, Message: "Approved or completed successfully",
		Raw: interfaces.TransferData{SessionID: sessionID, Status: "Completed", ResponseCode: string(enums.ResponseApproved), Fees: 10},
	}, nil
}

func (m *MockClient) GetTransferStatus(_ context.Context, lookup interfaces.StatusLookup) (*interfaces.TransferResult, error) {
	ref := strings.TrimSpace(lookup.SessionID)
	if ref == "" {
		ref = "MOCK" + strings.TrimSpace(lookup.PaymentReference)
	}
	m.mu.Lock()
	delete(m.pending, ref)
	m.mu.Unlock()
	return &interfaces.TransferResult{
		ProviderReference: ref, Status: enums.TransferStatusSuccess, Fee: 10, Message: "Approved or completed successfully",
		Raw: interfaces.TransferData{SessionID: ref, Status: "Completed", ResponseCode: string(enums.ResponseApproved), Fees: 10},
	}, nil
}
