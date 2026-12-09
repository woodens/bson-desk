# BSON Desk Frontend

Vue 3 and TypeScript frontend for the BSON Desk Wails desktop application.

## Development

From the repository root:

```bash
npm --prefix frontend install
npm --prefix frontend run test:unit
npm --prefix frontend run build
```

`npm --prefix frontend run dev` also starts a browser preview with session-scoped
sample connections, documents, index metadata, and query history. Production builds
use the generated Wails bindings and the Go backend.

The current interface includes the resource explorer, advanced query controls,
document grid and inspector, guarded single-document CRUD, index metadata, and query
history. Deferred product features are listed in the repository README.
