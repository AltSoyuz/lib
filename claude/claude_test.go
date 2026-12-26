package claude

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestStreamEndsWellOnMessageStopOnly(t *testing.T) {
	const delta = `data: {"type":"content_block_delta","delta":{"type":"text_delta","text":"Half an"}}` + "\n\n"
	f := func(body string, want error) {
		t.Helper()
		previous := http.DefaultTransport
		defer func() { http.DefaultTransport = previous }()
		http.DefaultTransport = transport(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
		})
		var got strings.Builder
		err := New("key").Stream(context.Background(), MessageRequest{Model: "m", MaxTokens: 10}, func(s string) error {
			got.WriteString(s)
			return nil
		})
		if !errors.Is(err, want) || (want == nil && err != nil) {
			t.Fatalf("stream of %q returned %v; want %v", body, err, want)
		}
		if got.String() != "Half an" {
			t.Fatalf("text received = %q", got.String())
		}
	}

	f(delta+`data: {"type":"message_stop"}`+"\n\n", nil)
	// The connection closed cleanly in the middle of the answer.
	f(delta, io.ErrUnexpectedEOF)
}
