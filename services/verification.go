package services

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/solomonolatunji/safehaven-go/enums"
	"github.com/solomonolatunji/safehaven-go/exceptions"
	"github.com/solomonolatunji/safehaven-go/interfaces"
	"github.com/solomonolatunji/safehaven-go/util"
)

type VerificationService struct{ req interfaces.Requestor }

func NewVerificationService(req interfaces.Requestor) *VerificationService {
	return &VerificationService{req: req}
}

func (s *VerificationService) InitiateVerification(ctx context.Context, idType enums.IdentityType, number, debitAccountNumber string, async bool) (*interfaces.IdentityInitiationResult, error) {
	if idType == "" {
		idType = enums.IdentityBVN
	}
	debit := util.FirstNonEmpty(debitAccountNumber, s.req.SettlementAccountNumber())
	if debit == "" {
		return nil, fmt.Errorf("%w: debitAccountNumber is required for identity verification", exceptions.ErrInvalidArgument)
	}
	var resp interfaces.Envelope[struct {
		ID                string `json:"_id"`
		IDAlt             string `json:"id"`
		IdentityID        string `json:"identityId"`
		MaskedPhone       string `json:"maskedPhone"`
		MaskedPhoneNumber string `json:"maskedPhoneNumber"`
		Phone             string `json:"phone"`
		PhoneNumber       string `json:"phoneNumber"`
	}]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{
		Operation: "initiate verification", Method: http.MethodPost, Path: "identity/v2",
		Payload: map[string]any{"type": idType, "number": strings.TrimSpace(number), "debitAccountNumber": debit, "async": async},
	}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("initiate verification", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	id := util.FirstNonEmpty(resp.Data.ID, resp.Data.IDAlt, resp.Data.IdentityID)
	if id == "" {
		return nil, fmt.Errorf("%w: initiate verification returned empty identity ID", exceptions.ErrInvalidResponse)
	}
	return &interfaces.IdentityInitiationResult{
		IdentityID:  id,
		Message:     util.FirstNonEmpty(resp.Message, "OTP has been sent to your registered mobile number"),
		MaskedPhone: util.FirstNonEmpty(resp.Data.MaskedPhone, resp.Data.MaskedPhoneNumber, resp.Data.Phone, resp.Data.PhoneNumber),
	}, nil
}

func (s *VerificationService) ValidateVerification(ctx context.Context, identityID string, idType enums.IdentityType, otp string) (*interfaces.IdentityValidationResult, error) {
	if idType == "" {
		idType = enums.IdentityBVN
	}
	var resp interfaces.Envelope[map[string]any]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{
		Operation: "validate verification", Method: http.MethodPost, Path: "identity/v2/validate",
		Payload: map[string]any{"identityId": strings.TrimSpace(identityID), "type": idType, "otp": strings.TrimSpace(otp)},
	}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("validate verification", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	data := resp.Data
	details := data
	if pr, ok := data["providerResponse"].(map[string]any); ok {
		details = pr
	}
	getStr := func(m map[string]any, keys ...string) string {
		for _, k := range keys {
			if v, ok := m[k].(string); ok && strings.TrimSpace(v) != "" {
				return strings.TrimSpace(v)
			}
		}
		return ""
	}
	return &interfaces.IdentityValidationResult{
		ID:          getStr(data, "_id", "id", "identityId"),
		Status:      getStr(data, "status"),
		FirstName:   getStr(details, "firstName", "firstname", "first_name"),
		MiddleName:  getStr(details, "middleName", "middlename", "middle_name"),
		LastName:    getStr(details, "lastName", "lastname", "surname", "last_name"),
		DOB:         util.FirstNonEmpty(getStr(details, "dob", "dateOfBirth"), getStr(data, "dob", "dateOfBirth")),
		Phone:       util.FirstNonEmpty(getStr(details, "phone", "phoneNumber"), getStr(data, "phone", "phoneNumber")),
		MaskedPhone: util.FirstNonEmpty(getStr(data, "maskedPhone", "maskedPhoneNumber"), getStr(details, "phone", "phoneNumber")),
		Gender:      util.FirstNonEmpty(getStr(details, "gender"), getStr(data, "gender")),
		Email:       util.FirstNonEmpty(getStr(details, "email"), getStr(data, "email")),
		Raw:         data,
	}, nil
}

func (s *VerificationService) RunCreditCheck(ctx context.Context, req interfaces.CreditCheckRequest) (map[string]any, error) {
	num := strings.TrimSpace(req.Number)
	if len(num) != 11 {
		return nil, fmt.Errorf("%w: a valid 11-digit BVN or NIN is required for credit check", exceptions.ErrInvalidArgument)
	}
	for _, r := range num {
		if r < '0' || r > '9' {
			return nil, fmt.Errorf("%w: a valid 11-digit BVN or NIN is required for credit check", exceptions.ErrInvalidArgument)
		}
	}
	debit := util.FirstNonEmpty(req.DebitAccountNumber, s.req.SettlementAccountNumber())
	if debit == "" {
		return nil, fmt.Errorf("%w: debitAccountNumber is required for credit check", exceptions.ErrInvalidArgument)
	}
	provider := req.Provider
	if provider == "" {
		provider = enums.CreditProviderFirstCentral
	}
	var resp interfaces.Envelope[map[string]any]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{
		Operation: "credit check", Method: http.MethodPost, Path: "identity/v2",
		Payload: map[string]any{"type": enums.IdentityCreditCheck, "number": num, "debitAccountNumber": debit, "provider": provider, "async": req.Async},
	}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("credit check", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

func (s *VerificationService) SendOTP(ctx context.Context, number string) (map[string]any, error) {
	var resp interfaces.Envelope[map[string]any]
	httpResp, err := s.req.DoRequest(ctx, interfaces.RequestOptions{
		Operation: "send identity otp", Method: http.MethodPost, Path: "identity/send-otp", Payload: map[string]string{"number": strings.TrimSpace(number)},
	}, &resp)
	if err != nil {
		return nil, err
	}
	if err := exceptions.AssertEnvelopeOK("send identity otp", exceptions.EffectiveStatus(resp.StatusCode, httpResp), resp.ResponseCode, resp.Message); err != nil {
		return nil, err
	}
	return resp.Data, nil
}
