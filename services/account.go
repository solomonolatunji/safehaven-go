// Package services implements resource-specific SafeHaven MFB API clients.
package services

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/solomonolatunji/safehaven-go/enums"
	"github.com/solomonolatunji/safehaven-go/exceptions"
	"github.com/solomonolatunji/safehaven-go/interfaces"
	"github.com/solomonolatunji/safehaven-go/util"
)

type AccountService struct {
	req            interfaces.Requestor
	mu             sync.Mutex
	accountIDCache map[string]string
}

func NewAccountService(req interfaces.Requestor) *AccountService {
	return &AccountService{req: req, accountIDCache: map[string]string{}}
}

func (s *AccountService) GetAccounts(ctx context.Context, page, limit int, isSubAccount bool) (interfaces.PagedResult[interfaces.AccountRecord], error) {
	if limit <= 0 {
		limit = 100
	}
	q := url.Values{
		"page":         {strconv.Itoa(page)},
		"limit":        {strconv.Itoa(limit)},
		"isSubAccount": {strconv.FormatBool(isSubAccount)},
	}
	var resp interfaces.Envelope[[]interfaces.AccountRecord]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "list accounts", Method: http.MethodGet, Path: "accounts?" + q.Encode()}, &resp)
	if err != nil {
		return interfaces.PagedResult[interfaces.AccountRecord]{}, err
	}
	if err := exceptions.AssertEnvelopeOK("list accounts", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return interfaces.PagedResult[interfaces.AccountRecord]{}, err
	}
	return interfaces.PagedResult[interfaces.AccountRecord]{Data: resp.Data, Pagination: resp.Pagination}, nil
}

func (s *AccountService) GetAccount(ctx context.Context, accountID string) (*interfaces.AccountRecord, error) {
	id := strings.TrimSpace(accountID)
	if id == "" {
		return nil, fmt.Errorf("%w: account ID is required", exceptions.ErrInvalidArgument)
	}
	var resp interfaces.Envelope[interfaces.AccountRecord]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "get account", Method: http.MethodGet, Path: "accounts/" + url.PathEscape(id)}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("get account", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	if resp.Data.BankCode == "" {
		resp.Data.BankCode = s.req.BankCode()
	}
	return &resp.Data, nil
}

func (s *AccountService) GetAccountBalanceDetails(ctx context.Context, accountIDOrNo string) (*interfaces.AccountBalanceDetails, error) {
	accountID := strings.TrimSpace(accountIDOrNo)
	if accountID == "" || accountID == s.req.SettlementAccountNumber() {
		accountID = s.req.SettlementAccountID()
		if accountID == "" {
			var err error
			accountID, err = s.ResolveAccountID(ctx, s.req.SettlementAccountNumber(), false)
			if err != nil {
				return nil, err
			}
		}
	}
	acct, err := s.GetAccount(ctx, accountID)
	if err != nil {
		return nil, err
	}
	return &interfaces.AccountBalanceDetails{
		AccountID:        acct.ID,
		AccountNumber:    acct.AccountNumber,
		AccountName:      acct.AccountName,
		CurrencyCode:     util.FirstNonEmpty(acct.CurrencyCode, "NGN"),
		AvailableBalance: acct.AccountBalance,
		BookBalance:      acct.BookBalance,
		Status:           acct.Status,
	}, nil
}

func (s *AccountService) ResolveAccountID(ctx context.Context, accountNumber string, includeSubAccounts bool) (string, error) {
	target := strings.TrimSpace(accountNumber)
	if target == "" {
		return "", fmt.Errorf("%w: account number is required", exceptions.ErrInvalidArgument)
	}
	s.mu.Lock()
	if hit := s.accountIDCache[target]; hit != "" {
		s.mu.Unlock()
		return hit, nil
	}
	s.mu.Unlock()

	flags := []bool{false}
	if includeSubAccounts {
		flags = []bool{true, false}
	}
	for _, isSub := range flags {
		for page := 0; page < 100; page++ {
			res, err := s.GetAccounts(ctx, page, 100, isSub)
			if err != nil {
				return "", err
			}
			s.mu.Lock()
			for _, acct := range res.Data {
				if num, id := strings.TrimSpace(acct.AccountNumber), strings.TrimSpace(acct.ID); num != "" && id != "" {
					s.accountIDCache[num] = id
				}
			}
			hit := s.accountIDCache[target]
			s.mu.Unlock()
			if hit != "" {
				return hit, nil
			}
			if (res.Pagination.Pages > 0 && page+1 >= int(res.Pagination.Pages)) || (res.Pagination.Pages == 0 && len(res.Data) < 100) {
				break
			}
		}
	}
	return "", fmt.Errorf("%w: account %s", exceptions.ErrRecordNotFound, target)
}

func (s *AccountService) CreateAccount(ctx context.Context, accountType, suffix string, metadata map[string]any) (*interfaces.AccountRecord, error) {
	payload := map[string]any{"accountType": accountType, "suffix": suffix}
	if metadata != nil {
		payload["metadata"] = metadata
	}
	var resp interfaces.Envelope[interfaces.AccountRecord]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "create account", Method: http.MethodPost, Path: "accounts", Payload: payload}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("create account", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

func (s *AccountService) CreateSubAccount(ctx context.Context, req interfaces.SubAccountRequest) (*interfaces.AccountRecord, error) {
	req.PhoneNumber = util.NormalizeNGPhone(req.PhoneNumber)
	var resp interfaces.Envelope[interfaces.AccountRecord]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "create subaccount", Method: http.MethodPost, Path: "accounts/v2/subaccount", Payload: req}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("create subaccount", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	if strings.TrimSpace(resp.Data.AccountNumber) == "" {
		return nil, fmt.Errorf("%w: create subaccount returned empty account number", exceptions.ErrInvalidResponse)
	}
	if resp.Data.BankCode == "" {
		resp.Data.BankCode = s.req.BankCode()
	}
	return &resp.Data, nil
}

func (s *AccountService) CreateCorporateSubAccount(ctx context.Context, req interfaces.CorporateSubAccountRequest) (*interfaces.AccountRecord, error) {
	payload := map[string]any{
		"phoneNumber":               util.NormalizeNGPhone(req.PhoneNumber),
		"emailAddress":              req.EmailAddress,
		"externalReference":         req.ExternalReference,
		"identityType":              enums.IdentityVID,
		"identityId":                req.IdentityID,
		"companyRegistrationNumber": strings.TrimSpace(req.CompanyRegistrationNumber),
		"autoSweep":                 req.AutoSweep,
	}
	if req.AutoSweepDetails != nil {
		payload["autoSweepDetails"] = req.AutoSweepDetails
	}
	if req.CallbackURL != "" {
		payload["callbackUrl"] = req.CallbackURL
	}
	var resp interfaces.Envelope[interfaces.AccountRecord]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "create corporate subaccount", Method: http.MethodPost, Path: "accounts/v2/subaccount", Payload: payload}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("create corporate subaccount", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	if strings.TrimSpace(resp.Data.AccountNumber) == "" {
		return nil, fmt.Errorf("%w: create corporate subaccount returned empty account number", exceptions.ErrInvalidResponse)
	}
	if resp.Data.BankCode == "" {
		resp.Data.BankCode = s.req.BankCode()
	}
	return &resp.Data, nil
}

func (s *AccountService) UpdateSubAccount(ctx context.Context, accountID string, updates map[string]any) (*interfaces.AccountRecord, error) {
	id := strings.TrimSpace(accountID)
	if id == "" {
		return nil, fmt.Errorf("%w: account ID is required", exceptions.ErrInvalidArgument)
	}
	var resp interfaces.Envelope[interfaces.AccountRecord]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "update subaccount", Method: http.MethodPut, Path: "accounts/" + url.PathEscape(id) + "/subaccount", Payload: updates}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("update subaccount", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

func (s *AccountService) UpdateAccountPreferences(ctx context.Context, accountID string, notificationSettings map[string]any) (*interfaces.AccountRecord, error) {
	id := strings.TrimSpace(accountID)
	if id == "" {
		return nil, fmt.Errorf("%w: account ID is required", exceptions.ErrInvalidArgument)
	}
	var resp interfaces.Envelope[interfaces.AccountRecord]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "update account preferences", Method: http.MethodPut, Path: "accounts/" + url.PathEscape(id), Payload: map[string]any{"notificationSettings": notificationSettings}}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("update account preferences", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

func (s *AccountService) GetAccountStatement(ctx context.Context, accountID string, page, limit int, from, to time.Time, entryType string) (interfaces.PagedResult[interfaces.StatementEntry], error) {
	id := strings.TrimSpace(accountID)
	if id == "" {
		return interfaces.PagedResult[interfaces.StatementEntry]{}, fmt.Errorf("%w: account ID is required", exceptions.ErrInvalidArgument)
	}
	if page < 0 {
		return interfaces.PagedResult[interfaces.StatementEntry]{}, fmt.Errorf("%w: statement page cannot be negative", exceptions.ErrInvalidArgument)
	}
	if limit <= 0 {
		limit = 100
	}
	q := url.Values{"page": {strconv.Itoa(page)}, "limit": {strconv.Itoa(limit)}}
	if !from.IsZero() {
		q.Set("fromDate", from.Format("2006-01-02"))
	}
	if !to.IsZero() {
		q.Set("toDate", to.Format("2006-01-02"))
	}
	if t := strings.TrimSpace(entryType); t != "" {
		q.Set("type", t)
	}
	var resp interfaces.Envelope[[]interfaces.StatementEntry]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "account statement", Method: http.MethodGet, Path: "accounts/" + url.PathEscape(id) + "/statement?" + q.Encode()}, &resp)
	if err != nil {
		return interfaces.PagedResult[interfaces.StatementEntry]{}, err
	}
	if err := exceptions.AssertEnvelopeOK("account statement", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return interfaces.PagedResult[interfaces.StatementEntry]{}, err
	}
	return interfaces.PagedResult[interfaces.StatementEntry]{Data: resp.Data, Pagination: resp.Pagination}, nil
}
