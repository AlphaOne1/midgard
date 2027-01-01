// SPDX-FileCopyrightText: 2026 The midgard contributors.
// SPDX-License-Identifier: MPL-2.0

package accesslog_test

import (
	"bytes"
	"encoding/base64"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/AlphaOne1/midgard/handler/accesslog"
	"github.com/AlphaOne1/midgard/helper"
)

// serve runs a single request through an access log middleware configured with options,
// logging to a dedicated text logger, and returns the resulting log output. The request
// can be adapted with prepare before it is served.
func serve(
	t *testing.T,
	prepare func(r *http.Request),
	options ...func(*accesslog.Handler) error,
) string {

	t.Helper()

	logBuf := bytes.Buffer{}
	logger := slog.New(slog.NewTextHandler(&logBuf, nil))

	options = append([]func(*accesslog.Handler) error{accesslog.WithLogger(logger)}, options...)
	handler := helper.Must(accesslog.New(options...))(http.HandlerFunc(helper.DummyHandler))

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/some/path?token=secret", nil)
	req.RemoteAddr = "192.0.2.10:4711"

	if prepare != nil {
		prepare(req)
	}

	handler.ServeHTTP(httptest.NewRecorder(), req)

	return logBuf.String()
}

// checkOutput verifies that out contains all of contains and none of excludes.
func checkOutput(t *testing.T, out string, contains, excludes []string) {
	t.Helper()

	for _, want := range contains {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in log output: %v", want, out)
		}
	}

	for _, unwanted := range excludes {
		if strings.Contains(out, unwanted) {
			t.Errorf("did not expect %q in log output: %v", unwanted, out)
		}
	}
}

//nolint:paralleltest // testing output, manipulating global log behaviour
func TestAccessLoggingDefault(t *testing.T) {
	oldLog := slog.Default()
	defer slog.SetDefault(oldLog)

	logBuf := bytes.Buffer{}
	slog.SetDefault(slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{})))

	handler := helper.Must(accesslog.New())(http.HandlerFunc(helper.DummyHandler))

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	req.Header.Add("X-Correlation-ID", "setOutside")

	handler.ServeHTTP(httptest.NewRecorder(), req)

	slog.SetDefault(oldLog)

	if !regexp.MustCompile("msg=access path=/\n").Match(logBuf.Bytes()) {
		t.Errorf("expected only the path to be logged by default: %v", logBuf.String())
	}
}

func TestStandardLogs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		prepare  func(r *http.Request)
		contains []string
		excludes []string
	}{
		{
			name:     "plain request",
			contains: []string{"msg=access client=192.0.2.10:4711 method=GET path=/some/path\n"},
			excludes: []string{"secret"},
		},
		{
			name: "correlation id",
			prepare: func(r *http.Request) {
				r.Header.Set("X-Correlation-ID", "setOutside")
			},
			contains: []string{" correlation_id=setOutside"},
		},
		{
			name: "basic auth user",
			prepare: func(r *http.Request) {
				r.Header.Set("Authorization",
					"Basic "+base64.StdEncoding.EncodeToString([]byte("testuser:testpass")))
			},
			contains: []string{" user=testuser"},
			excludes: []string{"testpass", "Basic"},
		},
		{
			name: "non basic authorization",
			prepare: func(r *http.Request) {
				r.Header.Set("Authorization", "Bearer abcdefghijkl")
			},
			excludes: []string{"user=", "Bearer"},
		},
		{
			name: "traceparent",
			prepare: func(r *http.Request) {
				r.Header.Set("Traceparent", "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01")
			},
			contains: []string{" headers.traceparent=00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			out := serve(t, test.prepare, accesslog.WithStandardLogs())
			checkOutput(t, out, test.contains, test.excludes)
		})
	}
}

func TestHandlerWithoutNew(t *testing.T) {
	t.Parallel()

	logBuf := bytes.Buffer{}
	handler := &accesslog.Handler{}

	if err := handler.GetMWBase().SetLog(slog.New(slog.NewTextHandler(&logBuf, nil))); err != nil {
		t.Fatalf("could not set logger: %v", err)
	}

	if err := handler.GetMWBase().SetNext(http.HandlerFunc(helper.DummyHandler)); err != nil {
		t.Fatalf("could not set next handler: %v", err)
	}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Body.String() != "dummy" {
		t.Errorf("next handler not called")
	}

	if !strings.Contains(logBuf.String(), "msg=access\n") {
		t.Errorf("expected access log without fields: %v", logBuf.String())
	}
}
