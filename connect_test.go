package mono

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

const connectOKEnvelope = `{"status":200,"success":true,"message":"ok","data":{}}`

// connectTestRecorder captures the last request seen by a test server.
type connectTestRecorder struct {
	method string
	path   string
	body   []byte
}

// newConnectTestServer starts a test server that records the last request's
// method, path, and body, and always replies with the given response body.
func newConnectTestServer(t *testing.T, respBody string) (*httptest.Server, *connectTestRecorder) {
	t.Helper()
	rec := &connectTestRecorder{}
	srv := &httptest.Server{Config: &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		rec.method = req.Method
		rec.path = req.URL.Path
		rec.body, _ = io.ReadAll(req.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, respBody)
	})}}
	// Bind IPv4 loopback explicitly: some sandboxes block IPv6 loopback.
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listening on 127.0.0.1: %v", err)
	}
	srv.Listener = ln
	srv.Start()
	t.Cleanup(srv.Close)
	return srv, rec
}

func requireNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestConnectOperations exercises every Connect operation and asserts the
// exact HTTP method and path the server received.
func TestConnectOperations(t *testing.T) {
	const (
		accountID = "acc_1"
		jobID     = "job_1"
	)

	tests := []struct {
		name   string
		call   func(t *testing.T, c *Connect)
		method string
		path   string
	}{
		{
			name: "Auth/ExchangeToken",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Auth.ExchangeToken(context.Background(), ExchangeTokenRequest{Token: "tok"})
				requireNoError(t, err)
			},
			method: http.MethodPost,
			path:   "/v2/accounts/auth",
		},
		{
			name: "Auth/InitiateAccountLinking",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Auth.InitiateAccountLinking(context.Background(), InitiateAccountLinkingRequest{
					Customer:    ConnectCustomer{ID: "cus_1"},
					Scope:       "auth",
					RedirectURL: "https://example.com/cb",
				})
				requireNoError(t, err)
			},
			method: http.MethodPost,
			path:   "/v2/accounts/initiate",
		},
		{
			name: "Auth/AccountReauthorisation",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Auth.AccountReauthorisation(context.Background(), AccountReauthorisationRequest{
					Account:     accountID,
					Scope:       "reauth",
					RedirectURL: "https://example.com/cb",
				})
				requireNoError(t, err)
			},
			method: http.MethodPost,
			path:   "/v2/accounts/initiate",
		},
		{
			name: "Accounts/AccountBalance",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Accounts.AccountBalance(context.Background(), accountID, nil)
				requireNoError(t, err)
			},
			method: http.MethodGet,
			path:   "/v2/accounts/acc_1/balance",
		},
		{
			name: "Accounts/CreditWorthiness",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Accounts.CreditWorthiness(context.Background(), accountID, CreditWorthinessRequest{})
				requireNoError(t, err)
			},
			method: http.MethodPost,
			path:   "/v2/accounts/acc_1/creditworthiness",
		},
		{
			name: "Accounts/AccountDetails",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Accounts.AccountDetails(context.Background(), accountID)
				requireNoError(t, err)
			},
			method: http.MethodGet,
			path:   "/v2/accounts/acc_1",
		},
		{
			name: "Accounts/GetCustomerAccounts",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Accounts.GetCustomerAccounts(context.Background(), QueryParams{"customer_id": "cus_1"})
				requireNoError(t, err)
			},
			method: http.MethodGet,
			path:   "/v2/accounts",
		},
		{
			name: "Accounts/AccountIdentity",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Accounts.AccountIdentity(context.Background(), accountID, nil)
				requireNoError(t, err)
			},
			method: http.MethodGet,
			path:   "/v2/accounts/acc_1/identity",
		},
		{
			name: "Accounts/Income",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Accounts.Income(context.Background(), accountID, nil)
				requireNoError(t, err)
			},
			method: http.MethodGet,
			path:   "/v2/accounts/acc_1/income",
		},
		{
			name: "Accounts/IncomeRecords",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Accounts.IncomeRecords(context.Background(), accountID, nil)
				requireNoError(t, err)
			},
			method: http.MethodGet,
			path:   "/v2/accounts/acc_1/income-records",
		},
		{
			name: "Accounts/Unlink",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Accounts.Unlink(context.Background(), accountID)
				requireNoError(t, err)
			},
			method: http.MethodPost,
			path:   "/v2/accounts/acc_1/unlink",
		},
		{
			name: "Transactions/Credits",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Transactions.Credits(context.Background(), accountID, nil)
				requireNoError(t, err)
			},
			method: http.MethodGet,
			path:   "/v2/accounts/acc_1/credits",
		},
		{
			name: "Transactions/Debits",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Transactions.Debits(context.Background(), accountID, nil)
				requireNoError(t, err)
			},
			method: http.MethodGet,
			path:   "/v2/accounts/acc_1/debits",
		},
		{
			name: "Transactions/Transactions",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Transactions.Transactions(context.Background(), accountID, nil)
				requireNoError(t, err)
			},
			method: http.MethodGet,
			path:   "/v2/accounts/acc_1/transactions",
		},
		{
			name: "Statements/Statements",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Statements.Statements(context.Background(), accountID, nil)
				requireNoError(t, err)
			},
			method: http.MethodGet,
			path:   "/v2/accounts/acc_1/statement",
		},
		{
			name: "Statements/PollPdfStatus",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Statements.PollPdfStatus(context.Background(), accountID, jobID)
				requireNoError(t, err)
			},
			method: http.MethodGet,
			path:   "/v2/accounts/acc_1/statement/jobs/job_1",
		},
		{
			name: "Enrichment/EnrichmentRecords",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Enrichment.EnrichmentRecords(context.Background(), jobID)
				requireNoError(t, err)
			},
			method: http.MethodGet,
			path:   "/v2/enrichments/record/job_1",
		},
		{
			name: "Enrichment/JobTracker",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Enrichment.JobTracker(context.Background(), jobID)
				requireNoError(t, err)
			},
			method: http.MethodGet,
			path:   "/v2/accounts/jobs/job_1",
		},
		{
			name: "Enrichment/StatementInsights",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Enrichment.StatementInsights(context.Background(), accountID)
				requireNoError(t, err)
			},
			method: http.MethodGet,
			path:   "/v2/accounts/acc_1/statement/insights",
		},
		{
			name: "Enrichment/StatementInsightsRecords",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Enrichment.StatementInsightsRecords(context.Background(), jobID)
				requireNoError(t, err)
			},
			method: http.MethodGet,
			path:   "/v2/enrichments/job_1/statement-insights/records",
		},
		{
			name: "Enrichment/TransactionCategorisation",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Enrichment.TransactionCategorisation(context.Background(), accountID)
				requireNoError(t, err)
			},
			method: http.MethodPost,
			path:   "/v2/accounts/acc_1/transactions/categorise",
		},
		{
			name: "Enrichment/TransactionCategorisationRecords",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Enrichment.TransactionCategorisationRecords(context.Background(), QueryParams{"job_id": jobID})
				requireNoError(t, err)
			},
			method: http.MethodGet,
			path:   "/v1/enrichments/transaction-categorisation/records",
		},
		{
			name: "Enrichment/TransactionCategorisationUpload",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Enrichment.TransactionCategorisationUpload(context.Background())
				requireNoError(t, err)
			},
			method: http.MethodPost,
			path:   "/v2/enrichments/transaction-categorisation",
		},
		{
			name: "Enrichment/TransactionMetadata",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Enrichment.TransactionMetadata(context.Background(), accountID)
				requireNoError(t, err)
			},
			method: http.MethodPost,
			path:   "/v2/accounts/acc_1/transactions/metadata",
		},
		{
			name: "Enrichment/TransactionMetadataRecords",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Enrichment.TransactionMetadataRecords(context.Background(), QueryParams{"job_id": jobID})
				requireNoError(t, err)
			},
			method: http.MethodGet,
			path:   "/v1/enrichments/transaction-metadata/records",
		},
		{
			name: "Enrichment/TransactionMetadataUpload",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Enrichment.TransactionMetadataUpload(context.Background())
				requireNoError(t, err)
			},
			method: http.MethodPost,
			path:   "/v2/enrichments/transaction-metadata",
		},
		{
			name: "Investments/Assets",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Investments.Assets(context.Background(), accountID, nil)
				requireNoError(t, err)
			},
			method: http.MethodGet,
			path:   "/v2/accounts/acc_1/assets",
		},
		{
			name: "Investments/Earnings",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Investments.Earnings(context.Background(), accountID, nil)
				requireNoError(t, err)
			},
			method: http.MethodGet,
			path:   "/v2/accounts/acc_1/earnings",
		},
		{
			name: "Investments/Liabilities",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Investments.Liabilities(context.Background(), accountID, nil)
				requireNoError(t, err)
			},
			method: http.MethodGet,
			path:   "/v2/accounts/acc_1/liabilities",
		},
		{
			name: "Partners/CommitSession",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Partners.CommitSession(context.Background(), CommitSessionRequest{SessionToken: "sess_1"})
				requireNoError(t, err)
			},
			method: http.MethodPost,
			path:   "/v2/connect/commit",
		},
		{
			name: "Partners/CreateAccountLinkingSession",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Partners.CreateAccountLinkingSession(context.Background(), CreateAccountLinkingSessionRequest{
					Institution: "inst_1",
					AuthMethod:  "internet_banking",
					Scope:       "financial_data",
					Customer:    ConnectCustomer{Name: "Jane Doe", Email: "jane@example.com"},
				})
				requireNoError(t, err)
			},
			method: http.MethodPost,
			path:   "/v2/connect/session",
		},
		{
			name: "Partners/Login",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Partners.Login(context.Background(), ConnectLoginRequest{Username: "u", Password: "p"})
				requireNoError(t, err)
			},
			method: http.MethodPost,
			path:   "/v2/connect/login",
		},
		{
			name: "Partners/ReauthLogin",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Partners.ReauthLogin(context.Background(), ConnectReauthLoginRequest{Username: "u", Password: "p"})
				requireNoError(t, err)
			},
			method: http.MethodPost,
			path:   "/v2/connect/reauth/login",
		},
		{
			name: "Partners/ReauthSession",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Partners.ReauthSession(context.Background(), ConnectReauthSessionRequest{Username: "u", Password: "p"})
				requireNoError(t, err)
			},
			method: http.MethodPost,
			path:   "/v2/connect/reauth/session",
		},
		{
			name: "Partners/RetrieveSandboxCredentials",
			call: func(t *testing.T, c *Connect) {
				_, err := c.Partners.RetrieveSandboxCredentials(context.Background())
				requireNoError(t, err)
			},
			method: http.MethodPost,
			path:   "/v2/connect/sandbox",
		},
	}

	if len(tests) != 35 {
		t.Fatalf("expected 35 operations, got %d", len(tests))
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv, rec := newConnectTestServer(t, connectOKEnvelope)
			client := New("test-key", WithBaseURL(srv.URL))
			tc.call(t, client.Connect)

			if rec.method != tc.method {
				t.Errorf("method = %q, want %q", rec.method, tc.method)
			}
			if rec.path != tc.path {
				t.Errorf("path = %q, want %q", rec.path, tc.path)
			}
		})
	}
}

func TestConnectExchangeTokenRequestBody(t *testing.T) {
	srv, rec := newConnectTestServer(t, connectOKEnvelope)
	client := New("test-key", WithBaseURL(srv.URL))

	_, err := client.Connect.Auth.ExchangeToken(context.Background(), ExchangeTokenRequest{Token: "bank-token-123"})
	requireNoError(t, err)

	if got, want := string(rec.body), `{"token":"bank-token-123"}`; got != want {
		t.Errorf("request body = %s, want %s", got, want)
	}
}

func TestConnectCreditWorthinessRequestBody(t *testing.T) {
	srv, rec := newConnectTestServer(t, connectOKEnvelope)
	client := New("test-key", WithBaseURL(srv.URL))

	_, err := client.Connect.Accounts.CreditWorthiness(context.Background(), "acc_1", CreditWorthinessRequest{
		BVN:            "12345678901",
		Principal:      30000000,
		InterestRate:   5,
		Term:           12,
		RunCreditCheck: true,
	})
	requireNoError(t, err)

	var body map[string]any
	if err := json.Unmarshal(rec.body, &body); err != nil {
		t.Fatalf("request body is not valid JSON: %v", err)
	}
	if body["bvn"] != "12345678901" || body["principal"] != float64(30000000) || body["run_credit_check"] != true {
		t.Errorf("body = %v", body)
	}
}

func TestConnectResponseParseUnknownFields(t *testing.T) {
	const data = `{"id":"acc_1","account_number":"0123456789","bank_name":"Test Bank","some_future_field":{"nested":true},"amounts":[100,200]}`
	srv, _ := newConnectTestServer(t, `{"status":200,"success":true,"message":"ok","data":`+data+`}`)
	client := New("test-key", WithBaseURL(srv.URL))

	resp, err := client.Connect.Accounts.AccountDetails(context.Background(), "acc_1")
	requireNoError(t, err)

	if resp.Status != 200 || !resp.Success || resp.Message != "ok" {
		t.Errorf("envelope = (status %d, success %v, message %q)", resp.Status, resp.Success, resp.Message)
	}
	if !bytes.Equal(resp.RawData, []byte(data)) {
		t.Errorf("RawData = %s, want %s", resp.RawData, data)
	}
	var m map[string]any
	if err := json.Unmarshal(resp.Data, &m); err != nil {
		t.Fatalf("unmarshalling data: %v", err)
	}
	if _, ok := m["some_future_field"]; !ok {
		t.Error("unknown field was dropped from the raw data")
	}
}
