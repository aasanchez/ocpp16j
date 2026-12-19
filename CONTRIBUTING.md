# Contributing

Thanks for your interest in improving `ocpp16j`.

## Quick start

- Install the prerequisites listed in `AGENTS.md`.
- Run formatting and quality checks before opening a PR:
  - `make format`
  - `make lint`
  - `make lint-md` (when you change a Markdown file)
  - `make test`

### Lint configuration

`golangci.yml` is shared with `ocpp16types` and `ocpp16messages`: it
enables every linter (`default: all`) and every revive rule. Only the module
names in the `depguard` and `wrapcheck` settings differ. Change a rule in all
three repositories in the same way. Fix a finding instead of excluding it; add a
`//nolint:<linter> // <reason>` comment only where the spec or the layout of
the code needs it, and give the reason.

## What to include in PRs

### OCPP-J compliance changes

When changing a rule of the message structure or of the JSON form of a
payload, include:

- The OCPP-J 1.6 section, table or errata item, or a short excerpt.
- For a payload: the Action and whether it affects `.req` and/or `.conf`.
- The wire message that shows the problem.
- A minimal failing test demonstrating the previous behavior.
- Updated tests proving the new behavior (and no regressions).

### Adding new public API

- Add public API tests in `tests/` subdirectories using `package <name>_test`.
- Add examples only when they improve discoverability.
- Follow the constructor + validation pattern (`New*` returns `(T, error)`).

### Concurrency / immutability

If your change touches pointers, slices or maps:

- Ensure constructors do not store caller-owned references.
- Update `./tests_race` to cover the new/changed aliasing behavior.

## Opt-in suites

This repo has opt-in suites. CI runs the race suite on every pull request and
compiles the fuzz and benchmark suites; the Weekly workflow runs all three.
Run them locally with:

- Fuzz: `make test-fuzz` (`./tests_fuzz`, build tag `fuzz`)
- Race: `make test-race` (`./tests_race`, build tag `race`)
- Bench: `make test-bench` (`./tests_benchmark`, build tag `bench`)

`FuzzDecodePayload` fuzzes `DecodePayload` of all 56 messages. Each input
that decodes must encode, and the encoded payload must decode and encode
again to the same bytes. Each error must hold a `*PayloadError` with an
ErrorCode of Table 7.

## API changes

The "API diff" job of CI compares the exported API of every pull request with
its base commit. An incompatible change fails the job, unless a commit of the
pull request declares it breaking, in the Conventional Commits form
(`type!:` in the subject or a `BREAKING CHANGE:` footer). The module path has
no major-version suffix: it stays `github.com/aasanchez/ocpp16j`, also
after a breaking change. Run it locally before you open a pull request:

- `make api-diff` compares your working tree with `origin/main`
  (set `API_BASE` to compare with another git ref).
- `make release-check` compares a clean tree with the latest release tag and
  suggests the next version. Run it before you tag a release and copy the
  incompatible changes into the release notes.

Name every incompatible change in the pull request description.

## Contributor License Agreement

By opening a pull request you accept the
[Contributor License Agreement](CLA.md). It assigns the copyright of your
contribution to Alexis Sánchez, the copyright holder, so that the project can
stay under one license holder and be relicensed in the future.

## Pull requests

- Keep PRs focused and small where possible.
- Ensure Markdown changes pass `make lint-md`.
- Prefer atomic tests (one behavior per test function).
- Add a line to the `Unreleased` section of `CHANGELOG.md` for every change
  to the public API or to a validation rule, under the heading that fits:
  `⚠ BREAKING CHANGES`, `Features`, `Bug Fixes`, `Documentation` or
  `Build System` (the Conventional Changelog groups). Name the message or
  function, say what changed, cite the spec section and link the pull
  request. Say when the change breaks code written for an earlier version.

## Releasing

Releases follow the same steps as in `ocpp16types` and `ocpp16messages`.
Only the maintainer releases, from a machine with GPG set up, because every
tag is signed and annotated.

1. Move the `Unreleased` lines of `CHANGELOG.md` to a new section for the
   version, in a pull request, and merge it.
2. Run `make release-check` on `main` and check the suggested version.
3. Run `scripts/release.sh vX.Y.Z` on an up-to-date `main`. The script checks
   the tree, finds the `CHANGELOG.md` section of the version, runs
   `make test-all`, creates the signed tag, pushes it and publishes the
   GitHub release with that section as notes.

The Release workflow checks that a pushed `v*` tag is annotated and that
`git tag -v` accepts its signature, using the GPG keys of the repository owner
on GitHub (`https://github.com/aasanchez.gpg`). It then creates the GitHub
release from `CHANGELOG.md` if the script did not.

## Code of Conduct

This project follows [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).
