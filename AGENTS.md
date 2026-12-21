# AGENTS.md

This file is for people and coding agents who change `ocpp16j`. It lists the
tools you need, the commands to run and the rules of the project.
[CONTRIBUTING.md](CONTRIBUTING.md) explains the rules and the pull request
process.

## What this package is

`ocpp16j` holds OCPP-J 1.6, the JSON encoding of OCPP 1.6: the RPC framework
of section 4 (the `Call`, `CallResult` and `CallError` message structures,
message type numbers, the message ID and the error codes of Table 7), the
JSON form of the payloads and the rules of the OCPP-J errata v1.0. It holds
nothing else:

- The types of chapter 7 (Types) of OCPP 1.6 Edition 2, such as
  `CiString20Type`, `IdToken` and `ChargingProfile`, and their rules belong to
  [`ocpp16types`](https://github.com/evcorehq/ocpp16types).
- The messages of chapter 6 (Messages) and the rules of their fields, such as
  `connectorId >= 0`, belong to
  [`ocpp16messages`](https://github.com/evcorehq/ocpp16messages).
- WebSocket connections, timeouts, matching a `CallResult` to its `Call` and
  every other piece of workflow belong to the application.

Do not check a chapter 6 or chapter 7 rule again here. The payload codec
reads JSON into the types of `ocpp16messages` and `ocpp16types` through
their constructors, and maps their errors to the ErrorCode of Table 7.

## Terminology

The code uses the words of OCPP-J 1.6, section 4. Reading the code should
feel like reading the spec.

| Spec term | Meaning |
| --- | --- |
| Message | The JSON array (not "frame") |
| MessageTypeId, MessageTypeNumber | The integer 2, 3 or 4 (Table 2) |
| UniqueId, messageId | The string that matches a response to its request; at most 36 characters (Table 3) |
| Action | The case-sensitive name of the remote procedure (Table 4) |
| Payload | The JSON object with the arguments or the result; `null` and `{}` are both allowed when there is no payload (Tables 4 and 5) |
| Call, CallResult, CallError | Message types 2, 3 and 4 |
| Req, Conf | The request and the confirmation of an Action: the Payload of a Call and of its CallResult. The types are those of `ocpp16messages` (chapter 6) |
| ErrorCode | A code of Table 7, with the spec spelling, also `OccurenceConstraintViolation` and `FormationViolation` (errata 5.1, 5.2) |
| ErrorDescription | "Should be filled in if possible, otherwise a clear empty string" (Table 6) |
| ErrorDetails | A JSON object; `{}` when there are no details (Table 6) |
| Charge Point, Central System | The two OCPP actors |

## Prerequisites

- Go 1.26 or later (the minimum in `go.mod`).
- `make` and `git`.
- For `make lint`: [golangci-lint](https://golangci-lint.run/) v2.15.0, the
  version CI pins. It runs staticcheck, so staticcheck needs no install of
  its own.
- For `make lint-md`: [Node.js](https://nodejs.org/), for `npx`. The target
  runs markdownlint-cli at the version that CI pins.
- For `make format`: [gci](https://github.com/daixiang0/gci),
  [gofumpt](https://github.com/mvdan/gofumpt),
  [golines](https://github.com/segmentio/golines) and
  [ripgrep](https://github.com/BurntSushi/ripgrep) (`rg`).

`make api-diff` and `make release-check` download their tools with `go run`.

## Commands

The `Makefile` is the same in `ocpp16types`, `ocpp16messages` and `ocpp16j`.

| Command | What it does |
| --- | --- |
| `make test` | Coverage run of every level, then the fuzzers |
| `make check` | Lint, unit and functional tests, and build: what CI checks |
| `make test-unit` | Unit tests only (`*_test.go`, `-tags=unit`) |
| `make test-functional` | Functional tests only (`*_functional_test.go`, `-tags=functional`) |
| `make test-race` | Every level with the race detector |
| `make test-coverage` | Every level under `-race`, each package held to its floor (90%) |
| `make test-example` | The `Example` functions |
| `make test-fuzz` | Each fuzz target for `FUZZ_TIME` (default 5s) |
| `make test-bench` | Benchmarks, saved to `reports/bench.txt` |
| `make test-scripts` | The bats tests of the shell scripts (`scripts/*.bats`). Needs bats 1.13.0 |
| `make lint` | golangci-lint, go vet (also with `GOARCH=386`) and the test-levels check. It fails on any finding |
| `make lint-levels` | The test-levels check alone (docs/testing.md section 4) |
| `make lint-md` | markdownlint on every Markdown file, with `.markdownlint.json`. It fails on any finding |
| `make format` | Format the code |
| `make api-diff` | Exported API changes compared with `origin/main` |
| `make release-check` | Exported API changes since the latest release, and the suggested next version |

## Rules

- **Spec first.** Every rule cites its section, table or errata item of
  OCPP-J 1.6. When the code and the spec differ, the spec wins. The spec
  source is the repository `aasanchez/ocpp.md`: the OCPP-J part at the end of
  `OCPP16.md` (with errata v1.0 as notes), the PDF in `spec.d/` and the JSON
  schemas in `spec.d/schemas/json`. A copy of the schemas is in
  `testdata/schemas`; `schema_conformance_functional_test.go` checks every
  payload codec against them. When the schemas change in `ocpp.md`, copy
  them again. The seeds of `FuzzDecodePayload` in
  `testdata/seeds/payloads.json` are the payloads that the schema test
  builds; `TestSchemaConformance_fuzzSeeds` fails when they differ.
- **First-class types.** A spec concept with a rule is its own Go type with
  a validating constructor, not a bare `string` or `int`.
- **Minimal API.** Export only what the spec needs. Weigh every new exported
  name.
- **Report, do not decide.** Functions return errors. The package never
  panics, logs or exits.
- **Definition of done.** A change updates the tests, examples, godoc,
  doc.go, README and, for an API or rule change, a line under `Unreleased` in
  CHANGELOG.md, in the same pull request.
- **Branches** follow [Conventional Branch](https://conventionalbranch.org/):
  `feature/`, `bugfix/`, `hotfix/`, `release/` or `chore/`, then a short
  description in lower case with hyphens.
- **No AI attribution** in commits, pull requests, issues, reviews or code
  comments.
- **Plain language** (ISO 24495-1) in docs, godoc and error text.
