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
				_, err := c.Prove.BlacklistCustomer(context.Background(), BlacklistCustomerRequest{CustomerReference: "ref"})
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
				_, err := c.Prove.InitiateProve(context.Background(), InitiateProveRequest{CustomerReference: "ref"})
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
				_, err := c.Prove.WhitelistCustomer(context.Background(), WhitelistCustomerRequest{CustomerReference: "ref"})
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
		CustomerReference: "ref",
		Email:             "user@example.com",
		PhoneNumber:       "+2348030000000",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var body map[string]any
	if err := json.Unmarshal(gotBody, &body); err != nil {
		t.Fatalf("request body is not valid JSON: %v", err)
	}
	if body["customer_reference"] != "ref" {
		t.Errorf("customer_reference = %v, want %q", body["customer_reference"], "ref")
	}
	if body["email"] != "user@example.com" {
		t.Errorf("email = %v, want %q", body["email"], "user@example.com")
	}
	if body["phone_number"] != "+2348030000000" {
		t.Errorf("phone_number = %v, want %q", body["phone_number"], "+2348030000000")
	}
}

func TestInitiateProveRequestOmitsEmptyOptionals(t *testing.T) {
	var gotBody []byte
	c := newProveTestClient(t, func(r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
	})

	_, err := c.Prove.InitiateProve(context.Background(), InitiateProveRequest{CustomerReference: "ref"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var body map[string]any
	if err := json.Unmarshal(gotBody, &body); err != nil {
		t.Fatalf("request body is not valid JSON: %v", err)
	}
	if len(body) != 1 {
		t.Errorf("expected only customer_reference to be sent, got %d fields: %v", len(body), body)
	}
}
