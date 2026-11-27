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

func TestDisburseRoutes(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name       string
		call       func(d *Disburse) error
		wantMethod string
		wantPath   string
		wantQuery  QueryParams
	}{
		{
			name: "AddDistributionsToBatch",
			call: func(d *Disburse) error {
				_, err := d.AddDistributionsToBatch(ctx, "batch_123", AddDistributionsToBatchRequest{
					BankCode:      "023",
					AccountNumber: "0123456789",
					Name:          "John Doe",
					Amount:        100000,
				})
				return err
			},
			wantMethod: http.MethodPost,
			wantPath:   "/v3/payments/disburse/disbursements/batch_123/distributions",
		},
		{
			name: "CreateInstantDisbursement",
			call: func(d *Disburse) error {
				_, err := d.CreateInstantDisbursement(ctx, CreateDisbursementRequest{
					BankCode:            "023",
					AccountNumber:       "0123456789",
					Name:                "John Doe",
					Amount:              100000,
					InstantDisbursement: true,
				})
				return err
			},
			wantMethod: http.MethodPost,
			wantPath:   "/v3/payments/disburse/disbursements",
		},
		{
			name: "CreateScheduledDisbursement",
			call: func(d *Disburse) error {
				_, err := d.CreateScheduledDisbursement(ctx, CreateDisbursementRequest{
					BankCode:            "023",
					AccountNumber:       "0123456789",
					Name:                "John Doe",
					Amount:              100000,
					ExpectedArrivalDate: "2026-01-31",
				})
				return err
			},
			wantMethod: http.MethodPost,
			wantPath:   "/v3/payments/disburse/disbursements",
		},
		{
			name: "CreateSourceAccount",
			call: func(d *Disburse) error {
				_, err := d.CreateSourceAccount(ctx, CreateSourceAccountRequest{
					BankCode:      "023",
					AccountNumber: "0123456789",
					Name:          "payouts",
				})
				return err
			},
			wantMethod: http.MethodPost,
			wantPath:   "/v3/payments/disburse/source-accounts",
		},
		{
			name: "DeleteDistributionInBatch",
			call: func(d *Disburse) error {
				_, err := d.DeleteDistributionInBatch(ctx, "batch_123", "dist_456")
				return err
			},
			wantMethod: http.MethodDelete,
			wantPath:   "/v3/payments/disburse/disbursements/batch_123/distributions/dist_456",
		},
		{
			name: "FetchADisbursement",
			call: func(d *Disburse) error {
				_, err := d.FetchADisbursement(ctx, "batch_123")
				return err
			},
			wantMethod: http.MethodGet,
			wantPath:   "/v3/payments/disburse/disbursements/batch_123",
		},
		{
			name: "FetchASingleDistribution",
			call: func(d *Disburse) error {
				_, err := d.FetchASingleDistribution(ctx, "batch_123", "dist_456")
				return err
			},
			wantMethod: http.MethodGet,
			wantPath:   "/v3/payments/disburse/disbursements/batch_123/distributions/dist_456",
		},
		{
			name: "FetchAllDisbursements",
			call: func(d *Disburse) error {
				_, err := d.FetchAllDisbursements(ctx, nil)
				return err
			},
			wantMethod: http.MethodGet,
			wantPath:   "/v3/payments/disburse/disbursements",
		},
		{
			name: "FetchAllDistributionsInBatch",
			call: func(d *Disburse) error {
				_, err := d.FetchAllDistributionsInBatch(ctx, "batch_123", nil)
				return err
			},
			wantMethod: http.MethodGet,
			wantPath:   "/v3/payments/disburse/disbursements/batch_123/distributions",
		},
		{
			name: "FetchAllSourceAccounts",
			call: func(d *Disburse) error {
				_, err := d.FetchAllSourceAccounts(ctx, nil)
				return err
			},
			wantMethod: http.MethodGet,
			wantPath:   "/v3/payments/disburse/source-accounts",
		},
		{
			name: "FetchSourceAccount",
			call: func(d *Disburse) error {
				_, err := d.FetchSourceAccount(ctx, "account_123")
				return err
			},
			wantMethod: http.MethodGet,
			wantPath:   "/v3/payments/disburse/source-accounts/account_123",
		},
		{
			name: "TransitionDisbursement",
			call: func(d *Disburse) error {
				_, err := d.TransitionDisbursement(ctx, "batch_123", TransitionDisbursementRequest{Action: "submit"})
				return err
			},
			wantMethod: http.MethodPost,
			wantPath:   "/v3/payments/disburse/disbursements/batch_123/transition",
		},
		{
			name: "UpdateDistributionInBatch",
			call: func(d *Disburse) error {
				name := "John Doe"
				_, err := d.UpdateDistributionInBatch(ctx, "batch_123", "dist_456", UpdateDistributionRequest{Name: &name})
				return err
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/v3/payments/disburse/disbursements/batch_123/distributions/dist_456",
		},
		{
			name: "UpdateSourceAccount",
			call: func(d *Disburse) error {
				_, err := d.UpdateSourceAccount(ctx, "account_123", UpdateSourceAccountRequest{Active: true})
				return err
			},
			wantMethod: http.MethodPut,
			wantPath:   "/v3/payments/disburse/source-accounts/account_123/status",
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
			if err := tc.call(client.Disburse); err != nil {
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

func TestCreateInstantDisbursementRequestBody(t *testing.T) {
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
	_, err := client.Disburse.CreateInstantDisbursement(context.Background(), CreateDisbursementRequest{
		BankCode:            "023",
		AccountNumber:       "0123456789",
		Name:                "John Doe",
		Amount:              100000,
		Narration:           "payout",
		InstantDisbursement: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := map[string]any{
		"bank_code":            "023",
		"account_number":       "0123456789",
		"name":                 "John Doe",
		"amount":               float64(100000),
		"narration":            "payout",
		"instant_disbursement": true,
	}
	for key, value := range want {
		if got := gotBody[key]; got != value {
			t.Errorf("body[%q] = %v, want %v", key, got, value)
		}
	}
}
