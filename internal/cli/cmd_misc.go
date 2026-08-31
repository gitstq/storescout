package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"strconv"
	"strings"

	"github.com/gitstq/storescout/internal/appstore"
	"github.com/gitstq/storescout/internal/render"
	"github.com/gitstq/storescout/internal/store"
)

func jsonMarshalIndent(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}

func (a *App) cmdGenres(args []string) int {
	var g globalOpts
	fs := flag.NewFlagSet("genres", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	addCommon(fs, &g, store.DefaultConfig())
	if err := parseInterspersed(fs, args); err != nil {
		return 2
	}
	list := appstore.SortedGenres()
	if g.format == render.JSON {
		b, err := jsonMarshalIndent(list)
		if err != nil {
			return a.fail(err)
		}
		return a.exitEmit(string(b)+"\n", g.out)
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("%-6s %-24s %s\n", "ID", "NAME", "KIND"))
	b.WriteString(strings.Repeat("-", 44) + "\n")
	for _, ge := range list {
		kind := "app"
		if ge.Game {
			kind = "game sub-genre"
		}
		b.WriteString(fmt.Sprintf("%-6s %-24s %s\n", ge.ID, ge.Name, kind))
	}
	return a.exitEmit(b.String(), g.out)
}

func (a *App) cmdConfig(args []string) int {
	if len(args) == 0 {
		args = []string{"get"}
	}
	action := args[0]
	var g globalOpts
	fs := flag.NewFlagSet("config", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	addCommon(fs, &g, store.DefaultConfig())
	if err := parseInterspersed(fs, args[1:]); err != nil {
		return 2
	}
	_, mgr, _, err := a.bootstrap(fs, &g)
	if err != nil {
		return a.fail(err)
	}
	cfg, err := mgr.LoadConfig()
	if err != nil {
		return a.fail(err)
	}
	switch action {
	case "get":
		rest := fs.Args()
		if len(rest) == 0 {
			b, _ := jsonMarshalIndent(cfg)
			fmt.Fprintf(a.Stdout, "data directory: %s\n%s\n", mgr.DataDir, string(b))
			return 0
		}
		key := rest[0]
		fmt.Fprintln(a.Stdout, configGet(cfg, key))
		return 0
	case "set":
		rest := fs.Args()
		if len(rest) != 2 {
			fmt.Fprintln(a.Stderr, "usage: storescout config set <country|format|entity|cacheTtlMinutes|priceCountries> <value>")
			return 2
		}
		if err := configSet(&cfg, rest[0], rest[1]); err != nil {
			return a.fail(err)
		}
		if err := mgr.SaveConfig(cfg); err != nil {
			return a.fail(err)
		}
		fmt.Fprintf(a.Stdout, "saved %s = %s (%s)\n", rest[0], rest[1], mgr.DataDir)
		return 0
	default:
		fmt.Fprintf(a.Stderr, "unknown config action %q (get|set)\n", action)
		return 2
	}
}

func configGet(c store.Config, key string) string {
	switch key {
	case "country":
		return c.Country
	case "format":
		return c.Format
	case "entity":
		return c.Entity
	case "cacheTtlMinutes":
		return strconv.Itoa(c.CacheTTLMin)
	case "priceCountries":
		return c.DefaultCountries
	default:
		return ""
	}
}

func configSet(c *store.Config, key, val string) error {
	val = strings.TrimSpace(val)
	switch key {
	case "country":
		c.Country = strings.ToLower(val)
	case "format":
		if !render.ValidFormat(val) {
			return fmt.Errorf("invalid format %q", val)
		}
		c.Format = val
	case "entity":
		if !appstore.ValidEntity(val) {
			return fmt.Errorf("invalid entity %q (software|iPadSoftware|macSoftware)", val)
		}
		c.Entity = val
	case "cacheTtlMinutes":
		n, err := strconv.Atoi(val)
		if err != nil || n < 0 {
			return fmt.Errorf("cacheTtlMinutes must be a non-negative integer")
		}
		c.CacheTTLMin = n
	case "priceCountries":
		c.DefaultCountries = strings.ToLower(val)
	default:
		return fmt.Errorf("unknown config key %q", key)
	}
	return nil
}

func (a *App) cmdReport(args []string) int {
	var g globalOpts
	var query, title string
	var fromWatch bool
	var limit int
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	addCommon(fs, &g, store.DefaultConfig())
	fs.StringVar(&query, "q", "", "search query to report on")
	fs.StringVar(&query, "query", "", "search query to report on")
	fs.BoolVar(&fromWatch, "watch", false, "report on the current watchlist")
	fs.StringVar(&title, "title", "StoreScout Report", "report title")
	fs.IntVar(&limit, "n", 25, "apps to include for a search report")
	if err := parseInterspersed(fs, args); err != nil {
		return 2
	}
	client, mgr, _, err := a.bootstrap(fs, &g)
	if err != nil {
		return a.fail(err)
	}
	ctx, cancel := ctxWithTimeout(g.timeout + g.timeout)
	defer cancel()

	var apps []appstore.App
	var changes []store.Change
	switch {
	case query != "":
		apps, err = client.Search(ctx, appstore.SearchOptions{
			Term: query, Country: g.country, Entity: g.entity, Limit: limit,
		})
		if err != nil {
			return a.fail(err)
		}
	case fromWatch:
		wl, werr := mgr.LoadWatchlist()
		if werr != nil {
			return a.fail(werr)
		}
		for _, it := range wl.Items {
			found, lerr := client.LookupRefs(ctx, []string{strconv.FormatInt(it.TrackID, 10)}, it.Country)
			if lerr == nil && len(found) == 1 {
				apps = append(apps, found[0])
			}
			hist, herr := mgr.ReadSnapshots(it.TrackID)
			if herr == nil {
				if c, ok := store.DiffLatest(hist); ok && (c.VersionBumped || c.PriceDelta != 0) {
					if c.Name == "" {
						c.Name = it.Name
					}
					changes = append(changes, c)
				}
			}
		}
	default:
		fmt.Fprintln(a.Stderr, "error: provide --query <term> or --watch")
		return 2
	}

	html, err := render.RenderHTMLReport(render.HTMLReport{
		Title: title, Subtitle: subtitleFor(query, fromWatch, g.country),
		Apps: apps, Changes: changes, HasChange: len(changes) > 0,
	})
	if err != nil {
		return a.fail(err)
	}
	out := g.out
	if out == "" {
		out = "storescout-report.html"
	}
	if err := a.emit(html, out); err != nil {
		return a.fail(err)
	}
	fmt.Fprintf(a.Stdout, "HTML report written to %s (%d apps)\n", out, len(apps))
	return 0
}

func subtitleFor(query string, watch bool, country string) string {
	if watch {
		return "Current state of your local watchlist · storefronts per item"
	}
	return fmt.Sprintf("Search %q on storefront %s · Apple public metadata", query, strings.ToUpper(country))
}
