package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// Statements fetches the bank statement of a linked account.
func (r *ConnectStatements) Statements(ctx context.Context, id string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/accounts/"+id+"/statement", query, nil, &data)
}

// PollPdfStatus polls the status of a statement PDF generation job.
func (r *ConnectStatements) PollPdfStatus(ctx context.Context, id, jobId string) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/accounts/"+id+"/statement/jobs/"+jobId, nil, nil, &data)
}
