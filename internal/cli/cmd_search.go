package cli

import (
	"flag"
	"fmt"
	"strings"

	"github.com/gitstq/storescout/internal/appstore"
	"github.com/gitstq/storescout/internal/render"
	"github.com/gitstq/storescout/internal/store"
)

func (a *App) cmdSearch(args []string) int {
	var g globalOpts
	var ctl listControls
	var lang string
	fs := flag.NewFlagSet("search", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	addCommon(fs, &g, store.DefaultConfig())
	fs.IntVar(&ctl.limit, "n", 10, "max results")
	fs.IntVar(&ctl.limit, "limit", 10, "max results")
	fs.StringVar(&ctl.genre, "genre", "", "filter by category id or name")
	fs.StringVar(&ctl.genre, "g", "", "filter by category id or name")
	fs.BoolVar(&ctl.free, "free", false, "free apps only")
	fs.BoolVar(&ctl.paid, "paid", false, "paid apps only")
	fs.StringVar(&ctl.sort, "sort", "relevance", "relevance|rating|popularity|price|price-desc|name|size|updated")
	fs.StringVar(&lang, "l", "", "language hint, e.g. en_us / zh_cn")
	fs.StringVar(&lang, "lang", "", "language hint")
	if err := parseInterspersed(fs, args); err != nil {
		return 2
	}
	query := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if query == "" {
		fmt.Fprintln(a.Stderr, "error: search requires a query, e.g.  storescout search \"procreate\"")
		return 2
	}
	if ctl.genre != "" {
		if _, ok := appstore.ResolveGenre(ctl.genre); !ok {
			fmt.Fprintf(a.Stderr, "warning: unknown genre %q (see `storescout genres`); falling back to name match\n", ctl.genre)
		}
	}

	client, _, _, err := a.bootstrap(fs, &g)
	if err != nil {
		return a.fail(err)
	}
	// Fetch a bit more than requested so client-side genre/price filters still
	// have material to work with, capped by a single API page.
	fetchN := ctl.limit
	if ctl.genre != "" || ctl.free || ctl.paid {
		fetchN = ctl.limit * 4
		if fetchN < 50 {
			fetchN = 50
		}
	}
	if fetchN > appstore.MaxPageSize {
		fetchN = appstore.MaxPageSize
	}
	ctx, cancel := ctxWithTimeout(g.timeout)
	defer cancel()
	apps, err := client.Search(ctx, appstore.SearchOptions{
		Term: query, Country: g.country, Entity: g.entity, Lang: lang, Limit: fetchN,
	})
	if err != nil {
		return a.fail(err)
	}
	apps = filterAndSort(apps, ctl)

	out, err := renderList(query, apps, g.format)
	if err != nil {
		return a.fail(err)
	}
	if err := a.emit(out, g.out); err != nil {
		return a.fail(err)
	}
	if g.verbose {
		fmt.Fprintf(a.Stderr, "fetched %d apps for %q on storefront %s\n", len(apps), query, g.country)
	}
	return 0
}

// renderList dispatches list rendering, including the HTML report shape.
func renderList(query string, apps []appstore.App, format string) (string, error) {
	if format == render.HTML {
		return render.RenderHTMLReport(render.HTMLReport{
			Title:    "Search: " + query,
			Subtitle: fmt.Sprintf("%d result(s) from Apple's public App Store metadata", len(apps)),
			Apps:     apps,
		})
	}
	if !render.ValidFormat(format) {
		return "", fmt.Errorf("unknown format %q", format)
	}
	return render.RenderApps(apps, format)
}
