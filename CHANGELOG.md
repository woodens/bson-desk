# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Wails v2 desktop shell with a Navicat-inspired MongoDB workbench layout
- Connection management: save, connect, disconnect, and ping MongoDB connections
- Server → database → collection object tree browsing
- Document listing with paging, and Grid / Tree / JSON views
- Single-document editing and update
- Open-source project governance: README (English and 简体中文), Apache-2.0 license
  with NOTICE, Contributor Covenant code of conduct, contributing guide, and security
  policy

### Known Limitations

- Credentials are held in memory only; OS keychain storage is not implemented
- Insert, delete, and bulk operations are not implemented
- The UI is English-only

[Unreleased]: https://github.com/woodens/bson-desk/commits/main
