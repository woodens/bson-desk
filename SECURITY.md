# Security Policy

## Supported Versions

BSON Desk has not shipped a stable release yet. Only the latest commit on `main`
receives security fixes.

| Version | Supported |
| --- | --- |
| `main` (unreleased) | ✅ |
| Any pre-release build | ❌ |

## Reporting a Vulnerability

**Please do not report security vulnerabilities through public GitHub issues.**

Report privately through GitHub Security Advisories:

👉 https://github.com/woodens/bson-desk/security/advisories/new

Please include:

- The type of issue (credential exposure, command injection, unsafe destructive
  operation, dependency vulnerability, etc.)
- Affected files, commit, and platform
- Steps to reproduce, and a proof of concept if you have one
- The impact, and how an attacker might exploit it

**What to expect**

- Acknowledgement within 5 business days
- A status update, with an assessment and a fix plan, within 15 business days
- Public disclosure coordinated with you once a fix is available; we will credit you
  unless you prefer to remain anonymous

## Security Expectations for the Codebase

These invariants apply to all code in this repository:

- Passwords and private key passphrases must be stored in the OS keychain, never in
  plaintext config files.
- Logs, screenshots, and error messages must redact credentials.
- Destructive actions must show the target connection, database, collection, and filter
  before execution.
- Delete-many operations must require an explicit preview and a confirmation token.

## Scope

In scope: the BSON Desk application, its build and packaging assets, and its direct
dependencies as configured here.

Out of scope: vulnerabilities in MongoDB server itself, and issues that require an
attacker to already have full control of the user's machine.
