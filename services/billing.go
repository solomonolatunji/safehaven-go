package services

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/solomonolatunji/safehaven-go/exceptions"
	"github.com/solomonolatunji/safehaven-go/interfaces"
)

type BillingService struct{ req interfaces.Requestor }

func NewBillingService(req interfaces.Requestor) *BillingService {
	return &BillingService{req: req}
}

func (s *BillingService) GetServices(ctx context.Context) ([]map[string]any, error) {
	var resp interfaces.Envelope[[]map[string]any]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "get vas services", Method: http.MethodGet, Path: "vas/services"}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("get vas services", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

func (s *BillingService) GetService(ctx context.Context, billableID string) (map[string]any, error) {
	id := strings.TrimSpace(billableID)
	if id == "" {
		return nil, fmt.Errorf("%w: billable ID is required", exceptions.ErrInvalidArgument)
	}
	var resp interfaces.Envelope[map[string]any]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "get vas service", Method: http.MethodGet, Path: "vas/service/" + url.PathEscape(id)}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("get vas service", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

func (s *BillingService) GetServiceCategories(ctx context.Context, billableID string) ([]map[string]any, error) {
	id := strings.TrimSpace(billableID)
	if id == "" {
		return nil, fmt.Errorf("%w: billable ID is required", exceptions.ErrInvalidArgument)
	}
	var resp interfaces.Envelope[[]map[string]any]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "get vas service categories", Method: http.MethodGet, Path: "vas/service/" + url.PathEscape(id) + "/service-categories"}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("get vas service categories", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

func (s *BillingService) GetCategoryProducts(ctx context.Context, categoryID string) ([]map[string]any, error) {
	id := strings.TrimSpace(categoryID)
	if id == "" {
		return nil, fmt.Errorf("%w: category ID is required", exceptions.ErrInvalidArgument)
	}
	var resp interfaces.Envelope[[]map[string]any]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "get vas category products", Method: http.MethodGet, Path: "vas/service-category/" + url.PathEscape(id) + "/products"}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("get vas category products", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

func (s *BillingService) VerifyBillable(ctx context.Context, serviceCategoryID, entityNumber string) (map[string]any, error) {
	var resp interfaces.Envelope[map[string]any]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "verify vas billable", Method: http.MethodPost, Path: "vas/verify", Payload: map[string]string{"serviceCategoryId": serviceCategoryID, "entityNumber": entityNumber}}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("verify vas billable", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

func (s *BillingService) PayUtilityBill(ctx context.Context, payload map[string]any) (map[string]any, error) {
	return s.postVAS(ctx, "pay utility bill", "vas/pay/utility", payload)
}

func (s *BillingService) PurchaseAirtime(ctx context.Context, payload map[string]any) (map[string]any, error) {
	return s.postVAS(ctx, "purchase airtime", "vas/pay/airtime", payload)
}

func (s *BillingService) PurchaseDataBundle(ctx context.Context, payload map[string]any) (map[string]any, error) {
	return s.postVAS(ctx, "purchase data bundle", "vas/pay/data", payload)
}

func (s *BillingService) PurchaseCableTVSubscription(ctx context.Context, payload map[string]any) (map[string]any, error) {
	return s.postVAS(ctx, "purchase cable tv", "vas/pay/cable-tv", payload)
}

func (s *BillingService) postVAS(ctx context.Context, op, path string, payload map[string]any) (map[string]any, error) {
	var resp interfaces.Envelope[map[string]any]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: op, Method: http.MethodPost, Path: path, Payload: payload, MoneyMoving: true}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK(op, exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

func (s *BillingService) GetTransactions(ctx context.Context) ([]map[string]any, error) {
	var resp interfaces.Envelope[[]map[string]any]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "get vas transactions", Method: http.MethodGet, Path: "vas/transactions"}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("get vas transactions", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

func (s *BillingService) GetTransaction(ctx context.Context, transactionID string) (map[string]any, error) {
	id := strings.TrimSpace(transactionID)
	if id == "" {
		return nil, fmt.Errorf("%w: transaction ID is required", exceptions.ErrInvalidArgument)
	}
	var resp interfaces.Envelope[map[string]any]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "get vas transaction", Method: http.MethodGet, Path: "vas/transaction/" + url.PathEscape(id)}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("get vas transaction", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return resp.Data, nil
}
