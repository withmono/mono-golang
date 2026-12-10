package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// Prove provides the Prove (data sharing) API operations.
type Prove struct {
	client *Client
}

// BlacklistCustomerRequest is the request body for blacklisting a Prove
// customer. Code is one of 101-105 (see the Mono Prove blacklist reasons).
// If Output is set (e.g. "pdf"), it is sent as the `output` query parameter.
type BlacklistCustomerRequest struct {
	Reference string `json:"reference"`
	Reason    string `json:"reason"`
	Code      string `json:"code"`
	Output    string `json:"-"`
}

// BlacklistCustomer blacklists a customer from data sharing.
func (r *Prove) BlacklistCustomer(ctx context.Context, req BlacklistCustomerRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	var query QueryParams
	if req.Output != "" {
		query = QueryParams{"output": req.Output}
	}
	return do(r.client, ctx, http.MethodPost, "/v1/prove/customers/blacklist", query, &req, &data)
}

// FetchAllSharedCustomersDetails fetches the details of all shared customers.
func (r *Prove) FetchAllSharedCustomersDetails(ctx context.Context, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v1/prove/customers", query, nil, &data)
}

// FetchCustomerDetails fetches the details of a Prove customer by reference.
func (r *Prove) FetchCustomerDetails(ctx context.Context, reference string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v1/prove/customers/"+reference, nil, nil, &data)
}

// ProveIdentity is an identity document supplied for a Prove customer.
type ProveIdentity struct {
	Type   string `json:"type,omitempty"`
	Number string `json:"number,omitempty"`
}

// ProveCustomer is the customer object supplied when initiating a Prove
// session.
type ProveCustomer struct {
	ID       string         `json:"id,omitempty"`
	Name     string         `json:"name,omitempty"`
	Phone    string         `json:"phone,omitempty"`
	Address  string         `json:"address,omitempty"`
	Email    string         `json:"email,omitempty"`
	Identity *ProveIdentity `json:"identity,omitempty"`
}

// InitiateProveRequest is the request body for initiating a Prove session.
//
// KycLevel is one of "tier_1", "tier_2", "tier_3" or "custom". Identities
// is required when KycLevel is "custom" and must contain at least "bvn" or
// "nin". BankAccounts controls whether bank account details are verified.
type InitiateProveRequest struct {
	Customer     ProveCustomer `json:"customer"`
	Reference    string        `json:"reference"`
	RedirectURL  string        `json:"redirect_url"`
	KycLevel     string        `json:"kyc_level"`
	Identities   []string      `json:"identities,omitempty"`
	BankAccounts bool          `json:"bank_accounts"`
}

// InitiateProve initiates a Prove data share for a customer.
func (r *Prove) InitiateProve(ctx context.Context, req InitiateProveRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v1/prove/initiate", nil, &req, &data)
}

// RevokeDataAccess revokes a customer's data access by reference.
func (r *Prove) RevokeDataAccess(ctx context.Context, reference string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodDelete, "/v1/prove/customers/"+reference, nil, nil, &data)
}

// WhitelistCustomerRequest is the request body for whitelisting a Prove
// customer that was previously blacklisted. If Output is set (e.g. "pdf"),
// it is sent as the `output` query parameter.
type WhitelistCustomerRequest struct {
	Reference string `json:"reference"`
	Output    string `json:"-"`
}

// WhitelistCustomer whitelists a customer for data sharing.
func (r *Prove) WhitelistCustomer(ctx context.Context, req WhitelistCustomerRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	var query QueryParams
	if req.Output != "" {
		query = QueryParams{"output": req.Output}
	}
	return do(r.client, ctx, http.MethodPost, "/v1/prove/customers/whitelist", query, &req, &data)
}
