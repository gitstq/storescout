// Package cli implements the StoreScout command-line interface.
package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gitstq/storescout/internal/appstore"
	"github.com/gitstq/storescout/internal/store"
)

// Version is the CLI semver, overridden at build time via -ldflags.
var Version = "1.0.0"

const usage = `StoreScout — App Store intelligence, price-drop & version tracker (no Apple ID needed)

Usage:
  storescout <command> [flags] [arguments]

Discovery:
  search <query>            Search apps on a storefront
  lookup  <id|bundleId>...  Show full details for one or more apps
  compare <id|bundleId>...  Compare apps (or one app across storefronts)
  price   <id|bundleId>...  Compare prices across multiple storefronts
  genres                    List App Store category ids

Tracking (local-first):
  watch add <refs...>       Add apps to your watchlist
  watch rm  <refs...>       Remove apps
  watch list                Show the watchlist
  watch sync                Snapshot every watched app (run it on a schedule)
  watch diff                Show version/price/rating changes vs last snapshot
  watch timeline <ref>      Show the local snapshot history of one app

Output & config:
  report [flags]            Build a self-contained HTML report
  config get [key]          Show config (or one key)
  config set <k> <v>        Set a config value (country|format|entity|priceCountries)
  version                   Print version

Common flags (every command):
  -c, --country us     Storefront code (us, cn, jp, gb, de, ...)
  -f, --format table   table | json | csv | md | html
  -e, --entity software  software | iPadSoftware | macSoftware
      --data-dir DIR   Override the local data directory
      --no-cache       Bypass the on-disk response cache
      --timeout 20s    Per-request timeout
  -o, --out FILE       Write to a file instead of stdout
  -h, --help           Command help

Examples:
  storescout search "procreate" -c us -n 5
  storescout lookup 425078282 -c us
  storescout price 425078282 --countries us,cn,jp,de,gb
  storescout search vpngate --genre utilities --free --sort rating -f md
  storescout watch add 425078282 -c us && storescout watch sync
`

type globalOpts struct {
	country string
	format  string
	entity  string
	dataDir string
	noCache bool
	timeout time.Duration
	verbose bool
	out     string
}

// App wires dependencies for one CLI invocation.
type App struct {
	Stdout io.Writer
	Stderr io.Writer
}

// New returns an App writing to the provided streams.
func New(out, errw io.Writer) *App {
	return &App{Stdout: out, Stderr: errw}
}

// Run dispatches a command and returns a process exit code.
func (a *App) Run(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(a.Stdout, usage)
		return 0
	}
	cmd, rest := args[0], args[1:]
	var code int
	switch cmd {
	case "search":
		code = a.cmdSearch(rest)
	case "lookup", "get", "show":
		code = a.cmdLookup(rest)
	case "compare":
		code = a.cmdCompare(rest)
	case "price":
		code = a.cmdPrice(rest)
	case "watch":
		code = a.cmdWatch(rest)
	case "report":
		code = a.cmdReport(rest)
	case "genres", "categories":
		code = a.cmdGenres(rest)
	case "config":
		code = a.cmdConfig(rest)
	case "version", "--version", "-v":
		fmt.Fprintf(a.Stdout, "storescout version %s\n", Version)
		return 0
	case "help", "-h", "--help":
		fmt.Fprint(a.Stdout, usage)
		return 0
	default:
		fmt.Fprintf(a.Stderr, "unknown command %q\n\n%s", cmd, usage)
		return 2
	}
	return code
}

// addCommon binds shared flags onto a FlagSet, seeding defaults from config.
func addCommon(fs *flag.FlagSet, g *globalOpts, cfg store.Config) {
	fs.StringVar(&g.country, "c", cfg.Country, "storefront")
	fs.StringVar(&g.country, "country", cfg.Country, "storefront")
	fs.StringVar(&g.format, "f", cfg.Format, "format")
	fs.StringVar(&g.format, "format", cfg.Format, "format")
	fs.StringVar(&g.entity, "e", cfg.Entity, "entity")
	fs.StringVar(&g.entity, "entity", cfg.Entity, "entity")
	fs.StringVar(&g.dataDir, "data-dir", "", "data directory")
	fs.BoolVar(&g.noCache, "no-cache", false, "bypass cache")
	fs.DurationVar(&g.timeout, "timeout", 20*time.Second, "request timeout")
	fs.BoolVar(&g.verbose, "verbose", false, "verbose")
	fs.StringVar(&g.out, "o", "", "output file")
	fs.StringVar(&g.out, "out", "", "output file")
}

// bootstrap resolves the store manager and API client. Saved config (config.json)
// fills country/format/entity only when the corresponding flag was not passed.
func (a *App) bootstrap(fs *flag.FlagSet, g *globalOpts) (*appstore.Client, *store.Manager, store.Config, error) {
	mgr, err := store.NewManager(g.dataDir)
	if err != nil {
		return nil, nil, store.DefaultConfig(), err
	}
	cfg, err := mgr.LoadConfig()
	if err != nil {
		return nil, nil, cfg, err
	}
	explicit := map[string]bool{}
	if fs != nil {
		fs.Visit(func(f *flag.Flag) { explicit[f.Name] = true })
	}
	if !explicit["c"] && !explicit["country"] {
		g.country = cfg.Country
	}
	if !explicit["f"] && !explicit["format"] {
		g.format = cfg.Format
	}
	if !explicit["e"] && !explicit["entity"] {
		g.entity = cfg.Entity
	}
	ttl := time.Duration(cfg.CacheTTLMin) * time.Minute
	if g.noCache || cfg.CacheTTLMin <= 0 {
		ttl = 0
	}
	cache := appstore.NewCache(mgr.CacheDir(), ttl)
	if g.country == "" {
		g.country = cfg.Country
	}
	client := appstore.New(g.country, g.entity, cache, g.timeout)
	return client, mgr, cfg, nil
}

func (a *App) emit(text, outFile string) error {
	if outFile == "" {
		_, err := io.WriteString(a.Stdout, text)
		return err
	}
	return os.WriteFile(outFile, []byte(text), 0o644)
}

func (a *App) fail(err error) int {
	fmt.Fprintf(a.Stderr, "error: %v\n", err)
	return 1
}

// ---------- shared filtering / sorting ----------

type listControls struct {
	genre string
	free  bool
	paid  bool
	sort  string
	limit int
}

func filterAndSort(apps []appstore.App, c listControls) []appstore.App {
	out := apps
	if c.genre != "" {
		g, ok := appstore.ResolveGenre(c.genre)
		want := ""
		if ok {
			want = g.ID
		}
		slugName := slugLower(c.genre)
		filtered := out[:0]
		for _, ap := range out {
			// Filter on the PRIMARY category for predictable results; Apple apps
			// may also carry secondary genres, which we intentionally ignore.
			match := false
			if want != "" && strconv.FormatInt(ap.PrimaryGenreID, 10) == want {
				match = true
			}
			if !match && slugLower(ap.PrimaryGenre) == slugName {
				match = true
			}
			if match {
				filtered = append(filtered, ap)
			}
		}
		out = filtered
	}
	if c.free {
		kept := out[:0]
		for _, ap := range out {
			if ap.IsFree {
				kept = append(kept, ap)
			}
		}
		out = kept
	}
	if c.paid {
		kept := out[:0]
		for _, ap := range out {
			if !ap.IsFree {
				kept = append(kept, ap)
			}
		}
		out = kept
	}
	sortApps(out, c.sort)
	if c.limit > 0 && len(out) > c.limit {
		out = out[:c.limit]
	}
	return out
}

func slugLower(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func sortApps(apps []appstore.App, mode string) {
	less := func(i, j int) bool { return false }
	switch mode {
	case "rating":
		less = func(i, j int) bool { return apps[i].AverageRating > apps[j].AverageRating }
	case "ratings", "popular", "popularity":
		less = func(i, j int) bool { return apps[i].RatingCount > apps[j].RatingCount }
	case "price":
		less = func(i, j int) bool { return apps[i].Price < apps[j].Price }
	case "price-desc":
		less = func(i, j int) bool { return apps[i].Price > apps[j].Price }
	case "name":
		less = func(i, j int) bool { return strings.ToLower(apps[i].TrackName) < strings.ToLower(apps[j].TrackName) }
	case "size":
		less = func(i, j int) bool { return apps[i].FileSizeBytes > apps[j].FileSizeBytes }
	case "updated":
		less = func(i, j int) bool { return apps[i].CurrentReleaseAt > apps[j].CurrentReleaseAt }
	default:
		return // keep API relevance order
	}
	sort.SliceStable(apps, less)
}

func ctxWithTimeout(d time.Duration) (context.Context, context.CancelFunc) {
	if d <= 0 {
		d = 20 * time.Second
	}
	return context.WithTimeout(context.Background(), d)
}

// boolFlagger is implemented by flag's boolean values; used to tell whether a
// flag consumes the following token as its value.
type boolFlagger interface {
	IsBoolFlag() bool
}

// parseInterspersed parses flags that may appear after positional arguments
// (e.g. `storescout search procreate -c us -n 5`), which the stdlib flag package
// otherwise stops parsing at the first positional.
func parseInterspersed(fs *flag.FlagSet, args []string) error {
	isBool := map[string]bool{}
	fs.VisitAll(func(f *flag.Flag) {
		if bf, ok := f.Value.(boolFlagger); ok && bf.IsBoolFlag() {
			isBool[f.Name] = true
		}
	})
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		t := args[i]
		if t == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if len(t) > 1 && t[0] == '-' {
			key := strings.TrimLeft(t, "-")
			name := key
			hasEq := strings.Contains(key, "=")
			if hasEq {
				name = strings.SplitN(key, "=", 2)[0]
			}
			flags = append(flags, t)
			f := fs.Lookup(name)
			if f != nil && !isBool[name] && !hasEq && i+1 < len(args) {
				flags = append(flags, args[i+1])
				i++
			}
		} else {
			pos = append(pos, t)
		}
	}
	return fs.Parse(append(flags, pos...))
}
