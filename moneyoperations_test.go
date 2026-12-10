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

func TestMoneyOperationsRoutes(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name       string
		call       func(m *MoneyOperations) error
		wantMethod string
		wantPath   string
		wantQuery  QueryParams
	}{
		{
			name: "CreateASubaccount",
			call: func(m *MoneyOperations) error {
				_, err := m.CreateASubaccount(ctx, CreateSubAccountRequest{
					Name:          "subaccount",
					BankCode:      "023",
					AccountNumber: "0123456789",
				})
				return err
			},
			wantMethod: http.MethodPost,
			wantPath:   "/v2/payments/payout/sub-account",
		},
		{
			name: "FetchAllSubaccounts",
			call: func(m *MoneyOperations) error {
				_, err := m.FetchAllSubaccounts(ctx, nil)
				return err
			},
			wantMethod: http.MethodGet,
			wantPath:   "/v2/payments/payout/sub-accounts",
		},
		{
			name: "Payouts",
			call: func(m *MoneyOperations) error {
				_, err := m.Payouts(ctx, nil)
				return err
			},
			wantMethod: http.MethodGet,
			wantPath:   "/v2/payments/payouts",
		},
		{
			name: "PayoutTransactions",
			call: func(m *MoneyOperations) error {
				_, err := m.PayoutTransactions(ctx, "payout_123", nil)
				return err
			},
			wantMethod: http.MethodGet,
			wantPath:   "/v2/payments/payout/payout_123/transactions",
		},
		{
			name: "Refund",
			call: func(m *MoneyOperations) error {
				_, err := m.Refund(ctx, RefundRequest{
					Reference: "ref_456",
					Amount:    50000,
				})
				return err
			},
			wantMethod: http.MethodPost,
			wantPath:   "/v2/payments/refund",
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
			if err := tc.call(client.MoneyOperations); err != nil {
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

func TestRefundRequestBody(t *testing.T) {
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
	_, err := client.MoneyOperations.Refund(context.Background(), RefundRequest{
		Reference: "ref_456",
		Amount:    50000,
		Reason:    "duplicate",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := map[string]any{
		"reference": "ref_456",
		"amount":    float64(50000),
		"reason":    "duplicate",
	}
	for key, value := range want {
		if got := gotBody[key]; got != value {
			t.Errorf("body[%q] = %v, want %v", key, got, value)
		}
	}
}
