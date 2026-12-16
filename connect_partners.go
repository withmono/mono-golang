package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// CommitSessionRequest is the request body for committing a Connect
// session.
type CommitSessionRequest struct {
	SessionToken string `json:"session_token"`
}

// CommitSession commits a Connect session, completing the account linking
// flow.
func (r *ConnectPartners) CommitSession(ctx context.Context, req CommitSessionRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v2/connect/commit", nil, &req, &data)
}

// CreateAccountLinkingSessionRequest is the request body for creating a
// Connect account linking session. Scope is "financial_data" or "payments";
// AuthMethod is one of "mobile_banking", "internet_banking",
// "equity_online", "account_number", "providus_ibs" or "pwa".
type CreateAccountLinkingSessionRequest struct {
	Institution string          `json:"institution"`
	AuthMethod  string          `json:"auth_method"`
	Scope       string          `json:"scope"`
	Customer    ConnectCustomer `json:"customer"`
	RedirectURL string          `json:"redirect_url,omitempty"`
}

// CreateAccountLinkingSession creates a Connect account linking session.
func (r *ConnectPartners) CreateAccountLinkingSession(ctx context.Context, req CreateAccountLinkingSessionRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v2/connect/session", nil, &req, &data)
}

// ConnectLoginRequest is the request body for logging in to a Connect
// sandbox environment.
type ConnectLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Login logs in to the Connect sandbox environment.
func (r *ConnectPartners) Login(ctx context.Context, req ConnectLoginRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v2/connect/login", nil, &req, &data)
}

// ConnectReauthLoginRequest is the request body for a Connect reauth login.
type ConnectReauthLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// ReauthLogin performs a Connect reauth login.
func (r *ConnectPartners) ReauthLogin(ctx context.Context, req ConnectReauthLoginRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v2/connect/reauth/login", nil, &req, &data)
}

// ConnectReauthSessionRequest is the request body for a Connect reauth
// session.
type ConnectReauthSessionRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// ReauthSession creates a Connect reauth session.
func (r *ConnectPartners) ReauthSession(ctx context.Context, req ConnectReauthSessionRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v2/connect/reauth/session", nil, &req, &data)
}

// RetrieveSandboxCredentials retrieves the Connect sandbox credentials.
func (r *ConnectPartners) RetrieveSandboxCredentials(ctx context.Context) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v2/connect/sandbox", nil, nil, &data)
}
