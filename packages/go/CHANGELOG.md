# Changelog

All notable changes to the Oway Go SDK will be documented in this file.

## [Unreleased]

## [0.4.6] - 2026-12-16

### Added

- `ReportMilestone` on the carrier client, with typed milestone requests, responses, coordinates, and constants for the existing Carrier API endpoint.
- `ReportExceptionWithIdempotencyKey` and the optional Carrier API exception `Idempotency-Key` header, preventing duplicate exception records when a response is lost or retried.
- Optional `Latitude` and `Longitude` on `CarrierAddress`, allowing carrier applications to use exact stop coordinates when available.

## [0.4.5] - 2026-11-18

### Added

- `StrapsRequired` on `ShipmentRequest`: set it to state that a load needs cargo straps. "Cargo straps required" is then printed on the shipment's documents and shown to the carrier. It adds no charge and does not change the quote. `Shipment` reports it back as `StrapsRequired`.

## [0.4.4] - 2026-11-03

### Added

- `RequestCarrierUploadURL`, `ConfirmCarrierUpload`, and `GetCarrierUploadedDocument` helpers for hosted POD registration and retrieval. Delivery accepts an optional `ProofOfDeliveryDocumentId` after authorized POD review.
- Runnable shipper and carrier sandbox examples with persistent recovery state and explicit business-state checks.

### Fixed

- Existing generated enum names remain available when the additive upload schemas require qualified enum names.
- Authentication and documentation links clarify company-key requirements and onboarding.

## [0.4.3]

### Added

- `PickupAccessorials` and `DeliveryAccessorials` on `Quote`: the services the
  quote was priced for at each stop, as the request asked for them, with the
  `QuoteStopAccessorials` alias. Nil when the quote recorded none.
- Regenerated from the production API: optional `Country` on `Address`
  (defaults to US), `CustomerReference` on `QuoteRequest`, `Country` and
  `PhoneExtension` on carrier addresses, the `REJECTED` order status, and the
  quote batch and quote-by-reference operations in the generated `client`
  package.

### Changed

- `Tracking.EstimatedDeliveryDate` and `Tracking.OrderStatus` keep their types;
  the API now documents both as nullable, so they marshal as JSON `null` when
  unset instead of being omitted.

## [0.4.2]

### Added

- Optional `PhoneExtension` on appointment contacts. It preserves leading zeros;
  nil omits the field, while a pointer to an empty string explicitly clears it.
  Base phone numbers remain E.164. Address extensions have the same update semantics.


### Added

- Hazardous material declarations: `Hazmat` and `HazmatPaper` on `QuoteRequest`
  and `ShipmentRequest`, with the `HazmatPaper`, `HazmatEntry`,
  `HazmatCertification`, `HazmatClassification`, `HazmatPackingGroup`,
  `HazmatCertificationStatement` and `HazmatFinding` aliases. Unknown facts are
  omitted from requests, never sent as null. See `docs/hazmat-capture.md`.
- `WithIdempotencyKey(ctx, key)` sets the `Idempotency-Key` that
  `CreateShipment` sends.

### Fixed

- `CreateShipment` retried a 5xx, 408 or 429 without an idempotency key, so a
  create that succeeded behind a lost response could make a second shipment.
  Every attempt of a call now sends one key: the caller's, or one generated per
  call.
- `Error.IsRetryable` is true for 409 `idempotency_key_in_progress`, which the
  API asks callers to retry.

Purely additive for existing callers.

## [0.4.1] - 2026-10-09

### Changed

- Shipment `referenceNumbers` documentation now allows up to 100 entries, each
  at most 128 characters. Supplied order and repeated values are preserved.
  Wire types and runtime behavior are unchanged. Confirm API support before
  submitting more than ten references.

## [0.3.1]

### Added

- `InvoiceLineItem.NmfcCode` — the NMFC commodity code for an invoice line, when
  the shipment supplied one. Nil when it did not; it never falls back to the
  freight class, which is a different thing. Lets consumers that bill or rate off
  the invoice read the NMFC the platform already stores per order component.
- Carrier milestone reporting, regenerated from the spec rather than added by
  hand: `POST /v1/carrier/shipments/{identifier}/milestones` with
  `MilestoneReportRequest` (`ARRIVED_AT_PICKUP`, `LOADED`, `DEPARTED_PICKUP`,
  `ARRIVED_AT_DELIVERY`, `UNLOADED`) and `ShipmentMilestoneDTO`.
- `QuoteRequestShipmentMode` (`ftl`, `ltl`).

Purely additive: every new field is a pointer and every new type is new, so
0.3.0 callers compile unchanged.

## [0.3.0]

### Added

- `Client.GetCarrierTracking(ctx, identifier)` convenience wrapper returning the GPS tracking history (`CarrierTracking`: order number, last-updated time, and an ordered list of GPS points) for a carrier shipment.
- `Client.TrackShipmentStatusOnly(ctx, orderNumber)` for lightweight status-only polling that omits the live position estimate.

### Changed

- **Breaking:** `Client.TrackShipment` now includes the live position estimate (GPS center, uncertainty radius, last-event time, delay flags) by default, via the new `include=location` query the server accepts. Callers who want status-only polling should use `TrackShipmentStatusOnly`.
- **Breaking:** `CarrierTracking` is now an alias of the generated `TrackingResponse` (the GPS tracking-history shape the carrier tracking endpoint actually returns).
- **Breaking:** Regenerated from the latest sandbox spec. Email fields (for example `ShipperDispatch.Email` and address email fields) are now typed as `openapi_types.Email` (an alias of `string`) to reflect the `email` format in the spec. Callers passing a plain `string` literal will need to wrap it, for example `openapi_types.Email("dispatch@example.com")`.

## [0.2.4]

### Added

- `ShipperDispatch` type alias on the public SDK surface, so callers can populate the dispatch contact without dropping into the `client` package.
- `ShipmentRequest.ShipperDispatch *ShipperDispatch` field. Pass a `*ShipperDispatch` value to attach the operational dispatch contact (the desk responsible for answering questions about the load) on shipment create. At least one of `Email` or `Phone` must be set. Existing callers that leave it `nil` send the same JSON body as before.

## [0.2.3]

### Added

- `Appointments`, `AppointmentRequirement`, `AppointmentContact`, and `AppointmentChannel` type aliases on the public SDK surface, so callers can populate the appointment block without dropping into the `client` package. The underlying generated types landed in 0.2.2; this release exposes them through the hand-written wrapper.
- `ShipmentRequest.Appointments *Appointments` field. Pass an `*Appointments` value to attach pickup and/or delivery `AppointmentRequirement` payloads on shipment create. Existing callers that leave it `nil` send the same JSON body as before.

## [0.2.2]

### Added

- `OrderComponent` now carries optional per-line-item freight fields: `Description`, `NmfcCode`, `PackagingType`, `PieceCount`. All four are pointer types and pass through to the server unchanged when set. Existing callers that only set `PalletCount`, `PoundsWeight`, and `Dimensions` continue to work without changes.
- Generated client picks up everything else that landed on sandbox between v0.2.1 and v0.2.2, including the new appointment endpoints (`GetAppointment`, `UpsertAppointment`, `GetAppointmentPdf`, appointment-document upload/delete) and the optional `Idempotency-Key` header on shipment creation. Convenience wrappers for the appointment endpoints will arrive in a follow-up.

### Changed

- The generated `CreateShipmentWithResponse` signature now takes a `*CreateShipmentParams` (for the optional `Idempotency-Key` header). The SDK-level `Client.CreateShipment` wrapper still presents the same `(ctx, *ShipmentRequest)` shape and passes `nil` params internally; callers who need idempotency can drop down to `GeneratedClient()` for now.

## [0.2.1]

### Added

- `oway.PalletDims(length, width, height int32) *Dimensions` helper. Lets callers construct dimensions inline without taking the address of each int32.

### Fixed

- README examples no longer show the deprecated `PalletDimensions []int32` field; they now use the modern `Dimensions` object via `oway.PalletDims`.

### Note

- The `packages/go/v0.2.0` tag was published to the Go module proxy against an older revision before the v0.2.0 work landed on main. Because proxy content is immutable per version, the actual v0.2.0 changes ship under this v0.2.1 tag.

## [0.2.0]

### Added

- `Error` now exposes `Code` (from `ProblemDetail.reason`), `Message` (server `detail` or `title`), `RequestID`, `Violations []Violation`, and `RawBody []byte`.
- `Violation{Field, Reason}` type and `AsError(err) (*Error, bool)` helper for use with `errors.As`.
- `parseHTTPError(status, requestID, body)` helper for advanced callers that bypass the wrapper.
- Per-request company API key via context: `ctx = oway.WithCompanyAPIKey(ctx, key)` then call any method.
- Full-jitter exponential backoff retries on transient HTTP errors (`408/429/500/502/503/504`), driven off `Error.IsRetryable()`. Configurable via `Config.MaxRetries` (default 3; `-1` disables).
- `Config.Logger *slog.Logger` for structured debug/info/warn/error output. SDK is silent when nil.
- `golangci-lint` baseline configuration (gofmt, govet, errcheck, ineffassign, staticcheck, unused, misspell, revive).

### Changed

- **Breaking:** Dropped the `*ForCompany` method variants. Use `WithCompanyAPIKey(ctx, key)` on the context, then call the regular method.
- **Breaking:** `Client.GetClient()` renamed to `Client.GeneratedClient()` to reflect its purpose.
- **Breaking:** `GetQuoteByID` renamed to `GetQuote` for consistency with other resource accessors.
- Minimum Go version is now `1.22` (was `1.24.0`, which exceeded released versions).
- Request IDs are now 128-bit random hex from `crypto/rand`. Replaces the nanosecond-timestamp scheme, which collided under concurrency.

### Fixed

- `refreshToken` now surfaces JSON decode errors instead of silently returning an empty token + zero expiry.
- `refreshToken` validates `accessToken` is non-empty and `expiresIn` is positive before caching.
- Removed `fmt.Printf` debug write from `New`; debug output now flows through `Config.Logger`.
- Removed an unchecked `interface{}` to `string` type assertion in the auth transport.
- Wrapper error messages now include the server's `requestId` and parsed problem code rather than a bare HTTP status.

## [0.1.0] - 2026-02-19

### Added

- Initial release of Oway Go SDK
- M2M authentication with `ClientID` and `ClientSecret`
- Per-company API key support
- Clean type aliases: `oway.Quote`, `oway.Shipment` (no "External" prefix)
- Error types with `IsRetryable()` method
- Thread-safe token management with `sync.RWMutex`
- Context support for timeouts and cancellation
- Request ID generation for tracing
