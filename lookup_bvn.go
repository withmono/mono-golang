package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// FetchBvnDetailsRequest is the request body for fetching BVN details.
type FetchBvnDetailsRequest struct {
	SessionID string `json:"-"` // sent as the x-session-id header
	Otp       string `json:"otp,omitempty"`
}

// FetchBvnDetails fetches BVN details. SessionID is sent as the
// x-session-id header required by the API.
func (r *LookupBvn) FetchBvnDetails(ctx context.Context, req FetchBvnDetailsRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	var headers map[string]string
	if req.SessionID != "" {
		headers = map[string]string{"x-session-id": req.SessionID}
	}
	return doWithHeaders(r.client, ctx, http.MethodPost, "/v3/lookup/bvn/details", nil, headers, &req, &data)
}

// FetchBvnDetailsLegacyRequest is the request body for the legacy BVN
// details route (POST /v3/lookup/bvn).
type FetchBvnDetailsLegacyRequest struct {
	Bvn         string `json:"bvn"`
	PhoneNumber string `json:"phone_number,omitempty"`
	Email       string `json:"email,omitempty"`
}

// FetchBvnDetailsLegacy fetches BVN details. The API mapping lists both
// POST /v3/lookup/bvn and POST /v3/lookup/bvn/details under the same
// "Fetch BVN Details" operation; this is the disambiguated legacy variant
// (POST /v3/lookup/bvn).
func (r *LookupBvn) FetchBvnDetailsLegacy(ctx context.Context, req FetchBvnDetailsLegacyRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/lookup/bvn", nil, &req, &data)
}

// InitiateBvnLookupRequest is the request body for initiating an
// asynchronous BVN lookup. The API accepts the BVN only; the response lists
// the available OTP delivery methods and a session ID.
type InitiateBvnLookupRequest struct {
	Bvn string `json:"bvn"`
}

// InitiateBvnLookup initiates an asynchronous BVN lookup.
func (r *LookupBvn) InitiateBvnLookup(ctx context.Context, req InitiateBvnLookupRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/lookup/bvn/initiate", nil, &req, &data)
}

// VerifyBvnOtpRequest selects the OTP delivery method for a BVN lookup.
// Method is one of "email", "phone" or "alternate_phone"; the API sends the
// OTP to the chosen destination. Submit the OTP with FetchBvnDetails.
type VerifyBvnOtpRequest struct {
	SessionID string `json:"-"` // sent as the x-session-id header
	Method    string `json:"method,omitempty"`
}

// VerifyBvnOtp requests delivery of the BVN lookup OTP. SessionID is sent as
// the x-session-id header required by the API.
func (r *LookupBvn) VerifyBvnOtp(ctx context.Context, req VerifyBvnOtpRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	var headers map[string]string
	if req.SessionID != "" {
		headers = map[string]string{"x-session-id": req.SessionID}
	}
	return doWithHeaders(r.client, ctx, http.MethodPost, "/v3/lookup/bvn/verify", nil, headers, &req, &data)
}
