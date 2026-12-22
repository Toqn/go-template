package logx

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// "time" is also slog's own timestamp key. A handler that assumes every
// attribute with that name holds a time.Time panics on this call.
func TestNewAllowsTimeAttr(t *testing.T) {
	var buf bytes.Buffer
	New(&buf, "info").Info("done", "time", 1500*time.Millisecond)
	if !strings.Contains(buf.String(), `"time":1500000000`) {
		t.Fatalf("attribute missing from %s", buf.String())
	}
}
