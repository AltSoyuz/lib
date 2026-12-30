package errtrack

import (
	"compress/gzip"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/AltSoyuz/lib/logger"
	"github.com/getsentry/sentry-go"
)

var app = Config{Module: "example.com/app", Shown: []string{"studio", "tasks"}}

func TestParseLine(t *testing.T) {
	f := func(line string, level sentry.Level, message string) {
		t.Helper()
		gotLevel, got, ok := parseLine(line)
		if ok != (level != "") || gotLevel != level || got != message {
			t.Errorf("parseLine(%q) = %q %q %v", line, gotLevel, got, ok)
		}
	}
	const start = "2026-12-28T10:00:00.000+00:00 "
	f(start+"error papers/read.go:10 cannot read a=1", sentry.LevelError, "cannot read a=1")
	f(start+"fatal cmd/main.go:10 store", sentry.LevelFatal, "store")
	f(start+"info cmd/main.go:10 listening", "", "")
	f(start+"error httpserver/httpserver.go:138 http error status=404 method=GET", "", "")
	f(start+"error httpserver/httpserver.go:138 http error status=500 method=GET", sentry.LevelError, "http error status=500 method=GET")
	f(start+`error db/tracer.go:93 db.query.error kind=query err="context canceled"`, "", "")
	f("free text", "", "")
	f("", "", "")
}

func TestEvent(t *testing.T) {
	f := func(message, title, details string) {
		t.Helper()
		e := app.event(sentry.LevelError, message, nil).Exception[0]
		if e.Type != title || e.Value != details {
			t.Errorf("event(%q) = %q, %q", message, e.Type, e.Value)
		}
	}
	f("cannot read the file path=x err=y", "cannot read the file", "path=x err=y")
	f("store", "store", "")
	f("http: panic serving 1.2.3.4:5: oops a=1\ngoroutine 1", "panic", "oops a=1")
}

func TestWithheldTexts(t *testing.T) {
	f := func(module, message, details string) {
		t.Helper()
		stack := &sentry.Stacktrace{Frames: []sentry.Frame{
			{Module: module, Function: "work"},
			{Module: "github.com/AltSoyuz/lib/httpserver", Function: "WriteError"},
			{Module: "github.com/AltSoyuz/lib/logger", Function: "Error"},
		}}
		if got := app.event(sentry.LevelError, message, stack).Exception[0].Value; got != details {
			t.Errorf("%s: %q is sent as %q; want %q", module, message, got, details)
		}
	}
	const (
		internal = "example.com/app/internal/"
		secret   = "dear diary, id=3"
	)
	// Not in Shown: withheld, a package that nobody thought of included.
	f(internal+"journal", `journal transcript failed id=2 err="whisper: exit 1: `+secret+`"`, "id=2 err="+Withheld)
	f(internal+"journal", "journal transcript failed err=a\n"+secret, "err="+Withheld)
	f(internal+"added-later", `http error status=500 path=/api/x err="parse amount (`+secret+`)" rid=1`, "status=500 path=/api/x err="+Withheld)
	f(internal+"journal", "http: panic serving 1.2.3.4:5: "+secret+"\ngoroutine 1", Withheld)

	f(internal+"studio", "studio render failed id=1 err=x", "id=1 err=x")
	f("main", "http serve err=x", "err=x")

	// Shown or not, the values of a query and the people never leave.
	f(internal+"tasks", "db.query.error kind=exec sql=\"INSERT INTO t\" args=[{ 1 "+secret+"}] dur=1ms err=\"disk full\"", "kind=exec sql=\"INSERT INTO t\" args="+Withheld)
	f(internal+"studio", "file unreadable name=\"Quote Anne.pdf\" err=x", "name="+Withheld+" err=x")
	f(internal+"studio", "task_mail_failed task=1 to=anne@example.com id=2", "task=1 to="+Withheld+" id=2")

	f(internal+"studio", "http error status=500 method=DELETE path=/api/invitations/anne@example.com rid=1", "status=500 method=DELETE path=/api/invitations/"+Withheld+" rid=1")

	// A mail provider repeats the address that it refuses.
	f("github.com/AltSoyuz/lib/backoffice", `sign_in_code_send_error email=anne@example.com err="refused: anne@example.com"`, "email="+Withheld+" err="+Withheld)
}

func TestInit(t *testing.T) {
	var (
		mu       sync.Mutex
		received []string
	)
	tracker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := r.Body
		if r.Header.Get("Content-Encoding") == "gzip" {
			var err error
			if body, err = gzip.NewReader(r.Body); err != nil {
				t.Error(err)
				return
			}
		}
		data, err := io.ReadAll(body)
		if err != nil {
			t.Error(err)
		}
		mu.Lock()
		received = append(received, string(data))
		mu.Unlock()
	}))
	defer tracker.Close()

	if _, err := Init(Config{}); err == nil {
		t.Error("Init accepts a Config without Module")
	}
	if _, err := Init(app); err != nil {
		t.Errorf("Init without -errors.dsn: %v", err)
	}

	defer func(old string) { *dsn = old }(*dsn)
	*dsn = "not a dsn"
	if _, err := Init(app); err == nil {
		t.Error("Init accepts an invalid -errors.dsn")
	}

	*dsn = strings.Replace(tracker.URL, "http://", "http://0123456789abcdef0123456789abcdef@", 1) + "/1"
	flush, err := Init(app)
	if err != nil {
		t.Fatal(err)
	}
	defer logger.ResetOutput()
	logger.Error("http error", "status", 404, "err", errors.New("refused as it should be"))
	logger.Info("nothing to see")
	logger.Error("disk is full", "path", "/x")
	flush()

	mu.Lock()
	defer mu.Unlock()
	all := strings.Join(received, "\n")
	if !strings.Contains(all, "disk is full") || !strings.Contains(all, "TestInit") {
		t.Errorf("the error or its stack did not arrive: %s", all)
	}
	if strings.Contains(all, "refused as it should be") || strings.Contains(all, "nothing to see") {
		t.Errorf("a line that is no failure was sent: %s", all)
	}
}
