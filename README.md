# ocpp16j

[![CI](https://github.com/evcorehq/ocpp16j/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpp16j/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpp16j.svg)](https://pkg.go.dev/github.com/evcorehq/ocpp16j)
[![Go Report Card](https://goreportcard.com/badge/github.com/evcorehq/ocpp16j)](https://goreportcard.com/report/github.com/evcorehq/ocpp16j)
[![codecov](https://codecov.io/gh/evcorehq/ocpp16j/branch/main/graph/badge.svg)](https://codecov.io/gh/evcorehq/ocpp16j)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpp16j?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A Go implementation of OCPP-J 1.6, the JSON encoding of the Open Charge Point
Protocol 1.6: it parses, builds and validates the `Call`, `CallResult` and
`CallError` messages that a Charge Point and a Central System exchange.

## Overview

`ocpp16j` holds the RPC framework of OCPP-J 1.6 (section 4 of the OCPP-J
specification): the three message structures, the message type numbers, the
unique message ID, the error codes of a `CallError`, and the JSON form of
the Payload of each Action. It is transport
agnostic: the JSON can come from a WebSocket, a message broker or a file.

The OCPP 1.6 libraries split the spec by part. A rule belongs only to the
library of the part that states it:

| Library | Part of OCPP 1.6 |
|---|---|
| [`ocpp16types`](https://github.com/evcorehq/ocpp16types) | Edition 2, chapter 7, Types, and their rules; Security Whitepaper, chapter 6 |
| [`ocpp16messages`](https://github.com/evcorehq/ocpp16messages) | Edition 2, chapter 6, Messages, and the rules of their fields; Security Whitepaper, chapter 5 |
| [`ocpp16j`](https://github.com/evcorehq/ocpp16j) | OCPP-J 1.6: JSON encoding, message structures, schemas and `CallError` |

Every library follows its spec with the published errata. Where the
libraries and the spec disagree, the spec wins: open an issue.

### Key Features

- **Spec terms** - `Call`, `CallResult`, `CallError`, `UniqueId`, `Action`,
  `Payload` and `ErrorCode` use the names of OCPP-J 1.6, section 4
- **First-class types** - `MessageType`, `UniqueId`, `Action` and
  `ErrorCode` are Go types; `Call`, `CallResult` and `CallError` are
  immutable values with accessors
- **Payload codec** - `DecodePayload` and `EncodePayload` map the
  Payload of each Action to the message types of `ocpp16messages`, with
  strict checks and the Table 7 error code of each fault
- **Spec spelling** - the ten error codes of Table 7 keep the wire spelling,
  including `OccurenceConstraintViolation` (errata 5.1)
- **Zero Panics** - All errors returned, never panicked
- **Transport agnostic** - no WebSocket, no connection state, no workflow

**Status:** Stable - v1.2.0. It covers OCPP-J 1.6 with errata v1.0 and the
Payload of all 39 Actions (28 of Edition 2 and 11 of the Security
Whitepaper), built on `ocpp16messages` v1.3.0 and `ocpp16types` v1.2.0.
[CHANGELOG.md](CHANGELOG.md) lists each change.

## Requirements

- Go **1.26** or later (the minimum in `go.mod`; CI also tests the latest
  Go release).

## Installation

```bash
go get github.com/evcorehq/ocpp16j
```

Up to v1.0.0, the module path was `github.com/aasanchez/ocpp16j`. From
v1.1.0 it is `github.com/evcorehq/ocpp16j`; the API is the same.

## Versioning

The exported API follows [Semantic Versioning](https://semver.org/).
v1.0.0 is the first stable release. The module path has no major-version
suffix. [CHANGELOG.md](CHANGELOG.md) lists each change and how to upgrade.

## Usage

The OCPP-J message structures (section 4.2):

```text
Call:       [<MessageTypeId>, "<UniqueId>", "<Action>", {<Payload>}]
CallResult: [<MessageTypeId>, "<UniqueId>", {<Payload>}]
CallError:  [<MessageTypeId>, "<UniqueId>", "<errorCode>",
             "<errorDescription>", {<errorDetails>}]
```

A `CallResult` does not carry the Action: the receiver knows it from the
`Call` with the same UniqueId.

### Parse an incoming message

```go
message, err := ocpp16j.Parse(data)
if err != nil {
    // Each broken rule is a *ocpp16j.ValidationError with the element,
    // the spec text of the rule and its section.
    return err
}

switch message := message.(type) {
case ocpp16j.Call:
    fmt.Println(message.UniqueId(), message.Action()) // 19223201 BootNotification
case ocpp16j.CallResult:
    // the response to the Call with the same UniqueId
case ocpp16j.CallError:
    fmt.Println(message.ErrorCode(), message.ErrorDescription())
}
```

### Build a CallError

```go
uniqueId, err := ocpp16j.NewUniqueId("162376037")
if err != nil {
    return err
}

callError, err := ocpp16j.NewCallError(
    uniqueId,
    ocpp16j.ErrorCodeNotSupported,
    "SendLocalList.req not implemented",
    json.RawMessage(`{}`),
)
if err != nil {
    return err
}

data, err := json.Marshal(callError)
// [4,"162376037","NotSupported","SendLocalList.req not implemented",{}]
```

### Decode and encode a Payload

The Payload of a `Call` is the request (`Req`) of its Action, from
[`ocpp16messages`](https://github.com/evcorehq/ocpp16messages). The
application picks the type from the Action:

```go
call, _ := message.(ocpp16j.Call)
if call.Action() == ocpp16j.ActionBootNotification {
    req, err := ocpp16j.DecodePayload[bootnotification.Req](call.Payload())
    if err != nil {
        // Each fault is a *ocpp16j.PayloadError with the field and the
        // ErrorCode of Table 7, for example TypeConstraintViolation.
        return err
    }

    fmt.Println(req.ChargePointVendor()) // VendorX
}
```

`EncodePayload` writes a message as the Payload of a `CallResult` or a
`Call`:

```go
conf := heartbeat.NewConf(heartbeat.ConfFields{CurrentTime: now})

payload, err := ocpp16j.EncodePayload(conf)
if err != nil {
    return err
}

result, err := ocpp16j.NewCallResult(call.UniqueId(), payload)
```

### Error handling

Every rule that a message breaks is a `*ocpp16j.ValidationError` with the
element (`Field`), the exact spec text (`Rule`) and the OCPP-J section
(`Section`). It wraps one of two sentinel errors:

```go
_, err := ocpp16j.Parse(data)
switch {
case errors.Is(err, ocpp16j.ErrUnsupportedMessageType):
    // MessageTypeNumber is not 2, 3 or 4: section 4.1.3 says to ignore it
case errors.Is(err, ocpp16j.ErrInvalidMessage):
    // the message breaks another rule of section 4
}
```

A field of a Payload that breaks a rule is a `*ocpp16j.PayloadError`. It
also wraps `ErrInvalidMessage`, and names the `ErrorCode` of Table 7 for the
fault, so a receiver can answer with a correct `CallError`:

| Fault | ErrorCode |
|---|---|
| Not JSON, not an object, or a field the message does not define (errata 3.1) | `FormationViolation` |
| A field with the wrong JSON type | `TypeConstraintViolation` |
| A missing required field, or an empty list with cardinality 1..* | `OccurenceConstraintViolation` |
| A value that its type does not allow | `PropertyConstraintViolation` |

`Error()` never prints the rejected value, only its length; read the `Value`
field where your application decides it is safe.

The godoc on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16j)
lists every function, type and error, with runnable examples.

## Design Principles

1. **Spec first** - Every rule cites its OCPP-J section, table or errata item
2. **Spec terms** - Go names follow the words of OCPP-J 1.6, section 4
3. **First-class types** - A spec concept with a rule is its own type
4. **Minimal API** - Only what the spec needs is exported
5. **No Panics** - Library never panics, logs or exits; all errors returned
6. **No workflow** - Connections, timeouts and request matching belong to the
   application

## Spec Coverage

| OCPP-J 1.6 | Status |
|---|---|
| 4.1 A message is a JSON array (the wrapper) | Checked by `Parse` |
| 4.1.2 Valid JSON encoded with UTF-8 | Checked by `Parse` and the constructors |
| 4.1.3 Message Type Numbers 2, 3 and 4 (Table 2) | Checked by `Parse` (`ErrUnsupportedMessageType`) |
| 4.1.4 Message ID: a string of at most 36 characters (Table 3) | Checked by `Parse` and `NewUniqueId` |
| 4.1.4 Message ID unique per connection, equal in the response | Not checked: needs the connection state |
| 4.2.1 Call: 4 elements, Action a string, Payload a JSON object or null (Table 4) | Checked by `Parse` and `NewCall`; `Action.IsValid` for the 39 Actions |
| 4.2.2 CallResult: 3 elements, Payload a JSON object or null (Table 5) | Checked by `Parse` and `NewCallResult` |
| 4.2.3 CallError: 5 elements, ErrorCode of Table 7, errorDescription a string, errorDetails a JSON object (Table 6) | Checked by `Parse` and `NewCallError` |
| 4.2.1, 4.2.2 Payload fields, JSON types and required fields of each message, no extra fields (errata 3.1) | `DecodePayload` and `EncodePayload`, for all 39 Actions, those of the Security Whitepaper included |
| Table 7 ErrorCode of each Payload fault | `*PayloadError` |
| Errata 2.1 (Celcius), 2.2 (idTagInfo of SendLocalList), 2.3 and 2.4 (interval, retries and retryInterval are integers), 2.5 (StopTransaction reason is optional) | `DecodePayload` and `EncodePayload` |
| 3.1.2 WebSocket subprotocol name `ocpp1.6` (Table 1) | `WebSocketSubprotocol` |
| 4.2.4 Payload schemas (errata 3.6) | `DecodePayload` and `EncodePayload` are tested against the 56 official schemas and the 22 schemas of the Security Whitepaper in `testdata/schemas` |
| 7 Configuration keys WebSocketPingInterval (Table 8) and AuthorizationKey (errata 3.10) | `KeyWebSocketPingInterval`, `KeyAuthorizationKey`; values not checked |

## Development

### Commands

The `Makefile` is the same in `ocpp16types`, `ocpp16messages` and `ocpp16j`.
[AGENTS.md](AGENTS.md) lists the tools that each target needs.

```bash
make test               # Coverage run of every level, then the fuzzers
make check              # Lint, unit and functional tests, build: what CI checks
make test-unit          # Unit tests only (*_test.go)
make test-functional    # Functional tests only (*_functional_test.go)
make test-race          # Every level with the race detector
make test-coverage      # Every level under -race, each package held to its floor
make test-coverage-html # HTML coverage report, in reports/coverage.html
make test-example       # Example tests (the godoc examples)
make test-fuzz          # Each fuzz target for FUZZ_TIME (default 5s)
make test-bench         # Benchmarks, in reports/bench.txt
make lint               # golangci-lint, go vet (also GOARCH=386), test levels
make lint-md            # markdownlint on every Markdown file
make format             # gci, gofumpt, golines and gofmt
make api-diff           # Exported API changes compared with origin/main
make release-check      # Exported API changes since the latest release
make pkgsite            # Local documentation server on port 8080
```

### Tests

[docs/testing.md](docs/testing.md) is the testing policy: the test levels,
what a change owes, and how to run each level. The test level of a file
comes from its name and its build constraint:

- Unit tests: `*_test.go`, with `//go:build !functional && !integration`.
  Runnable examples, race tests, benchmarks and most fuzz targets are unit
  tests.
- Functional tests: `*_functional_test.go`, with
  `//go:build !unit && !integration`. Here they read the official schemas
  and the fuzz seeds in `testdata/`.

Fuzz targets and benchmarks sit beside the code they test. Plain
`go test ./...` runs every level, and each fuzz target over its seeds and
over the crashers saved in `testdata/fuzz/`. `make test-fuzz` fuzzes each
target for `FUZZ_TIME`; `make test-bench` runs the benchmarks.

CI runs every level once under the race detector, holds each package to
90% statement coverage, and checks the level of each test file. The
Weekly workflow fuzzes and benchmarks.

### CI

GitHub Actions runs the same workflows as in `ocpp16types` and
`ocpp16messages`: CI (module hygiene, every test level under the race detector
with a 90% coverage floor, golangci-lint v2.15.0, go vet also with
`GOARCH=386` and the test-levels check, docs smoke with markdownlint, API
diff, required checks), Dependency Review, Weekly Security, Weekly, Go Report
Card and Release.

### Project Structure

```text
.
├── *.go               # The package: Parse, Call, CallResult, CallError,
│                      # MessageType, UniqueId, Action, ErrorCode, errors
├── *_test.go          # Tests beside the code (docs/testing.md)
├── example_*_test.go  # Runnable examples shown on pkg.go.dev
├── testdata/          # Official schemas and fuzz seeds
├── docs/testing.md    # Testing policy
└── scripts/           # Release and CI helper scripts
```

## Documentation

The godoc is the main documentation. Read it on
[pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16j), or run a local
pkgsite server with `make pkgsite` and open
`http://localhost:8080/github.com/evcorehq/ocpp16j`.

Other sources:

- [OCPP 1.6 and OCPP-J 1.6
  specifications](https://www.openchargealliance.org/protocols/ocpp-16/)
- [`ocpp16messages`
  documentation](https://pkg.go.dev/github.com/evcorehq/ocpp16messages)
- [`ocpp16types`
  documentation](https://pkg.go.dev/github.com/evcorehq/ocpp16types)

## Security

Report a vulnerability in private, with [GitHub private vulnerability
reporting](https://github.com/evcorehq/ocpp16j/security). Do not open a
public issue for it.

The package never panics, logs or exits: a function reports each rule that
the input breaks as an error, and your application decides what to do.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) before you open a pull request.
[AGENTS.md](AGENTS.md) lists the tools, the commands and the rules of the
project, for people and coding agents.

## Changelog

[CHANGELOG.md](CHANGELOG.md) lists the changes in each release, with the
breaking changes and how to upgrade.

## License

[MIT](LICENSE). Copyright (c) 2026 Alexis Sánchez.

Contributions are accepted under the
[Contributor License Agreement](CLA.md).
