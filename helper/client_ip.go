// SPDX-FileCopyrightText: 2026 The midgard contributors.
// SPDX-License-Identifier: MPL-2.0

package helper

import (
	"net/http"
	"net/netip"
	"slices"
	"strings"
)

// ParseAddr parses input as an IP address with or without port, e.g. "192.0.2.1", "192.0.2.1:4711",
// "2001:db8::1", "[2001:db8::1]" or "[2001:db8::1]:4711". Surrounding whitespace is ignored.
// IPv4-mapped IPv6 addresses are converted to plain IPv4 addresses.
func ParseAddr(input string) (netip.Addr, bool) {
	input = strings.TrimSpace(input)

	if addrPort, err := netip.ParseAddrPort(input); err == nil {
		return addrPort.Addr().Unmap(), true
	}

	if inner, found := strings.CutPrefix(input, "["); found {
		input, found = strings.CutSuffix(inner, "]")

		if !found {
			return netip.Addr{}, false
		}
	}

	if addr, err := netip.ParseAddr(input); err == nil {
		return addr.Unmap(), true
	}

	return netip.Addr{}, false
}

// RemoteAddr returns the IP address of the request's RemoteAddr, i.e. the direct peer.
func RemoteAddr(r *http.Request) (netip.Addr, bool) {
	return ParseAddr(r.RemoteAddr)
}

// ContainsAddr reports whether addr is contained in any of the prefixes.
func ContainsAddr(prefixes []netip.Prefix, addr netip.Addr) bool {
	for _, p := range prefixes {
		if p.Contains(addr) {
			return true
		}
	}

	return false
}

// ClientIP determines the IP address of the client that sent the request, taking the
// X-Forwarded-For header of trusted proxies into account.
//
// Starting with the direct peer (RemoteAddr), the chain of addresses is walked from right
// to left as long as the current address belongs to a trusted proxy. The first address not
// belonging to a trusted proxy is the client. If all addresses are trusted, the leftmost one
// is returned. Entries left of the client are ignored, as they can be set arbitrarily by the
// client itself. If an entry cannot be parsed, the walk stops and the last valid address,
// i.e. the trusted proxy that appended the invalid entry, is returned.
//
// The second return value is false, if RemoteAddr cannot be parsed.
func ClientIP(r *http.Request, trusted []netip.Prefix) (netip.Addr, bool) {
	addr, ok := RemoteAddr(r)

	if !ok {
		return netip.Addr{}, false
	}

	if !ContainsAddr(trusted, addr) {
		return addr, true
	}

	var chain []string

	for _, line := range r.Header.Values("X-Forwarded-For") {
		chain = append(chain, strings.Split(line, ",")...)
	}

	for _, entry := range slices.Backward(chain) {
		hop, hopOK := ParseAddr(entry)

		if !hopOK {
			return addr, true
		}

		addr = hop

		if !ContainsAddr(trusted, addr) {
			return addr, true
		}
	}

	return addr, true
}
