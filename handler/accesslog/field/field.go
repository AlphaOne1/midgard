// SPDX-FileCopyrightText: 2026 The midgard contributors.
// SPDX-License-Identifier: MPL-2.0

// Package field provides the fields that make up an access log entry. Each field
// decides whether it is logged, under which key and group it appears and how its
// value is formatted.
package field

import (
	"log/slog"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/AlphaOne1/midgard/handler/accesslog/cond"
	"github.com/AlphaOne1/midgard/handler/basicauth"
	"github.com/AlphaOne1/midgard/helper"
)

// truncationMarker is appended to values shortened because of MaxLen.
const truncationMarker = "…"

// HeaderGroup is the group header fields are placed in, if not configured otherwise.
const HeaderGroup = "headers"

// Field describes one attribute of an access log entry.
type Field interface {
	// Key returns the key the field is logged with.
	Key() string
	// Group returns the path of groups the field is placed in. An empty path means the top level.
	Group() []string
	// Value returns the value to log for the given request. If the second return value
	// is false, the field is omitted from the log entry.
	Value(r *http.Request) (slog.Value, bool)
	// Validate reports whether the field is correctly configured.
	Validate() bool
}

// Formatter converts the raw values of a field into the value to log. If the second
// return value is false, the field is omitted from the log entry.
type Formatter func(values []string) (slog.Value, bool)

// Option configures a field.
type Option func(f *Spec)

// Spec is the implementation of Field used by all constructors of this package. Its source
// extracts the raw values from the request, which are then filtered by the condition,
// formatted and truncated.
type Spec struct {
	key       string
	group     []string
	condition cond.Condition
	format    Formatter
	maxLen    int
	source    func(r *http.Request) []string
}

func newSpec(key string, group []string, source func(r *http.Request) []string, options []Option) *Spec {
	field := &Spec{
		key:       key,
		group:     group,
		condition: cond.Always(),
		format:    Join,
		source:    source,
	}

	for _, opt := range options {
		if opt != nil {
			opt(field)
		} else {
			field.source = nil // marks the field invalid
		}
	}

	return field
}

// Key returns the key the field is logged with.
func (f *Spec) Key() string {
	return f.key
}

// Group returns the path of groups the field is placed in.
func (f *Spec) Group() []string {
	return f.group
}

// Value returns the formatted value of the field for the given request.
func (f *Spec) Value(r *http.Request) (slog.Value, bool) {
	if !f.condition.IsTrue(r) {
		return slog.Value{}, false
	}

	values := f.source(r)

	if len(values) == 0 {
		return slog.Value{}, false
	}

	value, ok := f.format(values)

	if !ok {
		return slog.Value{}, false
	}

	if f.maxLen > 0 && value.Kind() == slog.KindString {
		value = slog.StringValue(truncate(value.String(), f.maxLen))
	}

	return value, true
}

// Validate reports whether the field has a key, a valid group path, a valid condition,
// a formatter and a non-negative maximum length.
func (f *Spec) Validate() bool {
	if f == nil || f.key == "" || f.source == nil || f.format == nil || f.maxLen < 0 {
		return false
	}

	if f.condition == nil || !f.condition.Validate() {
		return false
	}

	return !slices.Contains(f.group, "")
}

// truncate shortens value to at most maxLen bytes, cutting only at rune boundaries,
// and appends the truncation marker if value was shortened.
func truncate(value string, maxLen int) string {
	if len(value) <= maxLen {
		return value
	}

	cut := maxLen

	for cut > 0 && !utf8.RuneStart(value[cut]) {
		cut--
	}

	return value[:cut] + truncationMarker
}

// As sets the key the field is logged with.
func As(key string) Option {
	return func(f *Spec) {
		f.key = key
	}
}

// InGroup places the field in the given path of groups. InGroup() without arguments
// places the field on the top level.
func InGroup(path ...string) Option {
	return func(f *Spec) {
		f.group = append([]string(nil), path...)
	}
}

// When logs the field only if the condition is true for the request.
func When(condition cond.Condition) Option {
	return func(f *Spec) {
		f.condition = condition
	}
}

// Format sets the formatter converting the raw values into the logged value.
func Format(format Formatter) Option {
	return func(f *Spec) {
		f.format = format
	}
}

// MaxLen limits string values to at most maxLen bytes. Longer values are cut at a rune
// boundary and marked with "…". A maxLen of 0 means no limit, negative values are invalid.
func MaxLen(maxLen int) Option {
	return func(f *Spec) {
		f.maxLen = maxLen
	}
}

// Join is the default formatter. It joins multiple values with ", ".
func Join(values []string) (slog.Value, bool) {
	return slog.StringValue(strings.Join(values, ", ")), true
}

// BasicAuthUser is a formatter extracting the username from a basic authorization header.
// It omits the field if the value is not a valid basic authorization. Note that the
// username is not verified, it is what the client claims to be.
func BasicAuthUser(values []string) (slog.Value, bool) {
	username, _, found, _ := basicauth.ExtractUserPass(values[0])

	if !found {
		return slog.Value{}, false
	}

	return slog.StringValue(username), true
}

// Client logs the client's address as found in the request's RemoteAddr under the key "client".
func Client(options ...Option) *Spec {
	return newSpec("client", nil, func(r *http.Request) []string {
		return []string{r.RemoteAddr}
	}, options)
}

// Method logs the request's HTTP method under the key "method".
func Method(options ...Option) *Spec {
	return newSpec("method", nil, func(r *http.Request) []string {
		return []string{r.Method}
	}, options)
}

// Path logs the request's URL path under the key "path". The query is deliberately not
// logged, as it often contains sensitive information like tokens.
func Path(options ...Option) *Spec {
	return newSpec("path", nil, func(r *http.Request) []string {
		if r.URL == nil {
			return nil
		}

		return []string{r.URL.Path}
	}, options)
}

// Header logs the named request header. By default, it is placed in the group "headers"
// and its key is the lower case header name with dashes replaced by underscores, e.g.
// "X-Forwarded-For" is logged as "headers.x_forwarded_for". Multiple values are joined
// with ", ". The field is omitted if the header is not present.
//
// Be careful with headers containing secrets, e.g. Authorization or Cookie: they are
// logged verbatim unless a suitable formatter, e.g. BasicAuthUser, is configured.
func Header(name string, options ...Option) *Spec {
	canonical := http.CanonicalHeaderKey(name)
	key := strings.ReplaceAll(strings.ToLower(canonical), "-", "_")

	return newSpec(key, []string{HeaderGroup}, func(r *http.Request) []string {
		return r.Header.Values(canonical)
	}, options)
}

// ClientIP logs the IP address of the client under the key "client_ip", taking the
// X-Forwarded-For header of the trusted proxies into account, see helper.ClientIP for
// details. In contrast to Client, only the IP address without port is logged. Without
// trusted proxies, it is the IP address of RemoteAddr. Invalid prefixes make the field invalid.
func ClientIP(trusted []netip.Prefix, options ...Option) *Spec {
	trusted = slices.Clone(trusted)

	source := func(r *http.Request) []string {
		addr, ok := helper.ClientIP(r, trusted)

		if !ok {
			return nil
		}

		return []string{addr.String()}
	}

	if slices.ContainsFunc(trusted, func(p netip.Prefix) bool { return !p.IsValid() }) {
		source = nil // marks the field invalid
	}

	return newSpec("client_ip", nil, source, options)
}
