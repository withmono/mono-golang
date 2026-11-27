package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// InitiatePhoneNumberNinLookupRequest is the request body for initiating an
// asynchronous phone number NIN lookup.
type InitiatePhoneNumberNinLookupRequest struct {
	PhoneNumber string `json:"phone_number"`
}

// InitiatePhoneNumberNinLookup initiates an asynchronous phone number NIN
// lookup.
func (r *LookupPhone) InitiatePhoneNumberNinLookup(ctx context.Context, req InitiatePhoneNumberNinLookupRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/lookup/phone/initiate", nil, &req, &data)
}

// PhoneNumberNinLookupRequest is the request body for a phone number NIN
// lookup.
type PhoneNumberNinLookupRequest struct {
	PhoneNumber string `json:"phone_number"`
}

// PhoneNumberNinLookup performs a phone number NIN lookup.
func (r *LookupPhone) PhoneNumberNinLookup(ctx context.Context, req PhoneNumberNinLookupRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/lookup/phone", nil, &req, &data)
}

// VerifyPhoneNumberNinOtpRequest is the request body for verifying a phone
// number NIN lookup OTP.
type VerifyPhoneNumberNinOtpRequest struct {
	PhoneNumber string `json:"phone_number,omitempty"`
	Otp         string `json:"otp"`
	Reference   string `json:"reference,omitempty"`
}

// VerifyPhoneNumberNinOtp verifies the OTP for a phone number NIN lookup.
func (r *LookupPhone) VerifyPhoneNumberNinOtp(ctx context.Context, req VerifyPhoneNumberNinOtpRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/lookup/phone/verify", nil, &req, &data)
}
