package mono

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// newWhatsAppTestClient returns a Client pointed at a test server that
// captures the request and replies with a standard success envelope.
func newWhatsAppTestClient(t *testing.T, capture func(r *http.Request)) *Client {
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

func TestWhatsAppPaymentsOperations(t *testing.T) {
	tests := []struct {
		name   string
		call   func(c *Client) error
		method string
		path   string
	}{
		{
			name: "GetAllBeneficiaries",
			call: func(c *Client) error {
				_, err := c.WhatsAppPayments.GetAllBeneficiaries(context.Background(), nil)
				return err
			},
			method: http.MethodGet,
			path:   "/owo/v1/beneficiaries",
		},
		{
			name: "GetBeneficiary",
			call: func(c *Client) error {
				_, err := c.WhatsAppPayments.GetBeneficiary(context.Background(), "b1")
				return err
			},
			method: http.MethodGet,
			path:   "/owo/v1/beneficiaries/b1",
		},
		{
			name: "Link",
			call: func(c *Client) error {
				_, err := c.WhatsAppPayments.Link(context.Background(), LinkBeneficiaryRequest{Email: "user@example.com"})
				return err
			},
			method: http.MethodPost,
			path:   "/owo/v1/beneficiaries/link",
		},
		{
			name: "Unlink",
			call: func(c *Client) error {
				_, err := c.WhatsAppPayments.Unlink(context.Background(), UnlinkBeneficiaryRequest{BeneficiaryID: "b1"})
				return err
			},
			method: http.MethodPost,
			path:   "/owo/v1/beneficiaries/unlink",
		},
		{
			name: "AllFundRequests",
			call: func(c *Client) error {
				_, err := c.WhatsAppPayments.AllFundRequests(context.Background(), nil)
				return err
			},
			method: http.MethodGet,
			path:   "/owo/v1/fund-requests",
		},
		{
			name: "GetFundingRequestById",
			call: func(c *Client) error {
				_, err := c.WhatsAppPayments.GetFundingRequestById(context.Background(), "fr1")
				return err
			},
			method: http.MethodGet,
			path:   "/owo/v1/fund-requests/fr1",
		},
		{
			name: "InitiateOneTimeFundRequest",
			call: func(c *Client) error {
				_, err := c.WhatsAppPayments.InitiateOneTimeFundRequest(context.Background(), InitiateOneTimeFundRequestRequest{Amount: 10000})
				return err
			},
			method: http.MethodPost,
			path:   "/owo/v1/fund-requests",
		},
		{
			name: "InitiateRecurringFundRequest",
			call: func(c *Client) error {
				_, err := c.WhatsAppPayments.InitiateRecurringFundRequest(context.Background(), InitiateRecurringFundRequestRequest{Amount: 10000, Frequency: "weekly"})
				return err
			},
			method: http.MethodPost,
			path:   "/owo/v1/fund-requests",
		},
		{
			name: "AllFundRequestPayments",
			call: func(c *Client) error {
				_, err := c.WhatsAppPayments.AllFundRequestPayments(context.Background(), "fr1", nil)
				return err
			},
			method: http.MethodGet,
			path:   "/owo/v1/fund-requests/fr1/payments",
		},
		{
			name: "GetASpecificPaymentDetail",
			call: func(c *Client) error {
				_, err := c.WhatsAppPayments.GetASpecificPaymentDetail(context.Background(), "fr1", "p1")
				return err
			},
			method: http.MethodGet,
			path:   "/owo/v1/fund-requests/fr1/payments/p1",
		},
		{
			name: "CheckUserStatus",
			call: func(c *Client) error {
				_, err := c.WhatsAppPayments.CheckUserStatus(context.Background(), nil)
				return err
			},
			method: http.MethodGet,
			path:   "/owo/v1/users/status",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath string
			c := newWhatsAppTestClient(t, func(r *http.Request) {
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

func TestInitiateRecurringFundRequestRequestJSON(t *testing.T) {
	var gotBody []byte
	c := newWhatsAppTestClient(t, func(r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
	})

	_, err := c.WhatsAppPayments.InitiateRecurringFundRequest(context.Background(), InitiateRecurringFundRequestRequest{
		Amount:    150000,
		Currency:  "NGN",
		Narration: "Monthly subscription",
		Email:     "user@example.com",
		Frequency: "monthly",
		Duration:  "recurring",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var body map[string]any
	if err := json.Unmarshal(gotBody, &body); err != nil {
		t.Fatalf("request body is not valid JSON: %v", err)
	}
	if body["amount"] != float64(150000) {
		t.Errorf("amount = %v, want 150000", body["amount"])
	}
	if body["currency"] != "NGN" {
		t.Errorf("currency = %v, want %q", body["currency"], "NGN")
	}
	if body["narration"] != "Monthly subscription" {
		t.Errorf("narration = %v, want %q", body["narration"], "Monthly subscription")
	}
	if body["email"] != "user@example.com" {
		t.Errorf("email = %v, want %q", body["email"], "user@example.com")
	}
	if body["frequency"] != "monthly" {
		t.Errorf("frequency = %v, want %q", body["frequency"], "monthly")
	}
	if body["duration"] != "recurring" {
		t.Errorf("duration = %v, want %q", body["duration"], "recurring")
	}
	if _, ok := body["phone_number"]; ok {
		t.Errorf("phone_number should be omitted when empty, got %v", body["phone_number"])
	}
}
