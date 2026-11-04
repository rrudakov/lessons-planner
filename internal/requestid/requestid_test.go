package requestid_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/rrudakov/lessons-planner/internal/requestid"
)

func NewContextTest(t *testing.T) {
	ctx := context.Background()
	requestID := rand.Text()
	newCtx := requestid.NewContext(ctx, requestID)

	got, ok := requestid.FromContext(newCtx)

	if got != requestID {
		t.Errorf("got requestID in new context %q, want %q", got, requestID)
	}

	if !ok {
		t.Errorf("got ok %t, want true", ok)
	}
}

func NewLogHandlerTest(t *testing.T) {
	buf := &bytes.Buffer{}
	handler := slog.NewJSONHandler(buf, nil)
	wrapped := requestid.NewLogHandler(handler)
	requestID := rand.Text()
	ctx := requestid.NewContext(context.Background(), requestID)
	logger := slog.New(wrapped)
	logger.InfoContext(ctx, "Test message")
	logMsg := buf.String()
	want := fmt.Sprintf("requestID=%s", requestID)

	if !strings.Contains(logMsg, want) {
		t.Errorf("got log %q, want it to contain %q", logMsg, want)
	}
}
