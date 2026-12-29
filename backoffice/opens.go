package backoffice

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/AltSoyuz/lib/httpserver"
	"github.com/AltSoyuz/lib/logger"
)

// opensDays is the window of the opens report; the counts of a day are deleted after opensKeptDays.
const (
	opensDays     = 30
	opensKeptDays = 365
)

var errUnknownPage = errors.New("unknown_page")

// PageOpens is how much a page was opened over the window of the report, by the admins and by the other accounts
// (the members) apart: on how many days, and how many times.
type PageOpens struct {
	Page        string `json:"page"`
	MemberDays  int    `json:"member_days"`
	MemberOpens int    `json:"member_opens"`
	AdminDays   int    `json:"admin_days"`
	AdminOpens  int    `json:"admin_opens"`
}

// OpensReport is every page of Config.Pages, the most used by the members first, one never opened included. Since is
// the first day counted, "" before any.
type OpensReport struct {
	Days  int         `json:"days"`
	Since string      `json:"since"`
	Pages []PageOpens `json:"pages"`
}

func checkPages(pages []string) error {
	seen := map[string]bool{}
	for _, p := range pages {
		if !strings.HasPrefix(p, "/") || seen[p] {
			return fmt.Errorf("backoffice: Config.Pages has a duplicate or invalid page %q (a route starts with /)", p)
		}
		seen[p] = true
	}
	return nil
}

// handleOpen counts one open of a page. The account is read to refuse a View as and to tell an admin from a member,
// and is not kept: neither the table nor the metrics say who opened the page, nor at what time.
func (b *Backoffice) handleOpen(w http.ResponseWriter, r *http.Request) {
	sess, ok := b.Check(w, r)
	if !ok {
		return
	}
	in, err := httpserver.DecodeJSON[struct {
		Page string `json:"page"`
	}](r)
	if err != nil {
		httpserver.WriteError(w, r, http.StatusBadRequest, err)
		return
	}
	// A closed list: a page invented by a client would be a row and a metric series kept for ever.
	if !slices.Contains(b.cfg.Pages, in.Page) {
		httpserver.WriteError(w, r, http.StatusBadRequest, errUnknownPage)
		return
	}
	now := time.Now().Local()
	if _, err := b.cfg.DB.ExecContext(r.Context(), `INSERT INTO page_counts (day, page, admin, opens) VALUES (?, ?, ?, 1)
		ON CONFLICT (day, page, admin) DO UPDATE SET opens = opens + 1`, now.Format(time.DateOnly), in.Page, sess.Role == RoleAdmin); err != nil {
		httpserver.WriteError(w, r, http.StatusInternalServerError, fmt.Errorf("internal: cannot count an open of %s: %w", in.Page, err))
		return
	}
	if _, err := b.closeDay(r.Context(), now); err != nil {
		logger.Error("opens_close_day_error", "err", err)
	}
	w.WriteHeader(http.StatusNoContent)
}

// closeDay returns the report of the 30 days before today, read once a day: at the first open or the first scrape of
// the day, when it also deletes the counts past opensKeptDays.
func (b *Backoffice) closeDay(ctx context.Context, now time.Time) (OpensReport, error) {
	b.opensMu.Lock()
	defer b.opensMu.Unlock()
	today := now.Format(time.DateOnly)
	if b.opensClosed == today {
		return b.opensPast, nil
	}
	if _, err := b.cfg.DB.ExecContext(ctx, `DELETE FROM page_counts WHERE day < ?`, now.AddDate(0, 0, -opensKeptDays).Format(time.DateOnly)); err != nil {
		return OpensReport{}, fmt.Errorf("cannot delete the old counts: %w", err)
	}
	report, err := b.Opens(ctx, now.AddDate(0, 0, -1))
	if err != nil {
		return OpensReport{}, err
	}
	b.opensPast, b.opensClosed = report, today
	return report, nil
}

// writeOpensMetrics writes app_page_open_days and app_page_opens, the 30 days before today, at each scrape. They
// change once a day because a counter scraped every few seconds would keep the time of each open, which names someone
// where the members are few; and at a scrape, so that the pages of an app nobody opens any more go down to 0.
func (b *Backoffice) writeOpensMetrics(w io.Writer) {
	report, err := b.closeDay(context.Background(), time.Now().Local())
	if err != nil {
		logger.Error("opens_metrics_error", "err", err)
		return
	}
	for _, p := range report.Pages {
		_, _ = fmt.Fprintf(w, "app_page_open_days{page=%q,admin=\"false\"} %d\napp_page_open_days{page=%q,admin=\"true\"} %d\n", p.Page, p.MemberDays, p.Page, p.AdminDays)
		_, _ = fmt.Fprintf(w, "app_page_opens{page=%q,admin=\"false\"} %d\napp_page_opens{page=%q,admin=\"true\"} %d\n", p.Page, p.MemberOpens, p.Page, p.AdminOpens)
	}
}

// Opens reports the opens of the 30 days that end with the day of last, included, in the server's time zone.
func (b *Backoffice) Opens(ctx context.Context, last time.Time) (OpensReport, error) {
	out := OpensReport{Days: opensDays, Pages: make([]PageOpens, len(b.cfg.Pages))}
	if err := b.cfg.DB.QueryRowContext(ctx, `SELECT COALESCE(MIN(day), '') FROM page_counts`).Scan(&out.Since); err != nil {
		return OpensReport{}, fmt.Errorf("cannot read the first day counted: %w", err)
	}
	index := map[string]int{}
	for i, p := range b.cfg.Pages {
		out.Pages[i].Page = p
		index[p] = i
	}
	rows, err := b.cfg.DB.QueryContext(ctx, `SELECT page, admin, COUNT(*), SUM(opens) FROM page_counts WHERE day BETWEEN ? AND ? GROUP BY page, admin`,
		last.Local().AddDate(0, 0, 1-opensDays).Format(time.DateOnly), last.Local().Format(time.DateOnly))
	if err != nil {
		return OpensReport{}, fmt.Errorf("cannot read the opens: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var page string
		var admin bool
		var days, opens int
		if err := rows.Scan(&page, &admin, &days, &opens); err != nil {
			return OpensReport{}, fmt.Errorf("cannot read the opens of a page: %w", err)
		}
		i, ok := index[page]
		if !ok { // a page the app no longer has
			continue
		}
		if admin {
			out.Pages[i].AdminDays, out.Pages[i].AdminOpens = days, opens
		} else {
			out.Pages[i].MemberDays, out.Pages[i].MemberOpens = days, opens
		}
	}
	if err := rows.Err(); err != nil {
		return OpensReport{}, fmt.Errorf("cannot read the opens: %w", err)
	}
	slices.SortFunc(out.Pages, func(x, y PageOpens) int {
		return cmp.Or(cmp.Compare(y.MemberDays, x.MemberDays), cmp.Compare(y.MemberOpens, x.MemberOpens),
			cmp.Compare(y.AdminDays, x.AdminDays), cmp.Compare(y.AdminOpens, x.AdminOpens), cmp.Compare(x.Page, y.Page))
	})
	return out, nil
}

func (b *Backoffice) handleOpens(w http.ResponseWriter, r *http.Request) {
	if _, ok := b.RequireAdmin(w, r); !ok {
		return
	}
	report, err := b.Opens(r.Context(), time.Now())
	if err != nil {
		httpserver.WriteError(w, r, http.StatusInternalServerError, fmt.Errorf("internal: %w", err))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpserver.WriteJSON(w, r, http.StatusOK, report)
}

// routeGroup is a folder of SvelteKit that groups routes without being part of them; the kit's pages.ts drops the same.
var routeGroup = regexp.MustCompile(`/\([^/]+\)`)

// CheckPages compares Config.Pages with the pages under a SvelteKit routes folder, for a test of the app: a page
// added or removed there fails it, with the line to change. signedOut are the pages only used signed out, such as
// /login: nothing of them is counted, so Config.Pages leaves them out rather than report them as never opened.
func CheckPages(routes fs.FS, pages []string, signedOut ...string) error {
	var found []string
	err := fs.WalkDir(routes, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Name() == "+page.svelte" {
			found = append(found, cmp.Or(routeGroup.ReplaceAllString(strings.TrimSuffix(path.Join("/", path.Dir(name)), "/"), ""), "/"))
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("cannot read the routes: %w", err)
	}
	var errs []error
	for _, p := range found {
		if slices.Contains(pages, p) == slices.Contains(signedOut, p) {
			errs = append(errs, fmt.Errorf("add %q to the pages counted, or to the ones used signed out: it is a route of the app, in one of the two", p))
		}
	}
	for _, p := range slices.Concat(pages, signedOut) {
		if !slices.Contains(found, p) {
			errs = append(errs, fmt.Errorf("remove %q from the pages: no route of the app has it", p))
		}
	}
	return errors.Join(errs...)
}
