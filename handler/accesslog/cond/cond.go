// SPDX-FileCopyrightText: 2026 The midgard contributors.
// SPDX-License-Identifier: MPL-2.0

// Package cond provides composable conditions evaluated against an HTTP request,
// e.g. to decide whether a header should be included in the access log.
package cond

import (
	"log/slog"
	"net/http"
	"net/netip"

	"github.com/AlphaOne1/midgard/helper"
)

// Condition evaluates a request to decide whether an action, e.g. logging a header, should take place.
type Condition interface {
	// IsTrue reports whether the condition holds for the given request.
	IsTrue(r *http.Request) bool
	// Validate reports whether the condition is correctly configured.
	Validate() bool
}

// valid reports whether c is non-nil and valid.
func valid(c Condition) bool {
	return c != nil && c.Validate()
}

// AndCond evaluates to true only when all contained conditions are true.
type AndCond struct {
	conditions []Condition
}

// And returns a condition that is true only when all provided conditions are true.
// An And without conditions is invalid.
func And(conditions ...Condition) *AndCond {
	return &AndCond{conditions: conditions}
}

// IsTrue reports whether all contained conditions are true for the request.
func (c *AndCond) IsTrue(r *http.Request) bool {
	for _, cond := range c.conditions {
		if !cond.IsTrue(r) {
			return false
		}
	}

	return true
}

// Validate reports whether there is at least one contained condition and all of them are valid.
func (c *AndCond) Validate() bool {
	if c == nil || len(c.conditions) == 0 {
		return false
	}

	for _, cond := range c.conditions {
		if !valid(cond) {
			return false
		}
	}

	return true
}

// OrCond evaluates to true when any of the contained conditions is true.
type OrCond struct {
	conditions []Condition
}

// Or returns a condition that is true when any of the provided conditions is true.
// An Or without conditions is invalid.
func Or(conditions ...Condition) *OrCond {
	return &OrCond{conditions: conditions}
}

// IsTrue reports whether any contained condition is true for the request.
func (c *OrCond) IsTrue(r *http.Request) bool {
	for _, cond := range c.conditions {
		if cond.IsTrue(r) {
			return true
		}
	}

	return false
}

// Validate reports whether there is at least one contained condition and all of them are valid.
func (c *OrCond) Validate() bool {
	if c == nil || len(c.conditions) == 0 {
		return false
	}

	for _, cond := range c.conditions {
		if !valid(cond) {
			return false
		}
	}

	return true
}

// NotCond negates another condition.
type NotCond struct {
	condition Condition
}

// Not returns a condition that negates the result of cond.
func Not(cond Condition) *NotCond {
	return &NotCond{condition: cond}
}

// IsTrue reports whether the wrapped condition is false for the request.
func (c *NotCond) IsTrue(r *http.Request) bool {
	return !c.condition.IsTrue(r)
}

// Validate reports whether the wrapped condition is valid.
func (c *NotCond) Validate() bool {
	return c != nil && valid(c.condition)
}

// AlwaysCond is a condition that always evaluates to true.
type AlwaysCond struct{}

// Always returns a condition that always evaluates to true.
func Always() *AlwaysCond {
	return &AlwaysCond{}
}

// IsTrue always returns true.
func (*AlwaysCond) IsTrue(*http.Request) bool {
	return true
}

// Validate always returns true.
func (*AlwaysCond) Validate() bool {
	return true
}

// LogLevelCond checks whether a logger is enabled for a configured log level.
type LogLevelCond struct {
	logger *slog.Logger
	level  slog.Level
}

// LogLevel returns a condition that is true when logger is enabled for level.
// A LogLevel condition without logger is invalid.
func LogLevel(logger *slog.Logger, level slog.Level) *LogLevelCond {
	return &LogLevelCond{
		logger: logger,
		level:  level,
	}
}

// IsTrue reports whether the logger is enabled for the configured level using the request context.
func (c *LogLevelCond) IsTrue(r *http.Request) bool {
	return c.logger.Enabled(r.Context(), c.level)
}

// Validate reports whether a logger is configured.
func (c *LogLevelCond) Validate() bool {
	return c != nil && c.logger != nil
}

// TrustSourceCond reports whether a request's remote address is from a trusted source.
type TrustSourceCond struct {
	trustSource []netip.Prefix
}

// TrustSource returns a condition that is true for requests originating from the given network prefixes.
// A TrustSource condition without prefixes or with an invalid prefix is invalid.
func TrustSource(trustSource ...netip.Prefix) *TrustSourceCond {
	return &TrustSourceCond{trustSource: trustSource}
}

// IsTrue reports whether r's remote address is within a trusted source prefix.
// It returns false when RemoteAddr cannot be parsed.
func (c *TrustSourceCond) IsTrue(r *http.Request) bool {
	addr, ok := helper.RemoteAddr(r)

	return ok && helper.ContainsAddr(c.trustSource, addr)
}

// Validate reports whether the condition has at least one trusted source prefix and all prefixes are valid.
func (c *TrustSourceCond) Validate() bool {
	if c == nil || len(c.trustSource) == 0 {
		return false
	}

	for _, p := range c.trustSource {
		if !p.IsValid() {
			return false
		}
	}

	return true
}
