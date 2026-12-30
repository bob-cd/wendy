package pkg

import (
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

func readAllMessages(t *testing.T, input string) []SSEMessage {
	t.Helper()

	rdr := NewSSEReader(strings.NewReader(input))
	var msgs []SSEMessage
	for {
		msg, err := rdr.Next()
		if errors.Is(err, io.EOF) {
			return msgs
		}
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		msgs = append(msgs, msg)
	}
}

func TestSSEReaderParsesEvents(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []SSEMessage
	}{
		{
			name:  "single event",
			input: "data: hello\n\n",
			want:  []SSEMessage{{Event: "message", Data: "hello"}},
		},
		{
			name:  "multiple events",
			input: "data: one\n\ndata: two\n\n",
			want: []SSEMessage{
				{Event: "message", Data: "one"},
				{Event: "message", Data: "two"},
			},
		},
		{
			name:  "crlf line endings",
			input: "data: hello\r\n\r\n",
			want:  []SSEMessage{{Event: "message", Data: "hello"}},
		},
		{
			name:  "cr line endings",
			input: "data: hello\r\r",
			want:  []SSEMessage{{Event: "message", Data: "hello"}},
		},
		{
			name:  "multiline data",
			input: "data: line1\ndata: line2\n\n",
			want:  []SSEMessage{{Event: "message", Data: "line1\nline2"}},
		},
		{
			name:  "comments and unknown fields ignored",
			input: ": keepalive\nunknown: value\ndata: ok\n\n",
			want:  []SSEMessage{{Event: "message", Data: "ok"}},
		},
		{
			name:  "comments only produces no events",
			input: ": one\n: two\n\n",
			want:  nil,
		},
		{
			name:  "optional leading space handling",
			input: "data:no-space\n\ndata:  two-spaces\n\n",
			want: []SSEMessage{
				{Event: "message", Data: "no-space"},
				{Event: "message", Data: " two-spaces"},
			},
		},
		{
			name:  "data field without colon",
			input: "data\n\n",
			want:  []SSEMessage{{Event: "message", Data: ""}},
		},
		{
			name:  "event id and retry fields",
			input: "event: update\nid: 7\nretry: 2500\ndata: x\n\n",
			want: []SSEMessage{{
				Event: "update",
				Data:  "x",
				ID:    "7",
				Retry: 2500 * time.Millisecond,
			}},
		},
		{
			name:  "last event id persists",
			input: "id: 1\ndata: a\n\ndata: b\n\n",
			want: []SSEMessage{
				{Event: "message", Data: "a", ID: "1"},
				{Event: "message", Data: "b", ID: "1"},
			},
		},
		{
			name:  "id with null byte ignored",
			input: "id: 1\nid: bad\x00id\ndata: a\n\n",
			want:  []SSEMessage{{Event: "message", Data: "a", ID: "1"}},
		},
		{
			name:  "invalid retry ignored",
			input: "retry: nope\ndata: a\n\n",
			want:  []SSEMessage{{Event: "message", Data: "a"}},
		},
		{
			name:  "incomplete event at eof discarded",
			input: "data: complete\n\ndata: partial",
			want:  []SSEMessage{{Event: "message", Data: "complete"}},
		},
		{
			name:  "short and blank lines do not panic",
			input: "x\n\n\n\ndata: ok\n\n",
			want:  []SSEMessage{{Event: "message", Data: "ok"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := readAllMessages(t, tt.input)
			if len(got) != len(tt.want) {
				t.Fatalf("got %d messages (%+v), want %d (%+v)", len(got), got, len(tt.want), tt.want)
			}
			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Errorf("message %d: got %+v, want %+v", i, got[i], tt.want[i])
				}
			}
		})
	}
}
