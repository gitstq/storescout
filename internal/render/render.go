// Package render turns appstore data into human- or machine-readable output:
// aligned terminal tables, JSON, CSV, Markdown, detailed cards and a
// self-contained HTML report. It uses only the Go standard library.
package render

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/gitstq/storescout/internal/appstore"
	"github.com/gitstq/storescout/internal/store"
)

// Formats supported by list-style commands.
const (
	Table = "table"
	JSON  = "json"
	CSV   = "csv"
	MD    = "md"
	HTML  = "html"
)

// ValidFormat reports whether f is a supported output format.
func ValidFormat(f string) bool {
	switch f {
	case Table, JSON, CSV, MD, HTML:
		return true
	}
	return false
}

// displayWidth approximates terminal cell width, treating East-Asian wide
// runes as two columns.
func displayWidth(s string) int {
	w := 0
	for _, r := range s {
		if isWide(r) {
			w += 2
		} else {
			w++
		}
	}
	return w
}

func isWide(r rune) bool {
	return unicode.Is(unicode.Han, r) ||
		(r >= 0x3000 && r <= 0x30FF) || // CJK symbols + kana
		(r >= 0xFF00 && r <= 0xFFEF) || // fullwidth forms
		(r >= 0xAC00 && r <= 0xD7AF) // Hangul
}

func pad(s string, width int) string {
	d := width - displayWidth(s)
	if d <= 0 {
		return s
	}
	return s + strings.Repeat(" ", d)
}

func truncate(s string, max int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if displayWidth(s) <= max {
		return s
	}
	var b strings.Builder
	w := 0
	for _, r := range s {
		rw := 1
		if isWide(r) {
			rw = 2
		}
		if w+rw > max-1 {
			break
		}
		b.WriteRune(r)
		w += rw
	}
	b.WriteString("…")
	return b.String()
}

// HumanSize renders a byte count in human units.
func HumanSize(n int64) string {
	if n <= 0 {
		return "-"
	}
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for x := n / unit; x >= unit; x /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

func fmtRating(r float64) string {
	if r <= 0 {
		return "-"
	}
	return fmt.Sprintf("%.2f", r)
}

func priceLabel(a appstore.App) string {
	if a.IsFree {
		if a.FormattedPrice != "" {
			return a.FormattedPrice
		}
		return "Free"
	}
	if a.FormattedPrice != "" {
		return a.FormattedPrice
	}
	return fmt.Sprintf("%.2f %s", a.Price, a.Currency)
}

// ---------- list rendering ----------

func listHeader() []string {
	return []string{"ID", "NAME", "DEVELOPER", "VERSION", "PRICE", "RATING", "RATINGS#", "GENRE", "STORE"}
}

func listRow(a appstore.App) []string {
	dev := a.ArtistName
	if dev == "" {
		dev = a.SellerName
	}
	return []string{
		fmt.Sprintf("%d", a.TrackID),
		truncate(a.TrackName, 30),
		truncate(dev, 20),
		truncate(a.Version, 12),
		priceLabel(a),
		fmtRating(a.AverageRating),
		fmtCount(a.RatingCount),
		truncate(a.PrimaryGenre, 16),
		strings.ToUpper(a.Country),
	}
}

// fmtCount renders thousands compactly (1.2M / 34.5K).
func fmtCount(n int64) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	case n >= 1_000:
		return fmt.Sprintf("%.1fK", float64(n)/1e3)
	default:
		return fmt.Sprintf("%d", n)
	}
}

// RenderApps renders a slice of apps in the requested format.
func RenderApps(apps []appstore.App, format string) (string, error) {
	switch format {
	case JSON:
		return renderJSON(apps)
	case CSV:
		return renderAppsCSV(apps)
	case MD:
		return renderAppsMD(apps), nil
	case Table, "":
		return renderAppsTable(apps), nil
	default:
		return "", fmt.Errorf("unknown format %q (want table|json|csv|md|html)", format)
	}
}

func renderJSON(v any) (string, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b) + "\n", nil
}

func renderAppsTable(apps []appstore.App) string {
	if len(apps) == 0 {
		return "No results.\n"
	}
	header := listHeader()
	rows := make([][]string, 0, len(apps))
	for _, a := range apps {
		rows = append(rows, listRow(a))
	}
	return renderAlignedTable(header, rows)
}

func renderAlignedTable(header []string, rows [][]string) string {
	widths := make([]int, len(header))
	for i, h := range header {
		widths[i] = displayWidth(h)
	}
	for _, r := range rows {
		for i := range header {
			if i < len(r) && displayWidth(r[i]) > widths[i] {
				widths[i] = displayWidth(r[i])
			}
		}
	}
	var b strings.Builder
	writeRow := func(r []string) {
		for i := range header {
			cell := ""
			if i < len(r) {
				cell = r[i]
			}
			b.WriteString(pad(cell, widths[i]))
			if i < len(header)-1 {
				b.WriteString("  ")
			}
		}
		b.WriteString("\n")
	}
	writeRow(header)
	for i := range header {
		b.WriteString(strings.Repeat("-", widths[i]))
		if i < len(header)-1 {
			b.WriteString("  ")
		}
	}
	b.WriteString("\n")
	for _, r := range rows {
		writeRow(r)
	}
	return b.String()
}

func renderAppsCSV(apps []appstore.App) (string, error) {
	buf := &bytes.Buffer{}
	w := csv.NewWriter(buf)
	_ = w.Write(listHeader())
	for _, a := range apps {
		_ = w.Write(listRow(a))
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func renderAppsMD(apps []appstore.App) string {
	var b strings.Builder
	header := listHeader()
	b.WriteString("| " + strings.Join(header, " | ") + " |\n")
	sep := make([]string, len(header))
	for i := range sep {
		sep[i] = "---"
	}
	b.WriteString("| " + strings.Join(sep, " | ") + " |\n")
	for _, a := range apps {
		r := listRow(a)
		for i := range r {
			r[i] = strings.ReplaceAll(r[i], "|", "\\|")
		}
		b.WriteString("| " + strings.Join(r, " | ") + " |\n")
	}
	return b.String()
}

// ---------- detailed card ----------

func line(label, value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	return fmt.Sprintf("  %-14s %s\n", label+":", value)
}

// RenderCard renders one app in a detailed, human-friendly block.
func RenderCard(a appstore.App) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("\n\u250c\u2500 %s\n", a.TrackName))
	b.WriteString(line("Track ID", fmt.Sprintf("%d", a.TrackID)))
	b.WriteString(line("Bundle ID", a.BundleID))
	b.WriteString(line("Developer", firstNonEmpty(a.ArtistName, a.SellerName)))
	b.WriteString(line("Version", a.Version))
	b.WriteString(line("Price", priceLabel(a)))
	b.WriteString(line("Rating", fmt.Sprintf("%s (%s ratings, current ver %s/%s)",
		fmtRating(a.AverageRating), fmtCount(a.RatingCount),
		fmtRating(a.AverageRatingCurrent), fmtCount(a.RatingCountCurrent))))
	b.WriteString(line("Size", HumanSize(a.FileSizeBytes)))
	b.WriteString(line("Genres", strings.Join(a.Genres, " / ")))
	b.WriteString(line("Age Rating", a.ContentRating))
	b.WriteString(line("Requires iOS", a.MinOS))
	b.WriteString(line("Languages", joinLimited(a.LanguageCodes, 12)))
	b.WriteString(line("First Release", a.ReleaseDate))
	b.WriteString(line("Version Date", a.CurrentReleaseAt))
	b.WriteString(line("Store", strings.ToUpper(a.Country)+"  ("+appstore.StorefrontName(a.Country)+")"))
	b.WriteString(line("URL", a.StoreURL))
	if strings.TrimSpace(a.ReleaseNotes) != "" {
		b.WriteString("\n  Release notes:\n")
		for _, l := range strings.Split(strings.TrimSpace(a.ReleaseNotes), "\n") {
			b.WriteString("    " + strings.TrimSpace(l) + "\n")
		}
	}
	if strings.TrimSpace(a.Description) != "" {
		desc := strings.TrimSpace(a.Description)
		if len(desc) > 600 {
			desc = desc[:600] + " …"
		}
		b.WriteString("\n  Description:\n")
		for _, l := range wrapText(desc, 76) {
			b.WriteString("    " + l + "\n")
		}
	}
	b.WriteString(strings.Repeat("\u2500", 60) + "\n")
	return b.String()
}

func firstNonEmpty(x ...string) string {
	for _, s := range x {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

func joinLimited(items []string, n int) string {
	if len(items) == 0 {
		return "-"
	}
	if len(items) <= n {
		return strings.Join(items, ", ")
	}
	return strings.Join(items[:n], ", ") + fmt.Sprintf(" … (+%d)", len(items)-n)
}

func wrapText(s string, width int) []string {
	var out []string
	for _, raw := range strings.Split(s, "\n") {
		words := strings.Fields(raw)
		if len(words) == 0 {
			out = append(out, "")
			continue
		}
		line := words[0]
		for _, w := range words[1:] {
			if displayWidth(line)+1+displayWidth(w) <= width {
				line += " " + w
			} else {
				out = append(out, line)
				line = w
			}
		}
		out = append(out, line)
	}
	return out
}

// ---------- comparison ----------

// RenderCompare renders a side-by-side attribute matrix for the same app across
// storefronts (or several apps on one storefront).
func RenderCompare(apps []appstore.App) string {
	if len(apps) == 0 {
		return "Nothing to compare.\n"
	}
	header := []string{"FIELD"}
	for _, a := range apps {
		title := a.TrackName
		if len(apps) > 1 && sameName(apps) {
			title = strings.ToUpper(a.Country)
		} else {
			title = truncate(title+" ("+strings.ToUpper(a.Country)+")", 24)
		}
		header = append(header, title)
	}
	fields := []string{"Track ID", "Bundle ID", "Version", "Price", "Currency",
		"Rating", "Ratings#", "Size", "Genre", "Age", "Requires", "Updated"}
	var rows [][]string
	get := func(a appstore.App, field string) string {
		switch field {
		case "Track ID":
			return fmt.Sprintf("%d", a.TrackID)
		case "Bundle ID":
			return a.BundleID
		case "Version":
			return a.Version
		case "Price":
			return priceLabel(a)
		case "Currency":
			return a.Currency
		case "Rating":
			return fmtRating(a.AverageRating)
		case "Ratings#":
			return fmtCount(a.RatingCount)
		case "Size":
			return HumanSize(a.FileSizeBytes)
		case "Genre":
			return a.PrimaryGenre
		case "Age":
			return a.ContentRating
		case "Requires":
			return a.MinOS
		case "Updated":
			return a.CurrentReleaseAt
		}
		return ""
	}
	for _, f := range fields {
		row := []string{f}
		for _, a := range apps {
			row = append(row, get(a, f))
		}
		rows = append(rows, row)
	}
	return renderAlignedTable(header, rows)
}

func sameName(apps []appstore.App) bool {
	if len(apps) == 0 {
		return false
	}
	n := apps[0].TrackName
	for _, a := range apps[1:] {
		if a.TrackName != n {
			return false
		}
	}
	return true
}

// PriceCell is one app/storefront price observation.
type PriceCell struct {
	App     appstore.App
	Found   bool
	Country string
}

// RenderPriceMatrix renders apps (rows) x storefronts (columns).
func RenderPriceMatrix(appsByRef map[string][]PriceCell, refs []string, countries []string) string {
	header := append([]string{"APP"}, upperSlice(countries)...)
	var rows [][]string
	for _, ref := range refs {
		cells := appsByRef[ref]
		name := ref
		if len(cells) > 0 && cells[0].App.TrackName != "" {
			name = truncate(cells[0].App.TrackName, 26)
		}
		row := []string{name}
		byCountry := map[string]PriceCell{}
		for _, c := range cells {
			byCountry[c.Country] = c
		}
		for _, co := range countries {
			c, ok := byCountry[co]
			if !ok || !c.Found {
				row = append(row, "n/a")
			} else {
				row = append(row, priceLabel(c.App))
			}
		}
		rows = append(rows, row)
	}
	return renderAlignedTable(header, rows)
}

// ---------- watchlist changes ----------

// RenderWatchlist renders the watchlist as a table.
func RenderWatchlist(items []store.WatchItem) string {
	if len(items) == 0 {
		return "Watchlist is empty. Add apps with: storescout watch add <id|bundleId>\n"
	}
	header := []string{"ID", "NAME", "BUNDLE ID", "STORE", "ADDED", "NOTE"}
	var rows [][]string
	for _, it := range items {
		rows = append(rows, []string{
			fmt.Sprintf("%d", it.TrackID), truncate(it.Name, 30), it.Bundle,
			strings.ToUpper(it.Country), it.AddedAt, it.Note,
		})
	}
	return renderAlignedTable(header, rows)
}

// RenderChanges renders snapshot diffs.
func RenderChanges(changes []store.Change) string {
	if len(changes) == 0 {
		return "No changes since the previous snapshot.\n"
	}
	sort.Slice(changes, func(i, j int) bool {
		if changes[i].PriceDropped != changes[j].PriceDropped {
			return changes[i].PriceDropped
		}
		return changes[i].TrackID < changes[j].TrackID
	})
	header := []string{"APP", "STORE", "VERSION", "PRICE", "RATING", "DETAIL"}
	var rows [][]string
	for _, c := range changes {
		ver := "="
		if c.VersionBumped {
			ver = fmt.Sprintf("%s → %s", c.OldVersion, c.NewVersion)
		}
		pr := fmt.Sprintf("%.2f → %.2f", c.OldPrice, c.NewPrice)
		rt := fmt.Sprintf("%.2f → %.2f", c.OldRating, c.NewRating)
		var detail []string
		if c.VersionBumped {
			detail = append(detail, "version bump")
		}
		if c.PriceDropped {
			detail = append(detail, fmt.Sprintf("PRICE DROP %.2f %s", -c.PriceDelta, c.Currency))
		} else if c.PriceDelta > 0 {
			detail = append(detail, fmt.Sprintf("price up +%.2f", c.PriceDelta))
		}
		if c.NewCount != c.OldCount {
			detail = append(detail, fmt.Sprintf("+%d ratings", c.NewCount-c.OldCount))
		}
		rows = append(rows, []string{truncate(c.Name, 26), strings.ToUpper(c.Country), ver, pr, rt, strings.Join(detail, "; ")})
	}
	return renderAlignedTable(header, rows)
}

// RenderTimeline renders a single app's local snapshot history.
func RenderTimeline(id int64, name string, hist []appstore.Snapshot) string {
	if len(hist) == 0 {
		return fmt.Sprintf("No local snapshots for %d yet. Run `storescout watch sync` first.\n", id)
	}
	header := []string{"CAPTURED", "VERSION", "PRICE", "RATING", "RATINGS#", "VERSION DATE"}
	var rows [][]string
	for _, s := range hist {
		rows = append(rows, []string{
			s.FetchedAt, s.Version, s.FormattedPrice,
			fmtRating(s.AverageRating), fmtCount(s.RatingCount), s.CurrentRelease,
		})
	}
	title := name
	if title == "" {
		title = fmt.Sprintf("%d", id)
	}
	return title + "\n" + renderAlignedTable(header, rows)
}
