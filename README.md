<div align="center">

# 🍊 StoreScout

**App Store intelligence, price-drop & version tracker — cross-platform, zero-dependency, no Apple ID required.**

🌐 **Languages:** English · [简体中文](docs/README.zh-CN.md) · [繁體中文](docs/README.zh-TW.md)

[![CI](https://github.com/gitstq/storescout/actions/workflows/ci.yml/badge.svg)](https://github.com/gitstq/storescout/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Go Report](https://img.shields.io/badge/go-1.22+-00ADD8?logo=go&logoColor=white)](go.mod)
[![Release](https://img.shields.io/github/v/release/gitstq/storescout?color=orange&label=Release)](https://github.com/gitstq/storescout/releases/latest)

</div>

---

## 📥 Downloads (v1.0.0)

Pre-built, dependency-free binaries are attached to every [Release](https://github.com/gitstq/storescout/releases/latest):

| Platform | Architecture | Download |
| --- | --- | --- |
| 🐧 Linux | x86_64 (amd64) | [`storescout_1.0.0_linux_amd64.tar.gz`](https://github.com/gitstq/storescout/releases/latest/download/storescout_1.0.0_linux_amd64.tar.gz) |
| 🐧 Linux | ARM64 | [`storescout_1.0.0_linux_arm64.tar.gz`](https://github.com/gitstq/storescout/releases/latest/download/storescout_1.0.0_linux_arm64.tar.gz) |
| 🍎 macOS | Intel (amd64) | [`storescout_1.0.0_darwin_amd64.tar.gz`](https://github.com/gitstq/storescout/releases/latest/download/storescout_1.0.0_darwin_amd64.tar.gz) |
| 🍎 macOS | Apple Silicon (arm64) | [`storescout_1.0.0_darwin_arm64.tar.gz`](https://github.com/gitstq/storescout/releases/latest/download/storescout_1.0.0_darwin_arm64.tar.gz) |
| 🪟 Windows | x86_64 (amd64) | [`storescout_1.0.0_windows_amd64.zip`](https://github.com/gitstq/storescout/releases/latest/download/storescout_1.0.0_windows_amd64.zip) |
| 🪟 Windows | ARM64 | [`storescout_1.0.0_windows_arm64.zip`](https://github.com/gitstq/storescout/releases/latest/download/storescout_1.0.0_windows_arm64.zip) |

> Every archive ships with a `SHA256SUMS.txt` manifest so you can verify integrity. macOS Gatekeeper note: this is an unsigned binary — run `xattr -d com.apple.quarantine storescout` if needed.

---

## 🎉 Introduction

**StoreScout** turns Apple's *public* iTunes Search/Lookup metadata into a fast, local-first command-line workbench for anyone who researches iOS/iPadOS/macOS apps — developers tracking competitors, QA comparing regional builds, price-watchers hunting regional discounts, and power users who want a private, scriptable alternative to clicking through the App Store.

### The pain it solves 🧩
- Existing App-Store CLIs focus on **authenticated IPA downloads**, which need your Apple ID, 2FA and keychain access — overkill and a privacy concern when you only want *information*.
- The App Store itself makes **cross-region comparison** painful: prices, versions and ratings differ across 170+ storefronts, and you must switch accounts/regions to see them.
- There is no lightweight, offline-friendly way to **watch an app over time** and be told the moment it ships an update or drops its price.

### How StoreScout is different ✅
- 🔓 **No Apple ID, no login, no DRM** — it only reads Apple's public metadata endpoints.
- 🪶 **Zero third-party dependencies** — pure Go standard library; a single static binary ~3 MB.
- 🌍 **170+ storefronts** — search, lookup and compare localized prices/versions/ratings in one command.
- 🕰️ **Local-first tracking** — append-only JSONL snapshots build a real version/price timeline on your machine (nothing is uploaded).
- 🧮 **Five output formats** — aligned tables, JSON, CSV, Markdown and a self-contained HTML report.
- 🧰 **Automation-friendly** — deterministic exit codes, cron-ready `watch sync`, pipe-friendly stdout.

> 💡 **Inspiration & originality:** the project was inspired by the trending Go tool [`ipatool`](https://github.com/majd/ipatool), which proved demand for a CLI around the App Store. StoreScout deliberately solves a *different* problem (intelligence & tracking vs. authenticated binary download), was designed and implemented from scratch, and contains no third-party code.

---

## ✨ Features

- 🔎 **Powerful search** — keyword search with client-side category, free/paid filters and 8 sort modes (`relevance`, `rating`, `popularity`, `price`, `price-desc`, `name`, `size`, `updated`).
- 🪪 **Rich lookup** — resolve by numeric track ID **or bundle ID**, single or batched, with a detailed card (version, size, age rating, min OS, languages, release notes, description).
- 🌐 **Multi-storefront price matrix** — compare the *same* app across `us,cn,jp,gb,de,...` at once to spot regional pricing differences.
- ⚖️ **Side-by-side compare** — compare multiple apps, or one app across storefronts.
- ⭐ **iPhone / iPad / Mac** entities (`software`, `iPadSoftware`, `macSoftware`).
- 📚 **Verified category table** — 41 App Store genre IDs built in (`storescout genres`), with correct client-side filtering (the public search API silently ignores server-side genre filters — StoreScout handles this for you).
- 📡 **Resilient HTTP** — exponential backoff on 429/5xx, polite request pacing, and a TTL response cache to be gentle on Apple's API.
- 💾 **Watchlist & snapshots** — `watch add/sync/diff/timeline` detect **version bumps, price drops/rises and rating growth**.
- 🖥️ **HTML reports** — generate a standalone dark-mode dashboard from a query or your watchlist.
- 🧭 **Sensible config** — persistent defaults (`config set country jp`) plus `STORESCOUT_HOME` / `STORESCOUT_API_BASE` environment overrides.
- 🈶 **CJK-aware tables** — aligned output even when app names contain Chinese/Japanese/Korean characters.

---

## 🚀 Quick Start

### Requirements
- Any of Linux, macOS or Windows; no runtime, no installer, no network account.
- Building from source needs **Go 1.22+**.

### Option A — download a binary (recommended)
```bash
# Linux x86_64 example
curl -L -o storescout.tar.gz https://github.com/gitstq/storescout/releases/latest/download/storescout_1.0.0_linux_amd64.tar.gz
tar -xzf storescout.tar.gz
./storescout_1.0.0_linux_amd64/storescout version
```

### Option B — install with Go
```bash
go install github.com/gitstq/storescout@latest
storescout version
```

### Option C — build from source
```bash
git clone https://github.com/gitstq/storescout.git
cd storescout
make build          # or: go build -o storescout .
./storescout help
```

### Your first 30 seconds
```bash
# 1) Search the US store, top 5 by rating, as a table
storescout search "procreate" -c us -n 5 --sort rating

# 2) Full detail card for an app (track id or bundle id both work)
storescout lookup 479516143 -c us
storescout lookup com.tencent.xin -c cn

# 3) Compare the price of one app across five storefronts
storescout price 479516143 --countries us,cn,jp,gb,de
```

---

## 📖 Usage Guide

### Global flags (work on every command)
| Flag | Description | Default |
| --- | --- | --- |
| `-c, --country` | Storefront code (`us`, `cn`, `jp`, …) | `us` |
| `-f, --format` | `table` \| `json` \| `csv` \| `md` \| `html` | `table` |
| `-e, --entity` | `software` \| `iPadSoftware` \| `macSoftware` | `software` |
| `-o, --out` | Write output to a file | stdout |
| `--no-cache` | Bypass the on-disk response cache | off |
| `--timeout` | Per-request timeout | `20s` |
| `--data-dir` | Override local data directory | OS default |
| `--verbose` | Extra diagnostics on stderr | off |

> Flags may appear **before or after** positional arguments — `storescout search vpngate -c cn -n 3` and `storescout search -c cn -n 3 vpngate` are equivalent.

### 🔎 search
```bash
storescout search <query> [flags]
  -n, --limit N        max results (default 10)
  -g, --genre X        primary category: id (6002) or name ("Utilities")
      --free           free apps only
      --paid           paid apps only
      --sort MODE      relevance|rating|popularity|price|price-desc|name|size|updated
  -l, --lang en_us     optional language hint
```
Examples:
```bash
storescout search vpn --free --genre utilities --sort popularity -n 10
storescout search notebook -c jp --sort rating -f md -o notebooks.md
storescout search "photo editor" -f json > results.json
```

### 🪪 lookup / get
```bash
storescout lookup 479516143                 # detailed card
storescout lookup com.mojang.minecraftpe    # by bundle id
storescout lookup 479516143,310633997 -f json   # batch + JSON
```

### ⚖️ compare
```bash
# Two different apps side by side
storescout compare 479516143 310633997 -c us
# One app across storefronts
storescout compare 479516143 --countries us,jp,gb
```

### 🌍 price
```bash
storescout price 479516143 --countries us,cn,jp,gb,de,tr
storescout price 479516143 310633997 --countries us,jp,de -f json
```
`n/a` means the app is not available on that storefront. Prices are shown in each store's **native currency**; StoreScout intentionally does not fabricate FX rates.

### 🕰️ watch — local tracking pipeline
```bash
storescout watch add 479516143 -c us       # track + save a baseline snapshot
storescout watch list                       # show tracked apps (-f json supported)
storescout watch sync                       # refresh every tracked app (run on schedule)
storescout watch diff                       # report version/price/rating changes
storescout watch timeline 479516143         # full local history
storescout watch rm 479516143               # stop tracking
```
Run `watch sync` on a schedule (cron / Task Scheduler / launchd), then `watch diff`:
```cron
# every day at 09:00, refresh snapshots and append changes to a log
0 9 * * * /usr/local/bin/storescout watch sync --quiet && /usr/local/bin/storescout watch diff >> ~/storescout-changes.log
```
> ℹ️ Apple's public API exposes only the **current** version, so historical version/price points come from snapshots **you** accumulate over time — StoreScout is honest about this rather than inventing history.

### 🖥️ report
```bash
storescout report -q "productivity" -c us -n 25 -o report.html   # from a search
storescout report --watch -o watchlist.html                      # from watchlist
```

### 📚 genres & ⚙️ config
```bash
storescout genres                 # list category ids (also -f json)
storescout config get             # show resolved config + data directory
storescout config set country jp  # persist a default storefront
storescout config set format json
```

### 🗂️ Where is my data?
| OS | Data directory | Cache |
| --- | --- | --- |
| Linux | `$XDG_DATA_HOME/storescout` or `~/.local/share/storescout` | `~/.cache/storescout` |
| macOS | `~/Library/Application Support/storescout` | `~/Library/Caches/storescout` |
| Windows | `%AppData%\StoreScout` | `%LocalAppData%\StoreScout\cache` |

`watchlist.json` and human-readable `snapshots/*.jsonl` are plain JSON you can inspect or back up.

### 📷 Sample output

A real generated dashboard is checked in at [`docs/sample-report.html`](docs/sample-report.html) — open it in any browser. Terminal examples for every command are shown above; community screenshots are welcome (see Contributing).

---

## 💡 Design Notes & Roadmap

### Why this design
- **Standard library only** ⇒ auditable, reproducible builds and tiny static binaries that cross-compile cleanly to six OS/arch targets.
- **Public API only** ⇒ no credentials, no ToS-gray authentication, no DRM handling — the tool stays safe and legal to operate.
- **Local-first history** ⇒ your watchlist and snapshots never leave the machine; there is no telemetry and no server.
- **Separation of packages** ⇒ `appstore` (transport), `store` (persistence), `render` (formats), `cli` (commands) are independently testable; the test suite is hermetic (httptest + fixtures) and passes under `-race`.

### Roadmap 🛣️
- [ ] App review/comment retrieval and sentiment summary
- [ ] `watch diff --notify` desktop/webhook notifications
- [ ] Interactive TUI mode
- [ ] Snapshot export to SQLite and trend charts
- [ ] Developer/publisher lookup and "apps by this developer"
- [ ] More entities (Apple TV, Apple Watch) where the public API supports them

Community votes and PRs shape priorities — open an issue to propose a feature.

---

## 📦 Build & Deployment

### Cross-platform release builds
```bash
make release                 # or: VERSION=1.0.0 bash scripts/build.sh
```
This produces, under `dist/`, archives for `linux/{amd64,arm64}`, `darwin/{amd64,arm64}`, `windows/{amd64,arm64}` plus `SHA256SUMS.txt`. Builds are `CGO_ENABLED=0`, stripped (`-s -w`) and reproducible with `-trimpath`.

### Verify a download
```bash
sha256sum -c SHA256SUMS.txt --ignore-missing
```

### Deploy as a service / cron job
StoreScout is a single static binary with config under the data directory above — copy it anywhere and schedule `watch sync` + `watch diff`. It needs no database, daemon or open port.

### Compatibility matrix
| | linux x86_64/arm64 | macOS Intel/Apple Silicon | Windows x86_64/arm64 |
| --- | --- | --- | --- |
| Prebuilt binary | ✅ | ✅ | ✅ |
| Tested in CI | ✅ (ubuntu/macos/windows) | ✅ | ✅ |

---

## 🤝 Contributing

Contributions are very welcome! Please read [CONTRIBUTING.md](CONTRIBUTING.md) for the workflow. Quick version:

1. 🍴 Fork & create a branch: `git checkout -b feat/my-feature`
2. 🧪 Add tests and ensure `make fmt && make vet && make race` is green
3. ✍️ Use [Conventional Commits](https://www.conventionalcommits.org/): `feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `chore:`
4. 🔀 Open a pull request describing the problem and solution

For bugs, open an issue with the command run, storefront, expected vs. actual output. Be kind and constructive — see the code of conduct expectations in CONTRIBUTING.md.

---

## 🔒 Privacy & Legal

- StoreScout only contacts Apple's public `itunes.apple.com` metadata endpoints; it never asks for, stores or transmits an Apple ID or password.
- No analytics, no telemetry, no phoning home. Your watchlist and snapshots stay local.
- StoreScout is an **independent** project. It is not affiliated with, endorsed by, or sponsored by Apple Inc. "App Store", "iPhone", "iPad" and "macOS" are trademarks of Apple Inc.
- You are responsible for complying with Apple's terms for the public metadata you retrieve.

---

## 📄 License

Released under the [MIT License](LICENSE). © 2026 gitstq
