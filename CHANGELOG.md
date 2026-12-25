<!-- SPDX-FileCopyrightText: 2026 The midgard contributors.
     SPDX-License-Identifier: MPL-2.0
-->

Release 0.4.0
=============

- changed to self-maintained GoReportCard
- dependency updates
- reworked access log middleware. The logged fields are now configurable via
  `accesslog.WithFields` and the new packages `accesslog/field` and `accesslog/cond`,
  including arbitrary request headers, conditions (e.g. trusted proxies), formatting,
  grouping and length limits. **Breaking:** without configuration only the path is logged;
  use `accesslog.WithStandardLogs()` to log client, method, path, correlation ID, user and
  traceparent. The key `target` was renamed to `path`.
- added `field.ClientIP` to log the client's IP address behind trusted proxies, based on
  the new `helper.ClientIP`, which evaluates the `X-Forwarded-For` chain

Release 0.3.0
=============

- updated the minimum required Go version to 1.27
- dependency updates and used now included uuid package instead of an external one
- harden GitHub Actions against injections via {{...}}
- reworked CORS middleware. The CORS now does _not_ filter requests for allowed
  methods and headers. The methods filtering can be achieved with the methodfilter package.
  Further, the `cors.MinimumAllowHeaders` method is removed, as it is no longer necessary
  to allow for commonly used headers, the enforcing clients/browsers have them integrated.

Release 0.2.1
=============

- dependency updates
- updated copyright year

Release 0.2.0
=============

- introduced golangci-lint and adapted code accordingly
  - removed underscore of all package names
  - renamed package util to helper
  - introduced error variables for common errors
- added race check to tests
- introduced REUSE compliance check
- added release workflow with provenance generation

Release 0.1.2
=============

- update crypto dependency

Release 0.1.1
=============

- fix add_headers to allow for duplicate headers

Release 0.1.0
=============

Initial release

- added access log middleware
- added header adding middleware
- added basic auth middleware
- added correlation ID middleware
- added CORS middleware
- added method filter middleware
- added rate limiting middleware