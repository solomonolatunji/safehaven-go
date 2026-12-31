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

type CheckoutService struct{ req interfaces.Requestor }

func NewCheckoutService(req interfaces.Requestor) *CheckoutService {
	return &CheckoutService{req: req}
}

func (s *CheckoutService) VerifyTransaction(ctx context.Context, referenceCode string) (map[string]any, error) {
	ref := strings.TrimSpace(referenceCode)
	if ref == "" {
		return nil, fmt.Errorf("%w: referenceCode is required", exceptions.ErrInvalidArgument)
	}
	var resp interfaces.Envelope[map[string]any]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "verify checkout transaction", Method: http.MethodGet, Path: "checkout/" + url.PathEscape(ref) + "/verify"}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("verify checkout transaction", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return resp.Data, nil
}
