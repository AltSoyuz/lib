package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/AltSoyuz/lib/logger"
	"github.com/VictoriaMetrics/metrics"
)

func TestWrapHandlerWithBuiltins(t *testing.T) {
	h := wrapHandlerWithBuiltins(http.NotFoundHandler())

	t.Run("healthz returns OK", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/healthz", nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		res := w.Result()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("healthz status = %d; want %d", res.StatusCode, http.StatusOK)
		}
		body := w.Body.String()
		if body != "OK" {
			t.Fatalf("healthz body = %q; want %q", body, "OK")
		}
		if ct := res.Header.Get("Content-Type"); ct != "text/plain; charset=utf-8" {
			t.Fatalf("healthz content-type = %q; want %q", ct, "text/plain; charset=utf-8")
		}
	})

	t.Run("metrics returns 200 and content-type", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/metrics", nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		res := w.Result()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("metrics status = %d; want %d", res.StatusCode, http.StatusOK)
		}
		if ct := res.Header.Get("Content-Type"); ct != "text/plain; charset=utf-8" {
			t.Fatalf("metrics content-type = %q; want %q", ct, "text/plain; charset=utf-8")
		}
	})
}

// metricLines returns the lines of the registered metrics that contain every one of the given substrings.
func metricLines(t *testing.T, contains ...string) []string {
	t.Helper()
	var buf bytes.Buffer
	metrics.WritePrometheus(&buf, false)
	var out []string
	for _, line := range strings.Split(buf.String(), "\n") {
		match := true
		for _, c := range contains {
			match = match && strings.Contains(line, c)
		}
		if match {
			out = append(out, line)
		}
	}
	return out
}

func TestRequestMetricsLabelByRoutePattern(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /metrictest/files/{id}", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("POST /metrictest/upload/{id}", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("/metrictest/any/{id}", func(w http.ResponseWriter, r *http.Request) {})
	h := wrapHandlerWithBuiltins(mux)

	serve := func(method, path string) {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(method, path, nil))
	}

	t.Run("two ids of one pattern make one series", func(t *testing.T) {
		serve(http.MethodGet, "/metrictest/files/123")
		serve(http.MethodGet, "/metrictest/files/124")

		lines := metricLines(t, "app_http_requests_total{", "metrictest/files")
		want := `app_http_requests_total{method="GET",path="/metrictest/files/{id}",status_code="200"} 2`
		if len(lines) != 1 || lines[0] != want {
			t.Fatalf("request counters = %q; want [%q]", lines, want)
		}
		lines = metricLines(t, "app_http_request_duration_seconds_count{", "metrictest/files")
		want = `app_http_request_duration_seconds_count{method="GET",path="/metrictest/files/{id}"} 2`
		if len(lines) != 1 || lines[0] != want {
			t.Fatalf("duration counts = %q; want [%q]", lines, want)
		}
	})

	t.Run("unknown path is unmatched", func(t *testing.T) {
		serve(http.MethodGet, "/metrictest/unknown/1")
		serve(http.MethodGet, "/metrictest/unknown/2")

		if lines := metricLines(t, "metrictest/unknown"); len(lines) != 0 {
			t.Fatalf("raw path leaked into the metrics: %q", lines)
		}
		lines := metricLines(t, "app_http_requests_total{", `path="unmatched"`, `status_code="404"`)
		if len(lines) == 0 {
			t.Fatal("no unmatched series for the 404")
		}
	})

	t.Run("method prefix is dropped from the label", func(t *testing.T) {
		serve(http.MethodPost, "/metrictest/upload/7")

		lines := metricLines(t, "app_http_requests_total{", "metrictest/upload")
		want := `app_http_requests_total{method="POST",path="/metrictest/upload/{id}",status_code="200"} 1`
		if len(lines) != 1 || lines[0] != want {
			t.Fatalf("request counters = %q; want [%q]", lines, want)
		}
		if lines := metricLines(t, "metrictest", `path="GET `); len(lines) != 0 {
			t.Fatalf("method leaked into the path label: %q", lines)
		}
	})

	t.Run("pattern without method is kept as is", func(t *testing.T) {
		serve(http.MethodPut, "/metrictest/any/9")

		lines := metricLines(t, "app_http_requests_total{", "metrictest/any")
		want := `app_http_requests_total{method="PUT",path="/metrictest/any/{id}",status_code="200"} 1`
		if len(lines) != 1 || lines[0] != want {
			t.Fatalf("request counters = %q; want [%q]", lines, want)
		}
	})
}

func TestWriteJSONAndWriteError(t *testing.T) {
	t.Run("WriteJSON sets headers and body", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req.Header.Set("X-Request-Id", "rid-1")
		w := httptest.NewRecorder()

		WriteJSON(w, req, http.StatusCreated, map[string]string{"a": "b"})

		res := w.Result()
		if res.StatusCode != http.StatusCreated {
			t.Fatalf("status = %d; want %d", res.StatusCode, http.StatusCreated)
		}
		if ct := res.Header.Get("Content-Type"); ct != "application/json; charset=utf-8" {
			t.Fatalf("content-type = %q; want %q", ct, "application/json; charset=utf-8")
		}
		if got := res.Header.Get("X-Request-Id"); got != "rid-1" {
			t.Fatalf("X-Request-Id = %q; want %q", got, "rid-1")
		}
		var body map[string]string
		if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
			t.Fatalf("decode body error: %v", err)
		}
		if body["a"] != "b" {
			t.Fatalf("body = %v; want map[a:b]", body)
		}
	})

	t.Run("WriteError returns JSON error", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		w := httptest.NewRecorder()
		WriteError(w, req, http.StatusBadRequest, errors.New("boom"))
		res := w.Result()
		if res.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d; want %d", res.StatusCode, http.StatusBadRequest)
		}
		var er struct {
			Error string `json:"error"`
		}
		if err := json.NewDecoder(res.Body).Decode(&er); err != nil {
			t.Fatalf("decode error body: %v", err)
		}
		if er.Error != "boom" {
			t.Fatalf("error field = %q; want %q", er.Error, "boom")
		}
	})
}

func TestDecodeJSON(t *testing.T) {
	t.Run("valid JSON decodes", func(t *testing.T) {
		type payload struct {
			Name string `json:"name"`
		}
		body := `{"name":"alice"}`
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		var got payload
		v, err := DecodeJSON[payload](req)
		got = v
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Name != "alice" {
			t.Fatalf("got.Name = %q; want %q", got.Name, "alice")
		}
	})

	t.Run("unknown field returns error", func(t *testing.T) {
		type payload struct {
			Name string `json:"name"`
		}
		body := `{"name":"alice","extra":1}`
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		_, err := DecodeJSON[payload](req)
		if err == nil {
			t.Fatalf("expected error for unknown field, got nil")
		}
	})

	t.Run("trailing data returns io.ErrUnexpectedEOF", func(t *testing.T) {
		type payload struct {
			Name string `json:"name"`
		}
		// valid object followed by extra token
		body := `{"name":"alice"} 42`
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		_, err := DecodeJSON[payload](req)
		if err == nil {
			t.Fatalf("expected error for trailing data, got nil")
		}
		if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatalf("expected io.ErrUnexpectedEOF, got %v", err)
		}
	})

	t.Run("a body over the limit is refused, the route's smaller limit first", func(t *testing.T) {
		type payload struct {
			Name string `json:"name"`
		}
		name := strings.Repeat("a", 8<<20)
		limitOf := func(r *http.Request) int64 {
			_, err := DecodeJSON[payload](r)
			var tooLarge *http.MaxBytesError
			if !errors.As(err, &tooLarge) {
				t.Fatalf("expected *http.MaxBytesError, got %v", err)
			}
			return tooLarge.Limit
		}

		if got := limitOf(httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"`+name+`"}`))); got != 8<<20 {
			t.Fatalf("limit = %d; want 8 MB", got)
		}
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"`+name[:2048]+`"}`))
		req.Body = http.MaxBytesReader(httptest.NewRecorder(), req.Body, 1024)
		if got := limitOf(req); got != 1024 {
			t.Fatalf("limit = %d; want the route's 1024", got)
		}

		// The biggest legitimate write of the apps, 4 MB, still passes.
		v, err := DecodeJSON[payload](httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"`+name[:4<<20]+`"}`)))
		if err != nil || len(v.Name) != 4<<20 {
			t.Fatalf("4 MB body: %d bytes, %v", len(v.Name), err)
		}
	})
}

func TestServeGracefulShutdown(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	started := make(chan struct{})
	proceed := make(chan struct{})

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// signal that handler started handling the request
		close(started)
		// wait until allowed to proceed (simulates long-running work)
		<-proceed
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("done"))
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- ServeWithListener(ctx, ln, handler)
	}()

	// perform a client request; it will block in the handler until we close 'proceed'
	respCh := make(chan *http.Response, 1)
	errCh := make(chan error, 1)
	go func() {
		client := &http.Client{Timeout: 5 * time.Second}
		resp, err := client.Get("http://" + ln.Addr().String() + "/")
		if err != nil {
			errCh <- err
			return
		}
		respCh <- resp
	}()

	// wait until handler actually started processing the request
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("handler not started")
	}

	// cancel context to trigger graceful shutdown
	cancel()

	// allow handler to finish
	close(proceed)

	// verify client received response
	var resp *http.Response
	select {
	case r := <-respCh:
		resp = r
	case err := <-errCh:
		t.Fatalf("client error: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("client did not receive response")
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected status code: %d", resp.StatusCode)
	}
	_ = resp.Body.Close()

	// verify ServeWithListener returned due to context cancellation
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve returned unexpected error: %v; want nil on graceful shutdown", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("serve did not return after cancel")
	}
}

func TestServeCancelsTheRequestsStillRunningAtTheStop(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	var logs strings.Builder
	logger.SetOutput(&logs)
	t.Cleanup(func() { logger.SetOutput(os.Stderr) })

	started := make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
		WriteError(w, r, http.StatusBadGateway, fmt.Errorf("long call: %w", r.Context().Err()))
	})
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	done := make(chan error, 1)
	go func() { done <- ServeWithListener(ctx, ln, handler) }()

	type answer struct {
		status int
		body   string
		err    error
	}
	answered := make(chan answer, 1)
	go func() {
		resp, err := (&http.Client{Timeout: 2 * stopTimeout}).Get("http://" + ln.Addr().String() + "/long")
		if err != nil {
			answered <- answer{err: err}
			return
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		answered <- answer{resp.StatusCode, strings.TrimSpace(string(b)), err}
	}()

	<-started
	stop()
	begin := time.Now()
	if err := <-done; err != nil {
		t.Fatalf("serve returned %v; want nil", err)
	}
	if took := time.Since(begin); took < stopTimeout*8/10 || took > stopTimeout {
		t.Fatalf("stopped in %v; want between 80 %% and 100 %% of %v", took, stopTimeout)
	}
	if got := <-answered; got.err != nil || got.status != http.StatusServiceUnavailable || got.body != `{"error":"server_stopping"}` {
		t.Fatalf("answer = %+v; want 503 server_stopping", got)
	}
	// An answer cut is a fault someone met: it is an error line, seen by whoever reads the errors of a stop.
	if out := logs.String(); !strings.Contains(out, " error ") || !strings.Contains(out, "http request canceled by the server stop") || !strings.Contains(out, "path=/long") {
		t.Fatalf("logs = %q", out)
	}
}

func TestWriteErrorKeepsTheCauseOfA500InTheLog(t *testing.T) {
	var logs strings.Builder
	logger.SetOutput(&logs)
	t.Cleanup(func() { logger.SetOutput(os.Stderr) })

	cause := errors.New("no such table: sessions")
	for _, tc := range []struct {
		status int
		err    error
		body   string
	}{
		{http.StatusInternalServerError, cause, `{"error":"internal"}`},
		{http.StatusInternalServerError, nil, `{"error":"internal"}`},
		{http.StatusBadGateway, errors.New("model_unavailable"), `{"error":"model_unavailable"}`},
		{http.StatusServiceUnavailable, nil, `{"error":"Service Unavailable"}`},
	} {
		w := httptest.NewRecorder()
		WriteError(w, httptest.NewRequest(http.MethodGet, "/", nil), tc.status, tc.err)
		if got := strings.TrimSpace(w.Body.String()); w.Code != tc.status || got != tc.body {
			t.Errorf("%d %v: got %d %s; want %s", tc.status, tc.err, w.Code, got, tc.body)
		}
	}
	if out := logs.String(); !strings.Contains(out, " error ") || !strings.Contains(out, "status=500") || !strings.Contains(out, cause.Error()) {
		t.Fatalf("logs = %q; want the cause of the 500", out)
	}
}

func TestWriteErrorClientCanceled(t *testing.T) {
	var logs strings.Builder
	logger.SetOutput(&logs)
	t.Cleanup(func() { logger.SetOutput(os.Stderr) })

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	w := httptest.NewRecorder()
	WriteError(w, httptest.NewRequest(http.MethodGet, "/api/v1/guide", nil).WithContext(ctx), http.StatusInternalServerError, fmt.Errorf("internal: %w", context.Canceled))
	if w.Body.Len() != 0 {
		t.Fatalf("a canceled request got a body: %q", w.Body.String())
	}
	if out := logs.String(); strings.Contains(out, " error ") || !strings.Contains(out, " info ") || !strings.Contains(out, "http request canceled by the client") || !strings.Contains(out, "path=/api/v1/guide") {
		t.Fatalf("logs = %q", out)
	}

	// A request that ran out of time is the server's problem: it stays an error.
	logs.Reset()
	ctx, cancel = context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	w = httptest.NewRecorder()
	WriteError(w, httptest.NewRequest(http.MethodGet, "/slow", nil).WithContext(ctx), http.StatusInternalServerError, context.DeadlineExceeded)
	if w.Code != http.StatusInternalServerError || !strings.Contains(logs.String(), " error ") {
		t.Fatalf("deadline: status %d, logs %q", w.Code, logs.String())
	}
}

func TestRequestMetricsOfInventedMethodsAndPanics(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/methods/{id}", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("GET /panics/{id}", func(http.ResponseWriter, *http.Request) { panic("boom") })
	mux.HandleFunc("GET /aborts/{id}", func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) })
	h := wrapHandlerWithBuiltins(mux)
	lines := func(route string) (out []string) {
		var b strings.Builder
		metrics.WritePrometheus(&b, false)
		for line := range strings.Lines(b.String()) {
			if strings.HasPrefix(line, "app_http_requests_total{") && strings.Contains(line, `path="`+route+`"`) {
				out = append(out, strings.TrimSpace(line))
			}
		}
		return out
	}

	for i := range 500 {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(fmt.Sprintf("X%d", i), "/methods/1", nil))
	}
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPatch, "/methods/1", nil))
	want := []string{
		`app_http_requests_total{method="PATCH",path="/methods/{id}",status_code="204"} 1`,
		`app_http_requests_total{method="other",path="/methods/{id}",status_code="204"} 500`,
	}
	if got := lines("/methods/{id}"); !slices.Equal(got, want) {
		t.Fatalf("invented methods: %d series, %q", len(got), got[:min(3, len(got))])
	}

	// The panic must still reach net/http, which logs it and closes the connection.
	f := func(path string, wantPanic any, want []string) {
		t.Helper()
		defer func() {
			t.Helper()
			if got := recover(); got != wantPanic {
				t.Fatalf("%s: the caller saw the panic %v; want %v", path, got, wantPanic)
			}
			if got := lines(strings.Replace(path, "/7", "/{id}", 1)); !slices.Equal(got, want) {
				t.Fatalf("%s: %q; want %q", path, got, want)
			}
		}()
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
	}
	f("/panics/7", "boom", []string{`app_http_requests_total{method="GET",path="/panics/{id}",status_code="500"} 1`})
	f("/aborts/7", http.ErrAbortHandler, []string{`app_http_requests_total{method="GET",path="/aborts/{id}",status_code="200"} 1`})
}

// TestSecretLinkStaysOutOfTheLog: neither an error line nor a limiter's metric gives the {token} of a route.
func TestSecretLinkStaysOutOfTheLog(t *testing.T) {
	var logs bytes.Buffer
	logger.SetOutput(&logs)
	t.Cleanup(func() { logger.SetOutput(os.Stderr) })

	limiter := NewIPRateLimiter(1, time.Minute)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/orgs/{org}/join/{token}", func(w http.ResponseWriter, r *http.Request) {
		if limiter.Check(w, r) {
			WriteError(w, r, http.StatusConflict, errors.New("already_member"))
		}
	})
	for range 2 {
		mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/orgs/o1/join/s3cret-link", nil))
	}

	got := logs.String()
	if strings.Contains(got, "s3cret-link") || strings.Count(got, "/api/orgs/o1/join/{token}") != 2 {
		t.Fatalf("want two lines on /api/orgs/o1/join/{token} and no token, got:\n%s", got)
	}
	var out bytes.Buffer
	metrics.WritePrometheus(&out, false)
	if want := `app_rate_limited_total{endpoint="/api/orgs/{org}/join/{token}"} 1`; !strings.Contains(out.String(), want) || strings.Contains(out.String(), "s3cret-link") {
		t.Fatalf("want the metric %s and no token", want)
	}
}
