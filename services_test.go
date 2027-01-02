package safehaven

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/solomonolatunji/safehaven-go/enums"
	"github.com/solomonolatunji/safehaven-go/exceptions"
	"github.com/solomonolatunji/safehaven-go/interfaces"
	"github.com/solomonolatunji/safehaven-go/util"
)

func newMockAPIServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		switch {
		case p == "/oauth2/token":
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok-1", "ibs_client_id": "ibs-1", "expires_in": 1800})
		case p == "/accounts" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"statusCode": 200,
				"data": []map[string]any{{
					"_id": "acc-1", "accountNumber": "0104695931", "accountName": "Main",
					"accountBalance": 5000.0, "bookBalance": 5500.0, "status": "Active",
				}},
				"pagination": map[string]any{"total": 1, "pages": 1, "page": 0, "limit": 20},
			})
		case strings.Contains(p, "/statement"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"statusCode": 200,
				"data":       []map[string]any{{"_id": "st-1", "amount": 100.0, "type": "Credit"}},
				"pagination": map[string]any{"total": 1, "pages": 1, "page": 0, "limit": 10},
			})
		case p == "/transfers/banks":
			_ = json.NewEncoder(w).Encode(map[string]any{"statusCode": 200, "data": []map[string]any{{"bankCode": "090286", "name": "SafeHaven"}}})
		case p == "/transfers/name-enquiry":
			_ = json.NewEncoder(w).Encode(map[string]any{"statusCode": 200, "data": map[string]any{"sessionId": "ne-1", "accountName": "ADA", "accountNumber": "0123456789"}})
		case p == "/transfers/status":
			_ = json.NewEncoder(w).Encode(map[string]any{"statusCode": 200, "data": map[string]any{"_id": "tr-1", "sessionId": "sess-1", "status": "Completed", "fees": 10.0}})
		case p == "/transfers" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{"statusCode": 200, "data": []map[string]any{{"_id": "tr-1", "status": "Completed"}}})
		case p == "/transfers" && r.Method == http.MethodPost:
			_ = json.NewEncoder(w).Encode(map[string]any{"statusCode": 200, "data": map[string]any{"_id": "tr-1", "sessionId": "sess-1", "status": "Completed"}})
		case p == "/transfers/beneficiaries" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{"statusCode": 200, "data": []map[string]any{{"_id": "ben-1", "name": "Ada"}}})
		case p == "/identity/v2":
			_ = json.NewEncoder(w).Encode(map[string]any{"statusCode": 200, "message": "OTP sent", "data": map[string]any{"_id": "id-1", "phoneNumber": "080***111"}})
		case p == "/identity/v2/validate":
			_ = json.NewEncoder(w).Encode(map[string]any{"statusCode": 200, "data": map[string]any{"_id": "id-1", "status": "VERIFIED", "firstName": "Ada"}})
		case p == "/vas/services" || strings.Contains(p, "/service-categories") || strings.Contains(p, "/products") || p == "/vas/transactions" || p == "/ussd-payment/banks":
			_ = json.NewEncoder(w).Encode(map[string]any{"statusCode": 200, "data": []map[string]any{{"_id": "item-1"}}})
		case r.Method == http.MethodDelete:
			_ = json.NewEncoder(w).Encode(map[string]any{"statusCode": 200, "data": map[string]any{}})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{"statusCode": 200, "data": map[string]any{"_id": "ok-1", "accountNumber": "0104695931", "accountBalance": 5000.0}})
		}
	}))
}

func TestAllServicesAndHelpers(t *testing.T) {
	srv := newMockAPIServer()
	defer srv.Close()
	c := testClient(srv.URL)
	ctx := context.Background()

	// Account
	if _, err := c.Account.GetAccount(ctx, "acc-1"); err != nil {
		t.Fatal(err)
	}
	if bal, err := c.Account.GetAccountBalanceDetails(ctx, "acc-1"); err != nil || bal.AvailableBalance != 5000 {
		t.Fatalf("unexpected balance: %+v err=%v", bal, err)
	}
	if id, err := c.Account.ResolveAccountID(ctx, "0104695931", true); err != nil || id != "acc-1" {
		t.Fatalf("unexpected resolved id: %q err=%v", id, err)
	}
	if _, err := c.Account.CreateAccount(ctx, "Savings", "Demo", map[string]any{"k": "v"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Account.CreateSubAccount(ctx, interfaces.SubAccountRequest{
		PhoneNumber: "08031234567", EmailAddress: "a@b.com", ExternalReference: "ext-1",
		IdentityType: enums.IdentityBVN, IdentityNumber: "12345678901",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Account.CreateCorporateSubAccount(ctx, interfaces.CorporateSubAccountRequest{
		PhoneNumber: "08031234567", EmailAddress: "co@b.com", ExternalReference: "ext-co",
		IdentityID: "id-1", CompanyRegistrationNumber: "RC123",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Account.UpdateSubAccount(ctx, "acc-1", map[string]any{"externalReference": "ext-2"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Account.UpdateAccountPreferences(ctx, "acc-1", map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Account.GetAccountStatement(ctx, "acc-1", 0, 10, time.Now().Add(-24*time.Hour), time.Now(), "Credit"); err != nil {
		t.Fatal(err)
	}

	// Beneficiary, Checkout, USSD
	if _, err := c.Beneficiary.GetBeneficiaries(ctx); err != nil {
		t.Fatal(err)
	}
	if err := c.Beneficiary.DeleteBeneficiary(ctx, "ben-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Checkout.VerifyTransaction(ctx, "ref-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.USSD.GetBanks(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := c.USSD.CreateReference(ctx, interfaces.USSDReferenceRequest{
		Amount: "1000", MerchantName: "Demo", USSDBankCode: "090286", CallbackURL: "https://example.com/wh",
		SettlementAccount: interfaces.SettlementAccount{BankCode: "090286", AccountNumber: "0104695931"},
	}); err != nil {
		t.Fatal(err)
	}

	// Billing
	if _, err := c.Billing.GetServices(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Billing.GetService(ctx, "b-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Billing.GetServiceCategories(ctx, "b-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Billing.GetCategoryProducts(ctx, "c-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Billing.VerifyBillable(ctx, "c-1", "12345"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Billing.PayUtilityBill(ctx, map[string]any{"amount": 1000}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Billing.PurchaseAirtime(ctx, map[string]any{"amount": 500}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Billing.PurchaseDataBundle(ctx, map[string]any{"amount": 500}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Billing.PurchaseCableTVSubscription(ctx, map[string]any{"amount": 2500}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Billing.GetTransactions(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Billing.GetTransaction(ctx, "tx-1"); err != nil {
		t.Fatal(err)
	}

	// Transfer
	if _, err := c.Transfer.NameEnquiry(ctx, "090286", "0123456789"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Transfer.GetTransferStatus(ctx, interfaces.StatusLookup{SessionID: "sess-1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Transfer.GetTransfers(ctx, interfaces.ListTransfersParams{Page: 0, Limit: 10}); err != nil {
		t.Fatal(err)
	}

	// Verification
	if _, err := c.Verification.InitiateVerification(ctx, enums.IdentityBVN, "12345678901", "0104695931", false); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Verification.ValidateVerification(ctx, "id-1", enums.IdentityBVN, "123456"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Verification.RunCreditCheck(ctx, interfaces.CreditCheckRequest{
		Number: "12345678901", Provider: enums.CreditProviderFirstCentral, DebitAccountNumber: "0104695931",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Verification.SendOTP(ctx, "08031234567"); err != nil {
		t.Fatal(err)
	}

	// Virtual account
	if _, err := c.Virtual.CreateAccount(ctx, interfaces.VirtualAccountRequest{
		Amount: 5000, CallbackURL: "https://example.com/wh",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Virtual.GetAccount(ctx, "va-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Virtual.UpdateAccount(ctx, "va-1", map[string]any{"amount": 6000}); err != nil {
		t.Fatal(err)
	}
	if err := c.Virtual.DeleteAccount(ctx, "va-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Virtual.GetTransferStatus(ctx, interfaces.StatusLookup{SessionID: "sess-1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Virtual.GetTransaction(ctx, "va-1"); err != nil {
		t.Fatal(err)
	}

	// Helpers & enums & exceptions coverage
	if util.NormalizeNGPhone("+2348031234567") != "+2348031234567" {
		t.Fatal("unexpected phone")
	}
	if util.FirstNonEmpty("", "  ", "ok") != "ok" {
		t.Fatal("unexpected FirstNonEmpty")
	}
	if util.MapTransferStatus(200, "51", "", false) != enums.TransferStatusFailed {
		t.Fatal("expected failed")
	}
	if util.MapTransferStatus(200, "00", "Completed", false) != enums.TransferStatusSuccess {
		t.Fatal("expected success")
	}
	if util.MapTransferStatus(202, "30", "Created", false) != enums.TransferStatusPending {
		t.Fatal("expected pending")
	}
	if err := util.AssertFreshNameEnquiry(time.Now(), "Ada", "Bob", time.Now()); err == nil {
		t.Fatal("expected mismatch error")
	}
	if enums.ResponseApproved.Message() == "" || !enums.ResponseInsufficientFunds.IsTerminalFailure() {
		t.Fatal("unexpected enum response code helpers")
	}
	if err := exceptions.MapCause(400, enums.ResponseInsufficientFunds, "insufficient"); err == nil {
		t.Fatal("expected mapped error")
	}
	if err := exceptions.ClassifyTransportError("op", context.DeadlineExceeded, true); err == nil {
		t.Fatal("expected classified transport error")
	}
}
