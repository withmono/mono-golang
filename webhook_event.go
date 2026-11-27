package mono

import (
	"encoding/json"
	"fmt"
)

// WebhookEvent is a parsed Mono webhook delivery.
type WebhookEvent struct {
	// Event is the event type name (top-level "event", falling back to "type").
	Event string
	// Data is the decoded "data" object (empty if absent or not an object).
	Data map[string]any
	// Raw is the full raw payload.
	Raw json.RawMessage
}

// ParseWebhookEvent parses a raw webhook payload into a WebhookEvent.
//
// The payload must be valid JSON. The event name comes from the top-level
// "event" field, falling back to "type" when "event" is absent. If "data"
// is absent or not a JSON object, Data is an empty (non-nil) map.
func ParseWebhookEvent(body []byte) (*WebhookEvent, error) {
	var envelope struct {
		Event string          `json:"event"`
		Type  string          `json:"type"`
		Data  json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("mono: parsing webhook event: %w", err)
	}
	event := &WebhookEvent{
		Event: envelope.Event,
		Data:  map[string]any{},
		Raw:   append(json.RawMessage{}, body...),
	}
	if event.Event == "" {
		event.Event = envelope.Type
	}
	if len(envelope.Data) > 0 {
		var data map[string]any
		if err := json.Unmarshal(envelope.Data, &data); err == nil {
			event.Data = data
		}
	}
	return event, nil
}

// WebhookDispatcher routes parsed webhook events to registered handlers.
type WebhookDispatcher struct {
	handlers map[string]func(WebhookEvent) error
}

// NewWebhookDispatcher creates a WebhookDispatcher with no handlers.
func NewWebhookDispatcher() *WebhookDispatcher {
	return &WebhookDispatcher{handlers: make(map[string]func(WebhookEvent) error)}
}

// Register registers handler for the given event type and returns the
// dispatcher for fluent chaining.
func (d *WebhookDispatcher) Register(eventType string, handler func(WebhookEvent) error) *WebhookDispatcher {
	d.handlers[eventType] = handler
	return d
}

// Dispatch parses body and calls the handler registered for the event's
// name. If no handler is registered for that event, the parsed event is
// returned with a nil error. Handler errors propagate.
func (d *WebhookDispatcher) Dispatch(body []byte) (*WebhookEvent, error) {
	event, err := ParseWebhookEvent(body)
	if err != nil {
		return nil, err
	}
	if handler, ok := d.handlers[event.Event]; ok {
		if err := handler(*event); err != nil {
			return nil, err
		}
	}
	return event, nil
}

// Handle verifies the delivery signature with VerifyWebhookSignature and
// then parses and dispatches the event. It returns (nil, ErrInvalidSignature)
// when the signature check fails.
func (d *WebhookDispatcher) Handle(secret, signature string, body []byte) (*WebhookEvent, error) {
	if !VerifyWebhookSignature(body, secret, signature) {
		return nil, ErrInvalidSignature
	}
	return d.Dispatch(body)
}
