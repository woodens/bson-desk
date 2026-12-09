# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Persistent connection profiles with OS credential-store password protection
- Complete connection lifecycle: create, edit, duplicate, test, connect, disconnect,
  and delete
- Server → database → collection object tree browsing
- Filter, sort, projection, skip, matching totals, and bounded pagination
- Projected document grid with a complete-document Tree / JSON inspector
- BSON-safe single-document insert, duplicate, replacement update, and confirmed delete
- Read-only index metadata and the latest 50 successful queries
- Responsive document workbench with a collapsible desktop inspector and narrow-window
  drawer
- Collection tabs, resizable columns, command palette, light/dark themes, and four UI languages
- Extended JSON and JSON Lines file transfer, with an import preview, conflict strategies,
  progress and cancellation, and atomic export

### Fixed

- Pin document confirmation and editor actions to the original collection and identity
- Disconnect outdated clients when a profile's endpoint or credentials change
- Recover from damaged query history independently of saved connections

### Project
- Open-source project governance: README (English and 简体中文), Apache-2.0 license
  with NOTICE, Contributor Covenant code of conduct, contributing guide, and security
  policy

### Known Limitations

- MongoDB database tools, scripts, aggregation, index mutation, SSH,
  advanced TLS, and bulk document mutation are not implemented

[Unreleased]: https://github.com/woodens/bson-desk/commits/main
