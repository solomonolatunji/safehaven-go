package safehaven

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/solomonolatunji/safehaven-go/enums"
	"github.com/solomonolatunji/safehaven-go/exceptions"
	"github.com/solomonolatunji/safehaven-go/interfaces"
)

// VerifyWebhookSignature validates a SafeHaven webhook payload using constant-time HMAC-SHA256
// comparison (supports hex and base64 digests, optional "sha256=" prefix, and optional plain-secret fallback).
func VerifyWebhookSignature(rawBody []byte, providedSignature, secret string, allowPlainSecret bool) bool {
	cleanSecret := strings.TrimSpace(secret)
	cleanSig := strings.TrimSpace(providedSignature)
	if cleanSecret == "" || cleanSig == "" {
		return false
	}
	if allowPlainSecret && hmac.Equal([]byte(cleanSig), []byte(cleanSecret)) {
		return true
	}
	normalized := strings.TrimPrefix(cleanSig, "sha256=")
	mac := hmac.New(sha256.New, []byte(cleanSecret))
	mac.Write(rawBody)
	sum := mac.Sum(nil)

	if hmac.Equal([]byte(strings.ToLower(normalized)), []byte(strings.ToLower(hex.EncodeToString(sum)))) {
		return true
	}
	return hmac.Equal([]byte(normalized), []byte(base64.StdEncoding.EncodeToString(sum)))
}

// ParseWebhookEvent parses a raw SafeHaven webhook JSON payload into a typed WebhookEvent.
func ParseWebhookEvent(rawBody []byte) (*interfaces.WebhookEvent, error) {
	var raw struct {
		EventType string         `json:"eventType"`
		Type      string         `json:"type"`
		Data      map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rawBody, &raw); err != nil {
		return nil, fmt.Errorf("%w: invalid webhook JSON: %v", exceptions.ErrInvalidResponse, err)
	}
	eventType := strings.TrimSpace(raw.EventType)
	typ := strings.TrimSpace(raw.Type)
	kind := enums.WebhookUnknown
	switch {
	case eventType == string(enums.WebhookAccountCredit):
		kind = enums.WebhookAccountCredit
	case eventType == string(enums.WebhookAccountDebit):
		kind = enums.WebhookAccountDebit
	case eventType == string(enums.WebhookOutwardTransfer):
		kind = enums.WebhookOutwardTransfer
	case typ == string(enums.WebhookVirtualAccountTransfer):
		kind = enums.WebhookVirtualAccountTransfer
	}
	if raw.Data == nil {
		raw.Data = map[string]any{}
	}
	return &interfaces.WebhookEvent{Kind: kind, EventType: eventType, Type: typ, Data: raw.Data}, nil
}
