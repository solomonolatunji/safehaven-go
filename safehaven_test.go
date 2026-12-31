package safehaven

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/solomonolatunji/safehaven-go/enums"
	"github.com/solomonolatunji/safehaven-go/exceptions"
	"github.com/solomonolatunji/safehaven-go/interfaces"
	"github.com/solomonolatunji/safehaven-go/util"
)

func testClient(baseURL string) *Client {
	return NewClient(Config{
		BaseURL:                 baseURL,
		ClientID:                "client-1",
		CompanyURL:              "https://viardex.com",
		ClientAssertion:         "test-assertion",
		SettlementAccountNumber: "0104695931",
		RetryWait:               time.Millisecond,
	})
}

func TestGenerateClientAssertion(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	tok, err := GenerateClientAssertion(Config{
		BaseURL: "https://api.sandbox.safehavenmfb.com/", CompanyURL: "https://viardex.com/",
		ClientID: "client-123", PrivateKey: string(pemBytes),
	})
	if err != nil || tok == "" {
		t.Fatalf("expected valid assertion, got err=%v", err)
	}
}

func TestClient_401RetriesOnceAndSupportsIBSClientIdAlias(t *testing.T) {
	var tokenCalls, bankCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/oauth2/token":
			n := tokenCalls.Add(1)
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": fmt.Sprintf("tok-%d", n), "ibsClientId": "ibs-camel-1", "expires_in": 1800})
		case "/transfers/banks":
			if bankCalls.Add(1) == 1 {
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(map[string]any{"statusCode": 401, "message": "Unauthorized"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"statusCode": 200, "data": []map[string]any{{"routingKey": "090286", "name": "SafeHaven MFB"}}})
		}
	}))
	defer srv.Close()

	banks, err := testClient(srv.URL).Transfer.GetBanks(context.Background())
	if err != nil || len(banks) != 1 || banks[0].Code != "090286" || tokenCalls.Load() != 2 || bankCalls.Load() != 2 {
		t.Fatalf("unexpected result banks=%+v err=%v tok=%d bank=%d", banks, err, tokenCalls.Load(), bankCalls.Load())
	}
}

func TestClient_429GETOnlyAndEnvelopeFailure(t *testing.T) {
	var getCalls, postCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/oauth2/token":
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok-1", "ibs_client_id": "ibs-1", "expires_in": 1800})
		case "/transfers/banks":
			if getCalls.Add(1) == 1 {
				w.WriteHeader(http.StatusTooManyRequests)
				_ = json.NewEncoder(w).Encode(map[string]any{"statusCode": 429, "message": "Rate limited"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"statusCode": 200, "data": []map[string]any{{"bankCode": "090286", "name": "SafeHaven"}}})
		case "/transfers":
			postCalls.Add(1)
			w.WriteHeader(http.StatusTooManyRequests)
			_ = json.NewEncoder(w).Encode(map[string]any{"statusCode": 429, "message": "Rate limited"})
		case "/accounts":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"statusCode": 200, "data": []map[string]any{},
				"pagination": map[string]any{"total": "12", "pages": "2", "page": "0", "limit": "10"},
			})
		case "/transfers/name-enquiry":
			_ = json.NewEncoder(w).Encode(map[string]any{"statusCode": 400, "responseCode": "25", "message": "Unable to locate record"})
		}
	}))
	defer srv.Close()

	c := testClient(srv.URL)
	if _, err := c.Transfer.GetBanks(context.Background()); err != nil || getCalls.Load() != 2 {
		t.Fatalf("expected GET 429 retry, got calls=%d err=%v", getCalls.Load(), err)
	}
	_, err := c.Transfer.InitiateTransfer(context.Background(), interfaces.TransferRequest{
		DebitAccountNumber: "0104695931", Amount: 1000, PaymentReference: "ref-1",
	})
	if !errors.Is(err, exceptions.ErrRateLimited) || postCalls.Load() != 1 {
		t.Fatalf("expected POST 429 not to retry, got calls=%d err=%v", postCalls.Load(), err)
	}
	paged, err := c.Account.GetAccounts(context.Background(), 0, 10, true)
	if err != nil || paged.Pagination.Total != 12 {
		t.Fatalf("expected flex pagination, got %+v err=%v", paged.Pagination, err)
	}
	if _, err := c.Transfer.NameEnquiry(context.Background(), "000013", "0123456789"); !errors.Is(err, exceptions.ErrRecordNotFound) {
		t.Fatalf("expected ErrRecordNotFound, got %v", err)
	}
}

func TestWebhooksUtilsAndMock(t *testing.T) {
	secret := "whsec_go_test"
	body := []byte(`{"eventType":"account.credit","type":"transfer","data":{"amount":500}}`)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	sig := hex.EncodeToString(mac.Sum(nil))

	if !VerifyWebhookSignature(body, sig, secret, false) || VerifyWebhookSignature(body, secret, secret, false) {
		t.Fatal("webhook signature check failed")
	}
	ev, err := ParseWebhookEvent(body)
	if err != nil || ev.Kind != enums.WebhookAccountCredit {
		t.Fatalf("unexpected event: %+v err=%v", ev, err)
	}
	if util.NormalizeNGPhone("0803 123 4567") != "+2348031234567" {
		t.Fatal("NG phone normalization failed")
	}
	if util.MapTransferStatus(200, "00", "Completed", true) != enums.TransferStatusFailed {
		t.Fatal("reversed transfer should be FAILED")
	}
	if _, err := NewMockClient().NameEnquiry(context.Background(), "090286", "0000000000"); !errors.Is(err, exceptions.ErrRecordNotFound) {
		t.Fatalf("expected mock not found, got %v", err)
	}
}
