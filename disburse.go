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

// DisbursementAccount identifies a recipient bank account.
type DisbursementAccount struct {
	AccountNumber string `json:"account_number"`
	BankCode      string `json:"bank_code"`
}

// DisbursementDistribution is a single recipient payout in a disbursement
// batch. Amount is in minor currency units.
type DisbursementDistribution struct {
	Reference      string              `json:"reference"`
	RecipientEmail string              `json:"recipient_email,omitempty"`
	Account        DisbursementAccount `json:"account"`
	Amount         int                 `json:"amount"`
	Narration      string              `json:"narration,omitempty"`
}

// CreateDisbursementRequest is the request body for creating a
// disbursement, instant or scheduled.
//
// Source is "mandate" (wallet is not supported). Account is the ID of an
// authorised source account. Type is "instant" or "scheduled". For an
// instant disbursement Distribution is required; for a scheduled
// disbursement recipients can be added later. TotalAmount and each
// distribution amount are in minor currency units.
type CreateDisbursementRequest struct {
	Reference    string                     `json:"reference"`
	Source       string                     `json:"source"`
	Account      string                     `json:"account"`
	Type         string                     `json:"type"`
	TotalAmount  int                        `json:"total_amount"`
	Description  string                     `json:"description,omitempty"`
	Distribution []DisbursementDistribution `json:"distribution,omitempty"`
}

// CreateSourceAccountRequest is the request body for creating a
// disbursement source account.
type CreateSourceAccountRequest struct {
	App           string `json:"app"`
	AccountNumber string `json:"account_number"`
	BankCode      string `json:"bank_code"`
	Email         string `json:"email"`
}

// BatchDistribution is a recipient added to an existing disbursement
// batch. Amount is in minor currency units.
type BatchDistribution struct {
	BankCode       string `json:"bank_code"`
	AccountNumber  string `json:"account_number"`
	Amount         int    `json:"amount"`
	RecipientEmail string `json:"recipient_email,omitempty"`
	Narration      string `json:"narration,omitempty"`
	Reference      string `json:"reference,omitempty"`
}

// AddDistributionsToBatchRequest is the request body for adding
// distributions to a disbursement batch.
type AddDistributionsToBatchRequest struct {
	Distribution []BatchDistribution `json:"distribution"`
}

// UpdateDistribution is a partial update of a distribution in a batch.
// Only the fields that are set are sent. Amount is in minor currency units.
type UpdateDistribution struct {
	BankCode       *string `json:"bank_code,omitempty"`
	AccountNumber  *string `json:"account_number,omitempty"`
	RecipientEmail *string `json:"recipient_email,omitempty"`
	Amount         *int    `json:"amount,omitempty"`
	Narration      *string `json:"narration,omitempty"`
	Reference      *string `json:"reference,omitempty"`
}

// UpdateDistributionRequest is the request body for updating a
// distribution in a disbursement batch.
type UpdateDistributionRequest struct {
	Distribution []UpdateDistribution `json:"distribution"`
}

// TransitionDisbursementRequest is the request body for transitioning a
// disbursement batch. Action is the transition to apply (e.g. "submit",
// "process", "reverse").
type TransitionDisbursementRequest struct {
	Action string `json:"action"`
}

// UpdateSourceAccountRequest is the request body for updating a
// disbursement source account status. Action is "enable" or "disable".
type UpdateSourceAccountRequest struct {
	Action string `json:"action"`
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
