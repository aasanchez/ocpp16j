# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Build System

- A release tag must have a signature of the maintainer again.
- `scripts/annotate-go-diagnostics.sh` also works with bash 3.2, the version of
  macOS. Its tests failed there, so `scripts/release.sh` stopped before the tag.

## [1.2.0] - 2026-12-26

This release adds the messages of the Security Whitepaper to the codec, and tells
the application which message a fault belongs to.

### Features

- Add the 11 Actions of the Security Whitepaper ("Improved security for OCPP
  1.6-J", Edition 4): `ActionCertificateSigned`, `ActionDeleteCertificate`,
  `ActionExtendedTriggerMessage`, `ActionGetInstalledCertificateIds`,
  `ActionGetLog`, `ActionInstallCertificate`, `ActionLogStatusNotification`,
  `ActionSecurityEventNotification`, `ActionSignCertificate`,
  `ActionSignedFirmwareStatusNotification` and `ActionSignedUpdateFirmware`.
  `Action.IsValid` returns true for them, and `DecodePayload` and
  `EncodePayload` read and write their messages. A fault cites its section as
  "OCPP 1.6 Security section 5.17". The tests check the codecs against the 22
  schemas of the whitepaper.
- `ValidationError` has two new fields, `MessageType` and `UniqueId`. `Parse`
  sets them on each fault of a message whose type it can read, so that an
  application can answer a `Call` that has a fault with a `CallError`.

### Build System

- A release tag needs no signature for now.
- Add bats tests of the release scripts (`scripts/*.bats`, from the shared
  template), the `make test-scripts` target and the CI job "Script tests",
  which the required checks now include.

### Tests

- Adopt the testing policy in [docs/testing.md](docs/testing.md): each test
  file has one level (unit or functional) set by its name and build
  constraint. The tests of `tests/`, `tests_fuzz/`, `tests_benchmark/` and
  `tests_race/` move beside the code, without build tags, so plain
  `go test ./...` runs every level, every fuzz seed and the race tests. CI
  runs every level under `-race`, holds the package to 90% coverage and
  checks the level of each test file. New `make` targets: `check`,
  `test-unit`, `test-functional`, `test-integration`, `test-coverage-html`,
  `lint-levels`. `make test-all` is gone; `make test` replaces it. No API
  change. ([#42])

## [1.1.0] - 2026-12-20

This release moves the module to the `evcorehq` GitHub organization. It
needs `ocpp16messages` v1.3.0 and `ocpp16types` v1.2.0, the first releases
at their new paths. The API of v1.0.0 is unchanged.

### Build System

- The module path is now `github.com/evcorehq/ocpp16j`. It was
  `github.com/aasanchez/ocpp16j`. The module now requires
  `github.com/evcorehq/ocpp16messages` v1.3.0 and
  `github.com/evcorehq/ocpp16types` v1.2.0. To upgrade, replace the old
  paths with the new ones in your imports and run `go get
  github.com/evcorehq/ocpp16j@v1.1.0`. Versions up to v1.0.0 stay
  available at the old path. ([#41])

## [1.0.0] - 2026-11-30

The first stable release. It follows OCPP-J 1.6 with errata v1.0, and
encodes and decodes the Payload of all 28 Actions with `ocpp16messages`
v1.1.0 and `ocpp16types` v1.0.1. It breaks the v0.2.0 API; each entry
below says how to upgrade.

### ⚠ BREAKING CHANGES

- The package name is `ocpp16j`, the last element of the module path, as in
  `ocpp16types` and `ocpp16messages`. It was `ocpp16json`. To upgrade,
  drop the `ocpp16json` import alias and write `ocpp16j.Parse` instead of
  `ocpp16json.Parse`. ([#26])
- `Call`, `CallResult` and `CallError` are immutable: their fields are
  unexported and read with accessors (`UniqueId()`, `Action()`,
  `Payload()`, `ErrorCode()`, `ErrorDescription()`, `ErrorDetails()`).
  `NewCall`, `NewCallResult` and `NewCallError` take the Payload and the
  ErrorDetails as `json.RawMessage`, not `any`, and keep a copy. `Message`
  has `UniqueId()` instead of `MessageId()` and only the three message
  types implement it. ([#27])
- `Action` is a type with the 28 Actions of OCPP 1.6 (`ActionAuthorize` to
  `ActionUpdateFirmware`) and `IsValid`; `Call.Action()` returns it
  (OCPP-J 1.6, Table 4). ([#27])
- `UniqueId` is a struct with `Value()` and `String()`. `NewUniqueId`
  accepts the empty string, because Table 3 states only a maximum, and
  counts the 36 characters as Unicode characters, not bytes. ([#27])
- `ErrorCode` follows the enumeration pattern of `ocpp16types`: the
  constants are `ErrorCodeNotImplemented` to `ErrorCodeGenericError`, and
  `ParseErrorCode` replaces `NewErrorCode` (Table 7). ([#27])
- Errors are `*ValidationError` values with `Field`, `Value`, `Rule` (the
  exact spec text), `Section` and `Err`, like in `ocpp16types`. They wrap
  `ErrInvalidMessage` or `ErrUnsupportedMessageType`; the other sentinel
  errors are removed. `Parse` and `NewCallError` report every element that
  breaks a rule, joined with `errors.Join`. An empty Action is accepted:
  Table 4 states no minimum. ([#27])
- Removed, because OCPP-J does not call for them: `Registry`,
  `PayloadDecoder`, `JSONDecoder`, `DecodedMessage`, `NewDecodedCall`,
  `NewDecodedCallResult`, `IsCall`, `IsCallResult`, `IsCallError`,
  `AsCall`, `AsCallResult` and `AsCallError` (use a type switch). The
  JSON form of each payload comes in a later release. ([#27])

### Features

- `WebSocketSubprotocol` is the WebSocket subprotocol name "ocpp1.6"
  (OCPP-J 1.6, section 3.1.2, Table 1). `KeyWebSocketPingInterval` and
  `KeyAuthorizationKey` are the configuration keys of section 7, Table 8
  and errata v1.0 item 3.10. They are constants only: the package does
  not use them. ([#36])
- `DecodePayload` and `EncodePayload` map the Payload of a Call or
  CallResult to the message types of `ocpp16messages` v1.1.0, for the core
  Actions that the Charge Point sends: Authorize, BootNotification,
  DataTransfer, Heartbeat, MeterValues, StartTransaction,
  StatusNotification and StopTransaction. `Payload` is the type constraint
  that lists these messages. ([#29])
- `DecodePayload` is strict: it reports a missing required field, a field
  that the message does not define, also in a nested object (errata v1.0,
  item 3.1), a wrong JSON type and every rule of `ocpp16types` and
  `ocpp16messages`. An integer must be a JSON number with no fraction and
  no exponent (errata v1.0, item 2.3). ([#29])
- `*PayloadError` reports one fault of a Payload with its field path, the
  exact rule, the section and the ErrorCode of Table 7 for it:
  FormationViolation, TypeConstraintViolation,
  OccurenceConstraintViolation or PropertyConstraintViolation. It wraps
  `ErrInvalidMessage`. ([#29])
- `DecodePayload` reads the unit `Celcius` of a SampledValue as `Celsius`,
  and `EncodePayload` always writes `Celsius` (errata v1.0, item 2.1).
  StopTransaction.req has no required reason (errata v1.0, item 2.5).
  ([#29])

- `DecodePayload` and `EncodePayload` also cover the core Actions that the
  Central System sends: ChangeAvailability, ChangeConfiguration,
  ClearCache, GetConfiguration, RemoteStartTransaction,
  RemoteStopTransaction, Reset and UnlockConnector, with the classes
  KeyValue, ChargingProfile, ChargingSchedule and ChargingSchedulePeriod.
  A decimal is a JSON number; `DecodePayload` writes one with an exponent,
  such as `1.5e1`, in decimal notation. ([#30])

- `DecodePayload` and `EncodePayload` also cover the Firmware Management
  and Local Auth List Management Actions: GetDiagnostics,
  DiagnosticsStatusNotification, FirmwareStatusNotification,
  UpdateFirmware, GetLocalListVersion and SendLocalList, with the class
  AuthorizationData. retries and retryInterval are integers (errata v1.0,
  item 2.4), and expiryDate and parentIdTag belong inside idTagInfo
  (errata v1.0, item 2.2). ([#31])

- `DecodePayload` and `EncodePayload` also cover the Reservation, Smart
  Charging and Remote Trigger Actions: ReserveNow, CancelReservation,
  SetChargingProfile, ClearChargingProfile, GetCompositeSchedule and
  TriggerMessage. They now cover all 28 Actions of OCPP 1.6. ([#32])

### Bug Fixes

- `Parse`, `NewCall`, `NewCallResult`, `NewCallError` and `NewUniqueId`
  reject text that is not valid UTF-8 (OCPP-J 1.6, section 4.1.2). Before,
  `Parse` accepted it, and `json.Marshal` replaced each invalid byte with
  U+FFFD without an error. ([#28])
- The Payload of a Call or CallResult must be a JSON object or `null`
  (Tables 4 and 5); an array, string, number or boolean is an error.
  ([#28])
- The errorDetails of a CallError must be a JSON object (Table 6): "If
  there are no error details you MUST fill in an empty object {}." `null`
  is an error. ([#28])
- `Parse` reports a wrong UniqueId and a wrong Payload of a CallResult
  together, like for the other message types. ([#28])

### Documentation

- `README.md`, `AGENTS.md` and `CONTRIBUTING.md` follow the same structure
  as in `ocpp16types` and `ocpp16messages`. `AGENTS.md` replaces
  `CLAUDE.md` and keeps its OCPP-J terminology table. `CHANGELOG.md`,
  `CLA.md`, `CODE_OF_CONDUCT.md` and `CODEOWNERS` are added; `plan.md` is
  removed. ([#25])

### Tests

- The schema conformance tests check `DecodePayload` and `EncodePayload`
  of all 28 Actions against the 56 official OCPP-J 1.6 JSON schemas
  (section 4.2.4, errata v1.0 item 3.6), copied to `tests/testdata/schemas`
  from `aasanchez/ocpp.md`. For each field they check the required fields,
  the JSON types, the integers, maxLength, the enums, the date-time format
  and that no extra field is accepted. No difference was found. ([#34])
- `FuzzDecodePayload` fuzzes `DecodePayload` of all 56 messages, seeded
  with payloads built from the official schemas. It checks that a decoded
  payload encodes and that decode then encode is stable, and that every
  error holds a `*PayloadError` with an ErrorCode of Table 7. The race
  suite decodes and encodes payloads from many goroutines, and the
  benchmark suite measures `DecodePayload` and `EncodePayload`. ([#35])

### Build System

- Go 1.26 is the minimum, as in the sibling libraries. `golangci.yml` and
  the `Makefile` are the files shared with `ocpp16types` and
  `ocpp16messages`; the fuzz, race and benchmark suites use the sibling
  layout. ([#23])
- The workflows, the release scripts and the release workflow are the ones
  of the sibling libraries. The release workflow verifies that a pushed tag
  is annotated and signed by a GPG key of the repository owner. The
  benchstat, CodeQL, Scorecard and tag-policy workflows are removed. ([#24])

## [0.2.0] - 2026-03-27

### Documentation

- The documentation is transport agnostic: the JSON can come from any
  source, not only a WebSocket.

## [0.1.0] - 2026-03-26

### Features

- `Parse`, `NewCall`, `NewCallResult`, `NewCallError`, `UniqueId`,
  `ErrorCode`, `Registry` and `JSONDecoder`, with fuzz, race and benchmark
  suites.

## [0.0.1] - 2026-03-09

### Features

- First release.

[Unreleased]: https://github.com/evcorehq/ocpp16j/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/evcorehq/ocpp16j/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/evcorehq/ocpp16j/compare/v0.2.0...v1.0.0
[0.2.0]: https://github.com/evcorehq/ocpp16j/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/evcorehq/ocpp16j/compare/v0.0.1...v0.1.0
[0.0.1]: https://github.com/evcorehq/ocpp16j/releases/tag/v0.0.1
[#23]: https://github.com/evcorehq/ocpp16j/pull/23
[#24]: https://github.com/evcorehq/ocpp16j/pull/24
[#25]: https://github.com/evcorehq/ocpp16j/pull/25
[#26]: https://github.com/evcorehq/ocpp16j/pull/26
[#27]: https://github.com/evcorehq/ocpp16j/pull/27
[#28]: https://github.com/evcorehq/ocpp16j/pull/28
[#29]: https://github.com/evcorehq/ocpp16j/pull/29
[#30]: https://github.com/evcorehq/ocpp16j/pull/30
[#31]: https://github.com/evcorehq/ocpp16j/pull/31
[#32]: https://github.com/evcorehq/ocpp16j/pull/32
[#34]: https://github.com/evcorehq/ocpp16j/pull/34
[#35]: https://github.com/evcorehq/ocpp16j/pull/35
[#36]: https://github.com/evcorehq/ocpp16j/pull/36
[#41]: https://github.com/evcorehq/ocpp16j/pull/41
[#42]: https://github.com/evcorehq/ocpp16j/pull/42
