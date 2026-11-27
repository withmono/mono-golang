package mono

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// QueryParams holds optional query string parameters for a request.
type QueryParams map[string]string

// Response is the standard Mono API response envelope:
//
//	{"status": 200, "success": true, "message": "...", "data": ...}
type Response[T any] struct {
	Status  int    `json:"status"`
	Success bool   `json:"success"`
	Message string `json:"message"`

	// Data is the decoded "data" payload of the response.
	Data T

	// RawData is the raw JSON of the "data" field. It is always preserved
	// so callers can access fields the typed model does not cover.
	RawData json.RawMessage `json:"-"`
}

// do executes a request against the Mono API and decodes the standard
// response envelope. reqBody may be nil for requests without a body. out
// may be nil when the caller does not need the typed data.
//
// Requests are never retried automatically.
func do[T any](c *Client, ctx context.Context, method, path string, query QueryParams, reqBody any, out *T) (*Response[T], error) {
	var reqPayload []byte
	var body io.Reader
	if reqBody != nil {
		var err error
		reqPayload, err = json.Marshal(reqBody)
		if err != nil {
			return nil, fmt.Errorf("mono: encoding request body: %w", err)
		}
		body = bytes.NewReader(reqPayload)
	}

	endpoint := c.baseURL + path
	if len(query) > 0 {
		values := url.Values{}
		for key, value := range query {
			values.Set(key, value)
		}
		endpoint += "?" + values.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, fmt.Errorf("mono: building request: %w", err)
	}
	req.Header.Set("mono-sec-key", c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.realtime {
		req.Header.Set("x-realtime", "1")
	}

	start := time.Now()
	res, err := c.http.Do(req)
	if err != nil {
		if c.logger != nil {
			// Headers are never logged, so the API key cannot appear.
			c.logger.Error("mono request failed",
				"method", method,
				"path", req.URL.RequestURI(),
				"error", err,
			)
		}
		return nil, &Error{
			Kind: classifyTransportError(ctx, err),
			Err:  err,
		}
	}
	defer res.Body.Close()

	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, &Error{
			HTTPStatus: res.StatusCode,
			Kind:       KindNetwork,
			Err:        err,
		}
	}

	if c.logger != nil {
		fields := []any{
			"method", method,
			"path", req.URL.RequestURI(),
			"status", res.StatusCode,
			"duration_ms", int(time.Since(start).Milliseconds()),
			"bytes", len(raw),
		}
		c.logger.Info("mono request", fields...)
		if c.debug {
			c.logger.Debug("mono request bodies", append(fields,
				"request_body", string(reqPayload),
				"response_body", string(raw),
			)...)
		}
	}

	if res.StatusCode >= 400 {
		return nil, newAPIError(res.StatusCode, raw)
	}

	resp := &Response[T]{}
	if len(raw) > 0 {
		var envelope struct {
			Status  int             `json:"status"`
			Success bool            `json:"success"`
			Message string          `json:"message"`
			Data    json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(raw, &envelope); err != nil {
			return nil, &Error{
				HTTPStatus: res.StatusCode,
				Kind:       KindAPI,
				Message:    "response from Mono API is not valid JSON",
				Raw:        raw,
			}
		}
		resp.Status = envelope.Status
		resp.Success = envelope.Success
		resp.Message = envelope.Message
		resp.RawData = envelope.Data
		if out != nil && len(envelope.Data) > 0 {
			// Decoding is best-effort: unexpected or missing fields must
			// not break the caller. RawData remains authoritative.
			_ = json.Unmarshal(envelope.Data, out)
			resp.Data = *out
		}
	}
	return resp, nil
}
