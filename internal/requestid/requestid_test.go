package requestid_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json/v2"
	"log/slog"
	"strings"
	"testing"

	"github.com/rrudakov/lessons-planner/internal/requestid"
)

func TestNewContext(t *testing.T) {
	ctx := context.Background()
	requestID := "hello"
	newCtx := requestid.NewContext(ctx, requestID)

	got, ok := requestid.FromContext(newCtx)

	if got != requestID {
		t.Errorf("got requestID in new context %q, want %q", got, requestID)
	}

	if !ok {
		t.Errorf("got ok %t, want true", ok)
	}
}

func TestFromContext(t *testing.T) {
	testCases := []struct {
		name      string
		ctx       context.Context
		wantOK    bool
		wantValue string
	}{
		{
			name:      "empty context",
			ctx:       context.Background(),
			wantOK:    false,
			wantValue: "",
		},
		{
			name:      "non-empty context",
			ctx:       requestid.NewContext(context.Background(), "hello"),
			wantOK:    true,
			wantValue: "hello",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := requestid.FromContext(tc.ctx)

			if ok != tc.wantOK {
				t.Errorf("got ok %t, want %t", ok, tc.wantOK)
			}

			if got != tc.wantValue {
				t.Errorf("got requestID in the context %q, want %q", got, tc.wantValue)
			}
		})
	}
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

func TestNewLogHandler(t *testing.T) {
	buf := &bytes.Buffer{}
	handler := slog.NewJSONHandler(buf, nil)
	wrapped := requestid.NewLogHandler(handler)
	requestID := rand.Text()
	ctx := requestid.NewContext(context.Background(), requestID)
	logger := slog.New(wrapped)
	logger.InfoContext(ctx, "Test message")
	got := decodeLogLine(t, buf.String())

	if got["requestID"] != requestID {
		t.Errorf("got requestID %q, want %q", got["requestID"], requestID)
	}
}
