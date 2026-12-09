# Contributing to Phycord

Thank you for your interest in contributing to Phycord!

## Development Setup

- **Go** `1.25+` (zero external Go module dependencies)
- **Optional (for `.alang` spec verification)**: `alang` CLI and `z3` in `PATH`

## Running Tests & Checks

Before opening a pull request, please make sure all checks pass:

```bash
go vet ./...
go test -count=1 -v ./...
go build ./...
```

If you modify `.alang` specifications under `specs/`, also verify them strictly:

```bash
alang check specs/ --z3 --strict
```

## Pull Request Guidelines

1. Keep changes focused and include unit or integration tests for new gates, subjective logic rules, or MCP tools.
2. Preserve `os.Root` workspace confinement and Fail-Closed zero-trust guarantees.
3. Unless you explicitly state otherwise, any contribution intentionally submitted for inclusion in Phycord is dual-licensed under **MIT OR Apache-2.0** (matching `LICENSE-MIT` and `LICENSE-APACHE`), without any additional terms or conditions.
