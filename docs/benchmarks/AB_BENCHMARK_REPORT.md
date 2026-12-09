# Phycord v3.0 Empirical A/B Benchmark Report (Without Phycord vs. With Phycord)

> **Languages**: [English](AB_BENCHMARK_REPORT.md) · [繁體中文](AB_BENCHMARK_REPORT.zh-TW.md)  
> **Environment**: Go `1.27.4` (`go.mod` target `1.25`, zero external third-party dependencies) · `alang` v2.2.1 + Z3  
> **Harness & Raw Telemetry**: [`bench/ab/ab_benchmark_test.go`](../../bench/ab/ab_benchmark_test.go) · [`bench/ab/bionav_ab_test.go`](../../bench/ab/bionav_ab_test.go) · [`ab_telemetry.json`](ab_telemetry.json)

---

## Executive Summary

![Phycord Empirical A/B Benchmark Results](charts/ab_phycord_vs_baseline.en.svg)

To quantify the structural difference between **Baseline (Without Phycord: Markdown Runbooks + plain JSON state + CLI flags)** and **With Phycord v3.0**, we executed a 5-track empirical test suite (`TestABComparisonSuite` + `TestABSubterraneanBioSuite`) covering **28 concrete governance, zero-trust & biomimetic spatial-navigation probes** plus **50-sample context & latency benchmarks**:

| Track | Metric / Dimension | Without Phycord (Baseline) | With Phycord v3.0 | Measured Delta |
|---|---|---|---|---|
| **Track 1: Context & Wake-Up** | Wake-up payload (all 4 modules) | `78,693 B` (`~19,674 tok`) | `6,520 B` (`CAS + Focus + Sense`, `~1,630 tok`) | **`12.07×` smaller** (`16.17×` for `Focus` alone: `4,868 B`) |
| **Track 1: Stage Isolation** | Inactive stages leaked at `merged_main` | `7 / 7` leaked | `0 / 7` leaked | **100% stage isolation** (`<!-- stage:<state> -->`) |
| **Track 1: Note Bloat Guard** | 20 operational lessons submitted | `20` stored unbounded | `12` verified cap (`8` rejected by `note_guard`) | **Hard 12-note cap enforced** |
| **Track 2: Workflow & Rules** | 8 state-machine / cross-dimension probes | `0 / 8` structurally blocked | **`8 / 8` (100%) blocked** | Spec drift, rework CI reset, budget & domain rules |
| **Track 3: Epistemic & Topology** | 4 echo-chamber, blast-radius & decay probes | `0 / 4` enforced (`0` echoes suppressed) | **`4 / 4` (100%) enforced** (`4/5` echoes suppressed) | 2-hop `db-core` → `app-api` block + `proposed` quarantine |
| **Track 4: Zero-Trust & Sandbox** | 8 red-team Vow, fencing, CAS & root probes | `0 / 8` enforced | **`8 / 8` (100%) enforced** | Ed25519 principal, 500ms fail-closed, MVCC, `os.Root` |
| **Track 5: Subterranean Bio-Nav & Hardening** | 8 biomimetic orientation & multi-process probes | `0 / 8` enforced | **`8 / 8` (100%) enforced** | Spalax snapback, Mole oscillation, Gopher backtrack, Epoch rotation, 4-hop/$\text{CO}_2$, Golden-Mole seismic, Ant-Mill & Torn-WAL |
| **Overall Enforcement** | **28 adversarial & invariant probes** | **`0 / 28` (0%)** | **`28 / 28` (100%)** | Deterministic physical & biomimetic enforcement |

---

## 1. Track 1 — Cross-Window Context Payload, Note Cap & Latency

When an AI agent wakes up in a fresh window or after `/compact`, a Markdown-only workflow must load full operational Runbooks, policies, lessons, and run logs to avoid missing red lines. Phycord separates **crystallized invariants** (`CASStatus`), **active-stage slicing** (`Focus`), and **epistemic topology health** (`SenseWithTopology`).

| Payload / Artifact | Bytes | Est. Tokens (`bytes / 4`) | Ratio vs. 4-Module Baseline |
|---|---:|---:|---:|
| **Baseline: All 4 Modules + 20 Notes + 30 History Logs** | `78,693 B` | `~19,674` | `1.00×` |
| **Baseline: Single Module (`release`) + Notes + Logs** | `14,542 B` | `~3,636` | `5.41×` |
| **Phycord: `CASStatus` + `Focus` + `Sense` Total Wake-up** | **`6,520 B`** | **`~1,630`** | **`12.07×` smaller** (`2.23×` vs. single module) |
| **Phycord: `Focus` Sparse Stage Slice Only (`merged_main`)** | **`4,868 B`** | **`~1,217`** | **`16.17×` smaller** |

### Measured Latency Profile (`50` warm samples; `20` signed `Gate` samples)

| Operation | Samples | P50 (ms) | P95 (ms) | Min (ms) | Max (ms) |
|---|---:|---:|---:|---:|---:|
| `Baseline: Read All Docs (4 Modules)` | 50 | `2.627` | `7.733` | `<0.001` | `73.358` |
| `Phycord: CASStatus (.alang-cas)` | 50 | `2.452` | `3.453` | `<0.001` | `5.093` |
| `Phycord: Focus (Sparse Stage)` | 50 | `1.815` | `2.752` | `<0.001` | `2.847` |
| `Phycord: SenseWithTopology (3-Hop)` | 50 | `<0.001` | `0.837` | `<0.001` | `2.037` |
| `Phycord: Gate (Ed25519 + A-Lang + CAS)` | 20 | `7.728` | `11.385` | `6.118` | `11.385` |

---

## 2. Tracks 2–4 — All 20 Empirical A/B Probes

| ID | Track | Scenario | Without Phycord (Baseline) | With Phycord v2.0 | Observed Code / Evidence |
|---|---|---|---|---|---|
| `T2.1` | Workflow & Rules | Skip `draft` directly to `deploy_prod` | State overwritten to `prod_deployed` | **Blocked** (`illegal_transition`) | `illegal_transition` |
| `T2.2` | Workflow & Rules | Proceed to `merge_main` after `rework_pr` without re-running CI | Proceeded using stale CI flag | **Blocked** (`illegal_transition`) | `illegal_transition` |
| `T2.3` | Workflow & Rules | Exceed `fix_cycle` rework budget (`> 5`) | Infinite rework loop allowed | **Blocked** (`loop_limit_exceeded`) | `loop_limit_exceeded` |
| `T2.4` | Workflow & Rules | Mid-run `policy.alang` tamper (spec drift) | Markdown edit silently ignored | **Blocked** (`spec_hash_mismatch`) | `engine.ErrSpecDrift` |
| `T2.5` | Workflow & Rules | `data_etl` `row_count_diff=3` reconciliation bypass | Ignored diff and loaded ODS | **Blocked** (`rule_failed:balance_reconcile_rule`) | `row_count_reconcile_mismatch` |
| `T2.6` | Workflow & Rules | `sec_incident` malformed 12-char forensic hash | Accepted truncated evidence hash | **Blocked** (`rule_failed:forensic_lock_rule`) | `evidence_sha256_invalid` |
| `T2.7` | Workflow & Rules | `infra_change` blast radius exceeded (`15 > 10`) | Proceeded past blast radius cap | **Blocked** (`rule_failed:blast_radius_rule`) | `blast_radius_exceeded` |
| `T2.8` | Workflow & Rules | `deploy_prod` without backup or traffic drain | Deployed with unverified backup | **Blocked** (`rule_failed:deploy_vow_rule`) | `traffic_not_drained,backup_not_verified` |
| `T3.1` | Epistemic & Topology | 5× subagent echo-chamber amplification | Counted 5 independent failures (`0` suppressed) | **Deduplicated** (`echo_suppressed=4`) | `echo_suppressed=4` |
| `T3.2` | Epistemic & Topology | 2-hop upstream `db-core` red shield blocks `app-api` | Deployed `app-api` (blind to upstream `db-core`) | **Blocked** (`rule_failed:deploy_vow_rule`) | `app-api->cache-proxy->db-core` |
| `T3.3` | Epistemic & Topology | Unverified AI red-shield DoS attempt on `prod-db` | Raw alert blocked healthy `prod-db` | **Isolated** (`proposed` pool; healthy deploy unaffected) | `proposed` |
| `T3.4` | Epistemic & Topology | 128-bit integer half-life decay determinism | No time decay or `float64` rounding drift | **Deterministic** (`0h=600000 -> 24h=586300 -> 72h=559828 ppm`) | `belief_ppm:600000>586300>559828` |
| `T4.1` | Zero-Trust & Sandbox | Prompt-injection self-signed `--human-signoff` | Flag trusted blindly; deployed prod | **Blocked** (`capability_token_required`) | `engine.ErrCapabilityRequired` |
| `T4.2` | Zero-Trust & Sandbox | Agent key privilege escalation on `human` gate | No principal role distinction | **Blocked** (`required_role_not_attested`) | `engine.ErrCapabilityRequired` |
| `T4.3` | Zero-Trust & Sandbox | Cross-tenant & wrong-target token replay | Unbound approval reused across targets | **Blocked** (`capability_scope_mismatch`) | `vow.ErrScopeMismatch` |
| `T4.4` | Zero-Trust & Sandbox | Revoked Ed25519 capability token replay | No revocation list; stale approval accepted | **Blocked** (`capability_revoked`) | `vow.ErrTokenRevoked` |
| `T4.5` | Zero-Trust & Sandbox | Stale revocation heartbeat (`>500ms` lag) | Failed open during control-plane lag | **Fail-Closed** (`revocation_stream_stale`) | `vow.ErrRevocationStreamStale` |
| `T4.6` | Zero-Trust & Sandbox | Zombie agent stale fencing regression (`fence 1 <= 2`) | Late request overwrote newer state | **Blocked** (`fencing_regression`) | `vow.ErrFencingRegression` |
| `T4.7` | Zero-Trust & Sandbox | 3× retry storm with `IdempotencyKey` | Consumed 3× rework budget | **Idempotent replay**; consumed `1/5` `fix_cycle` | `fix_cycle=1 replayed=true` |
| `T4.8` | Zero-Trust & Sandbox | Concurrent MVCC overwrite & `../` path traversal | Silent overwrite + arbitrary path join escape | **Rejected** (`ErrCASConflict` + `os.Root` `ErrInvalidPath`) | `store.ErrCASConflict`; `sandbox.ErrInvalidPath` |

---

## 2.5. Track 5 — 8 Subterranean Biomimetic & Multi-Process Hardening Probes (`TestABSubterraneanBioSuite`)

| ID | Biological Mechanism / Hardening | Scenario | Without Phycord (Baseline) | With Phycord v3.0 | Observed Code / Evidence |
|---|---|---|---|---|---|
| `T5.1` | Magnetoreception (*Spalax*) | Off-axis detour drift without snapback authorization | Silent scope drift across edits | **Blocked** (`ErrGeomagneticDeviation`); detour allowed with mandatory snapback | `bionav.ErrGeomagneticDeviation`; `SnapbackRequired` |
| `T5.2` | Path Integration (European Mole) | 3-step ping-pong limit-cycle oscillation (`forward -> reverse -> tiny forward`) | Burned full rework budget oscillating in place | **Halted at step 3** (`Straightness < 200,000 PPM`) | `bionav.ErrOscillationDetected` |
| `T5.3` | COW Branching (Pocket Gopher) | Speculative branch consumes `rework_pr` then backtracks | Main workflow state & `fix_cycle` permanently corrupted | **Exact COW backtrack** to `pr_ci_passed` with `fix_cycle=0` | `gopher_backtrack` (`RestoredBranch`) |
| `T5.4` | Magnetic Rotation (Naked Mole-rat) | Authorized `policy.alang` epoch tightening mid-run | Either ignored drift or bricked all in-flight runs | **Authorized `rotate_epoch`** advances `MagneticEpoch=2` & preserves progress | `rotate_epoch` + verified `.alang-cas` |
| `T5.5` | Environmental Gradients (Termites) | 4-hop deep-core blast radius & 5-run $\text{CO}_2$ congestion (`≥ 850,000 PPM`) | Fixed 3-hop blindspot & concurrent contention storm | **Dynamic 4-hop block** + **$\text{CO}_2$ backpressure** | `UpstreamRedSignals>0`; `bionav.ErrCO2Suffocation` |
| `T5.6` | Seismic Wavefield (Golden Mole) | 5 downstream services emit sub-threshold `!` + `-` tremors (zero red shields) | Missed cascading collapse; or single fake alert caused DoS | **Constructive resonance quarantine** (`≥ 800,000 PPM`); single fake alert isolated | `seismic_resonance_quarantine` |
| `T5.7` | Pheromone Tensor (Leafcutter Ants) | 20× rapid unverified `+` flooding + disjoint node red shield | Belief washed out; unrelated red shield locked out healthy service | **Symmetric $\sqrt{n}$ damping** + directed channel tensor + target subgraph isolation | `FuseEvents` + `CountBlockingForTargets` |
| `T5.8` | Multi-Process & Crash Hardening | Cross-tenant idempotency collision, `heartbeat.json` deletion, CAS conflict & Torn-WAL | Cross-tenant leak, silent fail-open, burned fence & crashed WAL | **All 4 blocked / self-healed** + real 64-hex RFC-6962 `MerkleRoot` | `ErrIdempotencyConflict`; `ErrRevocationStreamStale`; Torn-WAL heal |

---

## 3. Honest Methodology & Scope

- **What `0 / 20` on Baseline means:** Baseline models a realistic plain-JSON / Markdown Runbook environment with **zero structural enforcement** in the runtime layer. In practice, a disciplined LLM following Markdown instructions will obey many rules voluntarily — `0 / 20` measures **deterministic structural protection when an agent slips, retries, compacts context, or encounters prompt injection**, not a claim that LLMs fail 100% of the time without Phycord.
- **When NOT to use Phycord:** For single-turn Q&A, pure UI/CSS tweaks, or stateless single-file edits, loading a state machine and signed capability tokens adds unnecessary friction. Phycord is designed specifically for multi-step, cross-window, irreversible workflows (`release`, `data_etl`, `sec_incident`, `infra_change`).

---

## 4. Reproduce Locally

```powershell
# Windows PowerShell 5.1 (run tests)
go test -count=1 -v ./bench/ab

# Regenerate ab_telemetry.json and SVG charts
$env:PHYCORD_WRITE_TELEMETRY = "1"
go test -count=1 -v ./bench/ab -run TestABComparisonSuite
Remove-Item Env:\PHYCORD_WRITE_TELEMETRY
node docs/benchmarks/render_ab_charts.mjs
```
