package pkg

import (
	"bufio"
	"io"
	"strconv"
	"strings"
	"time"
)

// SSEMessage is a single event dispatched by a server-sent events stream.
type SSEMessage struct {
	Event string
	Data  string
	ID    string
	Retry time.Duration
}

// SSEReader parses a text/event-stream according to the SSE specification.
type SSEReader struct {
	br          *bufio.Reader
	lastEventID string
}

func NewSSEReader(r io.Reader) *SSEReader {
	return &SSEReader{br: bufio.NewReader(r)}
}

// Next returns the next dispatched SSE event, or io.EOF when the stream ends.
// Incomplete events at EOF are discarded, as required by the SSE spec.
func (s *SSEReader) Next() (SSEMessage, error) {
	var data []string
	var eventType string
	var retry time.Duration

	for {
		line, err := s.readLine()
		if err != nil {
			return SSEMessage{}, err
		}

		if line == "" {
			if len(data) == 0 {
				eventType = ""
				retry = 0
				continue
			}

			msg := SSEMessage{
				Event: eventType,
				Data:  strings.Join(data, "\n"),
				ID:    s.lastEventID,
				Retry: retry,
			}
			if msg.Event == "" {
				msg.Event = "message"
			}

			return msg, nil
		}

		// Lines starting with ':' are comments.
		if strings.HasPrefix(line, ":") {
			continue
		}

		field, value, found := strings.Cut(line, ":")
		if !found {
			field = line
			value = ""
		} else if strings.HasPrefix(value, " ") {
			// A single leading space after the colon is part of the framing.
			value = value[1:]
		}

		switch field {
		case "data":
			data = append(data, value)
		case "event":
			eventType = value
		case "id":
			if !strings.ContainsRune(value, '\x00') {
				s.lastEventID = value
			}
		case "retry":
			if isASCIIDigits(value) {
				if ms, err := strconv.Atoi(value); err == nil {
					retry = time.Duration(ms) * time.Millisecond
				}
			}
		}
	}
}

// readLine reads a line terminated by LF, CRLF or CR.
func (s *SSEReader) readLine() (string, error) {
	var b strings.Builder

	for {
		c, err := s.br.ReadByte()
		if err != nil {
			if err == io.EOF && b.Len() > 0 {
				return b.String(), nil
			}
			return "", err
		}

		switch c {
		case '\n':
			return b.String(), nil
		case '\r':
			next, err := s.br.ReadByte()
			if err == nil && next != '\n' {
				_ = s.br.UnreadByte()
			} else if err != nil && err != io.EOF {
				return "", err
			}
			return b.String(), nil
		default:
			b.WriteByte(c)
		}
	}
}

func isASCIIDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
