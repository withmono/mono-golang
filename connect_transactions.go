package mono

import (
	"context"
	"encoding/json"
	"net/http"
)

// Credits fetches the credit (incoming) transactions of a linked account.
func (r *ConnectTransactions) Credits(ctx context.Context, id string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/accounts/"+id+"/credits", query, nil, &data)
}

// Debits fetches the debit (outgoing) transactions of a linked account.
func (r *ConnectTransactions) Debits(ctx context.Context, id string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/accounts/"+id+"/debits", query, nil, &data)
}

// Transactions fetches all transactions of a linked account.
func (r *ConnectTransactions) Transactions(ctx context.Context, id string, query QueryParams) (*Response[json.RawMessage], error) {
	var data json.RawMessage
	return do(r.client, ctx, http.MethodGet, "/v2/accounts/"+id+"/transactions", query, nil, &data)
}
