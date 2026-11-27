package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// Misc provides miscellaneous API operations.
type Misc struct {
	client *Client
}

// BankCoverage fetches the list of supported institutions.
func (r *Misc) BankCoverage(ctx context.Context, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/institutions", query, nil, &data)
}

// NameEnquiryRequest is the request body for a bank account name enquiry.
type NameEnquiryRequest struct {
	AccountNumber string `json:"account_number"`
	BankCode      string `json:"bank_code,omitempty"`
}

// NameEnquiry performs a bank account name enquiry.
func (r *Misc) NameEnquiry(ctx context.Context, req NameEnquiryRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v1/misc/verify/account", nil, &req, &data)
}
