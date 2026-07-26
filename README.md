<div align="center">

<img src="frontend/src/assets/brand-mark.svg" alt="BSON Desk" width="88" height="88" />

# BSON Desk

**A modern, open-source MongoDB desktop client.**

[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Vue](https://img.shields.io/badge/Vue-3-42b883?logo=vue.js&logoColor=white)](https://vuejs.org)
[![Wails](https://img.shields.io/badge/Wails-v2-d32a2a)](https://wails.io)
[![Status](https://img.shields.io/badge/status-alpha-orange.svg)](#project-status)

English · [简体中文](README.zh-CN.md)

</div>

---

## Overview

BSON Desk is a cross-platform desktop workbench for MongoDB, built for developers who
work with collections every day. It aims for high information density and predictable,
reversible operations rather than a marketing-driven interface.

It is built with [Wails v2](https://wails.io): a Go backend using the official MongoDB
Go Driver, and a Vue 3 + TypeScript frontend, packaged as a single native binary.

## Project Status

> **Alpha.** BSON Desk is under active development and not yet ready for production use.
> There is no tagged release yet; expect breaking changes between commits.

**Working today**

- Create and save MongoDB connections; connect, disconnect, and ping
- Browse the server → database → collection tree
- List and page through documents in a collection
- Grid, Tree, and JSON views for document inspection
- Edit and save an individual document

**Not implemented yet**

- OS keychain credential storage (secrets are currently held in memory only)
- Insert, delete, and bulk operations with confirmation flows
- Index and query builders, saved query history
- Import/export and `mongodump` / `mongorestore` integration
- Chinese UI localization

See the [design spec](docs/superpowers/specs/2026-06-17-bson-desk-navicat-inspired-workbench-design.md)
for the full target architecture.

## Design Principles

- **Read-first, destructive-last.** Any operation that mutates remote data must show its
  target connection, database, collection, and filter before it runs.
- **Credentials never leak.** Passwords and passphrases belong in the OS keychain, never
  in plaintext config, logs, or error messages.
- **Dense over decorative.** The workbench optimizes for how much you can see and act on
  at once.

## Requirements

| Tool | Version |
| --- | --- |
| Go | 1.23 or newer |
| Node.js | 20 or newer |
| Wails CLI | v2.12 or newer |

Install the Wails CLI and verify your toolchain:

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
wails doctor
```

## Getting Started

```bash
git clone https://github.com/woodens/bson-desk.git
cd bson-desk
npm --prefix frontend install
wails dev
```

`wails dev` starts the app with frontend hot reload and rebuilds the Go backend on change.

### Building a Release Binary

```bash
wails build
```

The packaged application is written to `build/bin/`. macOS, Windows, and Linux are
supported targets; see the [Wails platform guide](https://wails.io/docs/guides/crossplatform-build)
for cross-compilation caveats.

## Development

Run the checks that reviewers expect before opening a pull request:

```bash
go test ./...                        # Go unit tests
npm --prefix frontend run test:unit  # frontend shell contract check
npm --prefix frontend run build      # type-check and bundle
git diff --check                     # whitespace errors
```

Integration tests that need a live MongoDB are skipped unless `BSON_DESK_TEST_MONGODB_URI`
is set:

```bash
BSON_DESK_TEST_MONGODB_URI="mongodb://localhost:27017" go test ./...
```

### Repository Layout

```
.
├── app.go               # Wails-bound application API surface
├── main.go              # application entrypoint and window options
├── internal/
│   ├── connection/      # connection manager and MongoDB client lifecycle
│   ├── document/        # document find/update service
│   └── vault/           # credential storage abstraction
├── frontend/            # Vue 3 + TypeScript client
├── build/               # platform packaging assets and icons
└── docs/                # design specs and research notes
```

## Contributing

Contributions are welcome. Please read [CONTRIBUTING.md](CONTRIBUTING.md) for the
workflow and [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) for community expectations.

- Bugs and feature requests: [open an issue](https://github.com/woodens/bson-desk/issues)
- Security vulnerabilities: follow [SECURITY.md](SECURITY.md) — please do not open a
  public issue

## License

Licensed under the [Apache License 2.0](LICENSE). See [NOTICE](NOTICE) for attribution
and third-party components.

BSON Desk is an independent open-source project. It is not affiliated with, endorsed by,
or sponsored by MongoDB, Inc. "MongoDB" is a trademark of MongoDB, Inc.
