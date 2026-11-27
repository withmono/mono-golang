package mono

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestParseWebhookEventValid(t *testing.T) {
	body := []byte(`{"event":"payment.completed","data":{"reference":"ref-1","amount":100}}`)
	event, err := ParseWebhookEvent(body)
	if err != nil {
		t.Fatalf("ParseWebhookEvent: %v", err)
	}
	if event.Event != "payment.completed" {
		t.Errorf("Event = %q, want payment.completed", event.Event)
	}
	if event.Data["reference"] != "ref-1" {
		t.Errorf("Data[reference] = %v, want ref-1", event.Data["reference"])
	}
	if event.Data["amount"] != float64(100) {
		t.Errorf("Data[amount] = %v, want 100", event.Data["amount"])
	}
	if string(event.Raw) != string(body) {
		t.Errorf("Raw = %s, want the full raw payload", event.Raw)
	}
	if !json.Valid(event.Raw) {
		t.Error("Raw is not valid JSON")
	}
}

func TestParseWebhookEventTypeFallback(t *testing.T) {
	body := []byte(`{"type":"customer.created","data":{"id":"cust-1"}}`)
	event, err := ParseWebhookEvent(body)
	if err != nil {
		t.Fatalf("ParseWebhookEvent: %v", err)
	}
	if event.Event != "customer.created" {
		t.Errorf("Event = %q, want customer.created (from type fallback)", event.Event)
	}
	if event.Data["id"] != "cust-1" {
		t.Errorf("Data[id] = %v, want cust-1", event.Data["id"])
	}
}

func TestParseWebhookEventMissingData(t *testing.T) {
	event, err := ParseWebhookEvent([]byte(`{"event":"customer.created"}`))
	if err != nil {
		t.Fatalf("ParseWebhookEvent: %v", err)
	}
	if event.Data == nil {
		t.Error("Data is nil, want an empty (non-nil) map")
	}
	if len(event.Data) != 0 {
		t.Errorf("Data = %v, want an empty map", event.Data)
	}
}

func TestParseWebhookEventNonObjectData(t *testing.T) {
	event, err := ParseWebhookEvent([]byte(`{"event":"customer.created","data":42}`))
	if err != nil {
		t.Fatalf("ParseWebhookEvent: %v", err)
	}
	if event.Data == nil {
		t.Error("Data is nil, want an empty (non-nil) map")
	}
	if len(event.Data) != 0 {
		t.Errorf("Data = %v, want an empty map for non-object data", event.Data)
	}
}

func TestParseWebhookEventInvalidJSON(t *testing.T) {
	if _, err := ParseWebhookEvent([]byte(`not json`)); err == nil {
		t.Fatal("expected an error for invalid JSON")
	}
}

func TestDispatcherRoutesToCorrectHandler(t *testing.T) {
	var handled []string
	d := NewWebhookDispatcher().
		Register("payment.completed", func(e WebhookEvent) error {
			handled = append(handled, e.Event)
			return nil
		}).
		Register("customer.created", func(e WebhookEvent) error {
			handled = append(handled, e.Event)
			return nil
		})

	event, err := d.Dispatch([]byte(`{"event":"customer.created","data":{"id":"cust-1"}}`))
	if err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	if event.Event != "customer.created" {
		t.Errorf("Event = %q, want customer.created", event.Event)
	}
	if len(handled) != 1 || handled[0] != "customer.created" {
		t.Errorf("handled = %v, want only customer.created", handled)
	}
}

func TestDispatcherUnregisteredEvent(t *testing.T) {
	called := false
	d := NewWebhookDispatcher().Register("other.event", func(WebhookEvent) error {
		called = true
		return nil
	})

	event, err := d.Dispatch([]byte(`{"event":"unknown.event","data":{}}`))
	if err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	if event == nil || event.Event != "unknown.event" {
		t.Errorf("event = %+v, want the parsed event with a nil error", event)
	}
	if called {
		t.Error("handler for a different event was called")
	}
}

func TestDispatcherHandlerErrorPropagates(t *testing.T) {
	handlerErr := errors.New("handler boom")
	d := NewWebhookDispatcher().Register("payment.completed", func(WebhookEvent) error {
		return handlerErr
	})

	event, err := d.Dispatch([]byte(`{"event":"payment.completed","data":{}}`))
	if !errors.Is(err, handlerErr) {
		t.Errorf("err = %v, want the handler error to propagate", err)
	}
	if event != nil {
		t.Errorf("event = %+v, want nil when the handler fails", event)
	}
}

func TestHandleInvalidSignature(t *testing.T) {
	called := false
	d := NewWebhookDispatcher().Register("payment.completed", func(WebhookEvent) error {
		called = true
		return nil
	})

	body := []byte(`{"event":"payment.completed","data":{"reference":"ref-1"}}`)
	event, err := d.Handle("whsec_test", "deadbeef", body)
	if !errors.Is(err, ErrInvalidSignature) {
		t.Errorf("err = %v, want ErrInvalidSignature", err)
	}
	if event != nil {
		t.Errorf("event = %+v, want nil for an invalid signature", event)
	}
	if called {
		t.Error("handler was called despite an invalid signature")
	}
}

func TestHandleValidSignature(t *testing.T) {
	var handledEvent string
	d := NewWebhookDispatcher().Register("payment.completed", func(e WebhookEvent) error {
		handledEvent = e.Event
		return nil
	})

	body := []byte(`{"event":"payment.completed","data":{"reference":"ref-1"}}`)
	sig := sign(t, string(body), "whsec_test")
	event, err := d.Handle("whsec_test", sig, body)
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if event.Event != "payment.completed" {
		t.Errorf("Event = %q, want payment.completed", event.Event)
	}
	if handledEvent != "payment.completed" {
		t.Errorf("handler event = %q, want payment.completed", handledEvent)
	}
}
