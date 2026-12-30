package backoffice

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/AltSoyuz/lib/audit"
)

func TestPurge(t *testing.T) {
	a := newApp(t, false)
	ctx := context.Background()
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	const day = 24 * time.Hour
	at := func(d time.Duration) string { return now.Add(d).Format(time.RFC3339) }
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := a.db.ExecContext(ctx, query, args...); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}
	ids := func(query string) string {
		t.Helper()
		rows, err := a.db.QueryContext(ctx, query)
		if err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		defer func() { _ = rows.Close() }()
		var out []string
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				t.Fatal(err)
			}
			out = append(out, id)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return strings.Join(out, " ")
	}

	for _, u := range []string{"gone", "here", "boss"} {
		exec(`INSERT INTO users (id, email, created_at) VALUES (?, ? || '@example.com', ?)`, u, u, at(-200*day))
	}
	session := func(id, user string, seen, expires time.Duration, revoked, impersonator any) {
		t.Helper()
		exec(`INSERT INTO sessions (id, user_id, sid_hash, user_agent, ip, created_at, updated_at, last_seen_at, expires_at, revoked_at, impersonator_id)
			VALUES (?, ?, ?, 'phone', '203.0.113.7', ?, ?, ?, ?, ?, ?)`, id, user, []byte(id), at(seen), at(seen), at(seen), at(expires), revoked, impersonator)
	}
	session("gone-first", "gone", -90*day, -83*day, nil, nil)
	session("gone-last", "gone", -60*day, -53*day, nil, nil)
	session("gone-viewed", "gone", -40*day, -39*day, nil, "boss")
	session("here-revoked-old", "here", -50*day, 5*day, at(-31*day), nil)
	session("here-ended-recently", "here", -36*day, -29*day, nil, nil)
	session("here-open", "here", -time.Hour, 6*day, nil, nil)

	code := func(id string, expires time.Duration) {
		t.Helper()
		exec(`INSERT INTO magic_links (id, email, token_hash, purpose, created_at, expires_at) VALUES (?, 'here@example.com', ?, 'login_code', ?, ?)`,
			id, []byte(id), at(expires-CodeTTL), at(expires))
	}
	code("old", -25*time.Hour)
	code("counted", -23*time.Hour)
	code("open", 10*time.Minute)

	line := func(action string, d time.Duration) {
		t.Helper()
		exec(`INSERT INTO audit_events (at, actor_id, action, target) VALUES (?, 'here', ?, '')`, now.Add(d).Format(audit.Layout), action)
	}
	line(audit.SignedIn, -366*day)
	line(audit.SignedIn, -364*day)
	line("ledger_edited", -400*day)

	for range 2 { // the second run finds nothing more to do
		if err := a.bo.purge(ctx, now); err != nil {
			t.Fatalf("purge: %v", err)
		}
		f := func(query, want string) {
			t.Helper()
			if got := ids(query); got != want {
				t.Fatalf("%s: %q; want %q", query, got, want)
			}
		}
		f(`SELECT id FROM sessions ORDER BY id`, "gone-last here-ended-recently here-open")
		f(`SELECT id FROM sessions WHERE ip = '' AND user_agent = ''`, "gone-last")
		f(`SELECT id FROM magic_links ORDER BY id`, "counted open")
		f(`SELECT action FROM audit_events ORDER BY action`, "ledger_edited "+audit.SignedIn)
	}
}
