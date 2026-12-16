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
					Distribution: []BatchDistribution{{
						BankCode:      "023",
						AccountNumber: "0123456789",
						Amount:        100000,
					}},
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
					Reference:   "disburse_ref_1",
					Source:      "mandate",
					Account:     "src_123",
					Type:        "instant",
					TotalAmount: 100000,
					Distribution: []DisbursementDistribution{{
						Reference: "dist_ref_1",
						Account:   DisbursementAccount{AccountNumber: "0123456789", BankCode: "023"},
						Amount:    100000,
					}},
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
					Reference:   "disburse_ref_2",
					Source:      "mandate",
					Account:     "src_123",
					Type:        "scheduled",
					TotalAmount: 100000,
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
					App:           "app_123",
					BankCode:      "023",
					AccountNumber: "0123456789",
					Email:         "user@example.com",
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
				bankCode := "023"
				_, err := d.UpdateDistributionInBatch(ctx, "batch_123", "dist_456", UpdateDistributionRequest{
					Distribution: []UpdateDistribution{{BankCode: &bankCode}},
				})
				return err
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/v3/payments/disburse/disbursements/batch_123/distributions/dist_456",
		},
		{
			name: "UpdateSourceAccount",
			call: func(d *Disburse) error {
				_, err := d.UpdateSourceAccount(ctx, "account_123", UpdateSourceAccountRequest{Action: "disable"})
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
				_, _ = fmt.Fprint(w, `{"status":200,"success":true,"message":"ok","data":{}}`)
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
		_, _ = fmt.Fprint(w, `{"status":200,"success":true,"message":"ok","data":{}}`)
	}))
	defer server.Close()

	client := New("test-key", WithBaseURL(server.URL))
	_, err := client.Disburse.CreateInstantDisbursement(context.Background(), CreateDisbursementRequest{
		Reference:   "disburse_ref_1",
		Source:      "mandate",
		Account:     "src_123",
		Type:        "instant",
		TotalAmount: 100000,
		Description: "payout",
		Distribution: []DisbursementDistribution{{
			Reference: "dist_ref_1",
			Account:   DisbursementAccount{AccountNumber: "0123456789", BankCode: "023"},
			Amount:    100000,
			Narration: "payout",
		}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := map[string]any{
		"reference":    "disburse_ref_1",
		"source":       "mandate",
		"account":      "src_123",
		"type":         "instant",
		"total_amount": float64(100000),
		"description":  "payout",
	}
	for key, value := range want {
		if got := gotBody[key]; got != value {
			t.Errorf("body[%q] = %v, want %v", key, got, value)
		}
	}
	distributions, ok := gotBody["distribution"].([]any)
	if !ok || len(distributions) != 1 {
		t.Fatalf("distribution = %v, want one entry", gotBody["distribution"])
	}
	distribution, _ := distributions[0].(map[string]any)
	if distribution["reference"] != "dist_ref_1" || distribution["amount"] != float64(100000) {
		t.Errorf("distribution = %v", distribution)
	}
	account, _ := distribution["account"].(map[string]any)
	if account["account_number"] != "0123456789" || account["bank_code"] != "023" {
		t.Errorf("distribution.account = %v", account)
	}
}
