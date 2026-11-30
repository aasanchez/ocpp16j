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
