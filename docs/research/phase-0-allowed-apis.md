# Phase 0 Allowed APIs

This file records the documentation that must be checked before implementation.

## Sources To Read

- Wails: https://wails.io/docs/introduction/
- Wails CLI: https://wails.io/docs/reference/cli/
- MongoDB Go Driver: https://www.mongodb.com/docs/drivers/go/current/
- MongoDB Go Driver CRUD: https://www.mongodb.com/docs/drivers/go/current/fundamentals/crud/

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
