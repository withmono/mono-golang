package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// Customers provides the customer API operations.
type Customers struct {
	client *Client
}

// CreateCustomerBusinessRequest is the request body for creating a
// business customer. Type defaults to "business" when omitted by the API,
// or set it explicitly to "business".
type CreateCustomerBusinessRequest struct {
	Email        string            `json:"email"`
	Type         string            `json:"type,omitempty"`
	BusinessName string            `json:"business_name"`
	Address      string            `json:"address,omitempty"`
	Phone        string            `json:"phone,omitempty"`
	Identity     *CustomerIdentity `json:"identity,omitempty"`
}

// CreateCustomerIndividualRequest is the request body for creating an
// individual customer.
type CreateCustomerIndividualRequest struct {
	Email     string            `json:"email"`
	FirstName string            `json:"first_name"`
	LastName  string            `json:"last_name"`
	Address   string            `json:"address,omitempty"`
	Phone     string            `json:"phone,omitempty"`
	Type      string            `json:"type,omitempty"`
	Identity  *CustomerIdentity `json:"identity,omitempty"`
}

// CreateACustomerBusiness creates a business customer.
func (r *Customers) CreateACustomerBusiness(ctx context.Context, req CreateCustomerBusinessRequest) (*Response[Customer], error) {
	var data Customer
	return do(r.client, ctx, http.MethodPost, "/v2/customers", nil, &req, &data)
}

// CreateACustomerIndividual creates an individual customer.
func (r *Customers) CreateACustomerIndividual(ctx context.Context, req CreateCustomerIndividualRequest) (*Response[Customer], error) {
	var data Customer
	return do(r.client, ctx, http.MethodPost, "/v2/customers", nil, &req, &data)
}

// DeleteACustomer deletes a customer by ID.
func (r *Customers) DeleteACustomer(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodDelete, "/v2/customers/"+id, nil, nil, &data)
}

// FetchAllLinkedAccounts fetches all linked accounts.
func (r *Customers) FetchAllLinkedAccounts(ctx context.Context, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/accounts", query, nil, &data)
}

// GetAllCustomerTransactions fetches all transactions for a customer.
func (r *Customers) GetAllCustomerTransactions(ctx context.Context, id string, query QueryParams) (*Response[CustomerTransactionList], error) {
	var data CustomerTransactionList
	return do(r.client, ctx, http.MethodGet, "/v2/customers/"+id+"/transactions", query, nil, &data)
}

// ListAllCustomers lists all customers.
func (r *Customers) ListAllCustomers(ctx context.Context, query QueryParams) (*Response[CustomerList], error) {
	var data CustomerList
	return do(r.client, ctx, http.MethodGet, "/v2/customers", query, nil, &data)
}

// RetrieveACustomer retrieves a customer by ID.
func (r *Customers) RetrieveACustomer(ctx context.Context, id string) (*Response[Customer], error) {
	var data Customer
	return do(r.client, ctx, http.MethodGet, "/v2/customers/"+id, nil, nil, &data)
}

// UpdateCustomerRequest is the request body for updating a customer.
// Only the fields that are set are sent.
type UpdateCustomerRequest struct {
	Phone    *string           `json:"phone,omitempty"`
	Address  *string           `json:"address,omitempty"`
	Identity *CustomerIdentity `json:"identity,omitempty"`
}

// UpdateACustomer updates a customer by ID.
func (r *Customers) UpdateACustomer(ctx context.Context, id string, req UpdateCustomerRequest) (*Response[Customer], error) {
	var data Customer
	return do(r.client, ctx, http.MethodPatch, "/v2/customers/"+id, nil, &req, &data)
}
