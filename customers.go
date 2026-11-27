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
// business customer.
type CreateCustomerBusinessRequest struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	PhoneNumber  string `json:"phone_number"`
	BusinessName string `json:"business_name"`
	RCNumber     string `json:"rc_number,omitempty"`
	Address      string `json:"address,omitempty"`
	State        string `json:"state,omitempty"`
	City         string `json:"city,omitempty"`
	LGA          string `json:"lga,omitempty"`
}

// CreateCustomerIndividualRequest is the request body for creating an
// individual customer.
type CreateCustomerIndividualRequest struct {
	Name        string `json:"name"`
	Email       string `json:"email"`
	PhoneNumber string `json:"phone_number"`
	Address     string `json:"address,omitempty"`
	State       string `json:"state,omitempty"`
	City        string `json:"city,omitempty"`
	LGA         string `json:"lga,omitempty"`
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
	Name        *string `json:"name,omitempty"`
	Email       *string `json:"email,omitempty"`
	PhoneNumber *string `json:"phone_number,omitempty"`
	Address     *string `json:"address,omitempty"`
	State       *string `json:"state,omitempty"`
	City        *string `json:"city,omitempty"`
	LGA         *string `json:"lga,omitempty"`
	RCNumber    *string `json:"rc_number,omitempty"`
}

// UpdateACustomer updates a customer by ID.
func (r *Customers) UpdateACustomer(ctx context.Context, id string, req UpdateCustomerRequest) (*Response[Customer], error) {
	var data Customer
	return do(r.client, ctx, http.MethodPatch, "/v2/customers/"+id, nil, &req, &data)
}
