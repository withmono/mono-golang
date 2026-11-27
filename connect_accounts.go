package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// CreditWorthinessRequest is the request body for a creditworthiness check.
// The operation takes no documented body parameters.
type CreditWorthinessRequest struct{}

// AccountBalance fetches the balance of a linked account.
func (r *ConnectAccounts) AccountBalance(ctx context.Context, id string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/accounts/"+id+"/balance", query, nil, &data)
}

// CreditWorthiness checks the creditworthiness of a linked account.
func (r *ConnectAccounts) CreditWorthiness(ctx context.Context, id string, req CreditWorthinessRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v2/accounts/"+id+"/creditworthiness", nil, &req, &data)
}

// AccountDetails retrieves the details of a linked account.
func (r *ConnectAccounts) AccountDetails(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/accounts/"+id, nil, nil, &data)
}

// GetCustomerAccounts lists the linked accounts of a customer.
func (r *ConnectAccounts) GetCustomerAccounts(ctx context.Context, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/accounts", query, nil, &data)
}

// AccountIdentity retrieves the identity details of a linked account.
func (r *ConnectAccounts) AccountIdentity(ctx context.Context, id string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/accounts/"+id+"/identity", query, nil, &data)
}

// Income fetches the income profile of a linked account.
func (r *ConnectAccounts) Income(ctx context.Context, id string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/accounts/"+id+"/income", query, nil, &data)
}

// IncomeRecords fetches the income records of a linked account.
func (r *ConnectAccounts) IncomeRecords(ctx context.Context, id string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/accounts/"+id+"/income-records", query, nil, &data)
}

// Unlink unlinks a linked account from a customer.
func (r *ConnectAccounts) Unlink(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v2/accounts/"+id+"/unlink", nil, nil, &data)
}
