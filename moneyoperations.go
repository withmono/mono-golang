package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// MoneyOperations provides the money operations (payout, sub-account,
// refund) API operations.
type MoneyOperations struct {
	client *Client
}

// CreateSubAccountRequest is the request body for creating a payout
// sub-account.
type CreateSubAccountRequest struct {
	Name string `json:"name"`

	BankCode      string `json:"bank_code,omitempty"`
	AccountNumber string `json:"account_number,omitempty"`
	Email         string `json:"email,omitempty"`
	Phone         string `json:"phone,omitempty"`
}

// RefundRequest is the request body for refunding a payment. Amount is in
// minor currency units.
type RefundRequest struct {
	Reference string `json:"reference"`
	Amount    int    `json:"amount"`

	Reason string `json:"reason,omitempty"`
}

// CreateASubaccount creates a payout sub-account.
func (r *MoneyOperations) CreateASubaccount(ctx context.Context, req CreateSubAccountRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v2/payments/payout/sub-account", nil, &req, &data)
}

// FetchAllSubaccounts fetches all payout sub-accounts.
func (r *MoneyOperations) FetchAllSubaccounts(ctx context.Context, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/payments/payout/sub-accounts", query, nil, &data)
}

// Payouts fetches all payouts.
func (r *MoneyOperations) Payouts(ctx context.Context, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/payments/payouts", query, nil, &data)
}

// PayoutTransactions fetches the transactions of a payout.
func (r *MoneyOperations) PayoutTransactions(ctx context.Context, payout string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/payments/payout/"+payout+"/transactions", query, nil, &data)
}

// Refund refunds a payment.
//
// This is a mutating payment operation and is never retried automatically.
func (r *MoneyOperations) Refund(ctx context.Context, req RefundRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v2/payments/refund", nil, &req, &data)
}
