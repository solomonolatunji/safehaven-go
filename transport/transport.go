// Package transport implements OAuth2 token management and resilient HTTP
// request execution for the SafeHaven MFB SDK.
package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/solomonolatunji/safehaven-go/exceptions"
	"github.com/solomonolatunji/safehaven-go/interfaces"
	"golang.org/x/sync/singleflight"
)

const maxResponseBytes = 8 << 20

// Settings holds normalized runtime values consumed by OAuth and Requestor.
type Settings struct {
	BaseURL                 string
	ClientID                string
	CompanyURL              string
	PrivateKey              string
	PrivateKeyPath          string
	ClientAssertion         string
	SettlementAccountNumber string
	SettlementAccountID     string
	BankCode                string
	CallbackURL             string
	AssertionTTL            time.Duration
	TokenExpiryBuffer       time.Duration
	OAuthTimeout            time.Duration
	RequestTimeout          time.Duration
	MaxRateLimitRetries     int
	RetryWait               time.Duration
	MaxRetryAfterWait       time.Duration
}

type tokenResponse struct {
	AccessToken      string `json:"access_token"`
	ExpiresIn        int64  `json:"expires_in"`
	IBSClientID      string `json:"ibs_client_id"`
	IBSClientIDCamel string `json:"ibsClientId"`
	RefreshToken     string `json:"refresh_token"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
	StatusCode       int    `json:"statusCode"`
	Message          string `json:"message"`
}

func (t tokenResponse) effectiveIBSClientID() string {
	if id := strings.TrimSpace(t.IBSClientID); id != "" {
		return id
	}
	return strings.TrimSpace(t.IBSClientIDCamel)
}

type envelopeStatusReader interface {
	EnvelopeStatus() int
}

// GenerateClientAssertion creates a signed RS256 JWT client assertion for SafeHaven OAuth2.
func GenerateClientAssertion(s Settings, ttl time.Duration) (string, error) {
	if ttl <= 0 {
		ttl = s.AssertionTTL
	}
	if !validHTTPURL(s.CompanyURL) || !validHTTPURL(s.BaseURL) {
		return "", fmt.Errorf("%w: companyUrl and baseUrl must be valid HTTP(S) URLs", exceptions.ErrInvalidArgument)
	}
	if s.ClientID == "" {
		return "", exceptions.ErrProviderDisabled
	}
	pemData, err := resolvePrivateKeyPEM(s)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(pemData) == "" {
		return "", fmt.Errorf("%w: safehaven private key is empty", exceptions.ErrProviderDisabled)
	}
	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(pemData))
	if err != nil {
		return "", fmt.Errorf("parse safehaven RSA private key: %w", err)
	}
	now := time.Now().UTC()
	claims := jwt.MapClaims{
		"iss": s.CompanyURL,
		"sub": s.ClientID,
		"aud": s.BaseURL,
		"iat": now.Unix(),
		"exp": now.Add(ttl).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(privateKey)
}

// OAuth manages SafeHaven OAuth2 access tokens with singleflight refresh coalescing
// and refresh_token fallback to client_credentials.
type OAuth struct {
	settings     Settings
	httpClient   *http.Client
	mu           sync.Mutex
	tokenGroup   singleflight.Group
	accessToken  string
	refreshToken string
	ibsClientID  string
	tokenExpiry  time.Time
}

// NewOAuth creates a new token manager using the supplied settings and HTTP client.
func NewOAuth(settings Settings, httpClient *http.Client) *OAuth {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: settings.OAuthTimeout}
	}
	return &OAuth{settings: settings, httpClient: httpClient}
}

// EnsureConfigured checks that minimum OAuth credentials are present.
func (o *OAuth) EnsureConfigured() error {
	if o.settings.ClientID == "" || o.settings.BaseURL == "" {
		return exceptions.ErrProviderDisabled
	}
	if o.settings.PrivateKey == "" && o.settings.PrivateKeyPath == "" && o.settings.ClientAssertion == "" {
		return exceptions.ErrProviderDisabled
	}
	return nil
}

// Invalidate clears the cached access token so the next request refreshes it.
func (o *OAuth) Invalidate() {
	o.mu.Lock()
	o.accessToken = ""
	o.ibsClientID = ""
	o.tokenExpiry = time.Time{}
	o.mu.Unlock()
}

// GetHeaders returns Authorization, ClientID, Accept, and Content-Type headers.
func (o *OAuth) GetHeaders(ctx context.Context) (map[string]string, error) {
	tok, ibs, err := o.GetToken(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]string{
		"Authorization": "Bearer " + tok,
		"ClientID":      ibs,
		"Accept":        "application/json",
		"Content-Type":  "application/json",
	}, nil
}

// GetToken returns a valid cached token pair or coalesces a single refresh request.
func (o *OAuth) GetToken(ctx context.Context) (string, string, error) {
	if err := o.EnsureConfigured(); err != nil {
		return "", "", err
	}
	o.mu.Lock()
	if o.accessToken != "" && o.ibsClientID != "" && time.Now().Before(o.tokenExpiry) {
		tok, ibs := o.accessToken, o.ibsClientID
		o.mu.Unlock()
		return tok, ibs, nil
	}
	o.mu.Unlock()

	type tokenPair struct{ tok, ibs string }
	v, err, _ := o.tokenGroup.Do("oauth_token", func() (any, error) {
		o.mu.Lock()
		if o.accessToken != "" && o.ibsClientID != "" && time.Now().Before(o.tokenExpiry) {
			pair := tokenPair{o.accessToken, o.ibsClientID}
			o.mu.Unlock()
			return pair, nil
		}
		rt := o.refreshToken
		o.mu.Unlock()

		var assertion string
		var err error
		if o.settings.PrivateKey == "" && o.settings.PrivateKeyPath == "" && o.settings.ClientAssertion != "" {
			assertion = o.settings.ClientAssertion
		} else {
			assertion, err = GenerateClientAssertion(o.settings, o.settings.AssertionTTL)
			if err != nil {
				return tokenPair{}, fmt.Errorf("client assertion: %w", err)
			}
		}

		reqCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), o.settings.OAuthTimeout)
		defer cancel()

		var resp tokenResponse
		if rt != "" {
			resp, err = o.exchange(reqCtx, assertion, rt)
			if err != nil {
				resp, err = o.exchange(reqCtx, assertion, "")
			}
		} else {
			resp, err = o.exchange(reqCtx, assertion, "")
		}
		if err != nil {
			return tokenPair{}, err
		}

		ttl := time.Duration(resp.ExpiresIn)*time.Second - o.settings.TokenExpiryBuffer
		if ttl <= 0 {
			ttl = 30 * time.Minute
		}
		o.mu.Lock()
		o.accessToken = resp.AccessToken
		o.ibsClientID = resp.effectiveIBSClientID()
		if resp.RefreshToken != "" {
			o.refreshToken = resp.RefreshToken
		}
		o.tokenExpiry = time.Now().Add(ttl)
		pair := tokenPair{o.accessToken, o.ibsClientID}
		o.mu.Unlock()
		return pair, nil
	})
	if err != nil {
		return "", "", err
	}
	pair := v.(tokenPair)
	return pair.tok, pair.ibs, nil
}

func (o *OAuth) exchange(ctx context.Context, assertion, refreshToken string) (tokenResponse, error) {
	form := url.Values{}
	grantType := "client_credentials"
	if refreshToken != "" {
		grantType = "refresh_token"
		form.Set("refresh_token", refreshToken)
	}
	form.Set("grant_type", grantType)
	form.Set("client_assertion_type", "urn:ietf:params:oauth:client-assertion-type:jwt-bearer")
	form.Set("client_id", o.settings.ClientID)
	form.Set("client_assertion", assertion)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.settings.BaseURL+"/oauth2/token", strings.NewReader(form.Encode()))
	if err != nil {
		return tokenResponse{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	httpResp, err := o.httpClient.Do(req)
	if err != nil {
		return tokenResponse{}, exceptions.ClassifyTransportError("oauth2/token", err, false)
	}
	defer httpResp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(httpResp.Body, maxResponseBytes))
	if err != nil {
		return tokenResponse{}, err
	}

	var resp tokenResponse
	if len(bytes.TrimSpace(body)) > 0 {
		if err := json.Unmarshal(body, &resp); err != nil {
			return tokenResponse{}, fmt.Errorf("%w: oauth token decode (%d): %v", exceptions.ErrInvalidResponse, httpResp.StatusCode, err)
		}
	}
	if httpResp.StatusCode >= 400 && resp.StatusCode == 0 {
		resp.StatusCode = httpResp.StatusCode
	}
	if resp.Error != "" {
		if resp.ErrorDescription != "" {
			return tokenResponse{}, fmt.Errorf("%w: %s: %s", exceptions.ErrAuthFailed, resp.Error, resp.ErrorDescription)
		}
		return tokenResponse{}, fmt.Errorf("%w: %s", exceptions.ErrAuthFailed, resp.Error)
	}
	if resp.StatusCode >= 400 {
		return tokenResponse{}, fmt.Errorf("%w: status %d: %s", exceptions.ErrAuthFailed, resp.StatusCode, resp.Message)
	}
	if strings.TrimSpace(resp.AccessToken) == "" || resp.effectiveIBSClientID() == "" {
		return tokenResponse{}, fmt.Errorf("%w: oauth response is missing access_token or ibs_client_id", exceptions.ErrAuthFailed)
	}
	return resp, nil
}

// Requestor executes authenticated SafeHaven HTTP calls with 401 refresh-once
// and GET-only 429 retry policies.
type Requestor struct {
	settings   Settings
	oauth      *OAuth
	httpClient *http.Client
}

// NewRequestor builds a Requestor implementing interfaces.Requestor.
func NewRequestor(settings Settings, httpClient *http.Client) *Requestor {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: settings.RequestTimeout}
	}
	return &Requestor{
		settings:   settings,
		oauth:      NewOAuth(settings, httpClient),
		httpClient: httpClient,
	}
}

func (r *Requestor) BankCode() string                { return r.settings.BankCode }
func (r *Requestor) SettlementAccountNumber() string { return r.settings.SettlementAccountNumber }
func (r *Requestor) SettlementAccountID() string     { return r.settings.SettlementAccountID }
func (r *Requestor) CallbackURL() string             { return r.settings.CallbackURL }
func (r *Requestor) CompanyURL() string              { return r.settings.CompanyURL }
func (r *Requestor) InvalidateToken()                { r.oauth.Invalidate() }

// AuthHeaders returns cached or freshly refreshed OAuth2 authorization headers.
func (r *Requestor) AuthHeaders(ctx context.Context) (map[string]string, error) {
	return r.oauth.GetHeaders(ctx)
}

// DoRequest sends an authenticated request and unmarshals JSON into out.
func (r *Requestor) DoRequest(ctx context.Context, opts interfaces.RequestOptions, out any) (*http.Response, error) {
	if err := r.oauth.EnsureConfigured(); err != nil {
		return nil, err
	}
	allow429Retry := opts.Method == http.MethodGet && !opts.MoneyMoving
	endpoint := r.settings.BaseURL + "/" + strings.TrimLeft(opts.Path, "/")
	tokenRefreshed := false
	rateRetries := 0

	for {
		headers, err := r.oauth.GetHeaders(ctx)
		if err != nil {
			return nil, fmt.Errorf("safehaven auth: %w", err)
		}
		resetValue(out)

		var bodyReader io.Reader
		if opts.Method != http.MethodGet && opts.Payload != nil {
			encoded, err := json.Marshal(opts.Payload)
			if err != nil {
				return nil, fmt.Errorf("%w: marshal %s: %v", exceptions.ErrInvalidArgument, opts.Operation, err)
			}
			bodyReader = bytes.NewReader(encoded)
		}

		req, err := http.NewRequestWithContext(ctx, opts.Method, endpoint, bodyReader)
		if err != nil {
			return nil, err
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}

		httpResp, err := r.httpClient.Do(req)
		if err != nil {
			return nil, exceptions.ClassifyTransportError(opts.Operation, err, opts.MoneyMoving)
		}
		raw, readErr := io.ReadAll(io.LimitReader(httpResp.Body, maxResponseBytes))
		_ = httpResp.Body.Close()
		if readErr != nil {
			return httpResp, exceptions.ClassifyTransportError(opts.Operation, readErr, opts.MoneyMoving)
		}

		if httpResp.StatusCode == http.StatusUnauthorized && !tokenRefreshed {
			r.oauth.Invalidate()
			tokenRefreshed = true
			continue
		}
		if httpResp.StatusCode == http.StatusTooManyRequests && allow429Retry && rateRetries < r.settings.MaxRateLimitRetries {
			wait := r.rateLimitBackoff(httpResp, rateRetries)
			rateRetries++
			if sleepErr := sleepWithContext(ctx, wait); sleepErr != nil {
				return httpResp, exceptions.ClassifyTransportError(opts.Operation, sleepErr, opts.MoneyMoving)
			}
			continue
		}

		if len(bytes.TrimSpace(raw)) > 0 && out != nil {
			if err := json.Unmarshal(raw, out); err != nil {
				return httpResp, &exceptions.APIError{
					Operation:      opts.Operation,
					StatusCode:     httpResp.StatusCode,
					Message:        fmt.Sprintf("non-JSON response (%d)", httpResp.StatusCode),
					OutcomeUnknown: opts.MoneyMoving,
					Cause:          fmt.Errorf("%w: %v", exceptions.ErrInvalidResponse, err),
				}
			}
		}

		bodyStatus := 0
		if sr, ok := out.(envelopeStatusReader); ok {
			bodyStatus = sr.EnvelopeStatus()
		}
		status := exceptions.EffectiveStatus(bodyStatus, httpResp)
		if status == http.StatusUnauthorized && !tokenRefreshed {
			r.oauth.Invalidate()
			tokenRefreshed = true
			continue
		}
		if status == http.StatusTooManyRequests && allow429Retry && rateRetries < r.settings.MaxRateLimitRetries {
			wait := r.rateLimitBackoff(httpResp, rateRetries)
			rateRetries++
			if sleepErr := sleepWithContext(ctx, wait); sleepErr != nil {
				return httpResp, exceptions.ClassifyTransportError(opts.Operation, sleepErr, opts.MoneyMoving)
			}
			continue
		}
		return httpResp, nil
	}
}

func (r *Requestor) rateLimitBackoff(httpResp *http.Response, attempt int) time.Duration {
	if httpResp != nil {
		if raw := strings.TrimSpace(httpResp.Header.Get("Retry-After")); raw != "" {
			if secs, err := strconv.Atoi(raw); err == nil && secs > 0 {
				return min(time.Duration(secs)*time.Second, r.settings.MaxRetryAfterWait)
			}
		}
	}
	return min(r.settings.RetryWait<<attempt, r.settings.MaxRetryAfterWait)
}

func resolvePrivateKeyPEM(s Settings) (string, error) {
	if s.PrivateKey != "" {
		return s.PrivateKey, nil
	}
	if s.PrivateKeyPath != "" {
		data, err := os.ReadFile(s.PrivateKeyPath)
		if err != nil {
			return "", fmt.Errorf("read safehaven private key file: %w", err)
		}
		return strings.TrimSpace(strings.ReplaceAll(string(data), `\n`, "\n")), nil
	}
	return "", nil
}

func validHTTPURL(raw string) bool {
	parsed, err := url.ParseRequestURI(raw)
	return err == nil && parsed.Host != "" && (parsed.Scheme == "https" || parsed.Scheme == "http")
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func resetValue(v any) {
	if v == nil {
		return
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr && !rv.IsNil() {
		rv.Elem().Set(reflect.Zero(rv.Elem().Type()))
	}
}
