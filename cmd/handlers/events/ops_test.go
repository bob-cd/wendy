package events

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestStreamEvents(t *testing.T) {
	input := strings.Join([]string{
		": keepalive",
		"",
		`data: {"at":1,"kind":"Pipeline","type":"Normal","reason":"r1","message":"m1"}`,
		"",
		"data: not-json",
		"",
		`data: {"at":2,"kind":"Pipeline","type":"Normal","reason":"r2"}`,
		"",
		"",
	}, "\n")

	var out bytes.Buffer
	if err := streamEvents(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := out.String()
	want := "{At:1 Kind:Pipeline Type:Normal Reason:r1 Message:m1}\n" +
		"{At:2 Kind:Pipeline Type:Normal Reason:r2 Message:}\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestStreamEventsStopsOnContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	r, w := io.Pipe()
	defer r.Close()

	go func() {
		_, _ = w.Write([]byte("data: {}\n\n"))
		cancel()
		_ = w.Close()
	}()

	var out bytes.Buffer
	if err := streamEvents(ctx, r, &out); err != nil {
		t.Fatalf("expected nil error after cancellation, got %v", err)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("boom")
}

func TestStreamEventsPropagatesReadError(t *testing.T) {
	err := streamEvents(context.Background(), failingReader{}, io.Discard)
	if err == nil || err.Error() != "boom" {
		t.Fatalf("expected boom error, got %v", err)
	}
}
