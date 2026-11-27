package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// FetchBvnDetailsRequest is the request body for fetching BVN details.
type FetchBvnDetailsRequest struct {
	Bvn         string `json:"bvn"`
	PhoneNumber string `json:"phone_number,omitempty"`
	Email       string `json:"email,omitempty"`
}

// FetchBvnDetails fetches BVN details.
func (r *LookupBvn) FetchBvnDetails(ctx context.Context, req FetchBvnDetailsRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/lookup/bvn/details", nil, &req, &data)
}

// FetchBvnDetailsLegacy fetches BVN details. The API mapping lists both
// POST /v3/lookup/bvn and POST /v3/lookup/bvn/details under the same
// "Fetch BVN Details" operation; this is the disambiguated legacy variant
// (POST /v3/lookup/bvn).
func (r *LookupBvn) FetchBvnDetailsLegacy(ctx context.Context, req FetchBvnDetailsRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/lookup/bvn", nil, &req, &data)
}

// InitiateBvnLookupRequest is the request body for initiating an
// asynchronous BVN lookup.
type InitiateBvnLookupRequest struct {
	Bvn         string `json:"bvn"`
	PhoneNumber string `json:"phone_number,omitempty"`
	Email       string `json:"email,omitempty"`
	Reference   string `json:"reference,omitempty"`
}

// InitiateBvnLookup initiates an asynchronous BVN lookup.
func (r *LookupBvn) InitiateBvnLookup(ctx context.Context, req InitiateBvnLookupRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/lookup/bvn/initiate", nil, &req, &data)
}

// VerifyBvnOtpRequest is the request body for verifying a BVN lookup OTP.
type VerifyBvnOtpRequest struct {
	Bvn         string `json:"bvn,omitempty"`
	PhoneNumber string `json:"phone_number,omitempty"`
	Otp         string `json:"otp"`
	Reference   string `json:"reference,omitempty"`
}

// VerifyBvnOtp verifies the OTP for a BVN lookup.
func (r *LookupBvn) VerifyBvnOtp(ctx context.Context, req VerifyBvnOtpRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/lookup/bvn/verify", nil, &req, &data)
}
