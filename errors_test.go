package mono

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func TestErrorKindMapping(t *testing.T) {
	cases := []struct {
		status   int
		sentinel error
	}{
		{400, ErrValidation},
		{401, ErrAuthentication},
		{403, ErrPermissionDenied},
		{404, ErrNotFound},
		{409, ErrConflict},
		{422, ErrValidation},
		{429, ErrRateLimited},
		{500, ErrAPI},
	}
	for _, tc := range cases {
		t.Run(http.StatusText(tc.status), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, `{"status":`+strconv.Itoa(tc.status)+`,"success":false,"message":"boom","data":{"detail":"x"}}`)
			}))
			defer srv.Close()

			c := newTestClient(t, srv)
			_, err := c.Customers.RetrieveACustomer(context.Background(), "id-1")
			if err == nil {
				t.Fatal("expected an error")
			}
			if !errors.Is(err, tc.sentinel) {
				t.Fatalf("errors.Is(%v, %v) = false", err, tc.sentinel)
			}
			var apiErr *Error
			if !errors.As(err, &apiErr) {
				t.Fatalf("error type = %T, want *mono.Error", err)
			}
			if apiErr.Message != "boom" {
				t.Errorf("Message = %q, want boom", apiErr.Message)
			}
			if apiErr.HTTPStatus != tc.status {
				t.Errorf("HTTPStatus = %d, want %d", apiErr.HTTPStatus, tc.status)
			}
			if string(apiErr.Data) != `{"detail":"x"}` {
				t.Errorf("Data = %s, want Mono data preserved", apiErr.Data)
			}
		})
	}
}

func TestNetworkError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	deadURL := srv.URL
	srv.Close()

	c := New("test-key-123",
		WithBaseURL(deadURL),
		WithHTTPClient(&http.Client{Transport: &http.Transport{Proxy: nil}}),
	)
	_, err := c.Customers.ListAllCustomers(context.Background(), nil)
	if err == nil {
		t.Fatal("expected a network error")
	}
	if !errors.Is(err, ErrNetwork) {
		t.Fatalf("errors.Is(%v, ErrNetwork) = false", err)
	}
}

func TestTimeoutError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
		_, _ = io.WriteString(w, envelopeOK)
	}))
	defer srv.Close()

	c := newTestClient(t, srv, WithTimeout(50*time.Millisecond))
	_, err := c.Customers.ListAllCustomers(context.Background(), nil)
	if err == nil {
		t.Fatal("expected a timeout error")
	}
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("errors.Is(%v, ErrTimeout) = false", err)
	}
}

func TestNonJSONErrorBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = io.WriteString(w, "upstream oops")
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	_, err := c.Customers.ListAllCustomers(context.Background(), nil)
	if err == nil {
		t.Fatal("expected an error")
	}
	if !errors.Is(err, ErrAPI) {
		t.Fatalf("errors.Is(%v, ErrAPI) = false", err)
	}
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("error type = %T, want *mono.Error", err)
	}
	if string(apiErr.Raw) != "upstream oops" {
		t.Errorf("Raw = %q, want the raw body preserved", apiErr.Raw)
	}
}
