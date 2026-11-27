package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// LookupABusiness looks up a business registered with the CAC.
func (r *LookupCac) LookupABusiness(ctx context.Context, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/lookup/cac", query, nil, &data)
}

// LookupChangeOfName fetches the change-of-name records for a CAC company.
func (r *LookupCac) LookupChangeOfName(ctx context.Context, id string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/lookup/cac/company/"+id+"/change-of-name", query, nil, &data)
}

// LookupTheDirectors fetches the directors of a CAC company.
func (r *LookupCac) LookupTheDirectors(ctx context.Context, id string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/lookup/cac/company/"+id+"/directors", query, nil, &data)
}

// LookupPreviousAddress fetches the previous addresses of a CAC company.
func (r *LookupCac) LookupPreviousAddress(ctx context.Context, id string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/lookup/cac/company/"+id+"/previous-address", query, nil, &data)
}

// LookupCompanyProfile fetches a CAC company profile by RC number.
func (r *LookupCac) LookupCompanyProfile(ctx context.Context, rcnumber string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/lookup/cac/profile/"+rcnumber, query, nil, &data)
}

// LookupPersonsWithSignificantControl fetches the persons with significant
// control of a CAC company.
func (r *LookupCac) LookupPersonsWithSignificantControl(ctx context.Context, id string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/lookup/cac/company/"+id+"/psc", query, nil, &data)
}

// LookupASecretary fetches the secretary of a CAC company.
func (r *LookupCac) LookupASecretary(ctx context.Context, id string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/lookup/cac/company/"+id+"/secretary", query, nil, &data)
}

// LookupShareholderDetails fetches the shareholder details of a CAC
// company.
func (r *LookupCac) LookupShareholderDetails(ctx context.Context, id string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/lookup/cac/company/"+id, query, nil, &data)
}

// CacStatusReport fetches the status report of a CAC company.
func (r *LookupCac) CacStatusReport(ctx context.Context, id string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/lookup/cac/company/"+id+"/status-report", query, nil, &data)
}
