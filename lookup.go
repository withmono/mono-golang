package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// Lookup groups the lookup API operations.
type Lookup struct {
	client *Client

	// Sub-resources.
	Bvn       *LookupBvn
	Cac       *LookupCac
	Phone     *LookupPhone
	Watchlist *LookupWatchlist
}

// LookupBvn provides the BVN lookup operations.
type LookupBvn struct {
	client *Client
}

// LookupCac provides the CAC (company registration) lookup operations.
type LookupCac struct {
	client *Client
}

// LookupPhone provides the phone number NIN lookup operations.
type LookupPhone struct {
	client *Client
}

// LookupWatchlist provides the watchlist screening operations.
type LookupWatchlist struct {
	client *Client
}

// AccountNumberLookupRequest is the request body for a bank account
// number lookup (name enquiry).
type AccountNumberLookupRequest struct {
	AccountNumber string `json:"account_number"`
	BankCode      string `json:"bank_code,omitempty"`
}

// AccountNumberLookupResult is the "data" payload of an account number
// lookup.
type AccountNumberLookupResult struct {
	AccountNumber string `json:"account_number,omitempty"`
	AccountName   string `json:"account_name,omitempty"`
	BankName      string `json:"bank_name,omitempty"`
	BankCode      string `json:"bank_code,omitempty"`
}

// AccountNumberLookup performs a bank account number lookup (name enquiry).
func (r *Lookup) AccountNumberLookup(ctx context.Context, req AccountNumberLookupRequest) (*Response[AccountNumberLookupResult], error) {
	var data AccountNumberLookupResult
	return do(r.client, ctx, http.MethodPost, "/v3/lookup/account-number", nil, &req, &data)
}

// HouseAddressVerificationRequest is the request body for a house address
// verification.
type HouseAddressVerificationRequest struct {
	Address string `json:"address"`
	City    string `json:"city,omitempty"`
	State   string `json:"state,omitempty"`
	LGA     string `json:"lga,omitempty"`
}

// HouseAddressVerification verifies a house address.
func (r *Lookup) HouseAddressVerification(ctx context.Context, req HouseAddressVerificationRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/lookup/address", nil, &req, &data)
}

// BanksListingNip lists the banks supported by the NIP lookup service.
func (r *Lookup) BanksListingNip(ctx context.Context, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/lookup/banks", query, nil, &data)
}

// CreditHistoryRequest is the request body for a credit history lookup.
type CreditHistoryRequest struct {
	Bvn         string `json:"bvn,omitempty"`
	PhoneNumber string `json:"phone_number,omitempty"`
	Tin         string `json:"tin,omitempty"`
	Email       string `json:"email,omitempty"`
}

// CreditHistory fetches a credit history report from the given provider.
func (r *Lookup) CreditHistory(ctx context.Context, provider string, req CreditHistoryRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/lookup/credit-history/"+provider, nil, &req, &data)
}

// DriversLicenseLookupRequest is the request body for a driver's license
// lookup.
type DriversLicenseLookupRequest struct {
	DriverLicenseNumber string `json:"driver_license_number,omitempty"`
	PhoneNumber         string `json:"phone_number,omitempty"`
	Email               string `json:"email,omitempty"`
	FirstName           string `json:"first_name,omitempty"`
	MiddleName          string `json:"middle_name,omitempty"`
	LastName            string `json:"last_name,omitempty"`
}

// DriversLicenseLookup looks up a driver's license.
func (r *Lookup) DriversLicenseLookup(ctx context.Context, req DriversLicenseLookupRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/lookup/driver_license", nil, &req, &data)
}

// InternationalPassportLookupRequest is the request body for an
// international passport lookup.
type InternationalPassportLookupRequest struct {
	PassportNumber string `json:"passport_number,omitempty"`
	Email          string `json:"email,omitempty"`
	PhoneNumber    string `json:"phone_number,omitempty"`
	FirstName      string `json:"first_name,omitempty"`
	MiddleName     string `json:"middle_name,omitempty"`
	LastName       string `json:"last_name,omitempty"`
}

// InternationalPassportLookup looks up an international passport.
func (r *Lookup) InternationalPassportLookup(ctx context.Context, req InternationalPassportLookupRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/lookup/passport", nil, &req, &data)
}

// MashupLookupRequest is the request body for a mashup (combined identity)
// lookup.
type MashupLookupRequest struct {
	Bvn string `json:"bvn,omitempty"`
	Nrc string `json:"nrc,omitempty"`
	Tin string `json:"tin,omitempty"`
}

// MashupLookup performs a mashup (combined identity) lookup.
func (r *Lookup) MashupLookup(ctx context.Context, req MashupLookupRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/lookup/mashup", nil, &req, &data)
}

// PollNinJob polls the status of an asynchronous NIN lookup job.
func (r *Lookup) PollNinJob(ctx context.Context, jobId string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/lookup/nin/"+jobId+"/job", nil, nil, &data)
}

// NinLookupRequest is the request body for a NIN lookup.
type NinLookupRequest struct {
	Nin         string `json:"nin"`
	Email       string `json:"email,omitempty"`
	PhoneNumber string `json:"phone_number,omitempty"`
}

// NinLookup performs a NIN lookup.
func (r *Lookup) NinLookup(ctx context.Context, req NinLookupRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/lookup/nin", nil, &req, &data)
}

// TinLookupRequest is the request body for a TIN lookup.
type TinLookupRequest struct {
	Tin         string `json:"tin"`
	Email       string `json:"email,omitempty"`
	PhoneNumber string `json:"phone_number,omitempty"`
}

// TinLookup performs a TIN lookup.
func (r *Lookup) TinLookup(ctx context.Context, req TinLookupRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/lookup/tin", nil, &req, &data)
}
