package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// Assets fetches the investment assets of a linked account.
func (r *ConnectInvestments) Assets(ctx context.Context, id string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/accounts/"+id+"/assets", query, nil, &data)
}

// Earnings fetches the investment earnings of a linked account.
func (r *ConnectInvestments) Earnings(ctx context.Context, id string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/accounts/"+id+"/earnings", query, nil, &data)
}

// Liabilities fetches the investment liabilities of a linked account.
func (r *ConnectInvestments) Liabilities(ctx context.Context, id string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/accounts/"+id+"/liabilities", query, nil, &data)
}
