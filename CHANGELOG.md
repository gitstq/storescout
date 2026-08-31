# Changelog

All notable changes to StoreScout are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project
adheres to [Semantic Versioning](https://semver.org/).

## [1.0.0] - 2026-08-31

### 🎉 First stable release

### Added
- `search` — keyword search across iPhone/iPad/Mac entities with client-side
  primary-category filtering, free/paid filters and 8 sort modes.
- `lookup` — detailed app cards by numeric track id or bundle id, single or
  batched (also aliased as `get`/`show`).
- `compare` — side-by-side comparison of multiple apps or one app across
  storefronts.
- `price` — multi-storefront native-currency price matrix.
- `watch` — local-first tracking pipeline: `add`, `rm`, `list`, `sync`,
  `diff` (version bump / price drop / rating growth) and `timeline`.
- `report` — self-contained dark-mode HTML report from a query or watchlist.
- `genres` — built-in table of 41 App Store category ids (verified against
  live payloads).
- `config` — persistent defaults plus `STORESCOUT_HOME` and
  `STORESCOUT_API_BASE` environment overrides.
- Output formats: aligned CJK-aware table, JSON, CSV, Markdown, HTML.
- Resilient transport: exponential backoff on 429/5xx, polite pacing and a TTL
  response cache.
- Zero third-party dependencies (Go standard library only).
- Cross-platform static binaries for linux/darwin/windows × amd64/arm64 with
  `SHA256SUMS.txt`, plus a GitHub Actions CI workflow.
- Trilingual documentation: English, 简体中文, 繁體中文.

[1.0.0]: https://github.com/gitstq/storescout/releases/tag/v1.0.0
