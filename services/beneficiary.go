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

type BeneficiaryService struct{ req interfaces.Requestor }

func NewBeneficiaryService(req interfaces.Requestor) *BeneficiaryService {
	return &BeneficiaryService{req: req}
}

func (s *BeneficiaryService) GetBeneficiaries(ctx context.Context) ([]interfaces.BeneficiaryRecord, error) {
	var resp interfaces.Envelope[[]interfaces.BeneficiaryRecord]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "list beneficiaries", Method: http.MethodGet, Path: "transfers/beneficiaries"}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("list beneficiaries", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

func (s *BeneficiaryService) DeleteBeneficiary(ctx context.Context, beneficiaryID string) error {
	id := strings.TrimSpace(beneficiaryID)
	if id == "" {
		return fmt.Errorf("%w: beneficiary ID is required", exceptions.ErrInvalidArgument)
	}
	var resp interfaces.Envelope[any]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{Operation: "delete beneficiary", Method: http.MethodDelete, Path: "transfers/beneficiaries/" + url.PathEscape(id)}, &resp)
	if err != nil {
		return err
	}
	return exceptions.AssertEnvelopeOK("delete beneficiary", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message)
}
