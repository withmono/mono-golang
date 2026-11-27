package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// Disburse provides the disbursement API operations.
type Disburse struct {
	client *Client
}

// CreateDisbursementRequest is the request body for creating a
// disbursement, instant or scheduled. Amount is in minor currency units.
type CreateDisbursementRequest struct {
	BankCode      string `json:"bank_code"`
	AccountNumber string `json:"account_number"`
	Name          string `json:"name"`
	Amount        int    `json:"amount"`

	// InstantDisbursement credits the recipient immediately. When false,
	// the disbursement is scheduled for ExpectedArrivalDate.
	InstantDisbursement bool   `json:"instant_disbursement,omitempty"`
	ExpectedArrivalDate string `json:"expected_arrival_date,omitempty"`

	Narration string `json:"narration,omitempty"`
	Reference string `json:"reference,omitempty"`
}

// CreateSourceAccountRequest is the request body for creating a
// disbursement source account.
type CreateSourceAccountRequest struct {
	BankCode      string `json:"bank_code"`
	AccountNumber string `json:"account_number"`
	Name          string `json:"name"`

	Description string `json:"description,omitempty"`
	Active      bool   `json:"active,omitempty"`
}

// AddDistributionsToBatchRequest is the request body for adding a
// distribution to a disbursement batch. Amount is in minor currency units.
type AddDistributionsToBatchRequest struct {
	BankCode      string `json:"bank_code"`
	AccountNumber string `json:"account_number"`
	Name          string `json:"name"`
	Amount        int    `json:"amount"`

	Narration string `json:"narration,omitempty"`
	Reference string `json:"reference,omitempty"`
}

// UpdateDistributionRequest is the request body for updating a
// distribution in a disbursement batch. Only the fields that are set are
// sent. Amount is in minor currency units.
type UpdateDistributionRequest struct {
	BankCode      *string `json:"bank_code,omitempty"`
	AccountNumber *string `json:"account_number,omitempty"`
	Name          *string `json:"name,omitempty"`
	Amount        *int    `json:"amount,omitempty"`
	Narration     *string `json:"narration,omitempty"`
}

// TransitionDisbursementRequest is the request body for transitioning a
// disbursement batch. Action is the transition to apply (e.g. "submit",
// "process", "reverse").
type TransitionDisbursementRequest struct {
	Action string `json:"action"`
}

// UpdateSourceAccountRequest is the request body for updating a
// disbursement source account status.
type UpdateSourceAccountRequest struct {
	Active bool `json:"active"`
}

// AddDistributionsToBatch adds a distribution to a disbursement batch.
func (r *Disburse) AddDistributionsToBatch(ctx context.Context, batchID string, req AddDistributionsToBatchRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/payments/disburse/disbursements/"+batchID+"/distributions", nil, &req, &data)
}

// CreateInstantDisbursement creates a disbursement that credits the
// recipient immediately. Set InstantDisbursement to true in the request.
//
// This is a mutating payment operation and is never retried automatically.
func (r *Disburse) CreateInstantDisbursement(ctx context.Context, req CreateDisbursementRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/payments/disburse/disbursements", nil, &req, &data)
}

// CreateScheduledDisbursement creates a disbursement that is scheduled for
// a future date. Leave InstantDisbursement unset and set
// ExpectedArrivalDate in the request.
//
// This is a mutating payment operation and is never retried automatically.
func (r *Disburse) CreateScheduledDisbursement(ctx context.Context, req CreateDisbursementRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/payments/disburse/disbursements", nil, &req, &data)
}

// CreateSourceAccount creates a disbursement source account.
func (r *Disburse) CreateSourceAccount(ctx context.Context, req CreateSourceAccountRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/payments/disburse/source-accounts", nil, &req, &data)
}

// DeleteDistributionInBatch deletes a distribution from a disbursement
// batch.
func (r *Disburse) DeleteDistributionInBatch(ctx context.Context, batchID, distributionID string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodDelete, "/v3/payments/disburse/disbursements/"+batchID+"/distributions/"+distributionID, nil, nil, &data)
}

// FetchADisbursement fetches a disbursement batch by ID.
func (r *Disburse) FetchADisbursement(ctx context.Context, batchID string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/payments/disburse/disbursements/"+batchID, nil, nil, &data)
}

// FetchASingleDistribution fetches a single distribution in a disbursement
// batch.
func (r *Disburse) FetchASingleDistribution(ctx context.Context, batchID, distributionID string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/payments/disburse/disbursements/"+batchID+"/distributions/"+distributionID, nil, nil, &data)
}

// FetchAllDisbursements fetches all disbursement batches.
func (r *Disburse) FetchAllDisbursements(ctx context.Context, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/payments/disburse/disbursements", query, nil, &data)
}

// FetchAllDistributionsInBatch fetches all distributions in a disbursement
// batch.
func (r *Disburse) FetchAllDistributionsInBatch(ctx context.Context, batchID string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/payments/disburse/disbursements/"+batchID+"/distributions", query, nil, &data)
}

// FetchAllSourceAccounts fetches all disbursement source accounts.
func (r *Disburse) FetchAllSourceAccounts(ctx context.Context, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/payments/disburse/source-accounts", query, nil, &data)
}

// FetchSourceAccount fetches a disbursement source account by ID.
func (r *Disburse) FetchSourceAccount(ctx context.Context, accountID string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/payments/disburse/source-accounts/"+accountID, nil, nil, &data)
}

// TransitionDisbursement transitions a disbursement batch (e.g. submit,
// process, reverse).
func (r *Disburse) TransitionDisbursement(ctx context.Context, batchID string, req TransitionDisbursementRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/payments/disburse/disbursements/"+batchID+"/transition", nil, &req, &data)
}

// UpdateDistributionInBatch updates a distribution in a disbursement batch.
func (r *Disburse) UpdateDistributionInBatch(ctx context.Context, batchID, distributionID string, req UpdateDistributionRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPatch, "/v3/payments/disburse/disbursements/"+batchID+"/distributions/"+distributionID, nil, &req, &data)
}

// UpdateSourceAccount updates the status of a disbursement source account.
func (r *Disburse) UpdateSourceAccount(ctx context.Context, accountID string, req UpdateSourceAccountRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPut, "/v3/payments/disburse/source-accounts/"+accountID+"/status", nil, &req, &data)
}
