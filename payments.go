package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// Payments provides the payments API operations.
type Payments struct {
	client *Client
}

// Payment represents a payment transaction.
//
// Amount is in minor currency units.
type Payment struct {
	Reference     string `json:"reference,omitempty"`
	Amount        int    `json:"amount,omitempty"`
	Currency      string `json:"currency,omitempty"`
	Status        string `json:"status,omitempty"`
	Channel       string `json:"channel,omitempty"`
	Narration     string `json:"narration,omitempty"`
	TransactionID string `json:"transaction_id,omitempty"`
}

// FetchAllPayments fetches all payment transactions.
func (r *Payments) FetchAllPayments(ctx context.Context, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/payments/transactions", query, nil, &data)
}

// InitiateOnetimePaymentRequest is the request body for initiating a
// one-time payment. Amount is in minor currency units.
type InitiateOnetimePaymentRequest struct {
	Reference string `json:"reference"`
	Amount    int    `json:"amount"`
	Currency  string `json:"currency,omitempty"`
	Channel   string `json:"channel,omitempty"`

	CustomerEmail string `json:"customer_email,omitempty"`
	CustomerName  string `json:"customer_name,omitempty"`
	CustomerPhone string `json:"customer_phone,omitempty"`

	BankCode      string `json:"bank_code,omitempty"`
	AccountNumber string `json:"account_number,omitempty"`
}

// InitiateOnetimePayment initiates a one-time payment.
//
// This is a mutating payment operation and is never retried automatically.
func (r *Payments) InitiateOnetimePayment(ctx context.Context, req InitiateOnetimePaymentRequest) (*Response[Payment], error) {
	var data Payment
	return do(r.client, ctx, http.MethodPost, "/v2/payments/initiate", nil, &req, &data)
}

// VerifyPaymentStatus verifies the status of a payment by reference.
func (r *Payments) VerifyPaymentStatus(ctx context.Context, reference string, query QueryParams) (*Response[Payment], error) {
	var data Payment
	return do(r.client, ctx, http.MethodGet, "/v2/payments/verify/"+reference, query, nil, &data)
}
