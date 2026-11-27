package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// ExchangeTokenRequest is the request body for exchanging a bank OAuth
// token for a Mono account link token.
type ExchangeTokenRequest struct {
	Token string `json:"token"`
}

// ExchangeToken exchanges a bank OAuth token for a Mono account link token.
func (r *ConnectAuth) ExchangeToken(ctx context.Context, req ExchangeTokenRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v2/accounts/auth", nil, &req, &data)
}

// InitiateAccountLinkingRequest is the request body for initiating the
// linking of a new bank account to a customer.
type InitiateAccountLinkingRequest struct {
	CustomerID  string `json:"customer_id"`
	CallbackURL string `json:"callback_url,omitempty"`
	Reference   string `json:"reference,omitempty"`
}

// InitiateAccountLinking initiates the linking of a new bank account to a
// customer, returning the URL the customer must visit to authorise the link.
func (r *ConnectAuth) InitiateAccountLinking(ctx context.Context, req InitiateAccountLinkingRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v2/accounts/initiate", nil, &req, &data)
}

// AccountReauthorisationRequest is the request body for reauthorising an
// already linked account.
type AccountReauthorisationRequest struct {
	CustomerID  string `json:"customer_id"`
	AccountID   string `json:"account_id"`
	CallbackURL string `json:"callback_url,omitempty"`
	Reference   string `json:"reference,omitempty"`
}

// AccountReauthorisation reauthorises an existing linked account to refresh
// its authorisation. Unlike InitiateAccountLinking, which links a new
// account, it targets an already-linked account via the `account_id` body
// field.
func (r *ConnectAuth) AccountReauthorisation(ctx context.Context, req AccountReauthorisationRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v2/accounts/initiate", nil, &req, &data)
}
