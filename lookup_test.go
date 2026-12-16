package mono

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// newLookupTestClient builds a client for the test server. The transport uses no
// proxy so requests to 127.0.0.1 are never routed via ambient proxy
// environment variables.
func newLookupTestClient(serverURL string) *Client {
	return New("test-key",
		WithBaseURL(serverURL),
		WithHTTPClient(&http.Client{Transport: &http.Transport{Proxy: nil}}))
}

func newLookupTestServer(t *testing.T, out **http.Request, body *[]byte) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*out = r
		if r.Body != nil {
			raw, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("reading request body: %v", err)
			}
			if body != nil {
				*body = raw
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":200,"success":true,"message":"ok","data":{}}`))
	}))
}

func TestLookupOperations(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		call   func(c *Client) error
	}{
		{
			name:   "AccountNumberLookup",
			method: http.MethodPost,
			path:   "/v3/lookup/account-number",
			call: func(c *Client) error {
				_, err := c.Lookup.AccountNumberLookup(context.Background(), AccountNumberLookupRequest{AccountNumber: "0123456789"})
				return err
			},
		},
		{
			name:   "HouseAddressVerification",
			method: http.MethodPost,
			path:   "/v3/lookup/address",
			call: func(c *Client) error {
				_, err := c.Lookup.HouseAddressVerification(context.Background(), HouseAddressVerificationRequest{Address: "123 Example St"})
				return err
			},
		},
		{
			name:   "BanksListingNip",
			method: http.MethodGet,
			path:   "/v3/lookup/banks",
			call: func(c *Client) error {
				_, err := c.Lookup.BanksListingNip(context.Background(), nil)
				return err
			},
		},
		{
			name:   "CreditHistory",
			method: http.MethodPost,
			path:   "/v3/lookup/credit-history/credit-bureau",
			call: func(c *Client) error {
				_, err := c.Lookup.CreditHistory(context.Background(), "credit-bureau", CreditHistoryRequest{Bvn: "22212345678"})
				return err
			},
		},
		{
			name:   "DriversLicenseLookup",
			method: http.MethodPost,
			path:   "/v3/lookup/driver_license",
			call: func(c *Client) error {
				_, err := c.Lookup.DriversLicenseLookup(context.Background(), DriversLicenseLookupRequest{LicenseNumber: "DL123"})
				return err
			},
		},
		{
			name:   "InternationalPassportLookup",
			method: http.MethodPost,
			path:   "/v3/lookup/passport",
			call: func(c *Client) error {
				_, err := c.Lookup.InternationalPassportLookup(context.Background(), InternationalPassportLookupRequest{PassportNumber: "A1234567"})
				return err
			},
		},
		{
			name:   "MashupLookup",
			method: http.MethodPost,
			path:   "/v3/lookup/mashup",
			call: func(c *Client) error {
				_, err := c.Lookup.MashupLookup(context.Background(), MashupLookupRequest{Bvn: "22212345678"})
				return err
			},
		},
		{
			name:   "PollNinJob",
			method: http.MethodGet,
			path:   "/v3/lookup/nin/job-123/job",
			call: func(c *Client) error {
				_, err := c.Lookup.PollNinJob(context.Background(), "job-123")
				return err
			},
		},
		{
			name:   "NinLookup",
			method: http.MethodPost,
			path:   "/v3/lookup/nin",
			call: func(c *Client) error {
				_, err := c.Lookup.NinLookup(context.Background(), NinLookupRequest{Nin: "12345678901"})
				return err
			},
		},
		{
			name:   "TinLookup",
			method: http.MethodPost,
			path:   "/v3/lookup/tin",
			call: func(c *Client) error {
				_, err := c.Lookup.TinLookup(context.Background(), TinLookupRequest{Number: "TIN123"})
				return err
			},
		},
		{
			name:   "FetchBvnDetails",
			method: http.MethodPost,
			path:   "/v3/lookup/bvn/details",
			call: func(c *Client) error {
				_, err := c.Lookup.Bvn.FetchBvnDetails(context.Background(), FetchBvnDetailsRequest{})
				return err
			},
		},
		{
			name:   "FetchBvnDetailsLegacy",
			method: http.MethodPost,
			path:   "/v3/lookup/bvn",
			call: func(c *Client) error {
				_, err := c.Lookup.Bvn.FetchBvnDetailsLegacy(context.Background(), FetchBvnDetailsLegacyRequest{Bvn: "22212345678"})
				return err
			},
		},
		{
			name:   "InitiateBvnLookup",
			method: http.MethodPost,
			path:   "/v3/lookup/bvn/initiate",
			call: func(c *Client) error {
				_, err := c.Lookup.Bvn.InitiateBvnLookup(context.Background(), InitiateBvnLookupRequest{Bvn: "22212345678"})
				return err
			},
		},
		{
			name:   "VerifyBvnOtp",
			method: http.MethodPost,
			path:   "/v3/lookup/bvn/verify",
			call: func(c *Client) error {
				_, err := c.Lookup.Bvn.VerifyBvnOtp(context.Background(), VerifyBvnOtpRequest{Method: "email"})
				return err
			},
		},
		{
			name:   "LookupABusiness",
			method: http.MethodGet,
			path:   "/v3/lookup/cac",
			call: func(c *Client) error {
				_, err := c.Lookup.Cac.LookupABusiness(context.Background(), nil)
				return err
			},
		},
		{
			name:   "LookupChangeOfName",
			method: http.MethodGet,
			path:   "/v3/lookup/cac/company/comp-1/change-of-name",
			call: func(c *Client) error {
				_, err := c.Lookup.Cac.LookupChangeOfName(context.Background(), "comp-1", nil)
				return err
			},
		},
		{
			name:   "LookupTheDirectors",
			method: http.MethodGet,
			path:   "/v3/lookup/cac/company/comp-1/directors",
			call: func(c *Client) error {
				_, err := c.Lookup.Cac.LookupTheDirectors(context.Background(), "comp-1", nil)
				return err
			},
		},
		{
			name:   "LookupPreviousAddress",
			method: http.MethodGet,
			path:   "/v3/lookup/cac/company/comp-1/previous-address",
			call: func(c *Client) error {
				_, err := c.Lookup.Cac.LookupPreviousAddress(context.Background(), "comp-1", nil)
				return err
			},
		},
		{
			name:   "LookupCompanyProfile",
			method: http.MethodGet,
			path:   "/v3/lookup/cac/profile/RC12345",
			call: func(c *Client) error {
				_, err := c.Lookup.Cac.LookupCompanyProfile(context.Background(), "RC12345", nil)
				return err
			},
		},
		{
			name:   "LookupPersonsWithSignificantControl",
			method: http.MethodGet,
			path:   "/v3/lookup/cac/company/comp-1/psc",
			call: func(c *Client) error {
				_, err := c.Lookup.Cac.LookupPersonsWithSignificantControl(context.Background(), "comp-1", nil)
				return err
			},
		},
		{
			name:   "LookupASecretary",
			method: http.MethodGet,
			path:   "/v3/lookup/cac/company/comp-1/secretary",
			call: func(c *Client) error {
				_, err := c.Lookup.Cac.LookupASecretary(context.Background(), "comp-1", nil)
				return err
			},
		},
		{
			name:   "LookupShareholderDetails",
			method: http.MethodGet,
			path:   "/v3/lookup/cac/company/comp-1",
			call: func(c *Client) error {
				_, err := c.Lookup.Cac.LookupShareholderDetails(context.Background(), "comp-1", nil)
				return err
			},
		},
		{
			name:   "CacStatusReport",
			method: http.MethodGet,
			path:   "/v3/lookup/cac/company/comp-1/status-report",
			call: func(c *Client) error {
				_, err := c.Lookup.Cac.CacStatusReport(context.Background(), "comp-1", nil)
				return err
			},
		},
		{
			name:   "InitiatePhoneNumberNinLookup",
			method: http.MethodPost,
			path:   "/v3/lookup/phone/initiate",
			call: func(c *Client) error {
				_, err := c.Lookup.Phone.InitiatePhoneNumberNinLookup(context.Background(), InitiatePhoneNumberNinLookupRequest{PhoneNumber: "08012345678"})
				return err
			},
		},
		{
			name:   "PhoneNumberNinLookup",
			method: http.MethodPost,
			path:   "/v3/lookup/phone",
			call: func(c *Client) error {
				_, err := c.Lookup.Phone.PhoneNumberNinLookup(context.Background(), PhoneNumberNinLookupRequest{PhoneNumber: "08012345678"})
				return err
			},
		},
		{
			name:   "VerifyPhoneNumberNinOtp",
			method: http.MethodPost,
			path:   "/v3/lookup/phone/verify",
			call: func(c *Client) error {
				_, err := c.Lookup.Phone.VerifyPhoneNumberNinOtp(context.Background(), VerifyPhoneNumberNinOtpRequest{Otp: "123456"})
				return err
			},
		},
		{
			name:   "BatchScreening",
			method: http.MethodPost,
			path:   "/v3/lookup/watchlist/batch",
			call: func(c *Client) error {
				_, err := c.Lookup.Watchlist.BatchScreening(context.Background(), BatchScreeningRequest{Reference: "batch-ref"})
				return err
			},
		},
		{
			name:   "GetAuditLog",
			method: http.MethodGet,
			path:   "/v3/lookup/watchlist/screen-1/audit-log",
			call: func(c *Client) error {
				_, err := c.Lookup.Watchlist.GetAuditLog(context.Background(), "screen-1")
				return err
			},
		},
		{
			name:   "GetScreeningReport",
			method: http.MethodGet,
			path:   "/v3/lookup/watchlist/screen-1/report",
			call: func(c *Client) error {
				_, err := c.Lookup.Watchlist.GetScreeningReport(context.Background(), "screen-1")
				return err
			},
		},
		{
			name:   "GetScreeningResult",
			method: http.MethodGet,
			path:   "/v3/lookup/watchlist/screen-1",
			call: func(c *Client) error {
				_, err := c.Lookup.Watchlist.GetScreeningResult(context.Background(), "screen-1")
				return err
			},
		},
		{
			name:   "StartMonitoring",
			method: http.MethodPost,
			path:   "/v3/lookup/watchlist/monitor",
			call: func(c *Client) error {
				_, err := c.Lookup.Watchlist.StartMonitoring(context.Background(), StartMonitoringRequest{Reference: "monitor-ref"})
				return err
			},
		},
		{
			name:   "StopMonitoring",
			method: http.MethodDelete,
			path:   "/v3/lookup/watchlist/monitor/monitor-1",
			call: func(c *Client) error {
				_, err := c.Lookup.Watchlist.StopMonitoring(context.Background(), "monitor-1")
				return err
			},
		},
		{
			name:   "SubmitScreening",
			method: http.MethodPost,
			path:   "/v3/lookup/watchlist",
			call: func(c *Client) error {
				_, err := c.Lookup.Watchlist.SubmitScreening(context.Background(), SubmitScreeningRequest{Reference: "screen-ref"})
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotRequest *http.Request
			server := newLookupTestServer(t, &gotRequest, nil)
			defer server.Close()

			client := newLookupTestClient(server.URL)
			if err := tt.call(client); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotRequest.Method != tt.method {
				t.Errorf("method = %q, want %q", gotRequest.Method, tt.method)
			}
			if gotRequest.URL.Path != tt.path {
				t.Errorf("path = %q, want %q", gotRequest.URL.Path, tt.path)
			}
		})
	}
}

func TestAccountNumberLookupRequestBody(t *testing.T) {
	var gotRequest *http.Request
	var gotBody []byte
	server := newLookupTestServer(t, &gotRequest, &gotBody)
	defer server.Close()

	client := newLookupTestClient(server.URL)
	_, err := client.Lookup.AccountNumberLookup(context.Background(), AccountNumberLookupRequest{
		AccountNumber: "0123456789",
		BankCode:      "030",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(gotBody, &decoded); err != nil {
		t.Fatalf("request body is not valid JSON: %v", err)
	}
	if decoded["account_number"] != "0123456789" {
		t.Errorf("account_number = %v, want %q", decoded["account_number"], "0123456789")
	}
	if decoded["bank_code"] != "030" {
		t.Errorf("bank_code = %v, want %q", decoded["bank_code"], "030")
	}

	// Omitted optional fields must not be sent.
	_, err = client.Lookup.AccountNumberLookup(context.Background(), AccountNumberLookupRequest{
		AccountNumber: "0123456789",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var omitted map[string]any
	if err := json.Unmarshal(gotBody, &omitted); err != nil {
		t.Fatalf("request body is not valid JSON: %v", err)
	}
	if _, present := omitted["bank_code"]; present {
		t.Error("bank_code should be omitted when empty")
	}
}

func TestFetchBvnDetailsRequestBody(t *testing.T) {
	var gotRequest *http.Request
	var gotBody []byte
	server := newLookupTestServer(t, &gotRequest, &gotBody)
	defer server.Close()

	client := newLookupTestClient(server.URL)
	_, err := client.Lookup.Bvn.FetchBvnDetails(context.Background(), FetchBvnDetailsRequest{
		Otp: "123456",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(gotBody, &decoded); err != nil {
		t.Fatalf("request body is not valid JSON: %v", err)
	}
	if decoded["otp"] != "123456" {
		t.Errorf("otp = %v, want 123456", decoded["otp"])
	}
}

func TestSubmitScreeningRequestBody(t *testing.T) {
	var gotRequest *http.Request
	var gotBody []byte
	server := newLookupTestServer(t, &gotRequest, &gotBody)
	defer server.Close()

	client := newLookupTestClient(server.URL)
	_, err := client.Lookup.Watchlist.SubmitScreening(context.Background(), SubmitScreeningRequest{
		Reference:   "screen-ref",
		Type:        "individual",
		Name:        "Jane Doe",
		Country:     "NG",
		DateOfBirth: "1990-01-01",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var decoded struct {
		Reference   string `json:"reference"`
		Type        string `json:"type"`
		Name        string `json:"name"`
		Country     string `json:"country"`
		DateOfBirth string `json:"date_of_birth"`
	}
	if err := json.Unmarshal(gotBody, &decoded); err != nil {
		t.Fatalf("request body is not valid JSON: %v", err)
	}
	if decoded.Reference != "screen-ref" {
		t.Errorf("reference = %q, want %q", decoded.Reference, "screen-ref")
	}
	if decoded.Type != "individual" {
		t.Errorf("type = %q, want individual", decoded.Type)
	}
	if decoded.Name != "Jane Doe" {
		t.Errorf("name = %q, want Jane Doe", decoded.Name)
	}
	if decoded.Country != "NG" {
		t.Errorf("country = %q, want NG", decoded.Country)
	}
	if decoded.DateOfBirth != "1990-01-01" {
		t.Errorf("date_of_birth = %q, want %q", decoded.DateOfBirth, "1990-01-01")
	}
}
