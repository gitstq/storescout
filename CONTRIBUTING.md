# Contributing to StoreScout

Thanks for taking the time to contribute! StoreScout aims to stay small,
dependency-free (Go standard library only) and trustworthy (public API only,
local-first). The guidelines below keep it that way.

## Ways to contribute

- 🐛 **Bug reports** — open an issue with the exact command, storefront (`-c`),
  what you expected and what happened. Include output with `--verbose` if useful.
- 💡 **Feature ideas** — open an issue describing the use case first; for a
  focused tool, a strong "why" matters more than a big "what".
- 🔀 **Pull requests** — bug fixes, new commands/flags, tests, docs and
  translations are all welcome.
- 🌐 **Translations / docs** — the README ships in English, Simplified Chinese
  and Traditional Chinese; improvements and new languages are appreciated.

## Development setup

```bash
git clone https://github.com/gitstq/storescout.git
cd storescout
go version            # requires Go 1.22+
make fmt              # gofmt
make vet              # go vet
make race             # tests with the race detector
make build            # produce the local binary
```

### Testing rules

- Core logic lives in `internal/...` and must stay covered by **hermetic**
  tests (use `net/http/httptest` and the fixtures in `testdata/`; do not call
  the live Apple API from tests).
- Run the full suite before opening a PR:

```bash
go test ./... -race -count=1
```

- When adding a command, add at least: flag-parsing coverage, one happy-path
  test against a fake server, and an error/edge-case test.

## Coding standards

- **Standard library only** — do not add third-party modules without first
  opening an issue and getting agreement.
- Keep functions small, comment exported identifiers, and run `gofmt -s`.
- Never log or persist credentials — StoreScout must never require an Apple ID.
- Respect the public API: handle rate limits (429) and 5xx gracefully and keep
  request pacing polite.
- Output must remain pipe-friendly: data to stdout, diagnostics to stderr.

## Commit & PR conventions

Use [Conventional Commits](https://www.conventionalcommits.org/):

- `feat: add watch --notify flag`
- `fix: handle empty result page without error`
- `docs: clarify multi-storefront pricing`
- `refactor: extract table renderer`
- `test: cover offset pagination`
- `chore: bump ci go version`

Open PRs against `main`. Describe the problem, the approach, and how you tested
it. Keep PRs focused; split unrelated changes.

## Release checklist (maintainers)

1. Update `CHANGELOG.md` and the version.
2. `VERSION=x.y.z bash scripts/build.sh` and verify `dist/SHA256SUMS.txt`.
3. Tag `vx.y.z`, push the tag, and attach every archive + checksums to the
   GitHub Release.

## Code of conduct

Be respectful, assume good faith, and keep discussions constructive. Harassment
or abuse of any kind will not be tolerated.
