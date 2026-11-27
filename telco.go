package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// Telco provides the Telco (data) API operations. Telco is a separate
// resource from Connect even where documented paths overlap.
type Telco struct {
	client *Client
}

// TelcoBalances fetches the data balances for a telco account.
func (r *Telco) TelcoBalances(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/accounts/"+id+"/balances", nil, nil, &data)
}

// TelcoDetails fetches the details of a telco account.
func (r *Telco) TelcoDetails(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/accounts/"+id, nil, nil, &data)
}

// TelcoIdentity fetches the identity data for a telco account.
func (r *Telco) TelcoIdentity(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/accounts/"+id+"/identity", nil, nil, &data)
}

// TelcoLoginRequest is the request body for telco login (OTP initiation).
type TelcoLoginRequest struct {
	Phone   string `json:"phone"`
	Network string `json:"network,omitempty"`
}

// TelcoLogin initiates a telco login and sends an OTP to the phone number.
func (r *Telco) TelcoLogin(ctx context.Context, req TelcoLoginRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v2/telecom/auth", nil, &req, &data)
}

// TelcoOtpVerificationRequest is the request body for verifying a telco
// login OTP.
type TelcoOtpVerificationRequest struct {
	Phone string `json:"phone"`
	OTP   string `json:"otp"`
}

// TelcoOtpVerification verifies the OTP sent during telco login.
func (r *Telco) TelcoOtpVerification(ctx context.Context, req TelcoOtpVerificationRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v2/telecom/verify", nil, &req, &data)
}

// TelcoTokenExchangeRequest is the request body for exchanging a telco
// authentication token for an account.
type TelcoTokenExchangeRequest struct {
	Token    string `json:"token"`
	Provider string `json:"provider,omitempty"`
}

// TelcoTokenExchange exchanges a telco auth token for an account. This is
// distinct from Connect's token exchange, even though the paths overlap.
func (r *Telco) TelcoTokenExchange(ctx context.Context, req TelcoTokenExchangeRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v2/accounts/auth", nil, &req, &data)
}

// TelcoTransactions fetches the transactions for a telco account.
func (r *Telco) TelcoTransactions(ctx context.Context, id string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/accounts/"+id+"/transactions", query, nil, &data)
}
