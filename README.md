<!-- SPDX-FileCopyrightText: 2026 The midgard contributors.
     SPDX-License-Identifier: MPL-2.0
-->

<!-- markdownlint-disable MD013 MD033 MD041 -->
<p align="center">
    <img src="midgard_logo.svg" width="25%" alt="Logo"><br>
    <a href="https://github.com/AlphaOne1/midgard/blob/HEAD/go.mod"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://img.shields.io/github/go-mod/go-version/AlphaOne1/midgard"
             alt="Go Version">
    </a>
    <a href="https://github.com/AlphaOne1/midgard/releases"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://img.shields.io/github/v/release/AlphaOne1/midgard"
             alt="Latest Release">
    </a>
    <a href="https://github.com/AlphaOne1/midgard/actions/workflows/test.yml"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://github.com/AlphaOne1/midgard/actions/workflows/test.yml/badge.svg"
             alt="Test Pipeline Result">
    </a>
    <a href="https://github.com/AlphaOne1/midgard/actions/workflows/github-code-scanning/codeql"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://github.com/AlphaOne1/midgard/actions/workflows/github-code-scanning/codeql/badge.svg"
             alt="CodeQL Pipeline Result">
    </a>
    <a href="https://github.com/AlphaOne1/midgard/actions/workflows/security.yml"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://github.com/AlphaOne1/midgard/actions/workflows/security.yml/badge.svg"
             alt="Security Pipeline Result">
    </a>
    <!-- RepositoryID from https://api.github.com/repos/AlphaOne1/midgard, field id -->
    <a href="https://github.com/AlphaOne1/midgard/actions/workflows/scorecard.yml"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://img.shields.io/endpoint?url=https://gist.githubusercontent.com/AlphaOne1/0f47fabbef81ed7bcc00e34da9d5d78a/raw/goreca-796431679-classic-badge.json"
             alt="Go Report (goreca, level classic)">
    </a>
    <a href="https://app.codecov.io/gh/AlphaOne1/midgard"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://codecov.io/gh/AlphaOne1/midgard/graph/badge.svg"
             alt="Code Coverage">
    </a>
    <a href="https://coderabbit.ai"
       rel="external noopener noreferrer"
       target="_blank">
       <img src="https://img.shields.io/coderabbit/prs/github/AlphaOne1/midgard"
            alt="CodeRabbit Reviews">
    </a>
    <a href="https://www.bestpractices.dev/projects/9251"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://www.bestpractices.dev/projects/9251/badge"
             alt="OpenSSF Best Practises">
    </a>
    <a href="https://scorecard.dev/viewer/?uri=github.com/AlphaOne1/midgard"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://api.scorecard.dev/projects/github.com/AlphaOne1/midgard/badge"
             alt="OpenSSF Scorecard">
    </a>
    <a href="https://api.reuse.software/info/github.com/AlphaOne1/midgard"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://api.reuse.software/badge/github.com/AlphaOne1/midgard"
            alt="REUSE compliance">
    </a>
    <a href="https://slsa.dev"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://slsa.dev/images/gh-badge-level3.svg"
             alt="SLSA Level 3">
    </a>
    <a href="https://app.fossa.com/projects/git%2Bgithub.com%2FAlphaOne1%2Fmidgard?ref=badge_shield&issueType=license"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://app.fossa.com/api/projects/git%2Bgithub.com%2FAlphaOne1%2Fmidgard.svg?type=shield&issueType=license"
            alt="FOSSA License Status">
    </a>
    <a href="https://app.fossa.com/projects/git%2Bgithub.com%2FAlphaOne1%2Fmidgard?ref=badge_shield&issueType=security"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://app.fossa.com/api/projects/git%2Bgithub.com%2FAlphaOne1%2Fmidgard.svg?type=shield&issueType=security"
             alt="FOSSA Security Status">
    </a>
    <a href="https://pkg.go.dev/github.com/AlphaOne1/midgard"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://pkg.go.dev/badge/github.com/AlphaOne1/midgard.svg"
             alt="Go Reference">
    </a>
</p>
<!-- markdownlint-enable MD013 MD033 MD041 -->

midgard
=======

*midgard* is a collection of Golang http middlewares and helper functionality
to use them more elegantly.


Installation
------------

To install *midgard*, you can use the following command:

```bash
$ go get github.com/AlphaOne1/midgard
```

Builds are secured with SLSA Level 3 provenance via slsa-framework/slsa-github-generator.
The downloaded source archive together with the provenance file `multiple.intoto.jsonl`
can be verified using the [slsa-verifier](https://github.com/slsa-framework/slsa-verifier/)
(replace the `<VERSION>` with the one you actually downloaded):

```bash
$ slsa-verifier verify-artifact midgard-src-v<VERSION>.tar.gz \
    --provenance-path multiple.intoto.jsonl                   \
    --source-uri github.com/AlphaOne1/midgard                 \
    --source-tag v<VERSION>
```


Usage
-----

*midgard* defines a type `Middleware` that is just a convenience to not always
having to write the full definition of what is commonly known as http middleware.

```go
type Middleware func(http.Handler) http.Handler
```

To ease the pain of stacking different middlewares, *midgard* offers two functions
to facilitate it. `StackMiddlewareHandler` stacks the given slice of middlewares
on top of each other and finally calls the given handler. It generates a new handler
that has all the given middlewares prepended:

```go
finalHandler := midgard.StackMiddlewareHandler(
    []midgard.Middleware{
        helper.Must(correlation.New()),
        helper.Must(accesslog.New(
            accesslog.WithStandardLogs(),
            accesslog.WithLogLevel(slog.LevelDebug))),
        helper.Must(cors.New(
            cors.WithMethods([]string{http.MethodGet}),
            cors.WithOrigins([]string{"*"}))),
        helper.Must(methodfilter.New(
            methodfilter.WithMethods([]string{http.MethodGet}))),
        },
    http.HandlerFunc(HelloHandler),
)
```

`StackMiddleware` does basically the same, but without having given a handler.
It generates a new middleware:

```go
newMiddleware:= midgard.StackMiddleware(
    []midgard.Middleware{
        helper.Must(correlation.New()),
        helper.Must(accesslog.New(
            accesslog.WithStandardLogs(),
            accesslog.WithLogLevel(slog.LevelDebug))),
        helper.Must(cors.New(
            cors.WithMethods([]string{http.MethodGet}),
            cors.WithOrigins([]string{"*"}))),
        helper.Must(methodfilter.New(
            methodfilter.WithMethods([]string{http.MethodGet}))),
    })
```

The native solution for this would be to nest the calls to the middleware like this:

```go
finalHandler := helper.Must(correlation.New())(
                    helper.Must(accesslog.New(
                        accesslog.WithStandardLogs(),
                        accesslog.WithLogLevel(slog.LevelDebug)))(
                        helper.Must(cors.New(
                            cors.WithMethods([]string{http.MethodGet}),
                            cors.WithOrigins([]string{"*"})))(
                            helper.Must(methodfilter.New(
                                methodfilter.WithMethods([]string{http.MethodGet}))))))
```

As you see, depending on the number of middlewares, that can be quite confusing.
Further one cannot *easily* dynamically add or remove middlewares.
