package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// BatchScreeningRequest is the request body for a batch watchlist
// screening.
type BatchScreeningRequest struct {
	Reference string `json:"reference"`
}

// BatchScreening submits a batch watchlist screening.
func (r *LookupWatchlist) BatchScreening(ctx context.Context, req BatchScreeningRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/lookup/watchlist/batch", nil, &req, &data)
}

// GetAuditLog fetches the audit log of a watchlist screening by ID.
func (r *LookupWatchlist) GetAuditLog(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/lookup/watchlist/"+id+"/audit-log", nil, nil, &data)
}

// GetScreeningReport fetches the report of a watchlist screening by ID.
func (r *LookupWatchlist) GetScreeningReport(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/lookup/watchlist/"+id+"/report", nil, nil, &data)
}

// GetScreeningResult fetches the result of a watchlist screening by ID.
func (r *LookupWatchlist) GetScreeningResult(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v3/lookup/watchlist/"+id, nil, nil, &data)
}

// StartMonitoringRequest is the request body for starting watchlist
// monitoring. It carries the same subject fields as a screening request.
type StartMonitoringRequest struct {
	Reference   string `json:"reference,omitempty"`
	Type        string `json:"type"`
	Name        string `json:"name"`
	Country     string `json:"country"`
	Gender      string `json:"gender,omitempty"`
	DateOfBirth string `json:"date_of_birth,omitempty"`
}

// StartMonitoring starts watchlist monitoring for a screening.
func (r *LookupWatchlist) StartMonitoring(ctx context.Context, req StartMonitoringRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/lookup/watchlist/monitor", nil, &req, &data)
}

// StopMonitoring stops watchlist monitoring for the screening with the
// given ID.
func (r *LookupWatchlist) StopMonitoring(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodDelete, "/v3/lookup/watchlist/monitor/"+id, nil, nil, &data)
}

// SubmitScreeningRequest is the request body for a watchlist screening.
// The screened subject's details are top-level fields, not nested.
type SubmitScreeningRequest struct {
	Reference   string `json:"reference,omitempty"`
	Type        string `json:"type"` // "individual" or "entity"
	Name        string `json:"name"`
	Country     string `json:"country"`
	Gender      string `json:"gender,omitempty"` // "male" or "female"
	DateOfBirth string `json:"date_of_birth,omitempty"`
}

// SubmitScreening submits a watchlist screening.
func (r *LookupWatchlist) SubmitScreening(ctx context.Context, req SubmitScreeningRequest) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v3/lookup/watchlist", nil, &req, &data)
}
