package mono

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// collectLogEntries decodes the JSON log lines written to buf.
func collectLogEntries(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var entries []map[string]any
	dec := json.NewDecoder(buf)
	for {
		var entry map[string]any
		if err := dec.Decode(&entry); err != nil {
			break
		}
		entries = append(entries, entry)
	}
	return entries
}

func TestLoggingInfoAndRedaction(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, envelopeOK)
	}))
	defer srv.Close()

	c := newTestClient(t, srv, WithLogger(logger))
	if _, err := c.Payments.InitiateOnetimePayment(context.Background(), InitiateOnetimePaymentRequest{Reference: "ref-log", Amount: 100}); err != nil {
		t.Fatalf("InitiateOnetimePayment: %v", err)
	}

	entries := collectLogEntries(t, &buf)
	if len(entries) != 1 {
		t.Fatalf("expected 1 log entry, got %d", len(entries))
	}
	entry := entries[0]
	if entry["method"] != "POST" {
		t.Errorf("method = %v, want POST", entry["method"])
	}
	if entry["path"] != "/v2/payments/initiate" {
		t.Errorf("path = %v, want /v2/payments/initiate", entry["path"])
	}
	if entry["status"] != float64(200) {
		t.Errorf("status = %v, want 200", entry["status"])
	}
	if _, ok := entry["duration_ms"]; !ok {
		t.Error("duration_ms field missing")
	}
	if _, ok := entry["bytes"]; !ok {
		t.Error("bytes field missing")
	}
	output := buf.String()
	if strings.Contains(output, "test-key-123") {
		t.Errorf("log output leaks the API key: %s", output)
	}
}

func TestLoggingPathIncludesQuery(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, envelopeOK)
	}))
	defer srv.Close()

	c := newTestClient(t, srv, WithLogger(logger))
	if _, err := c.Customers.ListAllCustomers(context.Background(), QueryParams{"per_page": "10"}); err != nil {
		t.Fatalf("ListAllCustomers: %v", err)
	}

	entries := collectLogEntries(t, &buf)
	if len(entries) != 1 {
		t.Fatalf("expected 1 log entry, got %d", len(entries))
	}
	path, _ := entries[0]["path"].(string)
	if !strings.HasPrefix(path, "/v2/customers?") || !strings.Contains(path, "per_page=10") {
		t.Errorf("path = %q, want full path including query", path)
	}
}

func TestLoggingDebugBodies(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, envelopeOK)
	}))
	defer srv.Close()

	c := newTestClient(t, srv, WithLogger(logger), WithDebug(true))
	if _, err := c.Payments.InitiateOnetimePayment(context.Background(), InitiateOnetimePaymentRequest{Reference: "ref-debug", Amount: 100}); err != nil {
		t.Fatalf("InitiateOnetimePayment: %v", err)
	}

	entries := collectLogEntries(t, &buf)
	if len(entries) != 2 {
		t.Fatalf("expected 2 log entries (info + debug), got %d", len(entries))
	}
	var debugEntry map[string]any
	for _, entry := range entries {
		if _, ok := entry["request_body"]; ok {
			debugEntry = entry
		}
	}
	if debugEntry == nil {
		t.Fatal("no debug entry with request_body found")
	}
	reqBody, _ := debugEntry["request_body"].(string)
	if !strings.Contains(reqBody, "ref-debug") {
		t.Errorf("request_body = %q, want it to contain the request payload", reqBody)
	}
	respBody, _ := debugEntry["response_body"].(string)
	if !strings.Contains(respBody, "status") {
		t.Errorf("response_body = %q, want it to contain the response payload", respBody)
	}
	if strings.Contains(buf.String(), "test-key-123") {
		t.Errorf("debug log output leaks the API key: %s", buf.String())
	}
}

func TestLoggingNetworkError(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	deadURL := srv.URL
	srv.Close()

	c := New("test-key-123",
		WithBaseURL(deadURL),
		WithHTTPClient(&http.Client{Transport: &http.Transport{Proxy: nil}}),
		WithLogger(logger),
	)
	if _, err := c.Payments.InitiateOnetimePayment(context.Background(), InitiateOnetimePaymentRequest{Reference: "ref-err", Amount: 100}); err == nil {
		t.Fatal("expected a network error")
	}

	entries := collectLogEntries(t, &buf)
	if len(entries) != 1 {
		t.Fatalf("expected 1 log entry, got %d", len(entries))
	}
	entry := entries[0]
	if entry["method"] != "POST" {
		t.Errorf("method = %v, want POST", entry["method"])
	}
	if entry["path"] != "/v2/payments/initiate" {
		t.Errorf("path = %v, want /v2/payments/initiate", entry["path"])
	}
	if _, ok := entry["error"]; !ok {
		t.Error("error field missing")
	}
	if strings.Contains(buf.String(), "test-key-123") {
		t.Errorf("error log output leaks the API key: %s", buf.String())
	}
}

func TestNoLoggingWithoutLogger(t *testing.T) {
	var buf bytes.Buffer
	_ = slog.New(slog.NewJSONHandler(&buf, nil))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, envelopeOK)
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	if _, err := c.Payments.InitiateOnetimePayment(context.Background(), InitiateOnetimePaymentRequest{Reference: "ref-none", Amount: 100}); err != nil {
		t.Fatalf("InitiateOnetimePayment: %v", err)
	}
	if buf.Len() != 0 {
		t.Errorf("unexpected log output without a configured logger: %s", buf.String())
	}
}
