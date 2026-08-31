package cli

import (
	"context"
	"flag"
	"fmt"
	"strings"
	"sync"

	"github.com/gitstq/storescout/internal/appstore"
	"github.com/gitstq/storescout/internal/render"
	"github.com/gitstq/storescout/internal/store"
)

// normalizeRefs flattens positional args and comma-separated lists.
func normalizeRefs(args []string) []string {
	var out []string
	for _, a := range args {
		for _, part := range strings.Split(a, ",") {
			if p := strings.TrimSpace(part); p != "" {
				out = append(out, p)
			}
		}
	}
	return out
}

func (a *App) cmdLookup(args []string) int {
	var g globalOpts
	fs := flag.NewFlagSet("lookup", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	addCommon(fs, &g, store.DefaultConfig())
	if err := parseInterspersed(fs, args); err != nil {
		return 2
	}
	refs := normalizeRefs(fs.Args())
	if len(refs) == 0 {
		fmt.Fprintln(a.Stderr, "error: lookup needs a numeric track id or bundle id, e.g.  storescout lookup 425078282")
		return 2
	}
	client, _, _, err := a.bootstrap(fs, &g)
	if err != nil {
		return a.fail(err)
	}
	ctx, cancel := ctxWithTimeout(g.timeout)
	defer cancel()
	apps, err := client.LookupRefs(ctx, refs, g.country)
	if err != nil {
		return a.fail(err)
	}
	var out string
	switch g.format {
	case render.Table, "":
		var b strings.Builder
		for _, ap := range apps {
			b.WriteString(render.RenderCard(ap))
		}
		out = b.String()
	default:
		out, err = render.RenderApps(apps, g.format)
		if err != nil {
			return a.fail(err)
		}
	}
	return a.exitEmit(out, g.out)
}

func (a *App) cmdCompare(args []string) int {
	var g globalOpts
	var countries string
	fs := flag.NewFlagSet("compare", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	addCommon(fs, &g, store.DefaultConfig())
	fs.StringVar(&countries, "countries", "", "compare one app across storefronts: us,cn,jp")
	if err := parseInterspersed(fs, args); err != nil {
		return 2
	}
	refs := normalizeRefs(fs.Args())
	if len(refs) == 0 {
		fmt.Fprintln(a.Stderr, "error: compare needs at least one id/bundleId (two to compare side by side)")
		return 2
	}
	client, _, cfg, err := a.bootstrap(fs, &g)
	if err != nil {
		return a.fail(err)
	}
	ctx, cancel := ctxWithTimeout(g.timeout)
	defer cancel()

	var apps []appstore.App
	if codes := parseCountries(countries, cfg); len(codes) > 1 && len(refs) == 1 {
		apps, err = fetchAcross(ctx, client, refs[0], codes)
	} else {
		apps, err = client.LookupRefs(ctx, refs, g.country)
	}
	if err != nil {
		return a.fail(err)
	}
	if len(apps) < 1 {
		return a.fail(appstore.ErrNotFound)
	}
	out, err := formatAppsOr(apps, g.format, render.RenderCompare(apps))
	if err != nil {
		return a.fail(err)
	}
	return a.exitEmit(out, g.out)
}

func (a *App) cmdPrice(args []string) int {
	var g globalOpts
	var countries string
	fs := flag.NewFlagSet("price", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	addCommon(fs, &g, store.DefaultConfig())
	fs.StringVar(&countries, "countries", "", "storefronts to compare (default from config: us,cn,jp,gb,de)")
	if err := parseInterspersed(fs, args); err != nil {
		return 2
	}
	refs := normalizeRefs(fs.Args())
	if len(refs) == 0 {
		fmt.Fprintln(a.Stderr, "error: price needs at least one id/bundleId")
		return 2
	}
	client, _, cfg, err := a.bootstrap(fs, &g)
	if err != nil {
		return a.fail(err)
	}
	codes := parseCountries(countries, cfg)
	ctx, cancel := ctxWithTimeout(g.timeout + g.timeout) // multiple storefronts
	defer cancel()

	matrix := make(map[string][]render.PriceCell, len(refs))
	var mu sync.Mutex
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	var firstErr error
	var errMu sync.Mutex
	for _, ref := range refs {
		for _, co := range codes {
			wg.Add(1)
			go func(ref, co string) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				apps, err := client.LookupRefs(ctx, []string{ref}, co)
				cell := render.PriceCell{Country: co, Found: false}
				if err == nil && len(apps) == 1 {
					cell.App = apps[0]
					cell.Found = true
				}
				mu.Lock()
				matrix[ref] = append(matrix[ref], cell)
				mu.Unlock()
				if err != nil && err != appstore.ErrNotFound {
					errMu.Lock()
					if firstErr == nil {
						firstErr = err
					}
					errMu.Unlock()
				}
			}(ref, co)
		}
	}
	wg.Wait()
	if firstErr != nil {
		return a.fail(firstErr)
	}

	out := render.RenderPriceMatrix(matrix, refs, codes)
	if g.format == render.JSON {
		// Provide a machine-readable view.
		out, err = render.RenderApps(flattenMatrix(matrix, refs), render.JSON)
	}
	if err != nil {
		return a.fail(err)
	}
	return a.exitEmit(out, g.out)
}

// fetchAcross fetches one reference on several storefronts.
func fetchAcross(ctx context.Context, client *appstore.Client, ref string, countries []string) ([]appstore.App, error) {
	var out []appstore.App
	for _, co := range countries {
		apps, err := client.LookupRefs(ctx, []string{ref}, co)
		if err == appstore.ErrNotFound {
			continue
		}
		if err != nil {
			return out, err
		}
		out = append(out, apps...)
	}
	return out, nil
}

func flattenMatrix(m map[string][]render.PriceCell, refs []string) []appstore.App {
	var out []appstore.App
	for _, ref := range refs {
		for _, c := range m[ref] {
			if c.Found {
				out = append(out, c.App)
			}
		}
	}
	return out
}

// formatAppsOr returns structured output when a machine format is requested,
// otherwise the supplied human view.
func formatAppsOr(apps []appstore.App, format, human string) (string, error) {
	switch format {
	case render.JSON, render.CSV, render.MD:
		return render.RenderApps(apps, format)
	default:
		return human, nil
	}
}

func parseCountries(csv string, cfg store.Config) []string {
	if strings.TrimSpace(csv) == "" {
		csv = cfg.DefaultCountries
	}
	var out []string
	seen := map[string]bool{}
	for _, c := range strings.Split(csv, ",") {
		c = strings.ToLower(strings.TrimSpace(c))
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	if len(out) == 0 {
		return []string{"us"}
	}
	return out
}

func (a *App) exitEmit(text, file string) int {
	if err := a.emit(text, file); err != nil {
		return a.fail(err)
	}
	return 0
}
