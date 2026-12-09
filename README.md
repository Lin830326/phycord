<div align="center">

<p>
  <img src="docs/assets/phycord-banner.png" alt="Phycord v2.0 Logo Banner" width="860"/>
</p>

<h1>Phycord v2.0 (<code>phycord</code>)</h1>

<p><b>Stigmergy coordinate memory, 128-bit fixed-point subjective logic, and zero-trust Ed25519 + A-Lang Ω Z3 hard gates for multi-window AI agents.</b></p>

<p>
  <a href="docs/benchmarks/AB_BENCHMARK_REPORT.md"><b>A/B Benchmark Report</b></a>
  ·
  <a href="skills/phycord/SKILL.md"><code>SKILL.md</code></a>
  ·
  <a href="README.md">English</a>
  ·
  <a href="docs/translations/README.zh-TW.md">繁體中文</a>
</p>

<p>
  <a href="specs/core/coordinate_omega.alang"><img src="https://img.shields.io/badge/version-2.0-0b7285" alt="Version 2.0"/></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.25%2B%20(0%20external%20deps)-00ADD8?logo=go&logoColor=white" alt="Go 1.25+ Zero Deps"/></a>
  <a href="internal/mcpserver/mcp.go"><img src="https://img.shields.io/badge/MCP-14%20Built--in%20Tools-1f2937" alt="MCP 14 Built-in Tools"/></a>
  <a href="specs/"><img src="https://img.shields.io/badge/A--Lang%20%CE%A9-Z3%20%2B%20Farkas%20Certs-118d4f" alt="A-Lang Omega Z3 + Farkas"/></a>
  <a href="specs/modules/"><img src="https://img.shields.io/badge/Dimensions-4%20Enterprise%20Modules-4338ca" alt="4 Enterprise Modules"/></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT%20%2F%20Apache--2.0-3b4248" alt="License: MIT / Apache-2.0"/></a>
</p>

</div>

---

AI agents explore repositories quickly, yet across fresh windows, `/compact` summaries, and multi-agent handoffs they still suffer from **context amnesia**, **silent approval skipping**, **echo-chamber error amplification**, and **stale split-brain overwrites**.

**Phycord v2.0** pairs stigmergic environmental traces with **A-Lang Ω v2.2.1 + Z3-proven state machines**, **128-bit subjective logic**, and **Ed25519 principal-bound Capability Tokens (`phcap_v1_...`)** inside a single zero-dependency Go binary — exposing CLI, **14-tool stdio MCP**, and an HTTP Gate Server confined by OS-level `os.Root` sandboxing.

### Why teams & agents use Phycord v2.0

- **Zero-amnesia sparse wake-up (`cas-status` + `focus`).** Instead of flooding the context window with tens of kilobytes of Runbooks and historical logs after `/compact`, Phycord wakes `.alang-cas` Merkle invariants first and projects only the active `<!-- stage:<state> -->` slice (`12.07×` smaller payload; `0` leaked inactive stages; `1.82 ms` P50).
- **128-bit subjective logic & 3-hop topology conductance (`sense`).** Five stigmergy symbols (`+`, `-`, `x`, `~`, `!`) decay with pure-integer lookup half-lives and Jøsang Cumulative Belief Fusion (`OpinionPPM`), deduplicate subagent echo chambers via `EvidenceHash`, quarantine unverified AI `x` shields into `proposed`, and propagate upstream red shields across `graphify-out/graph.json`.
- **Zero-trust Ed25519 vows, monotonic fencing & `os.Root` (`gate`).** High-privilege transitions (`deploy_prod`, `publish_dw`, `contain_target`, `apply_canary`) reject `--human-signoff` self-signing whenever `.phycord/trust/keys.json` is active, requiring scoped `phcap_v1_...` tokens, `≤ 500 ms` Fail-Closed revocation freshness, monotonic `FencingToken`, `IdempotencyKey` replay, and MVCC `SaveRunCAS`.

---

## Empirical A/B Benchmark: Without Phycord vs. With Phycord v2.0

Every number below is measured directly in [`bench/ab/ab_benchmark_test.go`](bench/ab/ab_benchmark_test.go) (`ab_telemetry.json`, Go `1.27.4`, zero external dependencies) comparing **Without Phycord** (Markdown Runbooks + plain JSON state + CLI flags) against **With Phycord v2.0**:

| Benchmark Track | Without Phycord (Baseline) | With Phycord v2.0 | Measured Advantage |
|---|---|---|---|
| **Track 1 · Cross-Window Wake-up Context** | `78,693 B` (`~19,674 tok`, 4 modules + notes + logs) | `6,520 B` (`CAS + Focus + Sense`, `~1,630 tok`) | **`12.07×` smaller** (`16.17×` for `Focus` alone: `4,868 B`, `P50 1.82 ms`) |
| **Track 1 · Stage Isolation & Note Cap** | `7` inactive stages leaked · `20` notes unbounded | **`0` leaked stages** · **`12` verified note cap** | `8/8` overflow notes rejected by `note_guard` |
| **Track 2 · Workflow & Cross-Dimension Rules** | `0 / 8` structurally blocked | **`8 / 8` (100%) blocked** | State skips, stale CI after rework, `fix_cycle` cap, spec drift, 4 domain rules |
| **Track 3 · Epistemic & 2-Hop Topology** | `0 / 4` enforced (`0` echoes suppressed) | **`4 / 4` (100%) enforced** (`4/5` echoes suppressed) | `db-core -> cache-proxy -> app-api` block + `proposed` quarantine |
| **Track 4 · Zero-Trust, Fencing, CAS & `os.Root`** | `0 / 8` enforced | **`8 / 8` (100%) enforced** (`Gate P50 7.73 ms`) | Prompt-injection self-sign, role escalation, revocation, fencing, MVCC, `../` escape |
| **Total (20 Adversarial & Invariant Probes)** | **`0 / 20` (0% structural defense)** | **`20 / 20` (100% enforced)** | Deterministic physical guardrails |

<p align="center">
  <img src="docs/benchmarks/charts/ab_phycord_vs_baseline.en.svg" alt="Phycord v2.0 Empirical A/B Benchmark Scorecard" width="880"/>
</p>

Read the full 20-probe breakdown, latency percentiles, and honest methodology in [`docs/benchmarks/AB_BENCHMARK_REPORT.md`](docs/benchmarks/AB_BENCHMARK_REPORT.md) and [`docs/benchmarks/ab_telemetry.json`](docs/benchmarks/ab_telemetry.json).

---

## Crystal Memory & Topology Architecture

| Architecture Layer | Carrier in Phycord | Responsibility | Recall / Execution |
|---|---|---|---|
| **1. Stage Slice Layer** | `RUNBOOK.md` (`<!-- stage:<state> -->`), [`SKILL.md`](skills/phycord/SKILL.md) | Stage-sliced operational guidance & verified notes (`≤ 12`) | `phycord focus` (`1.82 ms` P50) |
| **2. Topology & Signal Layer** | Workspace topology JSON (`graphify-out/graph.json`) + `.phycord/signals.jsonl` | 128-bit subjective logic, `EvidenceHash` dedup & 3-hop blast radius | `phycord sense` (`<0.5 ms` P50) |
| **3. Zero-Trust Gate Layer** | `specs/**/*.alang` + `internal/vow` (`Ed25519` + `Fencing`) | Z3-proven state automata, non-self-signable human gates & revocation | `phycord gate` (`7.73 ms` P50) |
| **4. Crystallized Ledger Layer** | `.alang-cas/` + `specs/certs/*.cert.json` + `internal/generated/` | RFC-6962 Merkle invariants, Farkas proofs & zero-dep Go reflex code | `phycord cas-status` (`2.45 ms` P50) |

<p align="center">
  <img src="docs/assets/phycord-architecture.en.svg" alt="How AI Agents Invoke Phycord v2.0: Memory Wake-Up, Epistemic Sensing &amp; Zero-Trust Gate" width="880"/>
</p>

---

## Get started in 30 seconds

### 1. Verify formal specs, run tests & build (Windows PowerShell 5.1)

```powershell
$z3Bin = "$env:LOCALAPPDATA\Microsoft\WinGet\Packages\Microsoft.Z3_Microsoft.Winget.Source_8wekyb3d8bbwe\z3-5.1.0-x64-win\bin"
$env:PATH = "$z3Bin;C:\Program Files\Go\bin;$env:USERPROFILE\.local\bin;$env:PATH"
alang check specs/ --z3 --strict
go vet ./...
go test -count=1 -v ./...
go build -o bin/phycord.exe ./cmd/phycord
```

### 2. Core CLI, Zero-Trust Vow & MCP workflow

```powershell
# Inspect registered enterprise dimensions, certs, and crystallized CAS ledger
./bin/phycord.exe modules
./bin/phycord.exe cas-status

# Initialize a tenant-scoped run (locks policy.alang SHA-256) and wake active stage only
./bin/phycord.exe init-run --module release --run-id rel-001 --tenant yfy-prod
./bin/phycord.exe focus --module release --run-id rel-001
./bin/phycord.exe sense --module release

# Register public key in .phycord/trust/keys.json and sign a scoped capability token
./bin/phycord.exe keygen --key-id lead-human --role human --actor alice
./bin/phycord.exe sign-vow --priv-seed <hex> --key-id lead-human --tenant yfy-prod --run-id rel-001 --module release --action deploy_prod --targets aimcp-prod

# Pass deterministic gates with capability token, idempotency key, and target blast-radius check
./bin/phycord.exe gate --run-id rel-001 --action pass_tests --tests-passed
./bin/phycord.exe gate --run-id rel-001 --action deploy_prod --maintenance-approved --traffic-drained --backup-verified --targets aimcp-prod --capability-token phcap_v1_... --idempotency-key deploy-rel-001

# Record stigmergy signal (with EvidenceHash anti-echo dedup) or propose a lesson note
./bin/phycord.exe mark --module release --target db-core --symbol x --note "DB lock" --evidence-hash abc123 --epistemic-tier grounded
./bin/phycord.exe note --module release --content "Verify connection pool drain before blue-green swap"

# Launch 14-tool native stdio MCP server or HTTP Gate Server
./bin/phycord.exe mcp --workspace .
./bin/phycord.exe serve --workspace . --addr 127.0.0.1:8787
```

### 3. Run the Empirical A/B Benchmark yourself

```powershell
go test -count=1 -v ./bench/ab
go test -bench=BenchmarkAB_ -benchmem ./bench/ab
```

---

## See it in action

Every enterprise dimension is governed by a formal `.alang` specification verified by Z3 and accompanied by a Farkas proof certificate. Excerpt from [`specs/modules/release/policy.alang`](specs/modules/release/policy.alang):

```lisp
(rule deploy_vow_rule
  (inputs
    (human_signoff bool)
    (maintenance_approved bool)
    (traffic_drained bool)
    (backup_verified bool)
    (blocking_red_signals RedSignalCount))
  (require (= human_signoff true) "human_signoff_required")
  (require (= maintenance_approved true) "maintenance_approval_required")
  (require (= traffic_drained true) "traffic_not_drained")
  (require (= backup_verified true) "backup_not_verified")
  (require (= blocking_red_signals 0) "blocking_red_signals_present"))

(flow release_lifecycle
  (states draft tested pr_ci_passed merged_main prod_deployed verified rolled_back aborted)
  (start draft)
  (ends verified rolled_back aborted)
  (effects merge_to_main deploy_prod rollback_prod)
  (gates tests_gate ci_gate signoff_gate drain_gate)
  (budget fix_cycle 5)
  (require_gate deploy_prod tests_gate)
  (require_gate deploy_prod ci_gate)
  (require_gate deploy_prod signoff_gate)
  (require_gate deploy_prod drain_gate)
  (require_rule deploy_prod deploy_vow_rule))
```

### Built-in Enterprise Dimensions

| Dimension (`--module`) | Start State | Formal Z3 + Runtime Guards | Terminal States | Spec |
|---|---|---|---|---|
| **`release`** | `draft` | Tests (`failed_tests=0`), CI + SHA match, human signoff, drain, backup, 0 red shields | `verified` / `rolled_back` / `aborted` | [`specs/modules/release/policy.alang`](specs/modules/release/policy.alang) |
| **`data_etl`** | `draft` | Schema hash & non-breaking drift, zero row/amount diff (`balance_reconcile_rule`), human+verifier DW commit | `dw_published` / `quarantined` / `aborted` | [`specs/modules/data_etl/policy.alang`](specs/modules/data_etl/policy.alang) |
| **`sec_incident`** | `reported` | Severity & IOC triage, false-positive containment check, 64-hex WORM forensic lock | `recovered` / `escalated` / `aborted` | [`specs/modules/sec_incident/policy.alang`](specs/modules/sec_incident/policy.alang) |
| **`infra_change`** | `planned` | 64-hex IaC plan SHA pin, `graphify` blast-radius cap, maintenance window + dual signoff | `verified` / `rolled_back` / `aborted` | [`specs/modules/infra_change/policy.alang`](specs/modules/infra_change/policy.alang) |

---

## Formal guarantees at a glance

| Pillar | Guarantee enforced by Phycord v2.0 |
|---|---|
| **Zero External Dependencies** | Pure Go (`go.mod` `1.25`), compiling to a single static binary with 14 stdio MCP tools and HTTP Gate Server. |
| **128-bit Epistemic Conductance** | Fixed-point integer lookup table half-life decay, Jøsang `OpinionPPM` fusion, 60s negative sub-linear damping, and `EvidenceHash` anti-echo deduplication. |
| **Topology Blast-Radius Shielding** | Reads `graphify-out/graph.json` / `.phycord/topology.json` (up to 3 hops) to block downstream deployments when upstream dependencies hold verified red shields. |
| **Zero-Trust Ed25519 Vow & Fencing** | `.phycord/trust/keys.json` stores public keys only; enforces `phcap_v1_...` scope/SpecSHA256/TargetDigest binding, `500 ms` Fail-Closed revocation freshness, and strict monotonic `FencingToken`. |
| **MVCC CAS & Idempotent Retries** | `SaveRunCAS` prevents concurrent write clobbers (`ErrCASConflict`); `IdempotencyKey` replays results without double-debiting `fix_cycle` / rework budgets. |
| **OS-Level `os.Root` Containment** | All workspace reads, atomic writes, and append-only WAL appends (`signals.jsonl`) execute inside Go `os.Root`, preventing `../` traversal and symlink escapes. |

---

## Repository layout

```text
phycord/
├── cmd/phycord/                 # Unified CLI, 14-tool stdio MCP Server, and HTTP Gate Server entry point
├── internal/
│   ├── generated/               # Zero-dependency Go state machines & rules compiled by alang
│   ├── engine/                  # Sparse Focus, multi-dimension Gate arbitration, Vow verification, CAS status
│   ├── epistemic/               # 128-bit fixed-point subjective logic & graphify topology conductance
│   ├── signal/                  # Append-only Event WAL (.phycord/signals.jsonl) & topology sensing
│   ├── vow/                     # Ed25519 Capability Token, revocation ledger & monotonic Fencing
│   ├── store/                   # RunState MVCC CAS, note storage & IdempotencyKey persistence
│   ├── module/                  # Thread-safe generic dimension Adapter registry
│   ├── mcpserver/               # Zero-dep stdio MCP Server (14 tools) + HTTP Gate Server
│   └── sandbox/                 # Go os.Root path containment & atomic writes
├── specs/
│   ├── core/                    # lifecycle, signal_policy, note_guard, coordinate_omega (.alang)
│   ├── modules/                 # release, data_etl, sec_incident, infra_change (policy.alang + RUNBOOK.md)
│   └── certs/                   # Farkas / A-Lang formal proof certificates (*.cert.json)
├── .alang-cas/                  # RFC-6962 Merkle-DAG crystallized memory ledger & audit log
├── bench/ab/                    # 4-track, 20-probe Empirical A/B Benchmark Suite (ab_benchmark_test.go)
├── skills/phycord/SKILL.md      # Conditional Agent Skill for coding assistants
└── docs/
    ├── assets/                  # Transparent logo, hero banner & AI-invocation architecture SVGs
    ├── benchmarks/              # A/B telemetry JSON, bilingual reports & rendered SVG charts
    └── translations/            # Traditional Chinese README mirror (README.zh-TW.md)
```

---

## Honest limitations

- **Only for high-stakes multi-step workflows:** Phycord intentionally targets cross-window, irreversible engineering flows (`release`, `data_etl`, `sec_incident`, `infra_change`). Simple Q&A, formatting, or single-file edits should not load state machines or capability tokens.
- **External clock / revocation producer:** When `.phycord/trust/keys.json` is enabled, `vow` enforces a `500 ms` Fail-Closed revocation heartbeat (`revocation_stream_stale`) — operators or the local control plane must refresh the heartbeat before issuing high-privilege `gate` calls.
- **Go `os.Root` workspace scope:** All specs, trust keys, and topology files (`graphify-out/graph.json`) must reside inside the opened workspace root; external paths outside the sandbox are deliberately rejected.

---

## Learn more

- **A/B Benchmark**: [`docs/benchmarks/AB_BENCHMARK_REPORT.md`](docs/benchmarks/AB_BENCHMARK_REPORT.md) · [`ab_telemetry.json`](docs/benchmarks/ab_telemetry.json) · [`bench/ab/ab_benchmark_test.go`](bench/ab/ab_benchmark_test.go)
- **Specs & Skill**: [`skills/phycord/SKILL.md`](skills/phycord/SKILL.md) · [`specs/core/coordinate_omega.alang`](specs/core/coordinate_omega.alang)
- **Languages**: [English](README.md) · [繁體中文](docs/translations/README.zh-TW.md)

---

## License

Dual-licensed under your choice of [MIT License](LICENSE-MIT) or [Apache License, Version 2.0](LICENSE-APACHE). See [NOTICE](NOTICE) for copyright notices.

For vulnerability disclosures and contribution guidelines, see [SECURITY.md](SECURITY.md) and [CONTRIBUTING.md](CONTRIBUTING.md).
