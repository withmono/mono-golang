package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// EnrichmentRecords fetches the records of an enrichment job.
func (r *ConnectEnrichment) EnrichmentRecords(ctx context.Context, jobId string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/enrichments/record/"+jobId, nil, nil, &data)
}

// JobTracker tracks the status of a Connect job.
func (r *ConnectEnrichment) JobTracker(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/accounts/jobs/"+id, nil, nil, &data)
}

// StatementInsights fetches the insights derived from a linked account's
// statement.
func (r *ConnectEnrichment) StatementInsights(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/accounts/"+id+"/statement/insights", nil, nil, &data)
}

// StatementInsightsRecords fetches the records of a statement insights job.
func (r *ConnectEnrichment) StatementInsightsRecords(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/enrichments/"+id+"/statement-insights/records", nil, nil, &data)
}

// TransactionCategorisation categorises the transactions of a linked
// account.
func (r *ConnectEnrichment) TransactionCategorisation(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v2/accounts/"+id+"/transactions/categorise", nil, nil, &data)
}

// TransactionCategorisationRecords fetches the records of a transaction
// categorisation job.
func (r *ConnectEnrichment) TransactionCategorisationRecords(ctx context.Context, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v1/enrichments/transaction-categorisation/records", query, nil, &data)
}

// TransactionCategorisationUpload uploads transactions for categorisation.
func (r *ConnectEnrichment) TransactionCategorisationUpload(ctx context.Context) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v2/enrichments/transaction-categorisation", nil, nil, &data)
}

// TransactionMetadata enriches the transactions of a linked account with
// metadata.
func (r *ConnectEnrichment) TransactionMetadata(ctx context.Context, id string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v2/accounts/"+id+"/transactions/metadata", nil, nil, &data)
}

// TransactionMetadataRecords fetches the records of a transaction metadata
// job.
func (r *ConnectEnrichment) TransactionMetadataRecords(ctx context.Context, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v1/enrichments/transaction-metadata/records", query, nil, &data)
}

// TransactionMetadataUpload uploads transactions for metadata enrichment.
func (r *ConnectEnrichment) TransactionMetadataUpload(ctx context.Context) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodPost, "/v2/enrichments/transaction-metadata", nil, nil, &data)
}
