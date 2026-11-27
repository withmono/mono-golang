package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// WhatsAppPayments provides the WhatsApp Payments API operations.
type WhatsAppPayments struct {
	client *Client
}

// GetAllBeneficiaries fetches all linked beneficiaries.
func (r *WhatsAppPayments) GetAllBeneficiaries(ctx context.Context, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/owo/v1/beneficiaries", query, nil, &data)
}

// GetBeneficiary fetches a beneficiary by ID.
func (r *WhatsAppPayments) GetBeneficiary(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/owo/v1/beneficiaries/"+id, nil, nil, &data)
}

// LinkBeneficiaryRequest is the request body for linking a beneficiary.
type LinkBeneficiaryRequest struct {
	Name        string `json:"name,omitempty"`
	Email       string `json:"email,omitempty"`
	PhoneNumber string `json:"phone_number,omitempty"`
}

// Link links a beneficiary.
func (r *WhatsAppPayments) Link(ctx context.Context, req LinkBeneficiaryRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/owo/v1/beneficiaries/link", nil, &req, &data)
}

// UnlinkBeneficiaryRequest is the request body for unlinking a
// beneficiary.
type UnlinkBeneficiaryRequest struct {
	BeneficiaryID string `json:"beneficiary_id"`
}

// Unlink unlinks a beneficiary by ID.
func (r *WhatsAppPayments) Unlink(ctx context.Context, req UnlinkBeneficiaryRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/owo/v1/beneficiaries/unlink", nil, &req, &data)
}

// AllFundRequests fetches all fund requests.
func (r *WhatsAppPayments) AllFundRequests(ctx context.Context, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/owo/v1/fund-requests", query, nil, &data)
}

// GetFundingRequestById fetches a fund request by ID.
func (r *WhatsAppPayments) GetFundingRequestById(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/owo/v1/fund-requests/"+id, nil, nil, &data)
}

// InitiateOneTimeFundRequestRequest is the request body for initiating a
// one-time fund request. Amount is in minor currency units.
type InitiateOneTimeFundRequestRequest struct {
	Amount      int    `json:"amount"`
	Currency    string `json:"currency,omitempty"`
	Narration   string `json:"narration,omitempty"`
	Email       string `json:"email,omitempty"`
	PhoneNumber string `json:"phone_number,omitempty"`
}

// InitiateOneTimeFundRequest initiates a one-time fund request.
func (r *WhatsAppPayments) InitiateOneTimeFundRequest(ctx context.Context, req InitiateOneTimeFundRequestRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/owo/v1/fund-requests", nil, &req, &data)
}

// InitiateRecurringFundRequestRequest is the request body for initiating a
// recurring fund request. Amount is in minor currency units.
//
// Unlike the one-time variant, it carries the schedule fields: Frequency
// (e.g. "weekly", "monthly") and Duration (e.g. "recurring",
// "until_cancelled").
type InitiateRecurringFundRequestRequest struct {
	Amount      int    `json:"amount"`
	Currency    string `json:"currency,omitempty"`
	Narration   string `json:"narration,omitempty"`
	Email       string `json:"email,omitempty"`
	PhoneNumber string `json:"phone_number,omitempty"`
	Frequency   string `json:"frequency,omitempty"`
	Duration    string `json:"duration,omitempty"`
}

// InitiateRecurringFundRequest initiates a recurring fund request.
func (r *WhatsAppPayments) InitiateRecurringFundRequest(ctx context.Context, req InitiateRecurringFundRequestRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/owo/v1/fund-requests", nil, &req, &data)
}

// AllFundRequestPayments fetches all payments for a fund request.
func (r *WhatsAppPayments) AllFundRequestPayments(ctx context.Context, fundRequestID string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/owo/v1/fund-requests/"+fundRequestID+"/payments", query, nil, &data)
}

// GetASpecificPaymentDetail fetches a specific payment for a fund request.
func (r *WhatsAppPayments) GetASpecificPaymentDetail(ctx context.Context, fundRequestID, paymentID string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/owo/v1/fund-requests/"+fundRequestID+"/payments/"+paymentID, nil, nil, &data)
}

// CheckUserStatus checks the status of a user.
func (r *WhatsAppPayments) CheckUserStatus(ctx context.Context, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/owo/v1/users/status", query, nil, &data)
}
