package services

import (
	"context"
	"net/http"

	"github.com/solomonolatunji/safehaven-go/exceptions"
	"github.com/solomonolatunji/safehaven-go/interfaces"
)

type UssdPaymentService struct{ req interfaces.Requestor }

func NewUssdPaymentService(req interfaces.Requestor) *UssdPaymentService {
	return &UssdPaymentService{req: req}
}

func (s *UssdPaymentService) GetBanks(ctx context.Context) ([]map[string]any, error) {
	var resp interfaces.Envelope[[]map[string]any]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "get ussd banks", Method: http.MethodGet, Path: "ussd-payment/banks"}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("get ussd banks", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

func (s *UssdPaymentService) CreateReference(ctx context.Context, req interfaces.USSDReferenceRequest) (map[string]any, error) {
	var resp interfaces.Envelope[map[string]any]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "create ussd reference", Method: http.MethodPost, Path: "ussd-payment", Payload: req}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("create ussd reference", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return resp.Data, nil
}
