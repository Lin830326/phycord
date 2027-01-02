# AGENTS.md

Contributor and coding-agent guide for `Lin830326/phycord` (`phycord` v3.2.0).

## Repository Map

| Path | Responsibility | Authoritative Reference |
|---|---|---|
| `cmd/phycord/` | CLI entrypoint (`init-run`, `focus`, `gate`, `navigate`, `mcp`, `serve`, `sign-vow`) | [`README.md`](README.md) |
| `internal/engine/` & `internal/store/` | Stage-sliced run state machine, WAL/kernel locks, and idempotency ledger | [`llms.txt`](llms.txt) |
| `internal/vow/` & `internal/sandbox/` | Ed25519 capability tokens (`phcap_v1_...`), `500 ms` revocation heartbeat, Go `os.Root` isolation | [`SECURITY.md`](SECURITY.md) |
| `internal/bionav/` & `internal/signal/` | Biomimetic spatial navigation (`CompassVector`, `StraightnessIndexPPM`, `CO2`/Laplacian tremors) | [`docs/benchmarks/AB_BENCHMARK_REPORT.md`](docs/benchmarks/AB_BENCHMARK_REPORT.md) |
| `internal/mcpserver/` & `internal/epistemic/` | 15-tool stdio MCP server and causal/epistemic guards | [`skills/phycord/SKILL.md`](skills/phycord/SKILL.md) |
| `internal/generated/` & `specs/` | A-Lang Ω policy specs and compiled Go gates (`coordinate_omega`, `subterranean_bio_omega`, workflow modules) | [`specs/core/coordinate_omega.alang`](specs/core/coordinate_omega.alang) |
| `bench/ab/` | Reproducible A/B and bionav benchmark test suites | [`docs/benchmarks/ab_telemetry.json`](docs/benchmarks/ab_telemetry.json) |

## Verification Commands

Run before committing or pushing any change:

```sh
go vet ./...
go test ./...
go build -o bin/phycord ./cmd/phycord
```

If `.alang` specs under `specs/` are edited (requires `alang` and `z3` on `PATH`):

```sh
alang check specs/ --z3 --strict
```

## Hard Invariants

1. **Zero external Go module dependencies:** `go.mod` must remain standard-library only so static binaries build offline and reproducibly.
2. **Workspace `os.Root` confinement:** Never bypass `internal/sandbox` `os.Root` checks to read or write paths outside the opened workspace root.
3. **Fail-Closed zero-trust approvals:** Never weaken Ed25519 non-self-approval (`SpecSHA256` / `TargetDigest`) or the `<= 500 ms` revocation heartbeat check when `.phycord/trust/keys.json` is active.
4. **High-stakes scope & clean diffs:** Keep changes minimal, tested, and free of private URLs, credentials, or local machine paths.
