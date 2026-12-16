package mono

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// QueryParams holds optional query string parameters for a request.
type QueryParams map[string]string

// Response is the standard Mono API response envelope:
//
//	{"status": 200, "success": true, "message": "...", "data": ...}
//
// The live API also returns a string status:
//
//	{"status": "successful", "message": "...", "data": ...}
//
// Both shapes are accepted. Status is the numeric status when the API sends
// one, and the HTTP status otherwise; StatusText holds the string status when
// present.
type Response[T any] struct {
	Status     int    `json:"-"`
	StatusText string `json:"-"`
	Success    bool   `json:"-"`
	Message    string `json:"message"`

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
	return doWithHeaders(c, ctx, method, path, query, nil, reqBody, out)
}

// doWithHeaders is do with additional per-request headers. Used by endpoints
// that require a header such as x-session-id.
func doWithHeaders[T any](c *Client, ctx context.Context, method, path string, query QueryParams, headers map[string]string, reqBody any, out *T) (*Response[T], error) {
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
	for key, value := range headers {
		req.Header.Set(key, value)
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

	resp := &Response[T]{
		Status:  res.StatusCode,
		Success: res.StatusCode >= 200 && res.StatusCode < 300,
	}
	if len(raw) > 0 {
		trimmed := bytes.TrimSpace(raw)
		if len(trimmed) > 0 && trimmed[0] == '[' {
			// Some endpoints return the payload as a bare JSON array rather
			// than wrapping it in the standard envelope.
			resp.RawData = json.RawMessage(trimmed)
			if out != nil {
				_ = json.Unmarshal(trimmed, out)
				resp.Data = *out
			}
			return resp, nil
		}

		var envelope struct {
			Status  json.RawMessage `json:"status"`
			Success *bool           `json:"success"`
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
		if status, text, success, ok := decodeEnvelopeStatus(envelope.Status); ok {
			if status != 0 {
				resp.Status = status
			}
			resp.StatusText = text
			resp.Success = success
		}
		if envelope.Success != nil {
			resp.Success = *envelope.Success
		}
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

// decodeEnvelopeStatus accepts both numeric and string "status" values.
// Numeric statuses carry their own success meaning; string statuses use the
// API's "successful" convention.
func decodeEnvelopeStatus(raw json.RawMessage) (status int, text string, success bool, ok bool) {
	if len(raw) == 0 {
		return 0, "", false, false
	}
	var numeric int
	if err := json.Unmarshal(raw, &numeric); err == nil {
		return numeric, "", numeric >= 200 && numeric < 300, true
	}
	var str string
	if err := json.Unmarshal(raw, &str); err == nil {
		switch strings.ToLower(strings.TrimSpace(str)) {
		case "successful", "success", "ok", "true":
			return 0, str, true, true
		default:
			return 0, str, false, true
		}
	}
	return 0, "", false, false
}
