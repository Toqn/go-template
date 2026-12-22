package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	v1 "github.com/toqn/go-template/api/v1"
	"github.com/toqn/go-template/internal/platform/logx"
)

func TestHealthz(t *testing.T) {
	rec := httptest.NewRecorder()
	requestLogger(routes()).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q", ct)
	}
	var body v1.Health
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Status != "ok" {
		t.Fatalf("status field = %q, want ok", body.Status)
	}
}

func TestHealthzRejectsPost(t *testing.T) {
	rec := httptest.NewRecorder()
	routes().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/healthz", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestRequestLoggerRequestID(t *testing.T) {
	tests := map[string]struct {
		incoming string
		reuse    bool
	}{
		"missing":   {"", false},
		"valid":     {"abc-123_x.y:z", true},
		"too long":  {strings.Repeat("a", maxReqIDLen+1), false},
		"bad chars": {"abc\ndef", false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var seen string
			h := requestLogger(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				seen = logx.RequestID(r.Context())
			}))
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.incoming != "" {
				req.Header.Set("X-Request-ID", tc.incoming)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			got := rec.Header().Get("X-Request-ID")
			if got == "" || got != seen {
				t.Fatalf("response id %q, context id %q", got, seen)
			}
			if tc.reuse != (got == tc.incoming) {
				t.Fatalf("incoming %q, got %q, want reuse=%v", tc.incoming, got, tc.reuse)
			}
		})
	}
}

func TestStatusRecorder(t *testing.T) {
	rec := &statusRecorder{ResponseWriter: httptest.NewRecorder(), status: http.StatusOK}
	rec.WriteHeader(http.StatusTeapot)
	rec.WriteHeader(http.StatusInternalServerError) // superfluous; net/http ignores it
	if rec.status != http.StatusTeapot {
		t.Fatalf("status = %d, want %d", rec.status, http.StatusTeapot)
	}
}

func TestStatusRecorderSkipsInterimStatus(t *testing.T) {
	rec := &statusRecorder{ResponseWriter: httptest.NewRecorder(), status: http.StatusOK}
	rec.WriteHeader(http.StatusEarlyHints)
	rec.WriteHeader(http.StatusNotFound)
	if rec.status != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.status, http.StatusNotFound)
	}
}

func TestHandlerPanic(t *testing.T) {
	tests := map[string]struct {
		handler http.HandlerFunc
		cut     bool // the client must see a broken response, not a 500
		logged  bool
	}{
		"before writing": {
			handler: func(http.ResponseWriter, *http.Request) { panic("boom") },
			logged:  true,
		},
		"after interim response": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusEarlyHints)
				panic("boom")
			},
			logged: true,
		},
		"after writing": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(w, "partial")
				panic("boom")
			},
			cut:    true,
			logged: true,
		},
		"after flushing": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				_ = http.NewResponseController(w).Flush()
				panic("boom")
			},
			cut:    true,
			logged: true,
		},
		"deliberate abort": {
			handler: func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) },
			cut:     true,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			logs := captureLogs(t, "error")
			srv := httptest.NewServer(requestLogger(tc.handler))
			defer srv.Close()

			resp, err := srv.Client().Get(srv.URL)
			if err == nil {
				_, err = io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
			}
			srv.Close() // waits for the handler, so logs is safe to read

			switch {
			case tc.cut && err == nil:
				t.Errorf("client got a complete response with status %d", resp.StatusCode)
			case !tc.cut && err != nil:
				t.Errorf("client error: %v", err)
			case !tc.cut && resp.StatusCode != http.StatusInternalServerError:
				t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusInternalServerError)
			}
			if got := strings.Contains(logs.String(), `"panic":"boom"`); got != tc.logged {
				t.Errorf("panic logged = %v, want %v; logs: %s", got, tc.logged, logs)
			}
		})
	}
}

// captureLogs sends the default logger to a buffer for the rest of the test.
func captureLogs(t *testing.T, level string) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev, out, flags := slog.Default(), log.Writer(), log.Flags()
	logx.SetDefault(logx.New(&buf, level))
	t.Cleanup(func() {
		slog.SetDefault(prev)
		log.SetOutput(out) // slog.SetDefault also redirects package log
		log.SetFlags(flags)
	})
	return &buf
}
