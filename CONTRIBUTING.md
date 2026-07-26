# Contributing to BSON Desk

Thanks for helping build BSON Desk. This document covers how to get set up, what we
expect from a change, and how to get it merged.

By participating in this project you agree to abide by our
[Code of Conduct](CODE_OF_CONDUCT.md).

## Ways to Contribute

- **Report a bug** — open an [issue](https://github.com/woodens/bson-desk/issues/new/choose)
  using the bug report template. Include your OS, MongoDB server version, and the steps
  to reproduce.
- **Request a feature** — open an issue using the feature request template and describe
  the workflow you are trying to complete, not just the control you want added.
- **Send a pull request** — for anything larger than a small fix, please open an issue
  first so we can agree on the approach before you write code.
- **Report a vulnerability** — do *not* open a public issue. Follow [SECURITY.md](SECURITY.md).

## Development Setup

Requirements: Go 1.23+, Node.js 20+, Wails CLI v2.12+.

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
wails doctor

git clone https://github.com/woodens/bson-desk.git
cd bson-desk
npm --prefix frontend install
wails dev
```

## Development Principles

- Keep changes focused on a single issue or task.
- Prefer small, reviewable pull requests over large ones.
- Add or update tests for every behavior change.
- Never store, log, or print database credentials — see the security rules below.
- Do not add destructive database operations without an explicit preview,
  confirmation flow, and tests covering both.
- Match the surrounding code style; do not reformat unrelated code in the same PR.

## Security Rules for Contributors

These are non-negotiable and reviewers will block a PR that violates them:

1. Secrets (passwords, private key passphrases, connection strings containing
   credentials) must go through `internal/vault`, never into config files, logs, or
   error strings.
2. Errors surfaced to the UI must be redacted of any credential material.
3. Any operation that writes to or deletes from a remote database must show the target
   connection, database, collection, and filter before it executes.
4. Delete-many operations require an explicit preview and a confirmation token.

## Before Opening a Pull Request

Run the full check set and make sure it passes:

```bash
go test ./...                        # Go unit tests
npm --prefix frontend run test:unit  # frontend shell contract check
npm --prefix frontend run build      # type-check and bundle
gofmt -l .                           # must print nothing
git diff --check                     # whitespace errors
```

Integration tests that require a live MongoDB are skipped unless
`BSON_DESK_TEST_MONGODB_URI` is set:

```bash
BSON_DESK_TEST_MONGODB_URI="mongodb://localhost:27017" go test ./...
```

## Commit Messages

Use [Conventional Commits](https://www.conventionalcommits.org/):

```
feat: add document delete preview
fix: reset connection state after ping failure
docs: describe keychain storage plan
test: cover paging edge cases in document service
chore: bump mongo driver to v2.6.1
```

Keep the subject line in the imperative mood and under 72 characters.

## Pull Request Process

1. Branch from `main` using a descriptive name (`feat/document-delete-preview`).
2. Make your change, with tests.
3. Fill in the pull request template — what changed, why, and how you verified it.
4. Ensure all checks pass and the branch has no merge conflicts.
5. A maintainer will review. Address feedback with additional commits rather than a
   force-push, so the review history stays readable.

## License

By contributing to BSON Desk, you agree that your contributions will be licensed under
the [Apache License 2.0](LICENSE).
