# Security policy

Vidi is designed to run privately: by default it listens only on `127.0.0.1`
and has no user accounts. See [Exposing Vidi safely](README.md#-exposing-vidi-safely)
and [docs/sso.md](docs/sso.md).

## Reporting a vulnerability

Please report vulnerabilities privately through GitHub:
**Security → Report a vulnerability** on this repository. Don't open a public
issue.

Include the version or commit, your configuration (with secrets removed) and
steps to reproduce. You'll get a reply as soon as possible.

The most sensitive areas are the optional SSO gate (`backend/sso.go`,
`backend/sso_config_file.go`), device tokens (`backend/machine_tokens.go`) and
the guard that keeps other websites out while sign-in is off
(`backend/open_guard.go`).
