# BSON Desk

A modern open-source MongoDB desktop client.

## Status

BSON Desk is in the planning and repository initialization stage. The first implementation target is a Wails v2 desktop app with a Go backend and Vue 3 frontend.

## Product Direction

- Daily developer MongoDB client.
- Apache-2.0 open source.
- Cross-platform desktop app for macOS, Windows, and Linux.
- CRUD workflows with cautious deletion.
- Local credential storage through the operating system keychain.
- English and Chinese UI from the start.

## Planned Stack

- Wails v2
- Go
- Official MongoDB Go Driver
- Vue 3
- TypeScript
- Pinia
- Naive UI
- Monaco Editor

## Repository Setup

After GitHub CLI authentication is available:

```bash
gh repo create bson-desk --public --source . --remote origin --description "A modern open-source MongoDB desktop client"
git push -u origin main
```

## License

Apache-2.0
