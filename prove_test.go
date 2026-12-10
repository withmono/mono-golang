package mono

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// newProveTestClient returns a Client pointed at a test server that
// captures the request and replies with a standard success envelope.
func newProveTestClient(t *testing.T, capture func(r *http.Request)) *Client {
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

func TestProveOperations(t *testing.T) {
	tests := []struct {
		name   string
		call   func(c *Client) error
		method string
		path   string
	}{
		{
			name: "BlacklistCustomer",
			call: func(c *Client) error {
				_, err := c.Prove.BlacklistCustomer(context.Background(), BlacklistCustomerRequest{Reference: "ref", Reason: "fraud", Code: "104"})
				return err
			},
			method: http.MethodPost,
			path:   "/v1/prove/customers/blacklist",
		},
		{
			name: "FetchAllSharedCustomersDetails",
			call: func(c *Client) error {
				_, err := c.Prove.FetchAllSharedCustomersDetails(context.Background(), nil)
				return err
			},
			method: http.MethodGet,
			path:   "/v1/prove/customers",
		},
		{
			name: "FetchCustomerDetails",
			call: func(c *Client) error {
				_, err := c.Prove.FetchCustomerDetails(context.Background(), "ref")
				return err
			},
			method: http.MethodGet,
			path:   "/v1/prove/customers/ref",
		},
		{
			name: "InitiateProve",
			call: func(c *Client) error {
				_, err := c.Prove.InitiateProve(context.Background(), InitiateProveRequest{
					Customer:    ProveCustomer{Name: "Jane Doe", Phone: "08012345678"},
					Reference:   "ref",
					RedirectURL: "https://example.com/cb",
					KycLevel:    "tier_1",
				})
				return err
			},
			method: http.MethodPost,
			path:   "/v1/prove/initiate",
		},
		{
			name: "RevokeDataAccess",
			call: func(c *Client) error {
				_, err := c.Prove.RevokeDataAccess(context.Background(), "ref")
				return err
			},
			method: http.MethodDelete,
			path:   "/v1/prove/customers/ref",
		},
		{
			name: "WhitelistCustomer",
			call: func(c *Client) error {
				_, err := c.Prove.WhitelistCustomer(context.Background(), WhitelistCustomerRequest{Reference: "ref"})
				return err
			},
			method: http.MethodPost,
			path:   "/v1/prove/customers/whitelist",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath string
			c := newProveTestClient(t, func(r *http.Request) {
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

func TestInitiateProveRequestJSON(t *testing.T) {
	var gotBody []byte
	c := newProveTestClient(t, func(r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
	})

	_, err := c.Prove.InitiateProve(context.Background(), InitiateProveRequest{
		Customer: ProveCustomer{
			Name:     "Jane Doe",
			Phone:    "08012345678",
			Email:    "user@example.com",
			Identity: &ProveIdentity{Type: "bvn", Number: "12345678901"},
		},
		Reference:    "ref",
		RedirectURL:  "https://example.com/cb",
		KycLevel:     "tier_1",
		BankAccounts: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var body map[string]any
	if err := json.Unmarshal(gotBody, &body); err != nil {
		t.Fatalf("request body is not valid JSON: %v", err)
	}
	if body["reference"] != "ref" {
		t.Errorf("reference = %v, want %q", body["reference"], "ref")
	}
	if body["kyc_level"] != "tier_1" {
		t.Errorf("kyc_level = %v, want tier_1", body["kyc_level"])
	}
	if body["bank_accounts"] != true {
		t.Errorf("bank_accounts = %v, want true", body["bank_accounts"])
	}
	customer, _ := body["customer"].(map[string]any)
	if customer["email"] != "user@example.com" || customer["phone"] != "08012345678" {
		t.Errorf("customer = %v", customer)
	}
	identity, _ := customer["identity"].(map[string]any)
	if identity["type"] != "bvn" || identity["number"] != "12345678901" {
		t.Errorf("customer.identity = %v", identity)
	}
}

func TestInitiateProveRequestOmitsEmptyOptionals(t *testing.T) {
	var gotBody []byte
	c := newProveTestClient(t, func(r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
	})

	_, err := c.Prove.InitiateProve(context.Background(), InitiateProveRequest{
		Reference:   "ref",
		RedirectURL: "https://example.com/cb",
		KycLevel:    "tier_1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var body map[string]any
	if err := json.Unmarshal(gotBody, &body); err != nil {
		t.Fatalf("request body is not valid JSON: %v", err)
	}
	for _, key := range []string{"reference", "redirect_url", "kyc_level", "bank_accounts", "customer"} {
		if _, ok := body[key]; !ok {
			t.Errorf("expected %q in body: %v", key, body)
		}
	}
	if _, ok := body["identities"]; ok {
		t.Errorf("identities should be omitted when empty: %v", body)
	}
	customer, _ := body["customer"].(map[string]any)
	if len(customer) != 0 {
		t.Errorf("empty optional customer fields should be omitted, got %v", customer)
	}
}

func TestProveOutputQuery(t *testing.T) {
	var gotPath, gotQuery, rawBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		b, _ := io.ReadAll(r.Body)
		rawBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"successful","message":"ok","data":{}}`))
	}))
	defer srv.Close()

	c := New("test-key", WithBaseURL(srv.URL))
	if _, err := c.Prove.WhitelistCustomer(context.Background(), WhitelistCustomerRequest{
		Reference: "ref",
		Output:    "pdf",
	}); err != nil {
		t.Fatalf("WhitelistCustomer: %v", err)
	}
	if gotPath != "/v1/prove/customers/whitelist" {
		t.Errorf("path = %q", gotPath)
	}
	if gotQuery != "output=pdf" {
		t.Errorf("query = %q, want output=pdf", gotQuery)
	}
	if rawBody != `{"reference":"ref"}` {
		t.Errorf("body = %q, want output not in body", rawBody)
	}

	if _, err := c.Prove.BlacklistCustomer(context.Background(), BlacklistCustomerRequest{
		Reference: "ref",
		Reason:    "fraud",
		Code:      "104",
		Output:    "pdf",
	}); err != nil {
		t.Fatalf("BlacklistCustomer: %v", err)
	}
	if gotPath != "/v1/prove/customers/blacklist" {
		t.Errorf("path = %q", gotPath)
	}
	if gotQuery != "output=pdf" {
		t.Errorf("query = %q, want output=pdf", gotQuery)
	}
	if rawBody != `{"reference":"ref","reason":"fraud","code":"104"}` {
		t.Errorf("body = %q", rawBody)
	}
}
