# Assumptions

Per the engineering standard, places where the documentation was unclear are
implemented from the documented contract and recorded here for review.

## Webhook event envelope

`ParseWebhookEvent` assumes deliveries carry a top-level `event` field
(falling back to `type` when absent) plus a `data` object. Parsing is
defensive: a missing or non-object `data` yields an empty (non-nil) map, and
only the presence of a top-level JSON object is required. Confirm the exact
envelope against the published webhook guide.

## Webhook verification algorithm

`VerifyWebhookSignature` computes HMAC-SHA256 (hex) of the raw request body
keyed with the shared webhook secret and compares it, constant-time and
case-insensitively, to the value of the `mono-webhook-secret` header. Confirm
against the published webhook guide.

## `x-realtime` header

`WithRealtime()` sends `x-realtime: 1` on every request. The documented
realtime Connect endpoints are the intended consumers; the header is harmless
on other endpoints, but confirm whether per-request opt-in is preferred.

## `FetchBvnDetails` vs `FetchBvnDetailsLegacy`

The API mapping lists two distinct routes (`POST /v3/lookup/bvn/details` and
`POST /v3/lookup/bvn`) under the same operation name "Fetch BVN Details".
Both are implemented as separate methods; the latter is named
`FetchBvnDetailsLegacy` to disambiguate.

## Query parameters

GET operations that may take query parameters accept a
`mono.QueryParams` (`map[string]string`) rather than a typed query struct,
because the documented query parameters per endpoint are not fully
specified. Callers pass only documented parameters.

## Request body fields

Request structs contain conservative, well-known fields from the public API
reference (e.g. mandate creation: `customer`, `bank_code`, `account_number`,
`amount`, `currency`, `frequency`, `mandate_type`, `narration`). Fields that
could not be confirmed are omitted rather than invented. Notably:

- `ConnectPartners.ReauthSession` mirrors `ReauthLogin`
  (`username`/`password`); the documented body may differ.
- `CreditWorthiness` sends an empty JSON object (no documented body
  parameters).
- `Telco` login/OTP/token-exchange fields (`phone`, `network`, `otp`,
  `token`, `provider`) follow typical Mono telco naming.

## Shared-route operations

Distinct documented operations that share a route are separate methods:
`InitiateOnetimePayment` vs `InitiateMandateAuthorisation`
(`POST /v2/payments/initiate`), `CreateInstantDisbursement` vs
`CreateScheduledDisbursement`, `InitiateOneTimeFundRequest` vs
`InitiateRecurringFundRequest`, `InitiateAccountLinking` vs
`AccountReauthorisation`, `RetrieveAMandate` vs
`RetrieveAMandateViaReference` (the latter sends a `reference` query
parameter), `CreateAMandate` vs `SignedMandateApiReferenceDeprecated`.

## Typed response models

Typed `Data` models exist only for well-known shapes (`Customer`,
`Payment`, `Mandate`, `Bank`, account-number lookup result, customer
transaction list). All other operations return `json.RawMessage` as `Data`;
`Response.RawData` is always preserved.
