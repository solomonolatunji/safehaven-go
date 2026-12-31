package services

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/solomonolatunji/safehaven-go/exceptions"
	"github.com/solomonolatunji/safehaven-go/interfaces"
	"github.com/solomonolatunji/safehaven-go/util"
)

type TransferService struct{ req interfaces.Requestor }

func NewTransferService(req interfaces.Requestor) *TransferService {
	return &TransferService{req: req}
}

func (s *TransferService) GetBanks(ctx context.Context) ([]interfaces.Bank, error) {
	var resp interfaces.Envelope[[]struct {
		Name       string   `json:"name"`
		RoutingKey string   `json:"routingKey"`
		BankCode   string   `json:"bankCode"`
		CategoryID string   `json:"categoryId"`
		NubanCode  *string  `json:"nubanCode"`
		Alias      []string `json:"alias"`
	}]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "list banks", Method: http.MethodGet, Path: "transfers/banks"}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("list banks", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	banks := make([]interfaces.Bank, len(resp.Data))
	for i, b := range resp.Data {
		banks[i] = interfaces.Bank{Code: util.FirstNonEmpty(b.BankCode, b.RoutingKey), Name: b.Name, RoutingKey: b.RoutingKey, CategoryID: b.CategoryID, NubanCode: b.NubanCode, Alias: b.Alias}
	}
	return banks, nil
}

func (s *TransferService) NameEnquiry(ctx context.Context, bankCode, accountNumber string) (*interfaces.NameEnquiryResult, error) {
	var resp interfaces.Envelope[interfaces.NameEnquiryResult]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{
		Operation: "name enquiry", Method: http.MethodPost, Path: "transfers/name-enquiry",
		Payload: map[string]string{"bankCode": strings.TrimSpace(bankCode), "accountNumber": strings.TrimSpace(accountNumber)},
	}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("name enquiry", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

func (s *TransferService) InitiateTransfer(ctx context.Context, req interfaces.TransferRequest) (*interfaces.TransferResult, error) {
	if strings.TrimSpace(req.DebitAccountNumber) == "" {
		return nil, fmt.Errorf("%w: debitAccountNumber is required", exceptions.ErrInvalidArgument)
	}
	if req.Amount <= 0 {
		return nil, fmt.Errorf("%w: transfer amount must be positive", exceptions.ErrInvalidArgument)
	}
	var resp interfaces.Envelope[interfaces.TransferData]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{
		Operation: "initiate transfer", Method: http.MethodPost, Path: "transfers", Payload: req, MoneyMoving: true,
	}, &resp)
	if err != nil {
		return nil, err
	}
	eff := exceptions.EffectiveStatus(resp.StatusCode, httpResp)
	if err := exceptions.AssertEnvelopeOK("initiate transfer", eff, resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return &interfaces.TransferResult{
		ProviderReference: util.FirstNonEmpty(resp.Data.SessionID, resp.Data.ID),
		Status:            util.MapTransferStatus(eff, util.FirstNonEmpty(resp.Data.ResponseCode, resp.ResponseCode), resp.Data.Status, resp.Data.IsReversed),
		Fee:               resp.Data.Fees,
		Message:           util.FirstNonEmpty(resp.Message, resp.Data.ResponseMessage),
		Raw:               resp.Data,
	}, nil
}

func (s *TransferService) GetTransferStatus(ctx context.Context, lookup interfaces.StatusLookup) (*interfaces.TransferResult, error) {
	if strings.TrimSpace(lookup.SessionID) == "" && strings.TrimSpace(lookup.PaymentReference) == "" {
		return nil, fmt.Errorf("%w: sessionId or paymentReference is required", exceptions.ErrInvalidArgument)
	}
	var resp interfaces.Envelope[interfaces.TransferData]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{
		Operation: "transfer status", Method: http.MethodPost, Path: "transfers/status", Payload: lookup,
	}, &resp)
	if err != nil {
		return nil, err
	}
	eff := exceptions.EffectiveStatus(resp.StatusCode, httpResp)
	hasRecord := util.FirstNonEmpty(resp.Data.ID, resp.Data.SessionID, resp.Data.PaymentReference) != ""
	if eff >= 400 || !hasRecord {
		if err := exceptions.AssertEnvelopeOK("transfer status", eff, resp.ResponseCode, resp.Message); err != nil {
			return nil, err
		}
	}
	return &interfaces.TransferResult{
		ProviderReference: util.FirstNonEmpty(resp.Data.SessionID, resp.Data.ID),
		Status:            util.MapTransferStatus(eff, util.FirstNonEmpty(resp.Data.ResponseCode, resp.ResponseCode), resp.Data.Status, resp.Data.IsReversed),
		Fee:               resp.Data.Fees,
		Message:           util.FirstNonEmpty(resp.Message, resp.Data.ResponseMessage),
		Raw:               resp.Data,
	}, nil
}

func (s *TransferService) GetTransfers(ctx context.Context, params interfaces.ListTransfersParams) (interfaces.PagedResult[interfaces.TransferData], error) {
	limit := params.Limit
	if limit <= 0 {
		limit = 100
	}
	q := url.Values{"page": {strconv.Itoa(params.Page)}, "limit": {strconv.Itoa(limit)}}
	for k, v := range map[string]string{
		"accountId": params.AccountID, "fromDate": params.FromDate, "toDate": params.ToDate, "type": params.Type, "status": params.Status,
	} {
		if clean := strings.TrimSpace(v); clean != "" {
			q.Set(k, clean)
		}
	}
	var resp interfaces.Envelope[[]interfaces.TransferData]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "list transfers", Method: http.MethodGet, Path: "transfers?" + q.Encode()}, &resp)
	if err != nil {
		return interfaces.PagedResult[interfaces.TransferData]{}, err
	}
	if err := exceptions.AssertEnvelopeOK("list transfers", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return interfaces.PagedResult[interfaces.TransferData]{}, err
	}
	return interfaces.PagedResult[interfaces.TransferData]{Data: resp.Data, Pagination: resp.Pagination}, nil
}
