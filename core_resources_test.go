package mono

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestCoreResourceOperations asserts the exact HTTP method and path for the
// Customers, Payments and Misc operations.
func TestCoreResourceOperations(t *testing.T) {
	type op struct {
		name   string
		call   func(c *Client) error
		method string
		path   string
	}
	cases := []op{
		{"CreateACustomerBusiness", func(c *Client) error {
			_, err := c.Customers.CreateACustomerBusiness(context.Background(), CreateCustomerBusinessRequest{Name: "Ada"})
			return err
		}, http.MethodPost, "/v2/customers"},
		{"CreateACustomerIndividual", func(c *Client) error {
			_, err := c.Customers.CreateACustomerIndividual(context.Background(), CreateCustomerIndividualRequest{Name: "Ada"})
			return err
		}, http.MethodPost, "/v2/customers"},
		{"DeleteACustomer", func(c *Client) error {
			_, err := c.Customers.DeleteACustomer(context.Background(), "cust-1")
			return err
		}, http.MethodDelete, "/v2/customers/cust-1"},
		{"FetchAllLinkedAccounts", func(c *Client) error {
			_, err := c.Customers.FetchAllLinkedAccounts(context.Background(), nil)
			return err
		}, http.MethodGet, "/v2/accounts"},
		{"GetAllCustomerTransactions", func(c *Client) error {
			_, err := c.Customers.GetAllCustomerTransactions(context.Background(), "cust-1", nil)
			return err
		}, http.MethodGet, "/v2/customers/cust-1/transactions"},
		{"ListAllCustomers", func(c *Client) error {
			_, err := c.Customers.ListAllCustomers(context.Background(), nil)
			return err
		}, http.MethodGet, "/v2/customers"},
		{"RetrieveACustomer", func(c *Client) error {
			_, err := c.Customers.RetrieveACustomer(context.Background(), "cust-1")
			return err
		}, http.MethodGet, "/v2/customers/cust-1"},
		{"UpdateACustomer", func(c *Client) error {
			_, err := c.Customers.UpdateACustomer(context.Background(), "cust-1", UpdateCustomerRequest{})
			return err
		}, http.MethodPatch, "/v2/customers/cust-1"},
		{"FetchAllPayments", func(c *Client) error {
			_, err := c.Payments.FetchAllPayments(context.Background(), nil)
			return err
		}, http.MethodGet, "/v2/payments/transactions"},
		{"InitiateOnetimePayment", func(c *Client) error {
			_, err := c.Payments.InitiateOnetimePayment(context.Background(), InitiateOnetimePaymentRequest{Reference: "ref-1", Amount: 100})
			return err
		}, http.MethodPost, "/v2/payments/initiate"},
		{"VerifyPaymentStatus", func(c *Client) error {
			_, err := c.Payments.VerifyPaymentStatus(context.Background(), "ref-1", nil)
			return err
		}, http.MethodGet, "/v2/payments/verify/ref-1"},
		{"BankCoverage", func(c *Client) error {
			_, err := c.Misc.BankCoverage(context.Background(), nil)
			return err
		}, http.MethodGet, "/v3/institutions"},
		{"NameEnquiry", func(c *Client) error {
			_, err := c.Misc.NameEnquiry(context.Background(), NameEnquiryRequest{AccountNumber: "0123456789"})
			return err
		}, http.MethodPost, "/v1/misc/verify/account"},
	}
	if len(cases) != 13 {
		t.Fatalf("expected 13 operations, got %d", len(cases))
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var gotMethod, gotPath string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotMethod = r.Method
				gotPath = r.URL.Path
				io.WriteString(w, envelopeOK)
			}))
			defer srv.Close()

			c := newTestClient(t, srv)
			if err := tc.call(c); err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}
			if gotMethod != tc.method || gotPath != tc.path {
				t.Errorf("got %s %s, want %s %s", gotMethod, gotPath, tc.method, tc.path)
			}
		})
	}
}

func TestCreateCustomerBusinessRequestBody(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		io.WriteString(w, envelopeOK)
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	_, err := c.Customers.CreateACustomerBusiness(context.Background(), CreateCustomerBusinessRequest{
		Name:         "Ada Obi",
		Email:        "ada@example.com",
		PhoneNumber:  "+2348000000000",
		BusinessName: "Obi Ltd",
	})
	if err != nil {
		t.Fatalf("CreateACustomerBusiness: %v", err)
	}
	if got["name"] != "Ada Obi" || got["business_name"] != "Obi Ltd" {
		t.Errorf("body = %v", got)
	}
	if _, present := got["rc_number"]; present {
		t.Error("omitted optional field rc_number was sent")
	}
}

func TestInitiateOnetimePaymentRequestBody(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		io.WriteString(w, envelopeOK)
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	_, err := c.Payments.InitiateOnetimePayment(context.Background(), InitiateOnetimePaymentRequest{
		Reference: "ref-1",
		Amount:    150000,
	})
	if err != nil {
		t.Fatalf("InitiateOnetimePayment: %v", err)
	}
	if got["reference"] != "ref-1" || got["amount"] != float64(150000) {
		t.Errorf("body = %v", got)
	}
}

func TestResponseRawDataPreserved(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":200,"success":true,"message":"ok","data":{"id":"cust-1","name":"Ada","unknown_field":{"a":1}}}`)
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	resp, err := c.Customers.RetrieveACustomer(context.Background(), "cust-1")
	if err != nil {
		t.Fatalf("RetrieveACustomer: %v", err)
	}
	if resp.Data.ID != "cust-1" || resp.Data.Name != "Ada" {
		t.Errorf("Data = %+v", resp.Data)
	}
	if string(resp.RawData) == "" {
		t.Error("RawData was not preserved")
	}
	var raw map[string]any
	if err := json.Unmarshal(resp.RawData, &raw); err != nil {
		t.Fatalf("RawData is not valid JSON: %v", err)
	}
	if _, ok := raw["unknown_field"]; !ok {
		t.Error("unknown response field missing from RawData")
	}
}
