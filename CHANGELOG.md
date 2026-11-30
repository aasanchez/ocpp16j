# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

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

[Unreleased]: https://github.com/aasanchez/ocpp16j/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/aasanchez/ocpp16j/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/aasanchez/ocpp16j/compare/v0.0.1...v0.1.0
[0.0.1]: https://github.com/aasanchez/ocpp16j/releases/tag/v0.0.1
[#23]: https://github.com/aasanchez/ocpp16j/pull/23
[#24]: https://github.com/aasanchez/ocpp16j/pull/24
[#25]: https://github.com/aasanchez/ocpp16j/pull/25
[#26]: https://github.com/aasanchez/ocpp16j/pull/26
[#27]: https://github.com/aasanchez/ocpp16j/pull/27
[#28]: https://github.com/aasanchez/ocpp16j/pull/28
