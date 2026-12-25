// SPDX-FileCopyrightText: 2026 The midgard contributors.
// SPDX-License-Identifier: MPL-2.0

// Package accesslog provides a middleware that logs every request.
package accesslog

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/AlphaOne1/midgard/defs"
	"github.com/AlphaOne1/midgard/handler/accesslog/field"
	"github.com/AlphaOne1/midgard/helper"
)

// ErrNilOption is returned when an option is nil.
var ErrNilOption = errors.New("option cannot be nil")

// ErrInvalidField is returned when a field is nil or invalid.
var ErrInvalidField = errors.New("field invalid")

// ErrFieldConflict is returned when a field's key collides with a group of the same name.
var ErrFieldConflict = errors.New("field conflicts with group of same name")

// node is an element of the log entry structure. It is either a field (leaf) or a group
// containing further nodes.
type node struct {
	name     string
	field    field.Field
	children []*node
}

// child returns the direct child with the given name or nil if there is none.
func (n *node) child(name string) *node {
	for _, c := range n.children {
		if c.name == name {
			return c
		}
	}

	return nil
}

// attrs collects the attributes of all children for the given request. Groups without
// any attributes are omitted.
func (n *node) attrs(r *http.Request) []slog.Attr {
	if n == nil {
		return nil
	}

	result := make([]slog.Attr, 0, len(n.children))

	for _, c := range n.children {
		if c.field != nil {
			if value, ok := c.field.Value(r); ok {
				result = append(result, slog.Attr{Key: c.name, Value: value})
			}

			continue
		}

		if sub := c.attrs(r); len(sub) > 0 {
			result = append(result, slog.Attr{Key: c.name, Value: slog.GroupValue(sub...)})
		}
	}

	return result
}

// buildTree arranges the fields in their groups. A group is placed where its first field
// was configured. A field with the same key and group as an earlier one replaces it.
func buildTree(fields []field.Field) (*node, error) {
	root := &node{}

	for _, fld := range fields {
		parent := root

		for _, groupName := range fld.Group() {
			group := parent.child(groupName)

			if group == nil {
				group = &node{name: groupName}
				parent.children = append(parent.children, group)
			} else if group.field != nil {
				return nil, ErrFieldConflict
			}

			parent = group
		}

		existing := parent.child(fld.Key())

		switch {
		case existing == nil:
			parent.children = append(parent.children, &node{name: fld.Key(), field: fld})
		case existing.field == nil:
			return nil, ErrFieldConflict
		default:
			existing.field = fld
		}
	}

	return root, nil
}

// Handler holds the information necessary for the log.
type Handler struct {
	defs.MWBase

	fields []field.Field
	tree   *node
}

// GetMWBase returns the MWBase instance of the handler.
func (h *Handler) GetMWBase() *defs.MWBase {
	if h == nil {
		return nil
	}

	return &h.MWBase
}

// ServeHTTP implements the access logging middleware. It logs every request with the
// configured fields.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !helper.IntroCheck(h, w, r) {
		return
	}

	h.Log().LogAttrs(r.Context(), h.LogLevel(), "access", h.tree.attrs(r)...)

	h.Next().ServeHTTP(w, r)
}

// WithLogger configures the logger to use.
func WithLogger(log *slog.Logger) func(h *Handler) error {
	return defs.WithLogger[*Handler](log)
}

// WithLogLevel configures the log level to use with the logger.
func WithLogLevel(level slog.Level) func(h *Handler) error {
	return defs.WithLogLevel[*Handler](level)
}

// WithFields adds fields to the log entry. The fields appear in the order they are
// configured, groups at the position of their first field. A field with the same key
// and group as an earlier configured one replaces it. If no fields are configured at
// all, only the path is logged.
func WithFields(fields ...field.Field) func(h *Handler) error {
	return func(handler *Handler) error {
		if handler == nil {
			return defs.ErrNilHandler
		}

		for _, f := range fields {
			if f == nil || !f.Validate() {
				return ErrInvalidField
			}
		}

		handler.fields = append(handler.fields, fields...)

		return nil
	}
}

// WithStandardLogs adds the commonly used fields to the log entry:
//
//   - client: the client's address
//   - method: the HTTP method
//   - path: the URL path
//   - correlation_id: the X-Correlation-ID header
//   - user: the (unverified) username of a basic authorization
//   - headers.traceparent: the W3C trace context
func WithStandardLogs() func(h *Handler) error {
	return WithFields(
		field.Client(),
		field.Method(),
		field.Path(),
		field.Header("X-Correlation-ID", field.As("correlation_id"), field.InGroup()),
		field.Header("Authorization", field.As("user"), field.Format(field.BasicAuthUser), field.InGroup()),
		field.Header("traceparent"),
	)
}

// New generates a new access logging middleware.
func New(options ...func(*Handler) error) (defs.Middleware, error) {
	handler := new(Handler)

	for _, opt := range options {
		if opt == nil {
			return nil, ErrNilOption
		}

		if err := opt(handler); err != nil {
			return nil, err
		}
	}

	if len(handler.fields) == 0 {
		handler.fields = []field.Field{field.Path()}
	}

	tree, err := buildTree(handler.fields)

	if err != nil {
		return nil, err
	}

	handler.tree = tree

	return func(next http.Handler) http.Handler {
		if err := handler.SetNext(next); err != nil {
			return nil
		}

		return handler
	}, nil
}
