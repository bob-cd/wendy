package pipelines

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestStreamLogs(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "lines with trailing newline",
			input: "one\ntwo\n",
			want:  "one\ntwo\n",
		},
		{
			name:  "crlf lines",
			input: "one\r\ntwo\r\n",
			want:  "one\ntwo\n",
		},
		{
			name:  "partial final line at eof",
			input: "one\ntwo",
			want:  "one\ntwo\n",
		},
		{
			name:  "preserves indentation and blank lines",
			input: "  indented\n\nend\n",
			want:  "  indented\n\nend\n",
		},
		{
			name:  "empty input",
			input: "",
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := streamLogs(context.Background(), strings.NewReader(tt.input), &out); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := out.String(); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStreamLogsStopsOnContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	r, w := io.Pipe()
	defer r.Close()

	go func() {
		_, _ = w.Write([]byte("line\n"))
		cancel()
		_ = w.Close()
	}()

	var out bytes.Buffer
	if err := streamLogs(ctx, r, &out); err != nil {
		t.Fatalf("expected nil error after cancellation, got %v", err)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("boom")
}

func TestStreamLogsPropagatesReadError(t *testing.T) {
	err := streamLogs(context.Background(), failingReader{}, io.Discard)
	if err == nil || err.Error() != "boom" {
		t.Fatalf("expected boom error, got %v", err)
	}
}
