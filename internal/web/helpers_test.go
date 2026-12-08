package web

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/rrudakov/lessons-planner/internal/requestid"
	"github.com/rrudakov/lessons-planner/internal/space"
)

const (
	textHTMLContentType = "text/html; charset=utf-8"
	currentSpaceIDStub  = 20
)

type testDBPinger struct {
	err           error
	storedContext context.Context
}

func (p *testDBPinger) Ping(ctx context.Context) error {
	p.storedContext = ctx
	return p.err
}

func newLogger(buf *bytes.Buffer) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}

	handler := slog.NewJSONHandler(buf, opts)
	return slog.New(requestid.NewLogHandler(handler))
}

func decodeLogLine(t *testing.T, logMsg string) map[string]any {
	t.Helper()

	gotLines := strings.Split(strings.Trim(logMsg, "\n"), "\n")

	if len(logMsg) == 0 || len(gotLines) != 1 {
		t.Fatalf("got log %q, expect it to be exactly one line", logMsg)
	}

	var result map[string]any
	err := json.Unmarshal([]byte(logMsg), &result)
	if err != nil {
		t.Fatalf("got log %q, expect it to be a valid JSON", logMsg)
	}

	return result
}

func decodeLogLines(t *testing.T, logMsg string) []map[string]any {
	t.Helper()

	gotLines := strings.Split(strings.Trim(logMsg, "\n"), "\n")

	if len(logMsg) == 0 {
		t.Fatalf("got log %q, expect it to be at least one line", logMsg)
	}

	result := make([]map[string]any, len(gotLines))

	for i, line := range gotLines {
		err := json.Unmarshal([]byte(line), &result[i])
		if err != nil {
			t.Fatalf("got log line %q, expect it to be a valid JSON", line)
		}
	}

	return result
}

type testSpaces struct {
	err          error
	currentSpace space.Space
	callCount    int
}

func (s *testSpaces) Current(_ context.Context) (space.Space, error) {
	s.callCount++
	return s.currentSpace, s.err
}
