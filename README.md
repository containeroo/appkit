![appkit](docs/content/assets/appkit-wordmark.svg)

A composable Go toolkit for building HTTP applications without imposing an application framework.

## Features

- Reusable CLI flags and environment-based configuration
- Local, OIDC, and trusted proxy authentication
- Session management and authorization middleware
- External identity provisioning and group matching
- Structured logging and observability
- Secret encryption
- HTTP servers with separate application and management listeners
- Embedded single-page application serving

## Installation

```sh
go get github.com/containeroo/appkit
```

## Getting started

- [Documentation](https://containeroo.github.io/appkit/)
- [Quickstart guide](https://containeroo.github.io/appkit/guides/quickstart/)
- [Runnable examples](examples/)
- [Go package reference](https://pkg.go.dev/github.com/containeroo/appkit)

AppKit provides reusable building blocks while leaving application architecture,
persistence, user management, and authorization policies under your control.

## License

Licensed under the [Apache License, Version 2.0](LICENSE).
