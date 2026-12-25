<!-- SPDX-FileCopyrightText: 2026 The midgard contributors.
     SPDX-License-Identifier: MPL-2.0
-->

Access Logging Middleware
=========================

The access logging middleware logs each request with a configurable set of fields.
Without any configuration, only the request path is logged.

Example
-------

The access logging will use the default logger `slog.Default()` and INFO log level.

```go
finalHandler := midgard.StackMiddlewareHandler(
    []midgard.Middleware{
        helper.Must(accesslog.New()),
    },
    http.HandlerFunc(HelloHandler),
)
```

It can also be configured with a custom logger and level.

```go
finalHandler := midgard.StackMiddlewareHandler(
    []midgard.Middleware{
        helper.Must(accesslog.New(
            accesslog.WithLogger(someOtherLogger),
            accesslog.WithLogLevel(slog.LevelDebug),
        )),
    },
    http.HandlerFunc(HelloHandler),
)
```

Standard Fields
---------------

`WithStandardLogs()` adds the commonly used fields:

| Key                   | Content                                                    |
|-----------------------|------------------------------------------------------------|
| `client`              | the client's address (`RemoteAddr`)                        |
| `method`              | the HTTP method                                            |
| `path`                | the URL path, without query                                |
| `correlation_id`      | the `X-Correlation-ID` header                              |
| `user`                | the username of a basic authorization (not verified!)      |
| `headers.traceparent` | the [W3C trace context](https://www.w3.org/TR/trace-context/) |

```go
helper.Must(accesslog.New(accesslog.WithStandardLogs()))
```

Custom Fields
-------------

`WithFields` adds arbitrary fields from the `field` package. Each field decides whether
it is logged, under which key and group it appears and how its value is formatted:

```go
helper.Must(accesslog.New(
    accesslog.WithFields(
        field.Client(),
        field.Path(),
        field.Header("X-Real-IP"),
        field.Header("X-Forwarded-For",
            field.When(cond.TrustSource(netip.MustParsePrefix("10.0.0.0/8"))),
            field.MaxLen(256)),
        field.Header("Authorization",
            field.As("user"),
            field.Format(field.BasicAuthUser),
            field.InGroup()),
    ),
))
```

- Header fields are placed in the group `headers` and named after the lower case header
  name with dashes replaced by underscores, e.g. `headers.x_forwarded_for`.
- `field.As(key)` renames a field, `field.InGroup(path...)` places it in a (nested) group,
  `field.InGroup()` without arguments on the top level.
- `field.When(condition)` logs the field only if the condition from the `cond` package
  holds, e.g. only if the request comes from a trusted proxy.
- `field.Format(formatter)` converts the raw values, `field.MaxLen(n)` limits the length
  of string values.
- Fields appear in the order they are configured, groups at the position of their first
  field. A field with the same key and group as an earlier one replaces it.

Client IP behind Proxies
------------------------

`field.ClientIP(trusted)` logs the IP address of the actual client under the key `client_ip`.
If the request comes from one of the trusted proxies, the `X-Forwarded-For` chain is walked
from right to left, skipping trusted proxies; the first untrusted address is the client.
Entries left of it are ignored, as the client can set them arbitrarily. If an invalid entry
is found, the last valid address, i.e. the proxy that appended it, is logged.

```go
field.ClientIP([]netip.Prefix{
    netip.MustParsePrefix("10.0.0.0/8"),  // own reverse proxies
})
```

All proxies in front of the application, e.g. also a CDN, have to be in the trusted list,
otherwise the address of the first missing one is logged.

Be careful with headers containing secrets, e.g. `Authorization` or `Cookie`: they are
logged verbatim unless a suitable formatter is configured.
