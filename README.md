<div align="center">

<p>
  <img src="docs/assets/phycord-banner.png" alt="Phycord Logo Banner" width="860"/>
</p>

<h1>Phycord (<code>phycord</code>)</h1>

<p><b>Zero-trust guardrails, sparse stage memory, and biomimetic spatial navigation for multi-window AI agents.</b></p>

<p>
  <a href="#get-started-in-30-seconds"><b>Quickstart</b></a>
  ·
  <a href="docs/benchmarks/AB_BENCHMARK_REPORT.md"><b>A/B Benchmark</b></a>
  ·
  <a href="skills/phycord/SKILL.md"><code>SKILL.md</code></a>
  ·
  <a href="llms.txt"><code>llms.txt</code></a>
  ·
  <a href="AGENTS.md"><code>AGENTS.md</code></a>
  ·
  <a href="README.md"><b>English</b></a>
  ·
  <a href="docs/translations/README.zh-TW.md">繁體中文</a>
</p>

<p>
  <a href="https://github.com/Lin830326/phycord/actions/workflows/ci.yml"><img src="https://github.com/Lin830326/phycord/actions/workflows/ci.yml/badge.svg" alt="CI"/></a>
  <a href="https://github.com/Lin830326/phycord/releases/latest"><img src="https://img.shields.io/github/v/release/Lin830326/phycord?color=0b7285" alt="Latest Release"/></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.25%2B%20(0%20deps)-00ADD8?logo=go&logoColor=white" alt="Go 1.25+ Zero Deps"/></a>
  <a href="internal/mcpserver/mcp.go"><img src="https://img.shields.io/badge/MCP-15%20Tools-1f2937" alt="MCP 15 Built-in Tools"/></a>
  <a href="https://glama.ai/mcp/servers/Lin830326/phycord"><img src="https://glama.ai/mcp/servers/Lin830326/phycord/badges/score.svg" alt="Glama MCP Score"/></a>
  <a href="specs/"><img src="https://img.shields.io/badge/A--Lang%20%CE%A9-Z3%20%2B%20Farkas-118d4f" alt="A-Lang Omega Z3 + Farkas"/></a>
  <a href="#license"><img src="https://img.shields.io/badge/license-MIT%20%2F%20Apache--2.0-3b4248" alt="License: MIT / Apache-2.0"/></a>
</p>

</div>

---

> **100% local · Zero telemetry · Zero external runtime dependencies.** Ships as a single static Go binary (`CLI` + `15-tool stdio MCP` + `HTTP Gate Server`) with Z3-proven state machines embedded and workspace I/O confined by Go `os.Root` + OS kernel locks (`LockFileEx` / `flock`).

AI agents explore repositories fast, yet across fresh sessions, `/compact` summaries, and multi-agent handoffs they still suffer from **context amnesia**, **silent approval skipping**, **ping-pong oscillation loops**, **echo-chamber error amplification**, and **cross-process overwrites**.

**Phycord** gives coding and ops agents deterministic guardrails for high-stakes multi-step workflows (`release`, `data_etl`, `sec_incident`, `infra_change`) — combining **stage-sliced memory**, **Ed25519 human approval gates**, **Z3-verified A-Lang Ω workflows**, and **subterranean biomimetic spatial navigation**.

### Why teams & agents use Phycord

- **12× smaller zero-amnesia wake-up (`cas-status` + `focus` + `step`).** After `/compact` or a fresh window, Phycord verifies `.alang-cas` RFC-6962 Merkle invariants and projects only the active `<!-- stage:<state> -->` slice (`12.07×` smaller payload, `0` leaked inactive stages, `1.82 ms` P50) — pinning `actionable_checklist` (oral `[RUN_TODO]` policies + notes) and sub-step tracking (`phycord step --done/--todo`) at the top.
- **Unbypassable zero-trust approvals (`gate` + `sign-vow`).** High-privilege transitions (`deploy_prod`, `publish_dw`, `contain_target`, `apply_canary`) enforce Ed25519 principal-bound Capability Tokens (`phcap_v1_...`) **by default** across CLI and MCP (rejecting agent self-signing, enforcing `≤ 500 ms` Fail-Closed revocation, tenant-isolated `IdempotencyKey`, Torn-WAL crash healing, and CAS-first commits that never burn a human `FencingToken`).
- **Biomimetic drift & loop braking (`navigate`).** Anchors runs to a 16-D fixed-point geomagnetic compass with detour-and-snapback and authorized epoch rotation (`rotate_epoch`), halts ping-pong limit-cycle loops via 128-bit path integration (`Straightness < 200,000 PPM`), and provides Copy-on-Write speculative branches (`fork_branch` / `gopher_backtrack`) with zero trunk pollution.
- **Topology-aware blast radius & tremor shielding (`sense`).** Computes reverse-dependency structural depth to expand blast-radius hops (`3..8` Hops) and tighten priors, enforces 4-tier $\text{CO}_2$ backpressure (`≥ 850,000 PPM`), aggregates 4-channel directed pheromones, and solves Graph-Laplacian seismic interference to quarantine cascading sub-threshold tremors before red shields erupt.

---

## Subterranean Biomimetic Orientation Matrix

| Biological Mechanism | Natural Archetype | Phycord v3.0 Engineering Implementation | Z3 / Runtime Guarantee |
|---|---|---|---|
| **1. Magnetoreception** *(Global Axis & Rotation)* | Naked Mole-rat, Ansell's Mole-rat, Blind Mole-rat (*Spalax*) | 16-D 128-bit fixed-point `CompassVector` (`internal/bionav/geomag.go`), `align`, detour-and-snapback, and authorized `rotate_epoch` | Blocks off-axis drift (`< 750,000 PPM`); rotates in-flight runs cleanly on authorized policy evolution |
| **2. Path Integration** *(Vestibular & Branching)* | European Mole, Pocket Gopher | 128-bit displacement vs. path-length `StraightnessIndexPPM`, `VerifierLandmarkFix`, COW `fork_branch` & `gopher_backtrack` (`pathint.go`) | Halts ping-pong limit-cycle oscillation at step 3 (`< 200,000 PPM`); restores trunk gates & budgets with zero pollution |
| **3. Environmental Gradients** *(Depth, $\text{CO}_2$, Churn)* | Termites, Burrowing Beetles | Reverse Katz structural depth $D(v)$, dynamic `3..8` Hops, Z3 `compute_gradient_policy`, 4-tier $\text{CO}_2$ backpressure (`gradient.go`) | Auto-tightens deep-core priors (`500k → 200k PPM`); blocks writes under $\text{CO}_2$ suffocation (`≥ 850,000 PPM`) |
| **4. Pheromones & Seismic Echoes** *(Directed & Wavefield)* | Leafcutter Ants, Termites, Golden Mole | 4-channel directed edge tensors, symmetric `+`/`-` 60s $\sqrt{n}$ Ant-Mill damping, and Graph-Laplacian `SolveSeismicWavefield` (`seismic.go`) | Detects multi-path sub-threshold tremor resonance (`≥ 800,000 PPM`) while blocking single-agent unverified DoS |

---

## Empirical A/B Benchmark: Without Phycord vs. With Phycord v3.0

Every number below is measured directly in [`bench/ab/ab_benchmark_test.go`](bench/ab/ab_benchmark_test.go) and [`bench/ab/bionav_ab_test.go`](bench/ab/bionav_ab_test.go) (`ab_telemetry.json`, Go `1.27.4`, zero external dependencies) comparing **Without Phycord** (Markdown Runbooks + plain JSON state + CLI flags) against **With Phycord v3.0**:

| Benchmark Track | Without Phycord (Baseline) | With Phycord v3.0 | Measured Advantage |
|---|---|---|---|
| **Track 1 · Cross-Window Wake-up Context** | `78,693 B` (`~19,674 tok`, 4 modules + notes + logs) | `6,520 B` (`CAS + Focus + Sense`, `~1,630 tok`) | **`12.07×` smaller** (`16.17×` for `Focus` alone: `4,868 B`, `P50 1.82 ms`) |
| **Track 1 · Stage Isolation & Note Cap** | `7` inactive stages leaked · `20` notes unbounded | **`0` leaked stages** · **`12` verified note cap** | `8/8` overflow notes rejected by `note_guard` |
| **Track 2 · Workflow & Cross-Dimension Rules** | `0 / 8` structurally blocked | **`8 / 8` (100%) blocked** | State skips, stale CI after rework, `fix_cycle` cap, spec drift, 4 domain rules |
| **Track 3 · Epistemic & 2-Hop Topology** | `0 / 4` enforced (`0` echoes suppressed) | **`4 / 4` (100%) enforced** (`4/5` echoes suppressed) | `db-core -> cache-proxy -> app-api` block + `proposed` quarantine |
| **Track 4 · Zero-Trust, Fencing, CAS & `os.Root`** | `0 / 8` enforced | **`8 / 8` (100%) enforced** (`Gate P50 7.73 ms`) | Prompt-injection self-sign, role escalation, revocation, fencing, MVCC, `../` escape |
| **Track 5 · Subterranean Bio-Navigation & Hardening** | `0 / 8` enforced | **`8 / 8` (100%) enforced** | Spalax snapback, Mole oscillation, Gopher backtrack, Epoch rotation, 4-hop depth/$\text{CO}_2$, Golden-Mole seismic, Ant-Mill & Torn-WAL |
| **Total (28 Adversarial & Invariant Probes)** | **`0 / 28` (0% structural defense)** | **`28 / 28` (100% enforced)** | Deterministic physical & biomimetic guardrails |

<p align="center">
  <img src="docs/benchmarks/charts/ab_phycord_vs_baseline.en.svg" alt="Phycord Empirical A/B Benchmark Scorecard" width="880"/>
</p>

Read the full 28-probe breakdown, latency percentiles, and honest methodology in [`docs/benchmarks/AB_BENCHMARK_REPORT.md`](docs/benchmarks/AB_BENCHMARK_REPORT.md) and [`docs/benchmarks/ab_telemetry.json`](docs/benchmarks/ab_telemetry.json).

---

## Crystal Memory & Topology Architecture

| Architecture Layer | Carrier in Phycord | Responsibility | Recall / Execution |
|---|---|---|---|
| **1. Stage Slice Layer** | `RUNBOOK.md` (`<!-- stage:<state> -->`), [`SKILL.md`](skills/phycord/SKILL.md) | Stage-sliced operational guidance & verified notes (`≤ 12`) | `phycord focus` (`1.82 ms` P50) |
| **2. Topology & Signal Layer** | Workspace topology JSON (`graphify-out/graph.json`) + `.phycord/signals.jsonl` | 128-bit subjective logic, `EvidenceHash` dedup & 3-hop blast radius | `phycord sense` (`<0.5 ms` P50) |
| **3. Zero-Trust Gate Layer** | `specs/**/*.alang` + `internal/vow` (`Ed25519` + `Fencing`) | Z3-proven state automata, non-self-signable human gates & revocation | `phycord gate` (`7.73 ms` P50) |
| **4. Crystallized Ledger Layer** | `.alang-cas/` + `specs/certs/*.cert.json` + `internal/generated/` | RFC-6962 Merkle invariants, Farkas proofs & zero-dep Go reflex code | `phycord cas-status` (`2.45 ms` P50) |

<p align="center">
  <img src="docs/assets/phycord-architecture.en.svg" alt="How AI Agents Invoke Phycord v3.0: Bio-Navigation, Memory Wake-Up &amp; Zero-Trust Gate" width="880"/>
</p>

---

## Get started in 30 seconds

Phycord ships as a **single zero-dependency Go binary** with Z3-proven state machines (`internal/generated/`) and built-in enterprise specs embedded — **you do not need Z3 or `alang` installed to run it**.

### 1. Install (`macOS` / `Linux` / `Windows`)

Download a prebuilt static binary from [GitHub Releases](https://github.com/Lin830326/phycord/releases/latest) (verified with `SHA256SUMS.txt`), or install with Go:

```bash
go install github.com/Lin830326/phycord/cmd/phycord@latest
```

Or build from source:

```bash
git clone https://github.com/Lin830326/phycord.git
cd phycord
go build -o bin/phycord ./cmd/phycord   # use bin/phycord.exe on Windows
```

### 2. Connect as a 15-tool MCP Server (Claude Desktop / Cursor / Antigravity)

Browse the 15 tool schemas, quality score, or test online via [MCP Inspector](https://glama.ai/mcp/inspector) on **[Glama](https://glama.ai/mcp/servers/Lin830326/phycord)**.

Add this to your MCP client config (`mcpServers`). All 15 tools support an optional `workspace` argument for multi-workspace sessions:

```json
{
  "mcpServers": {
    "phycord": {
      "command": "phycord",
      "args": ["mcp", "--workspace", "/path/to/your/repo"]
    }
  }
}
```

### 3. Core CLI, Zero-Trust Vow & Bio-Navigation workflow

```bash
# Inspect registered enterprise dimensions, certs, and crystallized CAS ledger
phycord modules
phycord cas-status

# Initialize a tenant-scoped run (locks policy.alang SHA-256) and wake active stage only
phycord init-run --module release --run-id rel-001 --tenant acme-prod
phycord focus --module release --run-id rel-001
phycord sense --module release

# Register public key in .phycord/trust/keys.json and sign a scoped capability token
phycord keygen --key-id lead-human --role human --actor alice
phycord sign-vow --priv-seed <hex> --key-id lead-human --tenant acme-prod --run-id rel-001 --module release --action deploy_prod --targets billing-prod

# Pass deterministic gates with capability token, idempotency key, and target blast-radius check
phycord gate --run-id rel-001 --action pass_tests --tests-passed
phycord gate --run-id rel-001 --action deploy_prod --maintenance-approved --traffic-drained --backup-verified --targets billing-prod --capability-token phcap_v1_... --idempotency-key deploy-rel-001

# Record directed multi-channel stigmergy signal (with EvidenceHash anti-echo dedup) or propose a lesson note
phycord mark --module release --from-target app-api --target db-core --channel latency --symbol ! --note "P99 tail spike" --evidence-hash abc123 --epistemic-tier grounded
phycord note --module release --content "Verify connection pool drain before blue-green swap"

# Subterranean biomimetic navigation: geomagnetic align, Pocket-Gopher branch/backtrack & Golden-Mole seismic scan
phycord navigate --op align --run-id rel-001 --targets billing-prod --intent-anchor "prod-rollout"
phycord navigate --op fork_branch --run-id rel-001 --branch-id speculative-fix
phycord navigate --op gopher_backtrack --run-id rel-001
phycord navigate --op seismic_scan --module release

# Launch 15-tool native stdio MCP server or HTTP Gate Server (with POST /navigate)
phycord mcp --workspace .
phycord serve --workspace . --addr 127.0.0.1:8787
```

### 4. Run the Empirical A/B Benchmark yourself

```bash
go test -count=1 -v ./bench/ab
go test -bench=BenchmarkAB_ -benchmem ./bench/ab
```

### 5. Optional: Re-verify formal specs with Z3 & A-Lang (Contributors)

If you modify `specs/**/*.alang`, make sure `z3` (e.g. `brew install z3`, `apt install z3`, or `winget install Microsoft.Z3`) and `alang` are on your `PATH`, then re-verify:

```bash
alang check specs/ --z3 --strict
go vet ./...
go test -count=1 -v ./...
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

| Pillar | Guarantee enforced by Phycord v3.0 |
|---|---|
| **Zero External Dependencies** | Pure Go (`go.mod` `1.25`), compiling to a single static binary (Windows & Linux) with **15 stdio MCP tools** and HTTP Gate Server (`POST /navigate`). |
| **128-bit Epistemic & Biomimetic Math** | Zero-float 128-bit integer half-life decay, Jøsang `OpinionPPM` fusion, symmetric `+`/`-` 60s sub-linear Ant-Mill damping, `EvidenceHash` anti-echo dedup, and 16-D geomagnetic cosine alignment (`isqrt128`). |
| **Dynamic Gradient & Seismic Shielding** | Termite reverse-Katz depth dynamically expands blast radius (`3..8` Hops) and tightens priors; Golden-Mole Graph-Laplacian solver blocks multi-path sub-threshold tremor resonance (`≥ 800,000 PPM`) with target-scoped subgraph isolation. |
| **Zero-Trust Ed25519 Vow & Fencing** | `.phycord/trust/keys.json` stores public keys only; enforces `phcap_v1_...` scope/SpecSHA256/TargetDigest binding, tamper-resistant `strict_mode.json` `500 ms` Fail-Closed revocation, and CAS-first commits that never burn a `FencingToken` on conflict. |
| **Cross-Process Locks, MVCC & Torn-WAL** | OS kernel locks (`LockFileEx` / `flock`) protect multi-window concurrency; tenant/run/action-scoped `IdempotencyKey` prevents cross-tenant leaks; `signals.jsonl` self-heals trailing torn writes automatically. |
| **OS-Level `os.Root` & RFC-6962 CAS** | All workspace I/O stays confined inside Go `os.Root` (preventing `../` and symlink escapes); `cas-status` verifies real RFC-6962 Merkle roots and non-empty `.albc`/`.json` artifacts. |

---

## Repository layout

```text
phycord/
├── cmd/phycord/                 # Unified CLI, 15-tool stdio MCP Server, and HTTP Gate Server entry point
├── internal/
│   ├── bionav/                  # 128-bit geomagnetic compass, vestibular path integration, Termite gradients & Golden-Mole seismic solver
│   ├── generated/               # Zero-dependency Go state machines & rules compiled by alang (incl. subterraneanbio)
│   ├── engine/                  # Sparse Focus, target-scoped Gate arbitration, Vow verification, Navigate & RFC-6962 CAS status
│   ├── epistemic/               # 128-bit fixed-point subjective logic, symmetric Ant-Mill damping & graphify conductance
│   ├── signal/                  # Cross-process locked Event WAL (.phycord/signals.jsonl), Torn-WAL self-healing & directed pheromones
│   ├── vow/                     # Ed25519 Capability Token, tamper-resistant strict revocation ledger & monotonic Fencing
│   ├── store/                   # Cross-process locked RunState MVCC CAS, note storage & IdempotencyKey persistence
│   ├── module/                  # Thread-safe generic dimension Adapter registry
│   ├── mcpserver/               # Zero-dep stdio MCP Server (15 tools) + HTTP Gate Server (incl. POST /navigate)
│   └── sandbox/                 # Go os.Root path containment, atomic writes & cross-platform OS locks (LockFileEx / flock)
├── specs/
│   ├── core/                    # lifecycle, signal_policy, note_guard, coordinate_omega, subterranean_bio_omega (.alang)
│   ├── modules/                 # release, data_etl, sec_incident, infra_change (policy.alang + RUNBOOK.md)
│   └── certs/                   # Farkas / A-Lang formal proof certificates (*.cert.json)
├── .alang-cas/                  # RFC-6962 Merkle-DAG crystallized memory ledger & audit log (6 leaves, 2 core memories)
├── bench/ab/                    # 5-track, 28-probe Empirical A/B Benchmark Suite (ab_benchmark_test.go + bionav_ab_test.go)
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

## Ecosystem

| Project | Role |
|---|---|
| **[State-Loop](https://github.com/Lin830326/state-loop)** | **Flagship AI execution & governance kernel (`Engine v0.1`)** — single-binary Rust + SQLite WAL engine (`state-loop-client@0.1.0` on npm/PyPI, `npx -y state-loop-client demo`) with `State over Action`, `Dual-Loop`, `$untrusted` isolation, non-self-approval, 1s rollback, and optional A-Lang Ω policies. |
| **[A-Lang Ω](https://github.com/Lin830326/alang)** | Formal specification language (`.alang`), Z3 verifier, crystallized Merkle memory (`.alang-cas`), and multi-target compiler (`WASM` / `TS` / `Py` / `Go` / `Rust`) that proves and compiles Phycord's workflow specs. |
| **Phycord** *(this repo)* | Turnkey single-binary Go runtime & 15-tool MCP server enforcing stage-sliced memory, Ed25519 approval gates, and biomimetic spatial navigation for high-stakes engineering workflows. |
| **[UI Geometry Audit](https://github.com/Lin830326/ui-geometry-audit)** · **[Gemcast](https://github.com/Lin830326/gemcast)** · **[Agy Doctor](https://github.com/Lin830326/agy-doctor)** | Companion A-Lang Ω tools for screenshot-free Chrome CDP UI verification, zero-browser-token Gemini Web delegation, and Antigravity customization diagnostics. |

---

## Learn more

- **Agent Quick Index**: [`llms.txt`](llms.txt) · [`AGENTS.md`](AGENTS.md)
- **A/B Benchmark**: [`docs/benchmarks/AB_BENCHMARK_REPORT.md`](docs/benchmarks/AB_BENCHMARK_REPORT.md) · [`ab_telemetry.json`](docs/benchmarks/ab_telemetry.json) · [`bench/ab/ab_benchmark_test.go`](bench/ab/ab_benchmark_test.go) · [`bench/ab/bionav_ab_test.go`](bench/ab/bionav_ab_test.go)
- **Specs & Skill**: [`skills/phycord/SKILL.md`](skills/phycord/SKILL.md) · [`specs/core/coordinate_omega.alang`](specs/core/coordinate_omega.alang) · [`specs/core/subterranean_bio_omega.alang`](specs/core/subterranean_bio_omega.alang)
- **Languages**: [English](README.md) · [繁體中文](docs/translations/README.zh-TW.md)

---

## Open-Core & Enterprise Support

The Phycord core engine — single-binary Go runtime, subterranean bio-navigation (`bionav`), CLI, 15-tool MCP server, built-in reference modules, and reproducible A/B benchmarks — is and remains open source under **MIT / Apache-2.0**.

If your team is evaluating Phycord for production and needs **enterprise integrations or custom packaging** — such as a Web approval console (SSO / Teams / Slack), a managed `500 ms` revocation control plane, compliance audit exports (ISO 27001 / internal controls), industry-specific `.alang` policy packs, or private deployment support — feel free to [open an Enterprise Inquiry](https://github.com/Lin830326/phycord/issues/new?title=%5BEnterprise%20Inquiry%5D+) with a brief note on your workflow (if you prefer not to share details publicly, just leave a contact email or handle to move to a private channel).

---

## License

Dual-licensed under your choice of [MIT License](LICENSE-MIT) or [Apache License, Version 2.0](LICENSE-APACHE). See [NOTICE](NOTICE) for copyright notices.

For vulnerability disclosures and contribution guidelines, see [SECURITY.md](SECURITY.md) and [CONTRIBUTING.md](CONTRIBUTING.md).
