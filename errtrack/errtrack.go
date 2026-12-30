// Package errtrack sends a copy of each error of the log to an error tracker, Accroc or Sentry. It owns the choice of
// what leaves the machine: texts that can quote what people wrote stay in the log. It takes over the output of logger.
package errtrack

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/AltSoyuz/lib/buildinfo"
	"github.com/AltSoyuz/lib/logger"
	"github.com/getsentry/sentry-go"
)

var (
	dsn         = flag.String("errors.dsn", "", "Address of the error tracker, a DSN of Accroc or Sentry, that gets a copy of each error of the log (empty: off)")
	environment = flag.String("errors.environment", "production", "Environment the errors are sent under")
)

// Config says whose errors are sent, and which of their texts.
type Config struct {
	// Module is the Go module of the app, such as github.com/AltSoyuz/maun: its calls are shown first in a stack.
	Module string
	// Shown are the packages under internal/ whose error texts may leave the machine, because they cannot quote what people
	// wrote. An error that went through any other one is sent with its place in the code and without its text.
	Shown []string
}

// Withheld stands for a text that was not sent.
const Withheld = "[text kept in the log of the server]"

// Init starts the copy when -errors.dsn is set. Call it after logger.Init, before the first line that can be an error.
// The returned function waits up to 2 seconds for the errors on their way: call it when the app stops.
func Init(cfg Config) (flush func(), err error) {
	if cfg.Module == "" {
		return nil, errors.New("errtrack: Config.Module is required")
	}
	if *dsn == "" {
		return func() {}, nil
	}
	err = sentry.Init(sentry.ClientOptions{
		Dsn:         *dsn,
		Environment: *environment,
		Release:     buildinfo.Version,
	})
	if err != nil {
		return nil, fmt.Errorf("invalid -errors.dsn: %w", err)
	}
	var out io.Writer = os.Stdout
	if flag.Lookup("logger.output").Value.String() == "stderr" {
		out = os.Stderr
	}
	logger.SetOutput(tee{out, cfg})
	return func() { sentry.Flush(2 * time.Second) }, nil
}

// tee is called under the logger's lock: nothing here may log.
type tee struct {
	out io.Writer
	cfg Config
}

func (t tee) Write(p []byte) (int, error) {
	if level, message, ok := parseLine(string(bytes.TrimSpace(p))); ok {
		sentry.CaptureEvent(t.cfg.event(level, message, sentry.NewStacktrace()))
		if level != sentry.LevelError {
			sentry.Flush(2 * time.Second) // the process ends right after this line
		}
	}
	return t.out.Write(p)
}

// parseLine reads "time level caller message"; ok is false below the error level, and for what is no failure of the server:
// a request refused as it should be (4xx), a query stopped because its page was left.
func parseLine(line string) (level sentry.Level, message string, ok bool) {
	parts := strings.SplitN(line, " ", 4)
	if len(parts) < 4 || strings.HasPrefix(parts[3], "http error status=4") || strings.HasSuffix(parts[3], `err="context canceled"`) {
		return "", "", false
	}
	switch parts[1] {
	case "error":
		level = sentry.LevelError
	case "fatal", "panic":
		level = sentry.LevelFatal
	default:
		return "", "", false
	}
	return level, parts[3], true
}

var (
	firstPairRe = regexp.MustCompile(` [A-Za-z_]+=`)
	errPairRe   = regexp.MustCompile(`(?s)(^| )(err|error|args)=.*`)
	personRe    = regexp.MustCompile(`(^| )(email|login|name|to)=("[^"]*"|\S+)`)
	addressRe   = regexp.MustCompile(`[^\s"'<>=/]+@[^\s"'<>=/]+`) // in the path of a route too
	panicRe     = regexp.MustCompile(`^http: panic serving \S+: `)
)

func (cfg Config) event(level sentry.Level, message string, stack *sentry.Stacktrace) *sentry.Event {
	event := sentry.NewEvent()
	event.Level = level
	// "cannot read the file path=x err=y": the fixed words name the error, the pairs are its details.
	title, details := message, ""
	if at := firstPairRe.FindStringIndex(message); at != nil {
		title, details = message[:at[0]], message[at[0]+1:]
	}
	details = personRe.ReplaceAllString(details, "${1}${2}="+Withheld)
	if at := panicRe.FindString(message); at != "" {
		// net/http logs a panic with the client's address, never twice the same, then the goroutine.
		title = "panic"
		details, _, _ = strings.Cut(message[len(at):], "\n")
	}
	if stack != nil {
		stack.Frames = cfg.ownFrames(stack.Frames)
		// A failed query is logged with its values.
		if title == "db.query.error" || !cfg.shows(stack.Frames) {
			if title == "panic" {
				details = Withheld
			} else {
				details = errPairRe.ReplaceAllString(details, "${1}${2}="+Withheld)
			}
		}
	}
	details = addressRe.ReplaceAllString(details, Withheld)
	event.Exception = []sentry.Exception{{Type: title, Value: details, Stacktrace: stack}}
	return event
}

// quoting are the packages of lib whose errors can repeat an address: a mail provider answers with the one it refuses.
var quoting = []string{"github.com/AltSoyuz/lib/backoffice", "github.com/AltSoyuz/lib/mailer"}

func (cfg Config) shows(frames []sentry.Frame) bool {
	return !slices.ContainsFunc(frames, func(f sentry.Frame) bool {
		name, internal := strings.CutPrefix(f.Module, cfg.Module+"/internal/")
		return internal && !slices.Contains(cfg.Shown, name) || slices.Contains(quoting, f.Module)
	})
}

// ownFrames removes the logger from the end of the stack, and marks which calls are the app's.
func (cfg Config) ownFrames(frames []sentry.Frame) []sentry.Frame {
	for i, f := range frames {
		if strings.HasPrefix(f.Module, "github.com/AltSoyuz/lib/logger") {
			frames = frames[:i]
			break
		}
	}
	for i := range frames {
		frames[i].InApp = frames[i].Module == "main" || strings.HasPrefix(frames[i].Module, cfg.Module+"/")
	}
	return frames
}
