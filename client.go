// Package mono is the official Go SDK for the Mono payments API.
//
// The SDK provides typed access to the documented Mono API operations:
// customers, Connect, payments, Direct Debit (mandates), disburse,
// money operations, lookup, Prove, Telco, WhatsApp Payments and misc.
//
// All amounts are expressed in minor currency units (e.g. kobo for NGN)
// and are never converted to major units.
package mono

import (
	"net/http"
	"time"
)

// DefaultBaseURL is the default Mono API base URL. Sandbox and production
// use the same host; the API key determines the environment.
const DefaultBaseURL = "https://api.withmono.com"

// DefaultTimeout is the default HTTP client timeout.
const DefaultTimeout = 30 * time.Second

// Client is the main Mono API client. It holds configuration and provides
// access to the API resource groups.
//
// A Client is safe for concurrent use.
type Client struct {
	baseURL  string
	apiKey   string
	http     *http.Client
	realtime bool

	// Resource groups.
	Customers        *Customers
	Connect          *Connect
	Payments         *Payments
	DirectDebit      *DirectDebit
	Disburse         *Disburse
	MoneyOperations  *MoneyOperations
	Lookup           *Lookup
	Prove            *Prove
	Telco            *Telco
	WhatsAppPayments *WhatsAppPayments
	Misc             *Misc
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL overrides the API base URL. Primarily useful for tests.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = baseURL
	}
}

// WithTimeout sets the HTTP timeout. It also applies to an HTTP client
// injected via WithHTTPClient.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) {
		c.http.Timeout = timeout
	}
}

// WithHTTPClient injects a custom *http.Client.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		if httpClient != nil {
			c.http = httpClient
		}
	}
}

// WithRealtime enables the `x-realtime` request header, for Connect
// endpoints that support realtime data.
func WithRealtime() Option {
	return func(c *Client) {
		c.realtime = true
	}
}

// New creates a Mono client for the given API key.
//
// It panics if apiKey is empty. The key is sent as the `mono-sec-key`
// header on every request and is never logged or included in errors.
func New(apiKey string, opts ...Option) *Client {
	if apiKey == "" {
		panic("mono: API key must not be empty")
	}
	c := &Client{
		baseURL: DefaultBaseURL,
		apiKey:  apiKey,
		http:    &http.Client{Timeout: DefaultTimeout},
	}
	for _, opt := range opts {
		opt(c)
	}

	c.Customers = &Customers{client: c}
	c.Connect = &Connect{
		client:       c,
		Auth:         &ConnectAuth{client: c},
		Accounts:     &ConnectAccounts{client: c},
		Transactions: &ConnectTransactions{client: c},
		Statements:   &ConnectStatements{client: c},
		Enrichment:   &ConnectEnrichment{client: c},
		Investments:  &ConnectInvestments{client: c},
		Partners:     &ConnectPartners{client: c},
	}
	c.Payments = &Payments{client: c}
	c.DirectDebit = &DirectDebit{client: c}
	c.Disburse = &Disburse{client: c}
	c.MoneyOperations = &MoneyOperations{client: c}
	c.Lookup = &Lookup{
		client:    c,
		Bvn:       &LookupBvn{client: c},
		Cac:       &LookupCac{client: c},
		Phone:     &LookupPhone{client: c},
		Watchlist: &LookupWatchlist{client: c},
	}
	c.Prove = &Prove{client: c}
	c.Telco = &Telco{client: c}
	c.WhatsAppPayments = &WhatsAppPayments{client: c}
	c.Misc = &Misc{client: c}
	return c
}
