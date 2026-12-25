// SPDX-FileCopyrightText: 2026 The midgard contributors.
// SPDX-License-Identifier: MPL-2.0

package helper_test

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"github.com/AlphaOne1/midgard/helper"
)

func TestParseAddr(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input  string
		want   string
		wantOK bool
	}{
		{input: "192.0.2.1", want: "192.0.2.1", wantOK: true},
		{input: "192.0.2.1:4711", want: "192.0.2.1", wantOK: true},
		{input: " 192.0.2.1 ", want: "192.0.2.1", wantOK: true},
		{input: "2001:db8::1", want: "2001:db8::1", wantOK: true},
		{input: "[2001:db8::1]", want: "2001:db8::1", wantOK: true},
		{input: "[2001:db8::1]:4711", want: "2001:db8::1", wantOK: true},
		{input: "::ffff:192.0.2.1", want: "192.0.2.1", wantOK: true},
		{input: "[::ffff:192.0.2.1]:4711", want: "192.0.2.1", wantOK: true},
		{input: "[2001:db8::1", wantOK: false},
		{input: "unknown", wantOK: false},
		{input: "", wantOK: false},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()

			got, ok := helper.ParseAddr(test.input)

			if ok != test.wantOK {
				t.Fatalf("ParseAddr(%q) ok = %v, want %v", test.input, ok, test.wantOK)
			}

			if ok && got.String() != test.want {
				t.Errorf("ParseAddr(%q) = %v, want %v", test.input, got, test.want)
			}
		})
	}
}

func TestContainsAddr(t *testing.T) {
	t.Parallel()

	prefixes := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("2001:db8::/32")}

	if !helper.ContainsAddr(prefixes, netip.MustParseAddr("2001:db8::1")) {
		t.Errorf("expected address to be contained")
	}

	if helper.ContainsAddr(prefixes, netip.MustParseAddr("192.0.2.1")) {
		t.Errorf("expected address not to be contained")
	}

	if helper.ContainsAddr(nil, netip.MustParseAddr("10.0.0.1")) {
		t.Errorf("expected address not to be contained in empty prefix list")
	}
}

func TestClientIP(t *testing.T) {
	t.Parallel()

	trusted := []netip.Prefix{
		netip.MustParsePrefix("10.0.0.0/8"),
		netip.MustParsePrefix("2001:db8::/32"),
	}

	tests := []struct {
		name       string
		remoteAddr string
		xff        []string
		trusted    []netip.Prefix
		want       string
		wantOK     bool
	}{
		{
			name:       "untrusted peer ignores header",
			remoteAddr: "192.0.2.1:4711",
			xff:        []string{"198.51.100.1"},
			trusted:    trusted,
			want:       "192.0.2.1",
			wantOK:     true,
		},
		{
			name:       "no trusted proxies",
			remoteAddr: "10.0.0.5:4711",
			xff:        []string{"198.51.100.1"},
			want:       "10.0.0.5",
			wantOK:     true,
		},
		{
			name:       "trusted peer without header",
			remoteAddr: "10.0.0.5:4711",
			trusted:    trusted,
			want:       "10.0.0.5",
			wantOK:     true,
		},
		{
			name:       "trusted peer, client appended",
			remoteAddr: "10.0.0.5:4711",
			xff:        []string{"203.0.113.7"},
			trusted:    trusted,
			want:       "203.0.113.7",
			wantOK:     true,
		},
		{
			name:       "spoofed entries left of client ignored",
			remoteAddr: "10.0.0.5:4711",
			xff:        []string{"6.6.6.6, 203.0.113.7"},
			trusted:    trusted,
			want:       "203.0.113.7",
			wantOK:     true,
		},
		{
			name:       "multiple trusted proxies",
			remoteAddr: "10.0.0.5:4711",
			xff:        []string{"6.6.6.6, 203.0.113.7, 10.0.0.9, [2001:db8::2]:80"},
			trusted:    trusted,
			want:       "203.0.113.7",
			wantOK:     true,
		},
		{
			name:       "multiple header lines",
			remoteAddr: "10.0.0.5:4711",
			xff:        []string{"6.6.6.6, 203.0.113.7", "10.0.0.9"},
			trusted:    trusted,
			want:       "203.0.113.7",
			wantOK:     true,
		},
		{
			name:       "all trusted returns leftmost",
			remoteAddr: "10.0.0.5:4711",
			xff:        []string{"10.0.0.7, 10.0.0.9"},
			trusted:    trusted,
			want:       "10.0.0.7",
			wantOK:     true,
		},
		{
			name:       "invalid entry stops at last valid",
			remoteAddr: "10.0.0.5:4711",
			xff:        []string{"203.0.113.7, unknown, 10.0.0.9"},
			trusted:    trusted,
			want:       "10.0.0.9",
			wantOK:     true,
		},
		{
			name:       "empty entry stops at last valid",
			remoteAddr: "10.0.0.5:4711",
			xff:        []string{"203.0.113.7,,10.0.0.9"},
			trusted:    trusted,
			want:       "10.0.0.9",
			wantOK:     true,
		},
		{
			name:       "invalid rightmost entry returns peer",
			remoteAddr: "10.0.0.5:4711",
			xff:        []string{"203.0.113.7, unknown"},
			trusted:    trusted,
			want:       "10.0.0.5",
			wantOK:     true,
		},
		{
			name:       "mapped ipv6 peer",
			remoteAddr: "[::ffff:10.0.0.5]:4711",
			xff:        []string{"203.0.113.7"},
			trusted:    trusted,
			want:       "203.0.113.7",
			wantOK:     true,
		},
		{
			name:       "unparsable remote address",
			remoteAddr: "somewhere",
			xff:        []string{"203.0.113.7"},
			trusted:    trusted,
			wantOK:     false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			req.RemoteAddr = test.remoteAddr

			for _, line := range test.xff {
				req.Header.Add("X-Forwarded-For", line)
			}

			got, ok := helper.ClientIP(req, test.trusted)

			if ok != test.wantOK {
				t.Fatalf("ClientIP() ok = %v, want %v", ok, test.wantOK)
			}

			if ok && got.String() != test.want {
				t.Errorf("ClientIP() = %v, want %v", got, test.want)
			}
		})
	}
}
