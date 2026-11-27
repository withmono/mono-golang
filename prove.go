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
// customer.
type BlacklistCustomerRequest struct {
	CustomerReference string `json:"customer_reference"`
}

// BlacklistCustomer blacklists a customer from data sharing.
func (r *Prove) BlacklistCustomer(ctx context.Context, req BlacklistCustomerRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v1/prove/customers/blacklist", nil, &req, &data)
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

// InitiateProveRequest is the request body for initiating a Prove data
// share for a customer.
type InitiateProveRequest struct {
	CustomerReference string `json:"customer_reference"`
	Email             string `json:"email,omitempty"`
	PhoneNumber       string `json:"phone_number,omitempty"`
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
// customer.
type WhitelistCustomerRequest struct {
	CustomerReference string `json:"customer_reference"`
}

// WhitelistCustomer whitelists a customer for data sharing.
func (r *Prove) WhitelistCustomer(ctx context.Context, req WhitelistCustomerRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v1/prove/customers/whitelist", nil, &req, &data)
}
