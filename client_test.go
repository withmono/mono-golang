package mono

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// newTestClient builds a client pointed at the given test server. The HTTP
// client uses a transport with no proxy so ambient proxy environment
// variables never route loopback test traffic.
func newTestClient(t *testing.T, srv *httptest.Server, opts ...Option) *Client {
	t.Helper()
	httpClient := &http.Client{
		Transport: &http.Transport{Proxy: nil},
		Timeout:   DefaultTimeout,
	}
	allOpts := append([]Option{
		WithBaseURL(srv.URL),
		WithHTTPClient(httpClient),
	}, opts...)
	return New("test-key-123", allOpts...)
}

// envelopeOK is the standard success envelope used by tests.
const envelopeOK = `{"status":200,"success":true,"message":"ok","data":{}}`

func TestAuthHeaders(t *testing.T) {
	var gotSecKey, gotContentType, gotAccept string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotSecKey = r.Header.Get("mono-sec-key")
		gotContentType = r.Header.Get("Content-Type")
		gotAccept = r.Header.Get("Accept")
		io.WriteString(w, envelopeOK)
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	if _, err := c.Customers.ListAllCustomers(context.Background(), nil); err != nil {
		t.Fatalf("ListAllCustomers: %v", err)
	}
	if gotSecKey != "test-key-123" {
		t.Errorf("mono-sec-key = %q, want %q", gotSecKey, "test-key-123")
	}
	if gotContentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", gotContentType)
	}
	if gotAccept != "application/json" {
		t.Errorf("Accept = %q, want application/json", gotAccept)
	}
}

func TestBaseURLOverride(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		io.WriteString(w, envelopeOK)
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	if _, err := c.Misc.BankCoverage(context.Background(), nil); err != nil {
		t.Fatalf("BankCoverage: %v", err)
	}
	if gotPath != "/v3/institutions" {
		t.Errorf("path = %q, want /v3/institutions", gotPath)
	}
}

func TestRealtimeHeader(t *testing.T) {
	var withRealtime, withoutRealtime string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-realtime") == "1" {
			withRealtime = r.URL.Path
		} else {
			withoutRealtime = r.URL.Path
		}
		io.WriteString(w, envelopeOK)
	}))
	defer srv.Close()

	ctx := context.Background()
	c := newTestClient(t, srv, WithRealtime())
	if _, err := c.Connect.Accounts.AccountDetails(ctx, "acc-1"); err != nil {
		t.Fatalf("AccountDetails (realtime): %v", err)
	}
	c2 := newTestClient(t, srv)
	if _, err := c2.Connect.Accounts.AccountDetails(ctx, "acc-1"); err != nil {
		t.Fatalf("AccountDetails: %v", err)
	}
	if withRealtime != "/v2/accounts/acc-1" {
		t.Errorf("x-realtime header not sent when enabled (got %q)", withRealtime)
	}
	if withoutRealtime != "/v2/accounts/acc-1" {
		t.Errorf("x-realtime header sent when disabled (got %q)", withoutRealtime)
	}
}

func TestNewPanicsOnEmptyKey(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("New(\"\") did not panic")
		}
	}()
	New("")
}

func TestTimeoutOption(t *testing.T) {
	c := New("key", WithTimeout(7*time.Second))
	if c.http.Timeout != 7*time.Second {
		t.Errorf("timeout = %v, want 7s", c.http.Timeout)
	}
}

func TestAPIKeyNeverInError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		io.WriteString(w, `{"status":500,"success":false,"message":"internal failure"}`)
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	_, err := c.Payments.InitiateOnetimePayment(context.Background(), InitiateOnetimePaymentRequest{Reference: "ref-1", Amount: 100})
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), "test-key-123") {
		t.Errorf("error message leaks the API key: %v", err)
	}
}
