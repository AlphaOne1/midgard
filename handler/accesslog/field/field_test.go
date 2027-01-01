// SPDX-FileCopyrightText: 2026 The midgard contributors.
// SPDX-License-Identifier: MPL-2.0

package field_test

import (
	"encoding/base64"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"testing"

	"github.com/AlphaOne1/midgard/handler/accesslog/cond"
	"github.com/AlphaOne1/midgard/handler/accesslog/field"
)

func newRequest(t *testing.T) *http.Request {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/some/path?token=secret", nil)
	req.RemoteAddr = "10.1.2.3:4711"
	req.Header.Add("X-Forwarded-For", "192.0.2.1")
	req.Header.Add("X-Forwarded-For", "198.51.100.1")
	req.Header.Set("X-Long", "abcdefghij")
	req.Header.Set("X-Umlaut", "aäb") // ä takes two bytes
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte("testuser:testpass")))

	return req
}

func TestKeyAndGroup(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		field     field.Field
		wantKey   string
		wantGroup []string
	}{
		{name: "client", field: field.Client(), wantKey: "client"},
		{name: "method", field: field.Method(), wantKey: "method"},
		{name: "path", field: field.Path(), wantKey: "path"},
		{name: "client ip", field: field.ClientIP(nil), wantKey: "client_ip"},
		{
			name:      "header default",
			field:     field.Header("x-forwarded-for"),
			wantKey:   "x_forwarded_for",
			wantGroup: []string{field.HeaderGroup},
		},
		{name: "header top level", field: field.Header("X-Real-IP", field.InGroup()), wantKey: "x_real_ip"},
		{
			name:      "renamed in nested group",
			field:     field.Path(field.As("target"), field.InGroup("http", "request")),
			wantKey:   "target",
			wantGroup: []string{"http", "request"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got := test.field.Key(); got != test.wantKey {
				t.Errorf("Key() = %q, want %q", got, test.wantKey)
			}

			if got := test.field.Group(); !slices.Equal(got, test.wantGroup) {
				t.Errorf("Group() = %q, want %q", got, test.wantGroup)
			}
		})
	}
}

func TestValue(t *testing.T) {
	t.Parallel()

	intFormat := func([]string) (slog.Value, bool) { return slog.IntValue(1234567), true }

	tests := []struct {
		name   string
		field  field.Field
		want   slog.Value
		wantOK bool
	}{
		{name: "client", field: field.Client(), want: slog.StringValue("10.1.2.3:4711"), wantOK: true},
		{name: "method", field: field.Method(), want: slog.StringValue(http.MethodPost), wantOK: true},
		{name: "path without query", field: field.Path(), want: slog.StringValue("/some/path"), wantOK: true},
		{
			name:   "header values joined",
			field:  field.Header("X-Forwarded-For"),
			want:   slog.StringValue("192.0.2.1, 198.51.100.1"),
			wantOK: true,
		},
		{name: "header missing", field: field.Header("X-Missing"), wantOK: false},
		{
			name:   "condition true",
			field:  field.Client(field.When(cond.TrustSource(netip.MustParsePrefix("10.0.0.0/8")))),
			want:   slog.StringValue("10.1.2.3:4711"),
			wantOK: true,
		},
		{
			name:   "condition false",
			field:  field.Client(field.When(cond.TrustSource(netip.MustParsePrefix("192.168.0.0/16")))),
			wantOK: false,
		},
		{
			name:   "basic auth user",
			field:  field.Header("Authorization", field.Format(field.BasicAuthUser)),
			want:   slog.StringValue("testuser"),
			wantOK: true,
		},
		{
			name:   "basic auth user on other header",
			field:  field.Header("X-Long", field.Format(field.BasicAuthUser)),
			wantOK: false,
		},
		{
			name:   "max len not reached",
			field:  field.Header("X-Long", field.MaxLen(10)),
			want:   slog.StringValue("abcdefghij"),
			wantOK: true,
		},
		{
			name:   "max len exceeded",
			field:  field.Header("X-Long", field.MaxLen(4)),
			want:   slog.StringValue("abcd…"),
			wantOK: true,
		},
		{
			name:   "max len zero",
			field:  field.Header("X-Long", field.MaxLen(0)),
			want:   slog.StringValue("abcdefghij"),
			wantOK: true,
		},
		{
			name:   "max len inside rune",
			field:  field.Header("X-Umlaut", field.MaxLen(2)),
			want:   slog.StringValue("a…"),
			wantOK: true,
		},
		{
			name:   "max len ignores non string",
			field:  field.Header("X-Long", field.Format(intFormat), field.MaxLen(2)),
			want:   slog.IntValue(1234567),
			wantOK: true,
		},
		{
			name:   "client ip without trusted proxies",
			field:  field.ClientIP(nil),
			want:   slog.StringValue("10.1.2.3"),
			wantOK: true,
		},
		{
			name:   "client ip from trusted proxy",
			field:  field.ClientIP([]netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}),
			want:   slog.StringValue("198.51.100.1"),
			wantOK: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got, ok := test.field.Value(newRequest(t))

			if ok != test.wantOK {
				t.Fatalf("Value() ok = %v, want %v", ok, test.wantOK)
			}

			if ok && !got.Equal(test.want) {
				t.Errorf("Value() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestClientIPUnparsableRemote(t *testing.T) {
	t.Parallel()

	req := newRequest(t)
	req.RemoteAddr = "somewhere"

	if _, ok := field.ClientIP(nil).Value(req); ok {
		t.Errorf("expected no value for unparsable remote address")
	}
}

func TestClientIPCopiesTrusted(t *testing.T) {
	t.Parallel()

	trusted := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
	f := field.ClientIP(trusted)
	trusted[0] = netip.MustParsePrefix("192.168.0.0/16")

	if got, _ := f.Value(newRequest(t)); got.String() != "198.51.100.1" {
		t.Errorf("trusted prefixes not copied, got %v", got)
	}
}

func TestPathWithoutURL(t *testing.T) {
	t.Parallel()

	req := newRequest(t)
	req.URL = nil

	if _, ok := field.Path().Value(req); ok {
		t.Errorf("expected no value for request without URL")
	}
}

func TestValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		field field.Field
		want  bool
	}{
		{name: "client", field: field.Client(), want: true},
		{name: "header", field: field.Header("X-A"), want: true},
		{
			name: "all options",
			field: field.Header("X-A",
				field.As("a"),
				field.InGroup("x", "y"),
				field.When(cond.Always()),
				field.Format(field.Join),
				field.MaxLen(10)),
			want: true,
		},
		{name: "empty header name", field: field.Header(""), want: false},
		{name: "empty key", field: field.Path(field.As("")), want: false},
		{name: "empty group name", field: field.Path(field.InGroup("a", "")), want: false},
		{name: "nil condition", field: field.Path(field.When(nil)), want: false},
		{name: "invalid condition", field: field.Path(field.When(cond.Not(nil))), want: false},
		{name: "nil formatter", field: field.Path(field.Format(nil)), want: false},
		{name: "negative max len", field: field.Path(field.MaxLen(-1)), want: false},
		{name: "nil option", field: field.Path(nil), want: false},
		{name: "client ip", field: field.ClientIP([]netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}), want: true},
		{name: "client ip invalid prefix", field: field.ClientIP([]netip.Prefix{{}}), want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got := test.field.Validate(); got != test.want {
				t.Errorf("Validate() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestInGroupCopiesPath(t *testing.T) {
	t.Parallel()

	path := []string{"a", "b"}
	f := field.Path(field.InGroup(path...))
	path[0] = "changed"

	if got := f.Group(); got[0] != "a" {
		t.Errorf("group path not copied, got %q", got)
	}
}
