# 規格驗收說明：phycord_module_infra_change

- **規格來源**：`policy.alang`（模組 `phycord_module_infra_change`）
- **單元統計**：3 條檢核規則、0 條資料轉換、1 條狀態流程
- **驗證狀態**：✅ 已通過 Z3 數學驗證（含自動實例表）

## 1. 共用型別與值域定義

| 型別名稱 | 定義與合法範圍 |
| --- | --- |
| `BlastNodeCount` | 整數 (0 ~ 10000) |
| `RedSignalCount` | 整數 (0 ~ 100) |
| `PlanDigestLen` | 整數 (0 ~ 256) |

## 2. 商業規則與資料轉換

### 檢核規則 `plan_pin_rule`

**輸入欄位**

| 欄位 | 型別與合法範圍 |
| --- | --- |
| `plan_sha_matched` | 布林值（是 / 否） |
| `plan_sha_len` | 整數 (0 ~ 256) |
| `drift_check_passed` | 布林值（是 / 否） |

**必須滿足的業務規則**

- plan_sha_matched = 是（違反時回報 `iac_plan_sha_mismatch`）
- plan_sha_len = 64（違反時回報 `iac_plan_sha_invalid_length`）
- drift_check_passed = 是（違反時回報 `iac_state_drift_detected`）

**數學證明結果（Z3）**

- ✅ 所有規則條件可同時滿足（無互相矛盾）
- ✅ 無死規則或冗餘條件（每條皆有獨立把關作用）

**Z3 實例驗收表（拿來給業務／PM 核對）**

| 情境 | 預期結果 | 具體輸入範例 |
| --- | --- | --- |
| 正常案例（符合所有規則） | ✅ 應通過 | `drift_check_passed=true`, `plan_sha_len=64`, `plan_sha_matched=true` |
| 違反 `iac_plan_sha_mismatch` | ❌ 應擋下（`iac_plan_sha_mismatch`） | `drift_check_passed=true`, `plan_sha_len=64`, `plan_sha_matched=false` |
| 違反 `iac_plan_sha_invalid_length` | ❌ 應擋下（`iac_plan_sha_invalid_length`） | `drift_check_passed=true`, `plan_sha_len=63`, `plan_sha_matched=true` |
| 違反 `iac_state_drift_detected` | ❌ 應擋下（`iac_state_drift_detected`） | `drift_check_passed=false`, `plan_sha_len=64`, `plan_sha_matched=true` |

### 檢核規則 `blast_radius_rule`

**輸入欄位**

| 欄位 | 型別與合法範圍 |
| --- | --- |
| `impacted_nodes` | 整數 (0 ~ 10000) |
| `max_allowed_nodes` | 整數 (0 ~ 10000) |
| `blocking_red_signals` | 整數 (0 ~ 100) |
| `upstream_red_signals` | 整數 (0 ~ 100) |

**必須滿足的業務規則**

- max_allowed_nodes ≥ 1（違反時回報 `max_allowed_nodes_must_be_positive`）
- impacted_nodes ≤ max_allowed_nodes（違反時回報 `blast_radius_exceeded`）
- blocking_red_signals = 0（違反時回報 `blocking_red_signals_present`）
- upstream_red_signals = 0（違反時回報 `upstream_red_signals_present`）

**數學證明結果（Z3）**

- ✅ 所有規則條件可同時滿足（無互相矛盾）
- ✅ 無死規則或冗餘條件（每條皆有獨立把關作用）

**Z3 實例驗收表（拿來給業務／PM 核對）**

| 情境 | 預期結果 | 具體輸入範例 |
| --- | --- | --- |
| 正常案例（符合所有規則） | ✅ 應通過 | `blocking_red_signals=0`, `impacted_nodes=0`, `max_allowed_nodes=1`, `upstream_red_signals=0` |
| 違反 `max_allowed_nodes_must_be_positive` | ❌ 應擋下（`max_allowed_nodes_must_be_positive`） | `blocking_red_signals=0`, `impacted_nodes=0`, `max_allowed_nodes=0`, `upstream_red_signals=0` |
| 違反 `blast_radius_exceeded` | ❌ 應擋下（`blast_radius_exceeded`） | `blocking_red_signals=0`, `impacted_nodes=2`, `max_allowed_nodes=1`, `upstream_red_signals=0` |
| 違反 `blocking_red_signals_present` | ❌ 應擋下（`blocking_red_signals_present`） | `blocking_red_signals=1`, `impacted_nodes=1`, `max_allowed_nodes=1`, `upstream_red_signals=0` |
| 違反 `upstream_red_signals_present` | ❌ 應擋下（`upstream_red_signals_present`） | `blocking_red_signals=0`, `impacted_nodes=1`, `max_allowed_nodes=1`, `upstream_red_signals=1` |

### 檢核規則 `apply_vow_rule`

**輸入欄位**

| 欄位 | 型別與合法範圍 |
| --- | --- |
| `maintenance_window_open` | 布林值（是 / 否） |
| `backup_snapshot_verified` | 布林值（是 / 否） |
| `human_signoff` | 布林值（是 / 否） |
| `verifier_attested` | 布林值（是 / 否） |
| `blocking_red_signals` | 整數 (0 ~ 100) |
| `upstream_red_signals` | 整數 (0 ~ 100) |

**必須滿足的業務規則**

- maintenance_window_open = 是（違反時回報 `maintenance_window_closed`）
- backup_snapshot_verified = 是（違反時回報 `backup_snapshot_not_verified`）
- human_signoff = 是（違反時回報 `human_signoff_required`）
- verifier_attested = 是（違反時回報 `verifier_attestation_required`）
- blocking_red_signals = 0（違反時回報 `blocking_red_signals_present`）
- upstream_red_signals = 0（違反時回報 `upstream_red_signals_present`）

**數學證明結果（Z3）**

- ✅ 所有規則條件可同時滿足（無互相矛盾）
- ✅ 無死規則或冗餘條件（每條皆有獨立把關作用）

**Z3 實例驗收表（拿來給業務／PM 核對）**

| 情境 | 預期結果 | 具體輸入範例 |
| --- | --- | --- |
| 正常案例（符合所有規則） | ✅ 應通過 | `backup_snapshot_verified=true`, `blocking_red_signals=0`, `human_signoff=true`, `maintenance_window_open=true`, `upstream_red_signals=0`, `verifier_attested=true` |
| 違反 `maintenance_window_closed` | ❌ 應擋下（`maintenance_window_closed`） | `backup_snapshot_verified=true`, `blocking_red_signals=0`, `human_signoff=true`, `maintenance_window_open=false`, `upstream_red_signals=0`, `verifier_attested=true` |
| 違反 `backup_snapshot_not_verified` | ❌ 應擋下（`backup_snapshot_not_verified`） | `backup_snapshot_verified=false`, `blocking_red_signals=0`, `human_signoff=true`, `maintenance_window_open=true`, `upstream_red_signals=0`, `verifier_attested=true` |
| 違反 `human_signoff_required` | ❌ 應擋下（`human_signoff_required`） | `backup_snapshot_verified=true`, `blocking_red_signals=0`, `human_signoff=false`, `maintenance_window_open=true`, `upstream_red_signals=0`, `verifier_attested=true` |
| 違反 `verifier_attestation_required` | ❌ 應擋下（`verifier_attestation_required`） | `backup_snapshot_verified=true`, `blocking_red_signals=0`, `human_signoff=true`, `maintenance_window_open=true`, `upstream_red_signals=0`, `verifier_attested=false` |
| 違反 `blocking_red_signals_present` | ❌ 應擋下（`blocking_red_signals_present`） | `backup_snapshot_verified=true`, `blocking_red_signals=1`, `human_signoff=true`, `maintenance_window_open=true`, `upstream_red_signals=0`, `verifier_attested=true` |
| 違反 `upstream_red_signals_present` | ❌ 應擋下（`upstream_red_signals_present`） | `backup_snapshot_verified=true`, `blocking_red_signals=0`, `human_signoff=true`, `maintenance_window_open=true`, `upstream_red_signals=1`, `verifier_attested=true` |

## 3. 狀態流程與安全保證

### 流程 `infra_lifecycle`

- **起始狀態**：`planned`
- **終止狀態**：`verified`、`rolled_back`、`aborted`
- **宣告副作用**：`apply_canary`、`promote_infra`、`rollback_infra`
- **人工／安全閘門**：`plan_gate`（主體：`agent`）、`blast_gate`（主體：`verifier`）、`apply_gate`（主體：`human`）、`verify_gate`（主體：`verifier`）

**安全鐵律（靜態圖論證明）**

- ✅ 所有狀態皆從起點可達且無死胡同／孤兒狀態，所有循環路徑皆已設定最大次數上限。
- 🔐 主體綁定閘門（Principal-Bound Gates）：`plan_gate` → `agent`、`blast_gate` → `verifier`、`apply_gate` → `human`、`verify_gate` → `verifier`（僅對應授權主體可簽署放行）。
- 🛡️ 觸發副作用 `apply_canary` 前，所有執行路徑皆必經：閘門 `plan_gate`（主體：`agent`）、`blast_gate`（主體：`verifier`）、`apply_gate`（主體：`human`） 且 規則 `plan_pin_rule`、`blast_radius_rule`、`apply_vow_rule`。
- 🛡️ 觸發副作用 `promote_infra` 前，所有執行路徑皆必經：閘門 `plan_gate`（主體：`agent`）、`blast_gate`（主體：`verifier`）、`apply_gate`（主體：`human`）、`verify_gate`（主體：`verifier`） 且 規則 `plan_pin_rule`、`blast_radius_rule`、`apply_vow_rule`。
- 🛡️ 觸發副作用 `rollback_infra` 前，所有執行路徑皆必經：閘門 `apply_gate`（主體：`human`）。

**狀態轉移一覽表**

| 來源狀態 | 動作 | 目標狀態 | 檢核規則 | 通過閘門 | 觸發副作用 | 迴圈上限 |
| --- | --- | --- | --- | --- | --- | --- |
| `planned` | `check_blast_radius` | `blast_checked` | `plan_pin_rule`, `blast_radius_rule` | `plan_gate` (agent), `blast_gate` (verifier) | — | — |
| `blast_checked` | `rework_plan` | `planned` | — | — | — | 預算 `rework_budget`；清除閘門 `plan_gate`, `blast_gate`, `apply_gate`, `verify_gate`；清除規則 `plan_pin_rule`, `blast_radius_rule`, `apply_vow_rule` |
| `blast_checked` | `apply_canary` | `canary_applied` | `apply_vow_rule` | `apply_gate` (human) | `apply_canary` | — |
| `canary_applied` | `verify_infra` | `verified` | — | `verify_gate` (verifier) | `promote_infra` | — |
| `canary_applied` | `rollback_infra` | `rolled_back` | — | — | `rollback_infra` | — |
| `planned` | `abort` | `aborted` | — | — | — | — |
| `blast_checked` | `abort` | `aborted` | — | — | — | — |

```mermaid
%% flow infra_lifecycle
stateDiagram-v2
  [*] --> planned
  planned --> blast_checked: check_blast_radius / passes plan_gate+blast_gate / rule plan_pin_rule+blast_radius_rule
  blast_checked --> planned: rework_plan / clears_gates plan_gate+blast_gate+apply_gate+verify_gate / clears_rules plan_pin_rule+blast_radius_rule+apply_vow_rule / budget rework_budget
  blast_checked --> canary_applied: apply_canary / passes apply_gate / rule apply_vow_rule / effect apply_canary
  canary_applied --> verified: verify_infra / passes verify_gate / effect promote_infra
  canary_applied --> rolled_back: rollback_infra / effect rollback_infra
  planned --> aborted: abort
  blast_checked --> aborted: abort
  verified --> [*]
  rolled_back --> [*]
  aborted --> [*]
```
