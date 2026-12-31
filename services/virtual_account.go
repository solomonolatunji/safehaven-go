package services

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/solomonolatunji/safehaven-go/enums"
	"github.com/solomonolatunji/safehaven-go/exceptions"
	"github.com/solomonolatunji/safehaven-go/interfaces"
)

type VirtualAccountService struct{ req interfaces.Requestor }

func NewVirtualAccountService(req interfaces.Requestor) *VirtualAccountService {
	return &VirtualAccountService{req: req}
}

func (s *VirtualAccountService) CreateAccount(ctx context.Context, req interfaces.VirtualAccountRequest) (*interfaces.VirtualAccountRecord, error) {
	if req.Amount <= 0 {
		return nil, fmt.Errorf("%w: virtual account amount must be positive", exceptions.ErrInvalidArgument)
	}
	if req.ValidFor <= 0 {
		req.ValidFor = 900
	}
	if req.AmountControl == "" {
		req.AmountControl = enums.AmountControlFixed
	}
	if strings.TrimSpace(req.CallbackURL) == "" {
		req.CallbackURL = s.req.CallbackURL()
	}
	if strings.TrimSpace(req.CallbackURL) == "" && s.req.CompanyURL() != "" {
		req.CallbackURL = s.req.CompanyURL() + "/webhooks/safehaven"
	}
	if strings.TrimSpace(req.CallbackURL) == "" {
		return nil, fmt.Errorf("%w: callbackUrl is required", exceptions.ErrInvalidArgument)
	}
	if req.SettlementAccount == nil {
		if s.req.SettlementAccountNumber() == "" {
			return nil, fmt.Errorf("%w: settlement account number is required", exceptions.ErrInvalidArgument)
		}
		req.SettlementAccount = &interfaces.SettlementAccount{BankCode: s.req.BankCode(), AccountNumber: s.req.SettlementAccountNumber()}
	}
	var resp interfaces.Envelope[interfaces.VirtualAccountRecord]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "create virtual account", Method: http.MethodPost, Path: "virtual-accounts", Payload: req}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("create virtual account", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	if strings.TrimSpace(resp.Data.AccountNumber) == "" {
		return nil, fmt.Errorf("%w: create virtual account returned empty account number", exceptions.ErrInvalidResponse)
	}
	if resp.Data.BankCode == "" {
		resp.Data.BankCode = s.req.BankCode()
	}
	return &resp.Data, nil
}

func (s *VirtualAccountService) GetAccount(ctx context.Context, id string) (*interfaces.VirtualAccountRecord, error) {
	clean := strings.TrimSpace(id)
	if clean == "" {
		return nil, fmt.Errorf("%w: virtual account ID is required", exceptions.ErrInvalidArgument)
	}
	var resp interfaces.Envelope[interfaces.VirtualAccountRecord]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "get virtual account", Method: http.MethodGet, Path: "virtual-accounts/" + url.PathEscape(clean)}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("get virtual account", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	if resp.Data.BankCode == "" {
		resp.Data.BankCode = s.req.BankCode()
	}
	return &resp.Data, nil
}

func (s *VirtualAccountService) UpdateAccount(ctx context.Context, id string, updates map[string]any) (*interfaces.VirtualAccountRecord, error) {
	clean := strings.TrimSpace(id)
	if clean == "" {
		return nil, fmt.Errorf("%w: virtual account ID is required", exceptions.ErrInvalidArgument)
	}
	var resp interfaces.Envelope[interfaces.VirtualAccountRecord]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "update virtual account", Method: http.MethodPut, Path: "virtual-accounts/" + url.PathEscape(clean), Payload: updates}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("update virtual account", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

func (s *VirtualAccountService) DeleteAccount(ctx context.Context, id string) error {
	clean := strings.TrimSpace(id)
	if clean == "" {
		return fmt.Errorf("%w: virtual account ID is required", exceptions.ErrInvalidArgument)
	}
	var resp interfaces.Envelope[any]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "delete virtual account", Method: http.MethodDelete, Path: "virtual-accounts/" + url.PathEscape(clean)}, &resp)
	if err != nil {
		return err
	}
	return exceptions.AssertEnvelopeOK("delete virtual account", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message)
}

func (s *VirtualAccountService) GetTransferStatus(ctx context.Context, lookup interfaces.StatusLookup) (*interfaces.VirtualAccountTransferStatus, error) {
	if strings.TrimSpace(lookup.SessionID) == "" && strings.TrimSpace(lookup.PaymentReference) == "" {
		return nil, fmt.Errorf("%w: sessionId or paymentReference is required", exceptions.ErrInvalidArgument)
	}
	var resp interfaces.Envelope[interfaces.VirtualAccountTransferStatus]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "virtual account transfer status", Method: http.MethodPost, Path: "virtual-accounts/status", Payload: lookup}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("virtual account transfer status", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

func (s *VirtualAccountService) GetTransaction(ctx context.Context, id string) (*interfaces.VirtualAccountTransferStatus, error) {
	clean := strings.TrimSpace(id)
	if clean == "" {
		return nil, fmt.Errorf("%w: virtual account ID is required", exceptions.ErrInvalidArgument)
	}
	var resp interfaces.Envelope[interfaces.VirtualAccountTransferStatus]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "virtual account transaction", Method: http.MethodGet, Path: "virtual-accounts/" + url.PathEscape(clean) + "/transaction"}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("virtual account transaction", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}
