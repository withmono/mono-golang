# Mono Go SDK

Official Go SDK for the [Mono](https://www.withmono.com) payments API.

The SDK covers the full documented API surface: Customers, Connect, Payments,
Direct Debit (mandates), Disburse, Money Operations, Lookup, Prove, Telco,
WhatsApp Payments and Misc — 140 operations.

## Requirements

- Go 1.22+
- A Mono API key (`mono-sec-key`) from the [Mono dashboard](https://dashboard.withmono.com)

## Installation

```sh
go get github.com/withmono/mono-golang
```

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"

	mono "github.com/withmono/mono-golang"
)

func main() {
	// The same host is used for sandbox and production; the key
	// determines the environment.
	client := mono.New("your-mono-sec-key")

	ctx := context.Background()

	// Create an individual customer.
	customer, err := client.Customers.CreateACustomerIndividual(ctx, mono.CreateCustomerIndividualRequest{
		Name:        "Ada Obi",
		Email:       "ada@example.com",
		PhoneNumber: "+2348000000000",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(customer.Data.ID)

	// Initiate a one-time payment (amounts are in minor currency units).
	payment, err := client.Payments.InitiateOnetimePayment(ctx, mono.InitiateOnetimePaymentRequest{
		Reference:     "order-123",
		Amount:        150000, // 1,500.00 NGN
		CustomerEmail: "ada@example.com",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(payment.Data.Status)
}
```

## Configuration

```go
import "time"

client := mono.New("your-mono-sec-key",
	mono.WithBaseURL("https://api.withmono.com"), // default; override for tests
	mono.WithTimeout(30*time.Second),             // default
	mono.WithHTTPClient(myHTTPClient),            // inject a custom *http.Client
	mono.WithRealtime(),                          // send `x-realtime: 1` (Connect realtime endpoints)
)
```

## Logging

Configure a `log/slog` logger to log every completed request, and optionally
enable debug mode for raw bodies:

```go
import (
	"log/slog"
	"os"
)

client := mono.New("your-mono-sec-key",
	mono.WithLogger(slog.New(slog.NewJSONHandler(os.Stdout, nil))),
	mono.WithDebug(true), // also log request/response bodies
)
```

Each completed request is logged at `Info` level with `method`, `path` (full
request path including query), `status`, `duration_ms` and `bytes`. In debug
mode the raw `request_body` and `response_body` are additionally logged at
`Debug` level. Failed requests (no response, e.g. network errors or
timeouts) are logged at `Error` level with `method`, `path` and the error.

**Redaction:** request headers are never logged — only method/path/status/
duration/bytes (and bodies in debug mode). The API key travels only in the
`mono-sec-key` header, so it can never appear in log output.

## Resources

| Resource | Access | Example |
| --- | --- | --- |
| Customers | `client.Customers` | `CreateACustomerBusiness`, `ListAllCustomers` |
| Connect | `client.Connect` | `client.Connect.Accounts.AccountBalance(ctx, id)` |
| Payments | `client.Payments` | `InitiateOnetimePayment`, `VerifyPaymentStatus` |
| Direct Debit | `client.DirectDebit` | `CreateAMandate`, `DebitAccount` |
| Disburse | `client.Disburse` | `CreateInstantDisbursement` |
| Money Operations | `client.MoneyOperations` | `CreateASubaccount`, `Refund` |
| Lookup | `client.Lookup` | `client.Lookup.Bvn.FetchBvnDetails(ctx, req)` |
| Prove | `client.Prove` | `InitiateProve` |
| Telco | `client.Telco` | `TelcoLogin`, `TelcoBalances` |
| WhatsApp Payments | `client.WhatsAppPayments` | `InitiateOneTimeFundRequest` |
| Misc | `client.Misc` | `BankCoverage`, `NameEnquiry` |

Connect sub-resources: `Auth`, `Accounts`, `Transactions`, `Statements`,
`Enrichment`, `Investments`, `Partners`. Lookup sub-resources: `Bvn`, `Cac`,
`Phone`, `Watchlist`.

## Responses

Every method returns a `*mono.Response[T]` with the standard Mono envelope:

```go
resp, err := client.Customers.RetrieveACustomer(ctx, "customer-id")
if err != nil {
	// non-2xx responses, network failures and timeouts
}
fmt.Println(resp.Status)   // 200
fmt.Println(resp.Success)  // true
fmt.Println(resp.Message)  // "Success"
fmt.Println(resp.Data)     // typed payload (e.g. mono.Customer)
fmt.Println(resp.RawData)  // raw JSON of the "data" field — always preserved
```

Amounts are in **minor currency units** (e.g. kobo for NGN). The SDK never
converts them to major units.

Unknown response fields are never rejected; when a typed model does not cover
a field, `RawData` remains authoritative.

## Error handling

Non-2xx responses are returned as `*mono.Error` with the HTTP status and
Mono response details preserved. Match categories with `errors.Is`:

```go
import "errors"

_, err := client.DirectDebit.RetrieveAMandate(ctx, "mandate-id")
switch {
case errors.Is(err, mono.ErrAuthentication):    // 401
case errors.Is(err, mono.ErrPermissionDenied):  // 403
case errors.Is(err, mono.ErrValidation):        // 400 / 422
case errors.Is(err, mono.ErrNotFound):          // 404
case errors.Is(err, mono.ErrConflict):          // 409
case errors.Is(err, mono.ErrRateLimited):       // 429
case errors.Is(err, mono.ErrTimeout):
case errors.Is(err, mono.ErrNetwork):
case errors.Is(err, mono.ErrAPI):               // other non-2xx
}

var apiErr *mono.Error
if errors.As(err, &apiErr) {
	fmt.Println(apiErr.HTTPStatus, apiErr.Message, apiErr.Data)
}
```

The API key is never included in error messages, logs or debug output.
Requests are **never retried automatically** — in particular, mutating
payment operations are not retried, so the SDK cannot create duplicate
transactions.

## Webhooks

Verify webhook deliveries using your webhook secret and the
`mono-webhook-secret` request header:

```go
import "net/http"

func webhookHandler(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	signature := r.Header.Get("mono-webhook-secret")
	if !mono.VerifyWebhookSignature(body, "your-webhook-secret", signature) {
		http.StatusBadRequest(w)
		return
	}
	// process the event
}
```

Parse deliveries and route them by event type with `WebhookDispatcher` —
verify, parse, dispatch:

```go
import "errors"

dispatcher := mono.NewWebhookDispatcher().
	Register("payment.completed", func(e mono.WebhookEvent) error {
		// e.Data holds the decoded "data" object
		return nil
	}).
	Register("customer.created", func(e mono.WebhookEvent) error {
		return nil
	})

func webhookHandler(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	signature := r.Header.Get("mono-webhook-secret")

event, err := dispatcher.Handle("your-webhook-secret", signature, body)
	if err != nil {
		if errors.Is(err, mono.ErrInvalidSignature) {
			http.StatusUnauthorized(w)
			return
		}
		http.StatusInternalServerError(w)
		return
	}
	_ = event // already routed to the registered handler
}
```

`Handle` verifies the signature first and returns `mono.ErrInvalidSignature`
when it is invalid; no handler runs in that case. For manual parsing, use
`ParseWebhookEvent`: the event name comes from the top-level `event` field
(falling back to `type`), and `Data` is the decoded `data` object (an empty
map when absent or not an object). `Dispatch` returns the parsed event with a
nil error when no handler is registered for that event; handler errors
propagate.

## Testing

```sh
go test ./...
```

The test suite is fully mocked (`net/http/httptest`) and requires no live
credentials.

## Versioning

This SDK follows [Semantic Versioning](https://semver.org). Breaking changes
to the public API only land in major versions; the changelog is maintained in
[CHANGELOG.md](CHANGELOG.md).

## License

See your agreement with Mono for terms of use.
