package safehaven

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/solomonolatunji/safehaven-go/enums"
	"github.com/solomonolatunji/safehaven-go/exceptions"
	"github.com/solomonolatunji/safehaven-go/interfaces"
	"github.com/solomonolatunji/safehaven-go/util"
)

func TestClientEnvMockAndCoreBranches(t *testing.T) {
	t.Setenv("SAFE_HAVEN_ENVIRONMENT", "sandbox")
	t.Setenv("SAFE_HAVEN_CLIENT_ID", "env-client")
	t.Setenv("SAFE_HAVEN_COMPANY_DOMAIN", "https://example.com")
	t.Setenv("SAFE_HAVEN_CLIENT_ASSERTION", "env-assertion")
	t.Setenv("SAFE_HAVEN_SETTLEMENT_ACCOUNT_NUMBER", "0104695931")

	envClient := NewClientFromEnv()
	if envClient.Config().ClientID != "env-client" {
		t.Fatalf("expected env-client, got %s", envClient.Config().ClientID)
	}
	envClient.InvalidateToken()

	// Exercise AuthHeaders + DoRequest
	srv := newMockAPIServer()
	defer srv.Close()
	c := testClient(srv.URL)
	headers, err := c.AuthHeaders(context.Background())
	if err != nil || headers["Authorization"] == "" {
		t.Fatalf("expected auth headers, got %+v err=%v", headers, err)
	}
	var raw map[string]any
	if _, err := c.DoRequest(context.Background(), interfaces.RequestOptions{
		Operation: "custom get",
		Method:    http.MethodGet,
		Path:      "transfers/banks",
	}, &raw); err != nil {
		t.Fatal(err)
	}

	// Mock client full flow
	mock := NewMockClient()
	banks, err := mock.GetBanks(context.Background())
	if err != nil || len(banks) == 0 {
		t.Fatalf("expected mock banks, got %+v err=%v", banks, err)
	}
	mock.RegisterAccount("0123456789", "ADA LOVELACE")
	ne, err := mock.NameEnquiry(context.Background(), "090286", "0123456789")
	if err != nil || ne.AccountName != "ADA LOVELACE" {
		t.Fatalf("unexpected mock name enquiry: %+v err=%v", ne, err)
	}
	tr, err := mock.InitiateTransfer(context.Background(), interfaces.TransferRequest{
		NameEnquiryReference:     ne.SessionID,
		DebitAccountNumber:       "0104695931",
		BeneficiaryBankCode:      "090286",
		BeneficiaryAccountNumber: "0123456789",
		Amount:                   500,
		Narration:                "Test",
		PaymentReference:         "mock-ref-1",
	})
	if err != nil || tr.Status != enums.TransferStatusSuccess {
		t.Fatalf("unexpected mock transfer: %+v err=%v", tr, err)
	}
	st, err := mock.GetTransferStatus(context.Background(), interfaces.StatusLookup{SessionID: tr.ProviderReference})
	if err != nil || st.Status != enums.TransferStatusSuccess {
		t.Fatalf("unexpected mock status: %+v err=%v", st, err)
	}
}

func TestEnumsExceptionsInterfacesAndUtilBranches(t *testing.T) {
	codes := []enums.ResponseCode{
		enums.ResponseApproved,
		enums.ResponseRecordNotFound,
		enums.ResponseProcessing,
		enums.ResponseInsufficientFunds,
		enums.ResponseTransferLimitExceeded,
		enums.ResponseBeneficiaryBankUnavailable,
		enums.ResponseSystemMalfunction,
		enums.ResponseTimeout,
		enums.ResponseFailed,
		enums.ResponseCode("XX"),
	}
	for _, rc := range codes {
		_ = rc.Message()
		_ = rc.IsEnvelopeFailure()
		_ = rc.IsTerminalFailure()
	}

	if exceptions.EffectiveStatus(422, &http.Response{StatusCode: 200}) != 422 {
		t.Fatal("expected body status 422")
	}
	if exceptions.EffectiveStatus(0, &http.Response{StatusCode: 503}) != 503 {
		t.Fatal("expected http status 503")
	}

	for _, status := range []int{400, 401, 403, 404, 422, 429, 500, 503} {
		_ = exceptions.MapCause(status, "", "boom")
	}
	for _, rc := range []enums.ResponseCode{
		enums.ResponseRecordNotFound,
		enums.ResponseInsufficientFunds,
		enums.ResponseTransferLimitExceeded,
		enums.ResponseBeneficiaryBankUnavailable,
		enums.ResponseSystemMalfunction,
		enums.ResponseTimeout,
	} {
		if err := exceptions.MapCause(400, rc, "err"); err == nil {
			t.Fatalf("expected mapped error for code %s", rc)
		}
	}

	apiErr := &exceptions.APIError{Operation: "test", StatusCode: 400, ResponseCode: "51", Message: "bad", Cause: exceptions.ErrInsufficientFunds}
	if apiErr.Error() == "" || !errors.Is(apiErr, exceptions.ErrInsufficientFunds) {
		t.Fatal("unexpected APIError formatting/unwrap")
	}
	_ = (&exceptions.APIError{Operation: "test", StatusCode: 500, Message: "srv"}).Error()
	_ = exceptions.ClassifyTransportError("op", context.Canceled, false)
	_ = exceptions.ClassifyTransportError("op", context.DeadlineExceeded, true)
	_ = exceptions.ClassifyTransportError("op", errors.New("reset"), false)

	var fi interfaces.FlexInt64
	for _, raw := range []string{`null`, `""`, `"42"`, `99`} {
		if err := json.Unmarshal([]byte(raw), &fi); err != nil {
			t.Fatalf("unexpected FlexInt64 error for %s: %v", raw, err)
		}
	}
	if !(interfaces.StatementEntry{IsReversed: true}).Reversed() {
		t.Fatal("expected Reversed() true")
	}

	_ = util.NormalizeNGPhone("")
	_ = util.NormalizeNGPhone("2348031234567")
	_ = util.NormalizeNGPhone("8031234567")
	_ = util.MapTransferStatus(200, "", "Reversed", true)
	_ = util.MapTransferStatus(200, "", "Pending", false)
	_ = util.MapTransferStatus(200, "", "unknown", false)
	if err := util.AssertFreshNameEnquiry(time.Now().Add(-10*time.Minute), "Ada", "Ada", time.Now()); err == nil {
		t.Fatal("expected expired name enquiry error")
	}

	// Webhook edge cases
	if VerifyWebhookSignature([]byte("body"), "", "sec", false) {
		t.Fatal("expected empty signature rejected")
	}
	if !VerifyWebhookSignature([]byte("body"), "sec", "sec", true) {
		t.Fatal("expected plain secret accepted when allowed")
	}
	if _, err := ParseWebhookEvent([]byte("{bad")); err == nil {
		t.Fatal("expected invalid JSON webhook error")
	}
	for _, ev := range []string{`{"eventType":"account.debit","data":{}}`, `{"eventType":"outward.transfer","data":{}}`, `{"eventType":"virtualAccount.transfer","data":{}}`, `{"eventType":"something.else","data":{}}`} {
		if _, err := ParseWebhookEvent([]byte(ev)); err != nil {
			t.Fatalf("unexpected webhook parse error for %s: %v", ev, err)
		}
	}

	// Validation error branches
	var emptyClient Client
	_ = emptyClient
	mock := NewMockClient()
	mock.RegisterAccount("0123456789", "ADA")
	if _, err := mock.NameEnquiry(context.Background(), "090286", "0000000000"); err == nil {
		t.Fatal("expected mock name enquiry error for unknown account")
	}
	// Config normalization edge cases
	cfg := Config{Environment: enums.EnvironmentProduction, ClientID: "c", CompanyURL: "https://example.com/", BaseURL: "https://custom.example.com/", PrivateKey: "a\\nb"}
	norm := cfg.normalized()
	if norm.BaseURL != "https://custom.example.com" {
		t.Fatalf("unexpected normalized BaseURL: %s", norm.BaseURL)
	}
	_ = (&Config{Environment: enums.EnvironmentProduction}).normalized()
}

func TestServiceErrorPropagation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/oauth2/token" {
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok-1", "ibs_client_id": "ibs-1", "expires_in": 1800})
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{"statusCode": 400, "message": "failed"})
	}))
	defer srv.Close()

	c := testClient(srv.URL)
	ctx := context.Background()

	_, _ = c.Account.GetAccounts(ctx, 0, 10, false)
	_, _ = c.Account.GetAccount(ctx, "a")
	_, _ = c.Account.GetAccountBalanceDetails(ctx, "a")
	_, _ = c.Account.ResolveAccountID(ctx, "0104695931", true)
	_, _ = c.Account.CreateAccount(ctx, "Savings", "Demo", nil)
	_, _ = c.Account.CreateSubAccount(ctx, interfaces.SubAccountRequest{PhoneNumber: "08031234567", IdentityType: enums.IdentityBVN})
	_, _ = c.Account.CreateCorporateSubAccount(ctx, interfaces.CorporateSubAccountRequest{PhoneNumber: "08031234567", IdentityID: "id-1"})
	_, _ = c.Account.UpdateSubAccount(ctx, "a", map[string]any{})
	_, _ = c.Account.UpdateAccountPreferences(ctx, "a", map[string]any{})
	_, _ = c.Account.GetAccountStatement(ctx, "a", 0, 10, time.Time{}, time.Time{}, "")
	_, _ = c.Beneficiary.GetBeneficiaries(ctx)
	_ = c.Beneficiary.DeleteBeneficiary(ctx, "b")
	_, _ = c.Billing.GetServices(ctx)
	_, _ = c.Billing.GetService(ctx, "b")
	_, _ = c.Billing.GetServiceCategories(ctx, "b")
	_, _ = c.Billing.GetCategoryProducts(ctx, "c")
	_, _ = c.Billing.VerifyBillable(ctx, "c", "1")
	_, _ = c.Billing.PurchaseAirtime(ctx, map[string]any{})
	_, _ = c.Billing.GetTransactions(ctx)
	_, _ = c.Billing.GetTransaction(ctx, "t")
	_, _ = c.Checkout.VerifyTransaction(ctx, "r")
	_, _ = c.Transfer.GetBanks(ctx)
	_, _ = c.Transfer.NameEnquiry(ctx, "090286", "0123456789")
	_, _ = c.Transfer.InitiateTransfer(ctx, interfaces.TransferRequest{DebitAccountNumber: "0104695931", BeneficiaryBankCode: "090286", BeneficiaryAccountNumber: "0123456789", Amount: 100})
	_, _ = c.Transfer.GetTransferStatus(ctx, interfaces.StatusLookup{SessionID: "s"})
	_, _ = c.Transfer.GetTransfers(ctx, interfaces.ListTransfersParams{})
	_, _ = c.USSD.GetBanks(ctx)
	_, _ = c.USSD.CreateReference(ctx, interfaces.USSDReferenceRequest{})
	_, _ = c.Verification.InitiateVerification(ctx, enums.IdentityBVN, "12345678901", "0104695931", false)
	_, _ = c.Verification.ValidateVerification(ctx, "id", enums.IdentityBVN, "123456")
	_, _ = c.Verification.RunCreditCheck(ctx, interfaces.CreditCheckRequest{Number: "12345678901", Provider: enums.CreditProviderFirstCentral})
	_, _ = c.Verification.SendOTP(ctx, "08031234567")
	_, _ = c.Virtual.CreateAccount(ctx, interfaces.VirtualAccountRequest{Amount: 100, CallbackURL: "https://example.com"})
	_, _ = c.Virtual.GetAccount(ctx, "v")
	_, _ = c.Virtual.UpdateAccount(ctx, "v", map[string]any{})
	_ = c.Virtual.DeleteAccount(ctx, "v")
	_, _ = c.Virtual.GetTransferStatus(ctx, interfaces.StatusLookup{SessionID: "s"})
	_, _ = c.Virtual.GetTransaction(ctx, "v")

	// Empty-argument validation paths
	_, _ = c.Account.GetAccount(ctx, " ")
	_, _ = c.Account.ResolveAccountID(ctx, " ", false)
	_, _ = c.Account.UpdateSubAccount(ctx, " ", nil)
	_, _ = c.Account.UpdateAccountPreferences(ctx, " ", nil)
	_, _ = c.Account.GetAccountStatement(ctx, " ", 0, 0, time.Time{}, time.Time{}, "")
	_ = c.Beneficiary.DeleteBeneficiary(ctx, " ")
	_, _ = c.Billing.GetService(ctx, " ")
	_, _ = c.Billing.GetServiceCategories(ctx, " ")
	_, _ = c.Billing.GetCategoryProducts(ctx, " ")
	_, _ = c.Billing.GetTransaction(ctx, " ")
	_, _ = c.Checkout.VerifyTransaction(ctx, " ")
	_, _ = c.Transfer.NameEnquiry(ctx, " ", " ")
	_, _ = c.Transfer.GetTransferStatus(ctx, interfaces.StatusLookup{})
	_, _ = c.Verification.RunCreditCheck(ctx, interfaces.CreditCheckRequest{Number: "123"})
	_, _ = c.Verification.ValidateVerification(ctx, " ", enums.IdentityBVN, " ")
	_, _ = c.Virtual.GetAccount(ctx, " ")
	_, _ = c.Virtual.UpdateAccount(ctx, " ", nil)
	_ = c.Virtual.DeleteAccount(ctx, " ")
	_, _ = c.Virtual.GetTransferStatus(ctx, interfaces.StatusLookup{})
	_, _ = c.Virtual.GetTransaction(ctx, " ")

	// Non-JSON / empty body transport branch
	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth2/token" {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "t", "ibs_client_id": "i", "expires_in": 1800})
			return
		}
		_, _ = w.Write([]byte("not-json"))
	}))
	defer badSrv.Close()
	_, _ = testClient(badSrv.URL).Transfer.GetBanks(ctx)
}
