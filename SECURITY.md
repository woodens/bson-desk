# Security Policy

## Supported Versions

BSON Desk has not shipped a stable release yet. Security reports are still welcome.

## Reporting A Vulnerability

Open a private GitHub security advisory after the repository is published. Until then, report issues directly to the maintainer through the project owner account.

## Security Expectations

- Passwords and private key passphrases must be stored in the OS keychain, not plaintext config files.
- Logs, screenshots, and errors must redact credentials.
- Destructive actions must show target connection, database, collection, and filter before execution.
- Delete-many operations must require an explicit preview and confirmation token.
