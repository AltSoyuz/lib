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
	"strconv"
	"strings"
	"time"

	"github.com/AltSoyuz/lib/buildinfo"
	"github.com/AltSoyuz/lib/logger"
	"github.com/VictoriaMetrics/metrics"
)

// stopTimeout is how long Serve waits for the running requests once its context is done.
const stopTimeout = 10 * time.Second

// errServerStopping is the cause of a request context canceled by Serve, its message the error of the 503.
var errServerStopping = errors.New("server_stopping")

// Serve starts HTTP servers on the given addresses with the provided handler.
// It listens for context cancellation to initiate a graceful shutdown: the running requests get 10 seconds, the context
// of those still running after 8 is canceled, and WriteError then answers them 503 server_stopping.
// It returns an error if any server fails to start or if a handler outlives those 10 seconds.
func Serve(ctx context.Context, addr string, handler http.Handler) error {
	// Listener with TCP keep-alive configured simply.
	lc := net.ListenConfig{
		KeepAlive: 3 * time.Minute,
	}
	ln, err := lc.Listen(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	return ServeWithListener(ctx, ln, handler)
}

// ServeWithListener starts an HTTP server using a provided net.Listener.
// Useful for tests: you can create a listener to retrieve the address and
// control the server's lifecycle from the test.
func ServeWithListener(ctx context.Context, ln net.Listener, handler http.Handler) error {
	logger.InfoSkipframes(2, "listening", "addr", ln.Addr().String())

	srv := &http.Server{
		Handler:           wrapHandlerWithBuiltins(handler),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          logger.StdErrorLogger(),
	}

	return serveWithShutdown(ctx, srv, ln)
}

// serveWithShutdown manages the lifecycle of an HTTP server with graceful shutdown.
func serveWithShutdown(ctx context.Context, srv *http.Server, ln net.Listener) error {
	errCh := make(chan error, 1)
	reqCtx, cancelRequests := context.WithCancelCause(context.Background())
	defer cancelRequests(errServerStopping)
	srv.BaseContext = func(net.Listener) context.Context { return reqCtx }

	go func() {
		// Start the server and send errors to the channel if it fails unexpectedly.
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			errCh <- err
			return
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		// Bounded graceful shutdown
		shutdownCtx, cancel := context.WithTimeout(context.Background(), stopTimeout)
		defer cancel()
		defer time.AfterFunc(stopTimeout*8/10, func() { cancelRequests(errServerStopping) }).Stop()
		shutdownErr := srv.Shutdown(shutdownCtx) // Capture the error

		// Drain any potential error from Serve
		if err := <-errCh; err != nil {
			return err // Actual server error
		}
		// If the shutdown exceeded the timeout, signal it
		if shutdownErr == context.DeadlineExceeded {
			return shutdownErr
		}
		// Otherwise, normal shutdown → no error
		return nil

	case err := <-errCh:
		// Unexpected failure of Serve
		return err
	}
}

// ErrResponse is the JSON shape written by WriteError.
type ErrResponse struct {
	Error string `json:"error"`
}

// WriteJSON writes a JSON response with the given status code and value.
func WriteJSON(w http.ResponseWriter, r *http.Request, status int, v any) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(v); err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("X-Content-Type-Options", "nosniff")

	// Add request ID to the response header if present
	rid := r.Header.Get("X-Request-Id")
	if rid != "" {
		h.Set("X-Request-Id", rid)
	}

	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}

// LogPath is the path of r for a log line, without the secret of its link, the {token} of the route: reading the log
// must not open what the link opens. Known once the mux has matched r.
func LogPath(r *http.Request) string {
	if token := r.PathValue("token"); token != "" {
		return strings.Replace(r.URL.Path, token, "{token}", 1)
	}
	return r.URL.Path
}

// WriteError writes an error response with the given status code and error message, and logs it as an error.
// A request its client canceled gets no response and an info line instead: the client is gone, the server did nothing wrong.
// A 500 always answers {"error":"internal"}: its cause (a query, a path) stays in the log.
// A request canceled by the stop of the server (Serve) gets 503 server_stopping, whatever the status, and an error line.
func WriteError(w http.ResponseWriter, r *http.Request, status int, err error) {
	if errors.Is(r.Context().Err(), context.Canceled) {
		args := []any{"status", status, "method", r.Method, "path", LogPath(r)}
		if err != nil {
			args = append(args, "err", err.Error())
		}
		if context.Cause(r.Context()) == errServerStopping {
			logger.Error("http request canceled by the server stop", args...)
			WriteJSON(w, r, http.StatusServiceUnavailable, ErrResponse{Error: errServerStopping.Error()})
			return
		}
		// The client closed the request (a reload, a page left mid-load): nobody reads the answer, and it is no server fault.
		logger.Info("http request canceled by the client", args...)
		return
	}
	msg := http.StatusText(status)
	if err != nil {
		msg = err.Error()
		args := []any{
			"status", status,
			"method", r.Method,
			"path", LogPath(r),
			"err", err.Error(), // Flatten error
		}
		if rid := r.Header.Get("X-Request-Id"); rid != "" {
			args = append(args, "rid", rid) // Non-empty
		}
		logger.Error("http error", args...)
	}

	if status == http.StatusInternalServerError {
		msg = "internal"
	}
	WriteJSON(w, r, status, ErrResponse{Error: msg})
}

// maxJSONBody is the default body limit of DecodeJSON.
const maxJSONBody = 8 << 20

// DecodeJSON decodes a JSON request body into the specified type T.
// It ensures that no unknown fields are present and validates the input.
// A body over 8 MB is refused with an *http.MaxBytesError; a route sets a smaller limit with http.MaxBytesReader.
func DecodeJSON[T any](r *http.Request) (T, error) {
	var v T
	defer func() {
		// Ensure the request body is closed after decoding
		if err := r.Body.Close(); err != nil {
			logger.Error("error closing request body", "err", err)
		}
	}()
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, maxJSONBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		return v, err
	}
	// Check for unexpected extra data in the request body
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return v, io.ErrUnexpectedEOF
	}

	return v, nil
}

// ParsePaginationParams extracts offset, perPage, and page from query parameters.
func ParsePaginationParams(r *http.Request) (offset int64, perPage int64, page int64) {
	q := r.URL.Query()
	page = 1
	perPage = 20
	if v := q.Get("page"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
			page = n
		}
	}
	if v := q.Get("per_page"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 && n <= 100 {
			perPage = n
		}
	}
	offset = (page - 1) * perPage
	return offset, perPage, page
}

// statusResponseWriter wraps http.ResponseWriter to capture the HTTP status code.
type statusResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *statusResponseWriter) WriteHeader(statusCode int) {
	rw.statusCode = statusCode
	rw.ResponseWriter.WriteHeader(statusCode)
}

func (rw *statusResponseWriter) Flush() {
	if f, ok := rw.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// methodLabel is the method label of the request metrics: a client can send any word as a method, and a series is never freed.
func methodLabel(method string) string {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete,
		http.MethodOptions, http.MethodConnect, http.MethodTrace:
		return method
	}
	return "other"
}

// routeLabel is the path label of the request metrics: the mux pattern without its method, "unmatched" when none matched.
func routeLabel(pattern string) string {
	if pattern == "" {
		return "unmatched"
	}
	if _, path, ok := strings.Cut(pattern, " "); ok {
		return path
	}
	return pattern
}

// wrapHandlerWithBuiltins wraps the provided handler with built-in routes for health checks, version, and metrics.
// It also records per-request HTTP metrics for all non-builtin routes, labelled by the route pattern the mux matched
// (read from r.Pattern once the handler returns): a middleware between this wrapper and the mux that passes a copy of
// the request hides the pattern, and every request is then labelled "unmatched".
func wrapHandlerWithBuiltins(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/healthz":
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("OK"))
			return
		case r.Method == http.MethodGet && r.URL.Path == "/api/version":
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(buildinfo.Version))
			return
		case r.Method == http.MethodGet && r.URL.Path == "/api/metrics":
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			metrics.WritePrometheus(w, true)
			return
		}

		// Track request duration and status code for all application routes.
		srw := &statusResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		start := time.Now()
		defer func() {
			p := recover()
			// ErrAbortHandler is a handler's deliberate way to cut an answer, no fault.
			if p != nil && p != http.ErrAbortHandler {
				srw.statusCode = http.StatusInternalServerError
			}
			path, method := routeLabel(r.Pattern), methodLabel(r.Method)
			metrics.GetOrCreateCounter(fmt.Sprintf(`app_http_requests_total{method=%q,path=%q,status_code=%q}`, method, path, strconv.Itoa(srw.statusCode))).Inc()
			metrics.GetOrCreateHistogram(fmt.Sprintf(`app_http_request_duration_seconds{method=%q,path=%q}`, method, path)).Update(time.Since(start).Seconds())
			if p != nil {
				panic(p)
			}
		}()
		next.ServeHTTP(srw, r)
	})
}
