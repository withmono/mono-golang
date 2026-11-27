package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// DirectDebit provides the Direct Debit (mandate) API operations.
type DirectDebit struct {
	client *Client
}

// Mandate represents a Direct Debit mandate.
//
// Amount is in minor currency units.
type Mandate struct {
	ID            string `json:"id,omitempty"`
	Status        string `json:"status,omitempty"`
	Customer      string `json:"customer,omitempty"`
	Amount        int    `json:"amount,omitempty"`
	Frequency     string `json:"frequency,omitempty"`
	BankCode      string `json:"bank_code,omitempty"`
	AccountNumber string `json:"account_number,omitempty"`
	NextDebitDate string `json:"next_debit_date,omitempty"`
}

// BankList is the "data" payload of the bank list operation.
type BankList struct {
	Banks []Bank `json:"banks,omitempty"`
}

// CreateMandateRequest is the request body for creating a mandate.
// Amount is in minor currency units.
type CreateMandateRequest struct {
	Customer      string `json:"customer"`
	BankCode      string `json:"bank_code"`
	AccountNumber string `json:"account_number"`
	Amount        int    `json:"amount"`

	Currency     string `json:"currency,omitempty"`
	Frequency    string `json:"frequency,omitempty"`
	MandateType  string `json:"mandate_type,omitempty"`
	Narration    string `json:"narration,omitempty"`
	PartialSweep bool   `json:"partial_sweep,omitempty"`
}

// DebitAccountRequest is the request body for debiting an account under a
// mandate. Amount is in minor currency units.
type DebitAccountRequest struct {
	Narration string `json:"narration"`
	Amount    int    `json:"amount"`

	DebitDate string `json:"debit_date,omitempty"`
	Customer  string `json:"customer,omitempty"`
}

// InitiateMandateAuthorisationRequest is the request body for initiating
// mandate authorisation. Amount is in minor currency units.
type InitiateMandateAuthorisationRequest struct {
	MandateID string `json:"mandate_id"`
	Amount    int    `json:"amount"`

	Currency  string `json:"currency,omitempty"`
	Customer  string `json:"customer,omitempty"`
	Narration string `json:"narration,omitempty"`
}

// TogglePartialSweepRequest is the request body for toggling the partial
// sweep setting of a mandate.
type TogglePartialSweepRequest struct {
	PartialSweep bool `json:"partial_sweep"`
}

// BalanceInquiry fetches the available balance for a mandate.
func (r *DirectDebit) BalanceInquiry(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/payments/mandates/"+id+"/balance-inquiry", nil, nil, &data)
}

// DebitAccount debits an account under a mandate.
//
// This is a mutating payment operation and is never retried automatically.
func (r *DirectDebit) DebitAccount(ctx context.Context, id string, req DebitAccountRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/payments/mandates/"+id+"/debit", nil, &req, &data)
}

// RetrieveAllDebits fetches all debits across all mandates.
func (r *DirectDebit) RetrieveAllDebits(ctx context.Context, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/payments/mandates/debits", query, nil, &data)
}

// RetrieveADebit fetches a single debit for a mandate by reference.
func (r *DirectDebit) RetrieveADebit(ctx context.Context, id, reference string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/payments/mandates/"+id+"/debits/"+reference, nil, nil, &data)
}

// FetchAllDebitsForAMandate fetches all debits for a mandate.
func (r *DirectDebit) FetchAllDebitsForAMandate(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/payments/mandates/"+id+"/debits", nil, nil, &data)
}

// CancelAMandate cancels a mandate.
func (r *DirectDebit) CancelAMandate(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPatch, "/v3/payments/mandates/"+id+"/cancel", nil, nil, &data)
}

// CreateAMandate creates a mandate.
func (r *DirectDebit) CreateAMandate(ctx context.Context, req CreateMandateRequest) (*Response[Mandate], error) {
	var data Mandate
	return do(r.client, ctx, http.MethodPost, "/v3/payments/mandates", nil, &req, &data)
}

// GetAllMandates fetches all mandates.
func (r *DirectDebit) GetAllMandates(ctx context.Context, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/payments/mandates", query, nil, &data)
}

// GetBanks fetches the list of banks.
func (r *DirectDebit) GetBanks(ctx context.Context) (*Response[BankList], error) {
	var data BankList
	return do(r.client, ctx, http.MethodGet, "/v3/banks/list", nil, nil, &data)
}

// InitiateMandateAuthorisation initiates mandate authorisation for a
// mandate.
//
// This is a distinct method from Payments.InitiateOnetimePayment; both hit
// the same route but with different request shapes.
func (r *DirectDebit) InitiateMandateAuthorisation(ctx context.Context, req InitiateMandateAuthorisationRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v2/payments/initiate", nil, &req, &data)
}

// PauseAMandate pauses a mandate.
func (r *DirectDebit) PauseAMandate(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPatch, "/v3/payments/mandates/"+id+"/pause", nil, nil, &data)
}

// ReinstateAMandate reinstates a paused mandate.
func (r *DirectDebit) ReinstateAMandate(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPatch, "/v3/payments/mandates/"+id+"/reinstate", nil, nil, &data)
}

// RetrieveAMandate retrieves a mandate by ID.
func (r *DirectDebit) RetrieveAMandate(ctx context.Context, id string) (*Response[Mandate], error) {
	var data Mandate
	return do(r.client, ctx, http.MethodGet, "/v3/payments/mandates/"+id, nil, nil, &data)
}

// RetrieveAMandateViaReference retrieves a mandate by its reference. It
// shares the mandate route and sends the reference as a query parameter.
func (r *DirectDebit) RetrieveAMandateViaReference(ctx context.Context, id, reference string) (*Response[Mandate], error) {
	var data Mandate
	query := QueryParams{"reference": reference}
	return do(r.client, ctx, http.MethodGet, "/v3/payments/mandates/"+id, query, nil, &data)
}

// SignedMandateApiReferenceDeprecated creates a mandate via the signed
// mandate API.
//
// Deprecated: use CreateAMandate instead.
func (r *DirectDebit) SignedMandateApiReferenceDeprecated(ctx context.Context, req CreateMandateRequest) (*Response[Mandate], error) {
	var data Mandate
	return do(r.client, ctx, http.MethodPost, "/v3/payments/mandates", nil, &req, &data)
}

// TogglePartialSweep toggles the partial sweep setting of a mandate.
func (r *DirectDebit) TogglePartialSweep(ctx context.Context, id string, req TogglePartialSweepRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPatch, "/v3/payments/mandates/"+id+"/partial-sweep/toggle", nil, &req, &data)
}
