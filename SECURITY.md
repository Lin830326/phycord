# Security Policy

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| 3.x     | :white_check_mark: |
| < 3.0   | :x:                |

## Reporting a Vulnerability

Phycord enforces zero-trust capability tokens (`phcap_v1_...`), Fail-Closed revocation freshness, `os.Root` workspace sandboxing, and A-Lang Ω Z3 hard gates. If you discover a security or soundness vulnerability, **please do not open a public GitHub issue**.

Instead, report it privately via **GitHub Private Vulnerability Reporting** (under the repository's **Security** tab -> **Report a vulnerability**).

In your report, please include:
1. Steps or a minimal test case to reproduce the issue.
2. Which boundary is affected (e.g., Ed25519 capability verification, revocation check, `os.Root` path confinement, MVCC `SaveRunCAS`, or HTTP Gate Server).
3. Your Go version (`go version`) and Phycord commit/version.

We will acknowledge receipt within 72 hours and coordinate a fix before public disclosure.
