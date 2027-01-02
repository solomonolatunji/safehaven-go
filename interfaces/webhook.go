package interfaces

import "github.com/solomonolatunji/safehaven-go/enums"

// WebhookEvent represents a parsed incoming SafeHaven webhook notification.
type WebhookEvent struct {
	Kind      enums.WebhookEventType `json:"kind"`
	EventType string                 `json:"eventType,omitempty"`
	Type      string                 `json:"type,omitempty"`
	Data      map[string]any         `json:"data"`
}
