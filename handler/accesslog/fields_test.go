// SPDX-FileCopyrightText: 2026 The midgard contributors.
// SPDX-License-Identifier: MPL-2.0

package accesslog_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AlphaOne1/midgard/defs"
	"github.com/AlphaOne1/midgard/handler/accesslog"
	"github.com/AlphaOne1/midgard/handler/accesslog/cond"
	"github.com/AlphaOne1/midgard/handler/accesslog/field"
	"github.com/AlphaOne1/midgard/helper"
)

func setHeaders(headers map[string]string) func(r *http.Request) {
	return func(r *http.Request) {
		for k, v := range headers {
			r.Header.Set(k, v)
		}
	}
}

func TestWithFields(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		prepare  func(r *http.Request)
		fields   []field.Field
		contains []string
		excludes []string
	}{
		{
			name:     "configuration order",
			fields:   []field.Field{field.Path(), field.Method(), field.Client()},
			contains: []string{"msg=access path=/some/path method=GET client=192.0.2.10:4711\n"},
		},
		{
			name:    "group placed at first field",
			prepare: setHeaders(map[string]string{"X-A": "a", "X-B": "b"}),
			fields: []field.Field{
				field.Header("X-A"),
				field.Path(),
				field.Header("X-B"),
			},
			contains: []string{"msg=access headers.x_a=a headers.x_b=b path=/some/path\n"},
		},
		{
			name:     "empty group omitted",
			fields:   []field.Field{field.Path(), field.Header("X-Missing")},
			contains: []string{"msg=access path=/some/path\n"},
			excludes: []string{"headers"},
		},
		{
			name:    "nested groups",
			prepare: setHeaders(map[string]string{"X-A": "a", "X-B": "b"}),
			fields: []field.Field{
				field.Header("X-A", field.InGroup("http", "headers")),
				field.Method(field.InGroup("http")),
				field.Header("X-B", field.InGroup("http", "headers")),
			},
			contains: []string{"msg=access http.headers.x_a=a http.headers.x_b=b http.method=GET\n"},
		},
		{
			name: "same key in different groups",
			fields: []field.Field{
				field.Path(),
				field.Path(field.InGroup("other")),
			},
			contains: []string{"msg=access path=/some/path other.path=/some/path\n"},
		},
		{
			name:    "later field replaces earlier at its position",
			prepare: setHeaders(map[string]string{"X-A": "a"}),
			fields: []field.Field{
				field.Header("X-A"),
				field.Path(),
				field.Header("x-a", field.When(cond.Not(cond.Always()))),
			},
			contains: []string{"msg=access path=/some/path\n"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			out := serve(t, test.prepare, accesslog.WithFields(test.fields...))
			checkOutput(t, out, test.contains, test.excludes)
		})
	}
}

func TestWithFieldsMultipleCalls(t *testing.T) {
	t.Parallel()

	out := serve(t, nil,
		accesslog.WithFields(field.Method()),
		accesslog.WithFields(field.Path()))

	checkOutput(t, out, []string{"msg=access method=GET path=/some/path\n"}, nil)
}

func TestWithFieldsJSON(t *testing.T) {
	t.Parallel()

	logBuf := bytes.Buffer{}
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))

	handler := helper.Must(accesslog.New(
		accesslog.WithLogger(logger),
		accesslog.WithFields(
			field.Header("X-A"),
			field.Path(),
			field.Header("X-B"),
		),
	))(http.HandlerFunc(helper.DummyHandler))

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	req.Header.Set("X-A", "a")
	req.Header.Set("X-B", "b")

	handler.ServeHTTP(httptest.NewRecorder(), req)

	var entry struct {
		Headers map[string]string `json:"headers"`
		Path    string            `json:"path"`
	}

	if err := json.Unmarshal(logBuf.Bytes(), &entry); err != nil {
		t.Fatalf("could not parse log output %v: %v", logBuf.String(), err)
	}

	if entry.Headers["x_a"] != "a" || entry.Headers["x_b"] != "b" || entry.Path != "/" {
		t.Errorf("unexpected log entry: %v", logBuf.String())
	}

	if bytes.Count(logBuf.Bytes(), []byte(`"headers"`)) != 1 {
		t.Errorf("expected exactly one headers group: %v", logBuf.String())
	}
}

func TestWithFieldsErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		fields []field.Field
		want   error
	}{
		{
			name:   "nil field",
			fields: []field.Field{field.Path(), nil},
			want:   accesslog.ErrInvalidField,
		},
		{
			name:   "invalid field",
			fields: []field.Field{field.Path(field.As(""))},
			want:   accesslog.ErrInvalidField,
		},
		{
			name: "group conflicts with earlier field",
			fields: []field.Field{
				field.Path(field.As("headers")),
				field.Header("X-A"),
			},
			want: accesslog.ErrFieldConflict,
		},
		{
			name: "field conflicts with earlier group",
			fields: []field.Field{
				field.Header("X-A"),
				field.Path(field.As("headers")),
			},
			want: accesslog.ErrFieldConflict,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, err := accesslog.New(accesslog.WithFields(test.fields...))

			if !errors.Is(err, test.want) {
				t.Errorf("expected %v, got %v", test.want, err)
			}
		})
	}
}

func TestWithFieldsOnNil(t *testing.T) {
	t.Parallel()

	if err := accesslog.WithFields(field.Path())(nil); !errors.Is(err, defs.ErrNilHandler) {
		t.Errorf("expected %v, got %v", defs.ErrNilHandler, err)
	}
}
