// SPDX-FileCopyrightText: 2026 The midgard contributors.
// SPDX-License-Identifier: MPL-2.0

package cond_test

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"github.com/AlphaOne1/midgard/handler/accesslog/cond"
)

// boolCond is a condition with fixed results for IsTrue and Validate.
type boolCond struct {
	isTrue bool
	valid  bool
}

func (c boolCond) IsTrue(*http.Request) bool { return c.isTrue }
func (c boolCond) Validate() bool            { return c.valid }

func newRequest(t *testing.T, remoteAddr string) *http.Request {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	req.RemoteAddr = remoteAddr

	return req
}

func TestIsTrue(t *testing.T) {
	t.Parallel()

	condTrue := boolCond{isTrue: true, valid: true}
	condFalse := boolCond{isTrue: false, valid: true}

	debugLogger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, &slog.HandlerOptions{Level: slog.LevelDebug}))
	infoLogger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, &slog.HandlerOptions{Level: slog.LevelInfo}))

	trusted := cond.TrustSource(
		netip.MustParsePrefix("10.0.0.0/8"),
		netip.MustParsePrefix("2001:db8::/32"),
	)

	tests := []struct {
		name       string
		cond       cond.Condition
		remoteAddr string
		want       bool
	}{
		{name: "and all true", cond: cond.And(condTrue, condTrue), want: true},
		{name: "and one false", cond: cond.And(condTrue, condFalse), want: false},
		{name: "or one true", cond: cond.Or(condFalse, condTrue), want: true},
		{name: "or all false", cond: cond.Or(condFalse, condFalse), want: false},
		{name: "not true", cond: cond.Not(condTrue), want: false},
		{name: "not false", cond: cond.Not(condFalse), want: true},
		{name: "always", cond: cond.Always(), want: true},
		{name: "loglevel enabled", cond: cond.LogLevel(debugLogger, slog.LevelDebug), want: true},
		{name: "loglevel disabled", cond: cond.LogLevel(infoLogger, slog.LevelDebug), want: false},
		{name: "trust ipv4 with port", cond: trusted, remoteAddr: "10.1.2.3:4711", want: true},
		{name: "trust ipv4 without port", cond: trusted, remoteAddr: "10.1.2.3", want: true},
		{name: "trust mapped ipv6", cond: trusted, remoteAddr: "[::ffff:10.1.2.3]:4711", want: true},
		{name: "trust ipv6 with port", cond: trusted, remoteAddr: "[2001:db8::1]:4711", want: true},
		{name: "trust ipv6 without port", cond: trusted, remoteAddr: "2001:db8::1", want: true},
		{name: "untrusted ipv4", cond: trusted, remoteAddr: "192.0.2.1:4711", want: false},
		{name: "untrusted ipv6", cond: trusted, remoteAddr: "[2001:db9::1]:4711", want: false},
		{name: "unparsable remote", cond: trusted, remoteAddr: "not-an-address", want: false},
		{name: "empty remote", cond: trusted, remoteAddr: "", want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got := test.cond.IsTrue(newRequest(t, test.remoteAddr)); got != test.want {
				t.Errorf("IsTrue() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	t.Parallel()

	condTrue := boolCond{isTrue: true, valid: true}
	condFalse := boolCond{isTrue: false, valid: true}
	condInvalid := boolCond{isTrue: true, valid: false}

	logger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))

	tests := []struct {
		name string
		cond cond.Condition
		want bool
	}{
		{name: "and valid", cond: cond.And(condTrue, condFalse), want: true},
		{name: "and empty", cond: cond.And(), want: false},
		{name: "and nil child", cond: cond.And(condTrue, nil), want: false},
		{name: "and invalid child", cond: cond.And(condTrue, condInvalid), want: false},
		{name: "and nil receiver", cond: (*cond.AndCond)(nil), want: false},
		{name: "or valid", cond: cond.Or(condTrue, condFalse), want: true},
		{name: "or empty", cond: cond.Or(), want: false},
		{name: "or nil child", cond: cond.Or(condTrue, nil), want: false},
		{name: "or invalid child", cond: cond.Or(condTrue, condInvalid), want: false},
		{name: "or nil receiver", cond: (*cond.OrCond)(nil), want: false},
		{name: "not valid", cond: cond.Not(condTrue), want: true},
		{name: "not nil child", cond: cond.Not(nil), want: false},
		{name: "not invalid child", cond: cond.Not(condInvalid), want: false},
		{name: "not nil receiver", cond: (*cond.NotCond)(nil), want: false},
		{name: "always", cond: cond.Always(), want: true},
		{name: "loglevel valid", cond: cond.LogLevel(logger, slog.LevelDebug), want: true},
		{name: "loglevel nil logger", cond: cond.LogLevel(nil, slog.LevelDebug), want: false},
		{name: "loglevel nil receiver", cond: (*cond.LogLevelCond)(nil), want: false},
		{name: "trust valid", cond: cond.TrustSource(netip.MustParsePrefix("10.0.0.0/8")), want: true},
		{name: "trust empty", cond: cond.TrustSource(), want: false},
		{
			name: "trust invalid prefix",
			cond: cond.TrustSource(netip.MustParsePrefix("10.0.0.0/8"), netip.Prefix{}),
			want: false,
		},
		{name: "trust nil receiver", cond: (*cond.TrustSourceCond)(nil), want: false},
		{name: "nested valid", cond: cond.And(cond.Not(cond.Always()), cond.Or(cond.Always())), want: true},
		{name: "nested invalid", cond: cond.And(cond.Not(cond.Always()), cond.Or(cond.Not(nil))), want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got := test.cond.Validate(); got != test.want {
				t.Errorf("Validate() = %v, want %v", got, test.want)
			}
		})
	}
}
