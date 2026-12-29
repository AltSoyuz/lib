package backoffice

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func (a *app) opens(cookie *http.Cookie) OpensReport {
	a.t.Helper()
	w := a.call("GET", "/api/v1/admin/opens", nil, cookie)
	if w.Code != http.StatusOK {
		a.t.Fatalf("opens = %d %s", w.Code, w.Body)
	}
	var out OpensReport
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		a.t.Fatal(err)
	}
	return out
}

func TestOpensCountPagesByDayAndNeverByAccount(t *testing.T) {
	a := newApp(t, false)
	admin, _ := a.signIn(superAdmin)
	member, _ := a.signIn("ana@example.com")
	other, _ := a.signIn("ben@example.com")
	open := func(page string, want int, cookies ...*http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		w := a.call("POST", "/api/v1/opens", map[string]string{"page": page}, cookies...)
		if w.Code != want {
			t.Fatalf("open %s = %d %s, want %d", page, w.Code, w.Body, want)
		}
		return w
	}

	if got, want := a.opens(admin), (OpensReport{Days: 30, Pages: []PageOpens{{Page: "/"}, {Page: "/events"}, {Page: "/events/[id]"}}}); !reflect.DeepEqual(got, want) {
		t.Fatalf("report before any open = %+v, want %+v", got, want)
	}

	open("/", http.StatusUnauthorized)
	for _, page := range []string{"", "/nope", "/events/4", "events"} {
		if w := open(page, http.StatusBadRequest, member); errorOf(w) != "unknown_page" {
			t.Fatalf("open %q = %s, want unknown_page", page, w.Body)
		}
	}
	open("/events/[id]", http.StatusNoContent, member)
	open("/events/[id]", http.StatusNoContent, other)
	open("/", http.StatusNoContent, admin)

	today := time.Now().Format(time.DateOnly)
	want := OpensReport{Days: 30, Since: today, Pages: []PageOpens{
		{Page: "/events/[id]", MemberDays: 1, MemberOpens: 2}, {Page: "/", AdminDays: 1, AdminOpens: 1}, {Page: "/events"},
	}}
	if got := a.opens(admin); !reflect.DeepEqual(got, want) {
		t.Fatalf("report = %+v, want %+v", got, want)
	}

	// Two days of one page beat many opens of a single day; a day out of the window and a page of the past do not show.
	past := func(days int) string { return time.Now().AddDate(0, 0, -days).Format(time.DateOnly) }
	if _, err := a.db.Exec(`INSERT INTO page_counts (day, page, admin, opens) VALUES (?, '/events', 0, 1), (?, '/events', 0, 1), (?, '/events', 0, 50), (?, '/gone', 0, 9)`,
		past(1), past(29), past(30), past(1)); err != nil {
		t.Fatal(err)
	}
	want = OpensReport{Days: 30, Since: past(30), Pages: []PageOpens{
		{Page: "/events", MemberDays: 2, MemberOpens: 2}, {Page: "/events/[id]", MemberDays: 1, MemberOpens: 2}, {Page: "/", AdminDays: 1, AdminOpens: 1},
	}}
	if got := a.opens(admin); !reflect.DeepEqual(got, want) {
		t.Fatalf("report with past days = %+v, want %+v", got, want)
	}

	if w := a.call("GET", "/api/v1/admin/opens", nil, member); w.Code != http.StatusForbidden {
		t.Fatalf("a member reads the report: %d %s", w.Code, w.Body)
	}
}

func TestTheMetricsSayThePastDaysAndOldCountsGo(t *testing.T) {
	a := newApp(t, false)
	member, _ := a.signIn("ana@example.com")
	past := func(days int) string { return time.Now().AddDate(0, 0, -days).Format(time.DateOnly) }
	if _, err := a.db.Exec(`INSERT INTO page_counts (day, page, admin, opens) VALUES (?, '/events', 0, 4), (?, '/events', 0, 3), (?, '/', 1, 1), (?, '/', 1, 1)`,
		past(1), past(30), past(365), past(366)); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if w := a.call("POST", "/api/v1/opens", map[string]string{"page": "/events"}, member); w.Code != http.StatusNoContent {
			t.Fatalf("open = %d %s", w.Code, w.Body)
		}
	}

	var sb strings.Builder
	a.bo.writeOpensMetrics(&sb)
	for _, want := range []string{
		// Not the two opens of today: the metrics change once a day.
		`app_page_open_days{page="/events",admin="false"} 2`, `app_page_opens{page="/events",admin="false"} 7`,
		`app_page_open_days{page="/events/[id]",admin="false"} 0`,
	} {
		if !strings.Contains(sb.String(), want+"\n") {
			t.Errorf("no %s in:\n%s", want, sb.String())
		}
	}
	var oldest string
	if err := a.db.QueryRow(`SELECT MIN(day) FROM page_counts`).Scan(&oldest); err != nil || oldest != past(365) {
		t.Fatalf("oldest day kept = %s (%v), want %s", oldest, err, past(365))
	}
}

func TestAScrapeAloneClosesTheDay(t *testing.T) {
	a := newApp(t, false)
	past := func(days int) string { return time.Now().AddDate(0, 0, -days).Format(time.DateOnly) }
	if _, err := a.db.Exec(`INSERT INTO page_counts (day, page, admin, opens) VALUES (?, '/', 1, 5), (?, '/', 1, 5)`, past(31), past(366)); err != nil {
		t.Fatal(err)
	}
	// The metrics of an app nobody opens any more, its report still that of the day it was last opened.
	a.bo.opensClosed, a.bo.opensPast = past(1), OpensReport{Pages: []PageOpens{{Page: "/", AdminDays: 9, AdminOpens: 9}}}
	var sb strings.Builder
	a.bo.writeOpensMetrics(&sb)
	if want := `app_page_open_days{page="/",admin="true"} 0` + "\n"; !strings.Contains(sb.String(), want) {
		t.Fatalf("no %s in:\n%s", want, sb.String())
	}
	var days int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM page_counts`).Scan(&days); err != nil || days != 1 {
		t.Fatalf("days kept = %d (%v), want the one within a year", days, err)
	}
}

func TestAViewAsCountsNoOpen(t *testing.T) {
	a := newApp(t, false)
	admin, _ := a.signIn(superAdmin)
	_, member := a.signIn("ana@example.com")
	w := a.call("POST", "/api/v1/admin/users/"+member.ID+"/impersonate", nil, admin)
	if w.Code != http.StatusOK && w.Code != http.StatusNoContent {
		t.Fatalf("view as = %d %s", w.Code, w.Body)
	}
	var viewAs *http.Cookie
	for _, c := range w.Result().Cookies() {
		if c.Name == "sid" { // set twice when the admin's session is extended: a browser keeps the last
			viewAs = c
		}
	}
	if w := a.call("POST", "/api/v1/opens", map[string]string{"page": "/"}, viewAs); w.Code != http.StatusForbidden {
		t.Fatalf("open during a View as = %d %s, want 403", w.Code, w.Body)
	}
	if got := a.opens(admin); got.Since != "" {
		t.Fatalf("a View as was counted: %+v", got)
	}
}

func TestCheckPagesNamesTheLinesToChange(t *testing.T) {
	routes := fstest.MapFS{
		"+page.svelte": {}, "+layout.svelte": {}, "(app)/events/+page.svelte": {}, "(app)/events/[id]/+page.svelte": {},
		"(auth)/login/+page.svelte": {}, "(app)/events/Row.svelte": {},
	}
	if err := CheckPages(routes, []string{"/", "/events", "/events/[id]"}, "/login"); err != nil {
		t.Fatalf("the same pages: %v", err)
	}
	if err := CheckPages(fstest.MapFS{"(app)/+page.svelte": {}}, []string{"/"}); err != nil {
		t.Fatalf("a home page in a group: %v", err)
	}
	err := CheckPages(routes, []string{"/", "/events", "/login", "/old"}, "/login")
	for _, want := range []string{`add "/events/[id]"`, `add "/login"`, `remove "/old"`} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("err = %v, want %s", err, want)
		}
	}
}

func TestNewRefusesAPageThatIsNoRoute(t *testing.T) {
	a := newApp(t, false)
	for _, pages := range [][]string{{"events"}, {""}, {"/", "/"}} {
		cfg := a.bo.cfg
		cfg.Pages = pages
		if _, err := New(cfg); err == nil {
			t.Fatalf("New accepted the pages %q", pages)
		}
	}
}
