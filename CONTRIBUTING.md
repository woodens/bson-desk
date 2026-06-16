# Contributing To BSON Desk

Thanks for helping build BSON Desk.

## Development Principles

- Keep changes focused on the issue or task.
- Prefer small, reviewable pull requests.
- Add or update tests for behavior changes.
- Do not store or log database credentials.
- Do not add destructive database operations without explicit confirmation flows and tests.

## Before Opening A Pull Request

Run the relevant checks:

```bash
go test ./... -v
npm --prefix frontend run build
git diff --check
```

These commands will become stricter as the Wails app is scaffolded.
