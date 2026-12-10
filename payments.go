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
	ID            string `json:"id,omitempty"`
	Reference     string `json:"reference,omitempty"`
	Amount        int    `json:"amount,omitempty"`
	Currency      string `json:"currency,omitempty"`
	Status        string `json:"status,omitempty"`
	Type          string `json:"type,omitempty"`
	Channel       string `json:"channel,omitempty"`
	Description   string `json:"description,omitempty"`
	Narration     string `json:"narration,omitempty"`
	Fee           int    `json:"fee,omitempty"`
	FeeBearer     string `json:"feeBearer,omitempty"`
	TransactionID string `json:"transaction_id,omitempty"`
}

// PaymentInitiation is the response returned when a payment link is
// created. MonoURL is the checkout URL to present to the customer.
type PaymentInitiation struct {
	ID          string `json:"id,omitempty"`
	MonoURL     string `json:"mono_url,omitempty"`
	Type        string `json:"type,omitempty"`
	Method      string `json:"method,omitempty"`
	Amount      int    `json:"amount,omitempty"`
	Description string `json:"description,omitempty"`
	Reference   string `json:"reference,omitempty"`
	Customer    string `json:"customer,omitempty"`
	Institution string `json:"institution,omitempty"`
	AuthMethod  string `json:"auth_method,omitempty"`
	RedirectURL string `json:"redirect_url,omitempty"`
	CreatedAt   string `json:"created_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
}

// FetchAllPayments fetches all payment transactions.
func (r *Payments) FetchAllPayments(ctx context.Context, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/payments/transactions", query, nil, &data)
}

// PaymentCustomerIdentity is a customer identity document supplied when
// initiating a payment.
type PaymentCustomerIdentity struct {
	Type   string `json:"type,omitempty"`
	Number string `json:"number,omitempty"`
}

// PaymentCustomer is the customer object supplied when initiating a
// payment.
type PaymentCustomer struct {
	ID       string                   `json:"id,omitempty"`
	Name     string                   `json:"name,omitempty"`
	Email    string                   `json:"email,omitempty"`
	Phone    string                   `json:"phone,omitempty"`
	Address  string                   `json:"address,omitempty"`
	Identity *PaymentCustomerIdentity `json:"identity,omitempty"`
}

// PaymentInstitution optionally pre-selects the customer's bank during
// payment authorisation.
type PaymentInstitution struct {
	ID            string `json:"id,omitempty"`
	AuthMethod    string `json:"auth_method,omitempty"`
	AccountNumber string `json:"account_number,omitempty"`
}

// InitiateOnetimePaymentRequest is the request body for initiating a
// one-time payment. Amount is in minor currency units.
//
// Type must be "onetime-debit". Method is "account" (default), "transfer"
// or "whatsapp". Description and Reference are required by the API.
type InitiateOnetimePaymentRequest struct {
	Amount      int                 `json:"amount"`
	Type        string              `json:"type"`
	Description string              `json:"description"`
	Reference   string              `json:"reference"`
	Method      string              `json:"method,omitempty"`
	Account     string              `json:"account,omitempty"`
	RedirectURL string              `json:"redirect_url,omitempty"`
	Customer    PaymentCustomer     `json:"customer"`
	Institution *PaymentInstitution `json:"institution,omitempty"`
	Meta        map[string]any      `json:"meta,omitempty"`
}

// InitiateOnetimePayment initiates a one-time payment, returning the
// checkout URL to present to the customer.
//
// This is a mutating payment operation and is never retried automatically.
func (r *Payments) InitiateOnetimePayment(ctx context.Context, req InitiateOnetimePaymentRequest) (*Response[PaymentInitiation], error) {
	var data PaymentInitiation
	return do(r.client, ctx, http.MethodPost, "/v2/payments/initiate", nil, &req, &data)
}

// VerifyPaymentStatus verifies the status of a payment by reference.
func (r *Payments) VerifyPaymentStatus(ctx context.Context, reference string, query QueryParams) (*Response[Payment], error) {
	var data Payment
	return do(r.client, ctx, http.MethodGet, "/v2/payments/verify/"+reference, query, nil, &data)
}
