package mono

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// newTelcoTestClient returns a Client pointed at a test server that
// captures the request and replies with a standard success envelope.
func newTelcoTestClient(t *testing.T, capture func(r *http.Request)) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if capture != nil {
			capture(r)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":200,"success":true,"message":"ok","data":{}}`))
	}))
	t.Cleanup(server.Close)
	return New("test-key", WithBaseURL(server.URL))
}

func TestTelcoOperations(t *testing.T) {
	tests := []struct {
		name   string
		call   func(c *Client) error
		method string
		path   string
	}{
		{
			name: "TelcoBalances",
			call: func(c *Client) error {
				_, err := c.Telco.TelcoBalances(context.Background(), "123")
				return err
			},
			method: http.MethodGet,
			path:   "/v2/accounts/123/balances",
		},
		{
			name: "TelcoDetails",
			call: func(c *Client) error {
				_, err := c.Telco.TelcoDetails(context.Background(), "123")
				return err
			},
			method: http.MethodGet,
			path:   "/v2/accounts/123",
		},
		{
			name: "TelcoIdentity",
			call: func(c *Client) error {
				_, err := c.Telco.TelcoIdentity(context.Background(), "123")
				return err
			},
			method: http.MethodGet,
			path:   "/v2/accounts/123/identity",
		},
		{
			name: "TelcoLogin",
			call: func(c *Client) error {
				_, err := c.Telco.TelcoLogin(context.Background(), TelcoLoginRequest{Phone: "+2348030000000"})
				return err
			},
			method: http.MethodPost,
			path:   "/v2/telecom/auth",
		},
		{
			name: "TelcoOtpVerification",
			call: func(c *Client) error {
				_, err := c.Telco.TelcoOtpVerification(context.Background(), TelcoOtpVerificationRequest{Phone: "+2348030000000", OTP: "123456"})
				return err
			},
			method: http.MethodPost,
			path:   "/v2/telecom/verify",
		},
		{
			name: "TelcoTokenExchange",
			call: func(c *Client) error {
				_, err := c.Telco.TelcoTokenExchange(context.Background(), TelcoTokenExchangeRequest{Token: "tok"})
				return err
			},
			method: http.MethodPost,
			path:   "/v2/accounts/auth",
		},
		{
			name: "TelcoTransactions",
			call: func(c *Client) error {
				_, err := c.Telco.TelcoTransactions(context.Background(), "123", nil)
				return err
			},
			method: http.MethodGet,
			path:   "/v2/accounts/123/transactions",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath string
			c := newTelcoTestClient(t, func(r *http.Request) {
				gotMethod = r.Method
				gotPath = r.URL.Path
			})
			if err := tt.call(c); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotMethod != tt.method {
				t.Errorf("method = %q, want %q", gotMethod, tt.method)
			}
			if gotPath != tt.path {
				t.Errorf("path = %q, want %q", gotPath, tt.path)
			}
		})
	}
}

func TestTelcoOtpVerificationRequestJSON(t *testing.T) {
	var gotBody []byte
	c := newTelcoTestClient(t, func(r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
	})

	_, err := c.Telco.TelcoOtpVerification(context.Background(), TelcoOtpVerificationRequest{
		Phone: "+2348030000000",
		OTP:   "123456",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var body map[string]any
	if err := json.Unmarshal(gotBody, &body); err != nil {
		t.Fatalf("request body is not valid JSON: %v", err)
	}
	if body["phone"] != "+2348030000000" {
		t.Errorf("phone = %v, want %q", body["phone"], "+2348030000000")
	}
	if body["otp"] != "123456" {
		t.Errorf("otp = %v, want %q", body["otp"], "123456")
	}
	if len(body) != 2 {
		t.Errorf("expected exactly 2 fields, got %d: %v", len(body), body)
	}
}
