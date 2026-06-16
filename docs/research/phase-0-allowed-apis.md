# Phase 0 Allowed APIs

This file records the documentation that must be checked before implementation.

## Sources To Read

- Wails: https://wails.io/docs/introduction/
- Wails CLI: https://wails.io/docs/reference/cli/
- MongoDB Go Driver: https://www.mongodb.com/docs/drivers/go/current/
- MongoDB Go Driver CRUD: https://www.mongodb.com/docs/drivers/go/current/fundamentals/crud/
- Wails installation: https://wails.io/docs/gettingstarted/installation/
- Wails project creation: https://wails.io/docs/gettingstarted/firstproject/

## Local Toolchain Verified

- Go: `go version go1.26.3 darwin/arm64`
- Wails CLI: `v2.12.0`
- Node.js: `v22.22.3`
- npm: `10.9.8`
- Wails template selected: `vue-ts`

The current shell had a stale `GOROOT=/usr/local/go`. Run Go and Wails commands with `unset GOROOT;` until the global shell configuration is cleaned up.

## Allowed Wails Commands

- Create the app from the Vue TypeScript template:

```bash
unset GOROOT
wails init -n bson-desk -d <target-dir> -t vue-ts
```

- Build the app:

```bash
unset GOROOT
wails build
```

- Run diagnostics:

```bash
unset GOROOT
wails doctor
```

## Initial Allowed Direction

- Use Wails v2 for Go-to-frontend bindings and desktop packaging.
- Use the official MongoDB Go Driver for connection, CRUD, aggregation, and index metadata.
- Use Extended JSON at the frontend/backend boundary when BSON cannot be represented safely as plain JSON.
- Use context timeouts around database operations.

## Anti-Patterns

- Do not expose passwords to frontend stores.
- Do not log raw connection strings.
- Do not add drop database or drop collection in v1.
- Do not implement delete-many without a preview-issued confirmation token.
