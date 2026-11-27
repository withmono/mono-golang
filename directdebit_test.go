package mono

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestDirectDebitRoutes(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name       string
		call       func(d *DirectDebit) error
		wantMethod string
		wantPath   string
		wantQuery  QueryParams
	}{
		{
			name: "BalanceInquiry",
			call: func(d *DirectDebit) error {
				_, err := d.BalanceInquiry(ctx, "mandate_123")
				return err
			},
			wantMethod: http.MethodGet,
			wantPath:   "/v3/payments/mandates/mandate_123/balance-inquiry",
		},
		{
			name: "DebitAccount",
			call: func(d *DirectDebit) error {
				_, err := d.DebitAccount(ctx, "mandate_123", DebitAccountRequest{
					Narration: "salary",
					Amount:    100000,
				})
				return err
			},
			wantMethod: http.MethodPost,
			wantPath:   "/v3/payments/mandates/mandate_123/debit",
		},
		{
			name: "RetrieveAllDebits",
			call: func(d *DirectDebit) error {
				_, err := d.RetrieveAllDebits(ctx, nil)
				return err
			},
			wantMethod: http.MethodGet,
			wantPath:   "/v3/payments/mandates/debits",
		},
		{
			name: "RetrieveADebit",
			call: func(d *DirectDebit) error {
				_, err := d.RetrieveADebit(ctx, "mandate_123", "ref_456")
				return err
			},
			wantMethod: http.MethodGet,
			wantPath:   "/v3/payments/mandates/mandate_123/debits/ref_456",
		},
		{
			name: "FetchAllDebitsForAMandate",
			call: func(d *DirectDebit) error {
				_, err := d.FetchAllDebitsForAMandate(ctx, "mandate_123")
				return err
			},
			wantMethod: http.MethodGet,
			wantPath:   "/v3/payments/mandates/mandate_123/debits",
		},
		{
			name: "CancelAMandate",
			call: func(d *DirectDebit) error {
				_, err := d.CancelAMandate(ctx, "mandate_123")
				return err
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/v3/payments/mandates/mandate_123/cancel",
		},
		{
			name: "CreateAMandate",
			call: func(d *DirectDebit) error {
				_, err := d.CreateAMandate(ctx, CreateMandateRequest{
					Customer:      "customer_123",
					BankCode:      "023",
					AccountNumber: "0123456789",
					Amount:        100000,
				})
				return err
			},
			wantMethod: http.MethodPost,
			wantPath:   "/v3/payments/mandates",
		},
		{
			name: "GetAllMandates",
			call: func(d *DirectDebit) error {
				_, err := d.GetAllMandates(ctx, nil)
				return err
			},
			wantMethod: http.MethodGet,
			wantPath:   "/v3/payments/mandates",
		},
		{
			name: "GetBanks",
			call: func(d *DirectDebit) error {
				_, err := d.GetBanks(ctx)
				return err
			},
			wantMethod: http.MethodGet,
			wantPath:   "/v3/banks/list",
		},
		{
			name: "InitiateMandateAuthorisation",
			call: func(d *DirectDebit) error {
				_, err := d.InitiateMandateAuthorisation(ctx, InitiateMandateAuthorisationRequest{
					MandateID: "mandate_123",
					Amount:    100000,
				})
				return err
			},
			wantMethod: http.MethodPost,
			wantPath:   "/v2/payments/initiate",
		},
		{
			name: "PauseAMandate",
			call: func(d *DirectDebit) error {
				_, err := d.PauseAMandate(ctx, "mandate_123")
				return err
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/v3/payments/mandates/mandate_123/pause",
		},
		{
			name: "ReinstateAMandate",
			call: func(d *DirectDebit) error {
				_, err := d.ReinstateAMandate(ctx, "mandate_123")
				return err
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/v3/payments/mandates/mandate_123/reinstate",
		},
		{
			name: "RetrieveAMandate",
			call: func(d *DirectDebit) error {
				_, err := d.RetrieveAMandate(ctx, "mandate_123")
				return err
			},
			wantMethod: http.MethodGet,
			wantPath:   "/v3/payments/mandates/mandate_123",
		},
		{
			name: "RetrieveAMandateViaReference",
			call: func(d *DirectDebit) error {
				_, err := d.RetrieveAMandateViaReference(ctx, "mandate_123", "ref_456")
				return err
			},
			wantMethod: http.MethodGet,
			wantPath:   "/v3/payments/mandates/mandate_123",
			wantQuery:  QueryParams{"reference": "ref_456"},
		},
		{
			name: "SignedMandateApiReferenceDeprecated",
			call: func(d *DirectDebit) error {
				_, err := d.SignedMandateApiReferenceDeprecated(ctx, CreateMandateRequest{
					Customer:      "customer_123",
					BankCode:      "023",
					AccountNumber: "0123456789",
					Amount:        100000,
				})
				return err
			},
			wantMethod: http.MethodPost,
			wantPath:   "/v3/payments/mandates",
		},
		{
			name: "TogglePartialSweep",
			call: func(d *DirectDebit) error {
				_, err := d.TogglePartialSweep(ctx, "mandate_123", TogglePartialSweepRequest{PartialSweep: true})
				return err
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/v3/payments/mandates/mandate_123/partial-sweep/toggle",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotMethod, gotPath string
			var gotQuery url.Values
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotMethod = r.Method
				gotPath = r.URL.Path
				gotQuery = r.URL.Query()
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"status":200,"success":true,"message":"ok","data":{}}`)
			}))
			defer server.Close()

			client := New("test-key", WithBaseURL(server.URL))
			if err := tc.call(client.DirectDebit); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotMethod != tc.wantMethod {
				t.Errorf("method = %q, want %q", gotMethod, tc.wantMethod)
			}
			if gotPath != tc.wantPath {
				t.Errorf("path = %q, want %q", gotPath, tc.wantPath)
			}
			for key, value := range tc.wantQuery {
				if got := gotQuery.Get(key); got != value {
					t.Errorf("query %q = %q, want %q", key, got, value)
				}
			}
		})
	}
}

func TestCreateAMandateRequestBody(t *testing.T) {
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("decoding request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":200,"success":true,"message":"ok","data":{"id":"mandate_123"}}`)
	}))
	defer server.Close()

	client := New("test-key", WithBaseURL(server.URL))
	_, err := client.DirectDebit.CreateAMandate(context.Background(), CreateMandateRequest{
		Customer:      "customer_123",
		BankCode:      "023",
		AccountNumber: "0123456789",
		Amount:        100000,
		Currency:      "NGN",
		Frequency:     "monthly",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := map[string]any{
		"customer":       "customer_123",
		"bank_code":      "023",
		"account_number": "0123456789",
		"amount":         float64(100000),
		"currency":       "NGN",
		"frequency":      "monthly",
	}
	for key, value := range want {
		if got := gotBody[key]; got != value {
			t.Errorf("body[%q] = %v, want %v", key, got, value)
		}
	}
}

func TestDebitAccountRequestBody(t *testing.T) {
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("decoding request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":200,"success":true,"message":"ok","data":{}}`)
	}))
	defer server.Close()

	client := New("test-key", WithBaseURL(server.URL))
	_, err := client.DirectDebit.DebitAccount(context.Background(), "mandate_123", DebitAccountRequest{
		Narration: "salary",
		Amount:    100000,
		DebitDate: "2026-01-31",
		Customer:  "customer_123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := map[string]any{
		"narration":  "salary",
		"amount":     float64(100000),
		"debit_date": "2026-01-31",
		"customer":   "customer_123",
	}
	for key, value := range want {
		if got := gotBody[key]; got != value {
			t.Errorf("body[%q] = %v, want %v", key, got, value)
		}
	}
}
