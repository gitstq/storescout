package cli

import (
	"flag"
	"fmt"
	"strconv"
	"time"

	"github.com/gitstq/storescout/internal/appstore"
	"github.com/gitstq/storescout/internal/render"
	"github.com/gitstq/storescout/internal/store"
)

func (a *App) cmdWatch(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(a.Stderr, "usage: storescout watch <add|rm|list|sync|diff|timeline> [flags]")
		return 2
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "add":
		return a.watchAdd(rest)
	case "rm", "remove", "del":
		return a.watchRemove(rest)
	case "list", "ls":
		return a.watchList(rest)
	case "sync", "snapshot":
		return a.watchSync(rest)
	case "diff", "changes":
		return a.watchDiff(rest)
	case "timeline", "history":
		return a.watchTimeline(rest)
	default:
		fmt.Fprintf(a.Stderr, "unknown watch subcommand %q\n", sub)
		return 2
	}
}

func (a *App) watchAdd(args []string) int {
	var g globalOpts
	var note string
	fs := flag.NewFlagSet("watch add", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	addCommon(fs, &g, store.DefaultConfig())
	fs.StringVar(&note, "note", "", "optional note")
	if err := parseInterspersed(fs, args); err != nil {
		return 2
	}
	refs := normalizeRefs(fs.Args())
	if len(refs) == 0 {
		fmt.Fprintln(a.Stderr, "usage: storescout watch add <id|bundleId>... [-c us]")
		return 2
	}
	client, mgr, _, err := a.bootstrap(fs, &g)
	if err != nil {
		return a.fail(err)
	}
	ctx, cancel := ctxWithTimeout(g.timeout)
	defer cancel()
	apps, err := client.LookupRefs(ctx, refs, g.country)
	if err != nil {
		return a.fail(err)
	}
	added, err := mgr.WatchAdd(apps, note)
	if err != nil {
		return a.fail(err)
	}
	now := nowStamp()
	for _, ap := range apps {
		_ = mgr.AppendSnapshot(appstore.FromApp(ap, now))
	}
	fmt.Fprintf(a.Stdout, "Added %d app(s) to watchlist (%d already tracked); baseline snapshot saved.\n", added, len(apps)-added)
	return 0
}

func (a *App) watchRemove(args []string) int {
	var g globalOpts
	fs := flag.NewFlagSet("watch rm", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	addCommon(fs, &g, store.DefaultConfig())
	if err := parseInterspersed(fs, args); err != nil {
		return 2
	}
	refs := normalizeRefs(fs.Args())
	if len(refs) == 0 {
		fmt.Fprintln(a.Stderr, "usage: storescout watch rm <id|bundleId>...")
		return 2
	}
	_, mgr, _, err := a.bootstrap(fs, &g)
	if err != nil {
		return a.fail(err)
	}
	removed, err := mgr.WatchRemove(refs)
	if err != nil {
		return a.fail(err)
	}
	fmt.Fprintf(a.Stdout, "Removed %d item(s) from watchlist.\n", removed)
	return 0
}

func (a *App) watchList(args []string) int {
	var g globalOpts
	fs := flag.NewFlagSet("watch list", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	addCommon(fs, &g, store.DefaultConfig())
	if err := parseInterspersed(fs, args); err != nil {
		return 2
	}
	_, mgr, _, err := a.bootstrap(fs, &g)
	if err != nil {
		return a.fail(err)
	}
	wl, err := mgr.LoadWatchlist()
	if err != nil {
		return a.fail(err)
	}
	if g.format == render.JSON {
		b, err := jsonMarshalIndent(wl)
		if err != nil {
			return a.fail(err)
		}
		return a.exitEmit(string(b)+"\n", g.out)
	}
	return a.exitEmit(render.RenderWatchlist(wl.Items), g.out)
}

func (a *App) watchSync(args []string) int {
	var g globalOpts
	fs := flag.NewFlagSet("watch sync", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	addCommon(fs, &g, store.DefaultConfig())
	if err := parseInterspersed(fs, args); err != nil {
		return 2
	}
	client, mgr, _, err := a.bootstrap(fs, &g)
	if err != nil {
		return a.fail(err)
	}
	wl, err := mgr.LoadWatchlist()
	if err != nil {
		return a.fail(err)
	}
	if len(wl.Items) == 0 {
		fmt.Fprintln(a.Stdout, "Watchlist is empty; nothing to sync.")
		return 0
	}
	now := nowStamp()
	var synced, failed int
	var latest []appstore.App
	for _, it := range wl.Items {
		ctx, cancel := ctxWithTimeout(g.timeout)
		apps, err := client.LookupRefs(ctx, []string{strconv.FormatInt(it.TrackID, 10)}, it.Country)
		cancel()
		if err != nil || len(apps) == 0 {
			failed++
			fmt.Fprintf(a.Stderr, "  ! failed to refresh %d (%s): %v\n", it.TrackID, it.Country, err)
			continue
		}
		ap := apps[0]
		if err := mgr.AppendSnapshot(appstore.FromApp(ap, now)); err != nil {
			return a.fail(err)
		}
		synced++
		latest = append(latest, ap)
	}
	fmt.Fprintf(a.Stdout, "Snapshot complete: %d refreshed, %d failed at %s.\n", synced, failed, now)
	if g.format == render.JSON {
		out, err := render.RenderApps(latest, render.JSON)
		if err != nil {
			return a.fail(err)
		}
		return a.exitEmit(out, g.out)
	}
	return 0
}

func (a *App) watchDiff(args []string) int {
	var g globalOpts
	fs := flag.NewFlagSet("watch diff", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	addCommon(fs, &g, store.DefaultConfig())
	if err := parseInterspersed(fs, args); err != nil {
		return 2
	}
	_, mgr, _, err := a.bootstrap(fs, &g)
	if err != nil {
		return a.fail(err)
	}
	wl, err := mgr.LoadWatchlist()
	if err != nil {
		return a.fail(err)
	}
	var changes []store.Change
	for _, it := range wl.Items {
		hist, err := mgr.ReadSnapshots(it.TrackID)
		if err != nil {
			return a.fail(err)
		}
		c, ok := store.DiffLatest(hist)
		if !ok {
			continue
		}
		if c.VersionBumped || c.PriceDelta != 0 || c.NewCount != c.OldCount || c.RatingDelta != 0 {
			if c.Name == "" {
				c.Name = it.Name
			}
			changes = append(changes, c)
		}
	}
	return a.exitEmit(render.RenderChanges(changes), g.out)
}

func (a *App) watchTimeline(args []string) int {
	var g globalOpts
	fs := flag.NewFlagSet("watch timeline", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	addCommon(fs, &g, store.DefaultConfig())
	if err := parseInterspersed(fs, args); err != nil {
		return 2
	}
	refs := normalizeRefs(fs.Args())
	if len(refs) != 1 {
		fmt.Fprintln(a.Stderr, "usage: storescout watch timeline <id|bundleId>")
		return 2
	}
	_, mgr, _, err := a.bootstrap(fs, &g)
	if err != nil {
		return a.fail(err)
	}
	var id int64
	if v, err := strconv.ParseInt(refs[0], 10, 64); err == nil {
		id = v
	} else {
		// bundle id: resolve via watchlist first, else API.
		wl, _ := mgr.LoadWatchlist()
		for _, it := range wl.Items {
			if it.Bundle == refs[0] {
				id = it.TrackID
				break
			}
		}
		if id == 0 {
			fmt.Fprintf(a.Stderr, "bundle id %s is not in the watchlist; add it first\n", refs[0])
			return 1
		}
	}
	hist, err := mgr.ReadSnapshots(id)
	if err != nil {
		return a.fail(err)
	}
	name := ""
	wl, _ := mgr.LoadWatchlist()
	for _, it := range wl.Items {
		if it.TrackID == id {
			name = it.Name
		}
	}
	return a.exitEmit(render.RenderTimeline(id, name, hist), g.out)
}

func nowStamp() string { return time.Now().UTC().Format(time.RFC3339) }
