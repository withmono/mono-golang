# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- `WithLogger(*slog.Logger)` and `WithDebug(bool)` client options: completed
  requests are logged at `Info` level with `method`, `path`, `status`,
  `duration_ms` and `bytes`; in debug mode the raw request/response bodies
  are additionally logged at `Debug` level. Failed requests (no response)
  are logged at `Error` level. Request headers are never logged, so the
  `mono-sec-key` value can never appear in log output.
- Webhook event parsing and dispatch: `WebhookEvent`,
  `ParseWebhookEvent` (top-level `event` with `type` fallback, defensive
  `data` decoding), `WebhookDispatcher` (`Register`, `Dispatch`, `Handle`)
  and the `ErrInvalidSignature` sentinel error.

### Removed

- `DirectDebit.SignedMandateApiReferenceDeprecated` (deprecated in the API
  reference; use `DirectDebit.CreateAMandate` instead).

## [0.1.0] - 2026-11-27

### Added

- Initial release.
- `mono.New` client with options: `WithBaseURL`, `WithTimeout`,
  `WithHTTPClient`, `WithRealtime`.
- Full API coverage (140 operations):
  - Customers (8)
  - Connect: Auth (3), Accounts (8), Transactions (3), Statements (2),
    Enrichment (10), Investments (3), Partners (6)
  - Payments (3)
  - Direct Debit (16)
  - Disburse (14)
  - Money Operations (5)
  - Lookup (10), BVN (4), CAC (9), Phone (3), Watchlist (7)
  - Prove (6)
  - Telco (7)
  - WhatsApp Payments (11)
  - Misc (2)
- Generic `Response[T]` envelope with raw `data` preservation.
- Typed error taxonomy with sentinel errors (`ErrAuthentication`,
  `ErrPermissionDenied`, `ErrValidation`, `ErrNotFound`, `ErrConflict`,
  `ErrRateLimited`, `ErrAPI`, `ErrNetwork`, `ErrTimeout`) and
  `errors.Is`/`errors.As` support.
- Webhook signature verification (`ComputeWebhookSignature`,
  `VerifyWebhookSignature`) based on the `mono-webhook-secret` header.
- No automatic retries (mutating payment operations are never retried).
