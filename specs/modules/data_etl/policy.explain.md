# 規格驗收說明：phycord_module_data_etl

- **規格來源**：`policy.alang`（模組 `phycord_module_data_etl`）
- **單元統計**：3 條檢核規則、0 條資料轉換、1 條狀態流程
- **驗證狀態**：✅ 已通過 Z3 數學驗證（含自動實例表）

## 1. 共用型別與值域定義

| 型別名稱 | 定義與合法範圍 |
| --- | --- |
| `RowCount` | 整數 (0 ~ 100000000) |
| `DiffCents` | 整數 (0 ~ 100000000) |
| `RedSignalCount` | 整數 (0 ~ 100) |
| `SchemaVersion` | 整數 (1 ~ 10000) |

## 2. 商業規則與資料轉換

### 檢核規則 `schema_drift_rule`

**輸入欄位**

| 欄位 | 型別與合法範圍 |
| --- | --- |
| `schema_hash_matched` | 布林值（是 / 否） |
| `breaking_drift_detected` | 布林值（是 / 否） |
| `source_schema_version` | 整數 (1 ~ 10000) |
| `target_schema_version` | 整數 (1 ~ 10000) |

**必須滿足的業務規則**

- schema_hash_matched = 是（違反時回報 `schema_hash_mismatch`）
- breaking_drift_detected = 否（違反時回報 `breaking_schema_drift_detected`）
- target_schema_version ≥ source_schema_version（違反時回報 `target_schema_version_behind`）

**數學證明結果（Z3）**

- ✅ 所有規則條件可同時滿足（無互相矛盾）
- ✅ 無死規則或冗餘條件（每條皆有獨立把關作用）

**Z3 實例驗收表（拿來給業務／PM 核對）**

| 情境 | 預期結果 | 具體輸入範例 |
| --- | --- | --- |
| 正常案例（符合所有規則） | ✅ 應通過 | `breaking_drift_detected=false`, `schema_hash_matched=true`, `source_schema_version=1`, `target_schema_version=1` |
| 違反 `schema_hash_mismatch` | ❌ 應擋下（`schema_hash_mismatch`） | `breaking_drift_detected=false`, `schema_hash_matched=false`, `source_schema_version=1`, `target_schema_version=1` |
| 違反 `breaking_schema_drift_detected` | ❌ 應擋下（`breaking_schema_drift_detected`） | `breaking_drift_detected=true`, `schema_hash_matched=true`, `source_schema_version=1`, `target_schema_version=1` |
| 違反 `target_schema_version_behind` | ❌ 應擋下（`target_schema_version_behind`） | `breaking_drift_detected=false`, `schema_hash_matched=true`, `source_schema_version=2`, `target_schema_version=1` |

### 檢核規則 `balance_reconcile_rule`

**輸入欄位**

| 欄位 | 型別與合法範圍 |
| --- | --- |
| `row_count_diff` | 整數 (0 ~ 100000000) |
| `amount_diff_cents` | 整數 (0 ~ 100000000) |
| `reconcile_verified` | 布林值（是 / 否） |
| `blocking_red_signals` | 整數 (0 ~ 100) |

**必須滿足的業務規則**

- row_count_diff = 0（違反時回報 `row_count_reconcile_mismatch`）
- amount_diff_cents = 0（違反時回報 `amount_reconcile_diff_nonzero`）
- reconcile_verified = 是（違反時回報 `reconcile_not_verified`）
- blocking_red_signals = 0（違反時回報 `blocking_red_signals_present`）

**數學證明結果（Z3）**

- ✅ 所有規則條件可同時滿足（無互相矛盾）
- ✅ 無死規則或冗餘條件（每條皆有獨立把關作用）

**Z3 實例驗收表（拿來給業務／PM 核對）**

| 情境 | 預期結果 | 具體輸入範例 |
| --- | --- | --- |
| 正常案例（符合所有規則） | ✅ 應通過 | `amount_diff_cents=0`, `blocking_red_signals=0`, `reconcile_verified=true`, `row_count_diff=0` |
| 違反 `row_count_reconcile_mismatch` | ❌ 應擋下（`row_count_reconcile_mismatch`） | `amount_diff_cents=0`, `blocking_red_signals=0`, `reconcile_verified=true`, `row_count_diff=1` |
| 違反 `amount_reconcile_diff_nonzero` | ❌ 應擋下（`amount_reconcile_diff_nonzero`） | `amount_diff_cents=1`, `blocking_red_signals=0`, `reconcile_verified=true`, `row_count_diff=0` |
| 違反 `reconcile_not_verified` | ❌ 應擋下（`reconcile_not_verified`） | `amount_diff_cents=0`, `blocking_red_signals=0`, `reconcile_verified=false`, `row_count_diff=0` |
| 違反 `blocking_red_signals_present` | ❌ 應擋下（`blocking_red_signals_present`） | `amount_diff_cents=0`, `blocking_red_signals=1`, `reconcile_verified=true`, `row_count_diff=0` |

### 檢核規則 `ods_dw_commit_rule`

**輸入欄位**

| 欄位 | 型別與合法範圍 |
| --- | --- |
| `human_signoff` | 布林值（是 / 否） |
| `verifier_attested` | 布林值（是 / 否） |
| `backup_snapshot_ready` | 布林值（是 / 否） |
| `blocking_red_signals` | 整數 (0 ~ 100) |

**必須滿足的業務規則**

- human_signoff = 是（違反時回報 `human_signoff_required`）
- verifier_attested = 是（違反時回報 `verifier_attestation_required`）
- backup_snapshot_ready = 是（違反時回報 `backup_snapshot_not_ready`）
- blocking_red_signals = 0（違反時回報 `blocking_red_signals_present`）

**數學證明結果（Z3）**

- ✅ 所有規則條件可同時滿足（無互相矛盾）
- ✅ 無死規則或冗餘條件（每條皆有獨立把關作用）

**Z3 實例驗收表（拿來給業務／PM 核對）**

| 情境 | 預期結果 | 具體輸入範例 |
| --- | --- | --- |
| 正常案例（符合所有規則） | ✅ 應通過 | `backup_snapshot_ready=true`, `blocking_red_signals=0`, `human_signoff=true`, `verifier_attested=true` |
| 違反 `human_signoff_required` | ❌ 應擋下（`human_signoff_required`） | `backup_snapshot_ready=true`, `blocking_red_signals=0`, `human_signoff=false`, `verifier_attested=true` |
| 違反 `verifier_attestation_required` | ❌ 應擋下（`verifier_attestation_required`） | `backup_snapshot_ready=true`, `blocking_red_signals=0`, `human_signoff=true`, `verifier_attested=false` |
| 違反 `backup_snapshot_not_ready` | ❌ 應擋下（`backup_snapshot_not_ready`） | `backup_snapshot_ready=false`, `blocking_red_signals=0`, `human_signoff=true`, `verifier_attested=true` |
| 違反 `blocking_red_signals_present` | ❌ 應擋下（`blocking_red_signals_present`） | `backup_snapshot_ready=true`, `blocking_red_signals=1`, `human_signoff=true`, `verifier_attested=true` |

## 3. 狀態流程與安全保證

### 流程 `etl_lifecycle`

- **起始狀態**：`draft`
- **終止狀態**：`dw_published`、`quarantined`、`aborted`
- **宣告副作用**：`load_ods`、`publish_dw`、`quarantine_batch`
- **人工／安全閘門**：`extract_gate`（主體：`agent`）、`reconcile_gate`（主體：`verifier`）、`ods_gate`（主體：`verifier`）、`dw_signoff`（主體：`human`）

**安全鐵律（靜態圖論證明）**

- ✅ 所有狀態皆從起點可達且無死胡同／孤兒狀態，所有循環路徑皆已設定最大次數上限。
- 🔐 主體綁定閘門（Principal-Bound Gates）：`extract_gate` → `agent`、`reconcile_gate` → `verifier`、`ods_gate` → `verifier`、`dw_signoff` → `human`（僅對應授權主體可簽署放行）。
- 🛡️ 觸發副作用 `load_ods` 前，所有執行路徑皆必經：閘門 `extract_gate`（主體：`agent`）、`reconcile_gate`（主體：`verifier`）、`ods_gate`（主體：`verifier`） 且 規則 `schema_drift_rule`、`balance_reconcile_rule`。
- 🛡️ 觸發副作用 `publish_dw` 前，所有執行路徑皆必經：閘門 `extract_gate`（主體：`agent`）、`reconcile_gate`（主體：`verifier`）、`ods_gate`（主體：`verifier`）、`dw_signoff`（主體：`human`） 且 規則 `schema_drift_rule`、`balance_reconcile_rule`、`ods_dw_commit_rule`。

**狀態轉移一覽表**

| 來源狀態 | 動作 | 目標狀態 | 檢核規則 | 通過閘門 | 觸發副作用 | 迴圈上限 |
| --- | --- | --- | --- | --- | --- | --- |
| `draft` | `extract_source` | `extracted` | `schema_drift_rule` | `extract_gate` (agent) | — | — |
| `extracted` | `validate_reconcile` | `validated` | `balance_reconcile_rule` | `reconcile_gate` (verifier) | — | — |
| `extracted` | `rework_extract` | `draft` | — | — | — | 預算 `rework_budget`；清除閘門 `extract_gate`, `reconcile_gate`, `ods_gate`, `dw_signoff`；清除規則 `schema_drift_rule`, `balance_reconcile_rule`, `ods_dw_commit_rule` |
| `validated` | `load_ods` | `ods_loaded` | — | `ods_gate` (verifier) | `load_ods` | — |
| `validated` | `rework_validation` | `draft` | — | — | — | 預算 `rework_budget`；清除閘門 `extract_gate`, `reconcile_gate`, `ods_gate`, `dw_signoff`；清除規則 `schema_drift_rule`, `balance_reconcile_rule`, `ods_dw_commit_rule` |
| `ods_loaded` | `publish_dw` | `dw_published` | `ods_dw_commit_rule` | `dw_signoff` (human) | `publish_dw` | — |
| `extracted` | `quarantine` | `quarantined` | — | — | `quarantine_batch` | — |
| `validated` | `quarantine` | `quarantined` | — | — | `quarantine_batch` | — |
| `ods_loaded` | `quarantine` | `quarantined` | — | — | `quarantine_batch` | — |
| `draft` | `abort` | `aborted` | — | — | — | — |
| `extracted` | `abort` | `aborted` | — | — | — | — |
| `validated` | `abort` | `aborted` | — | — | — | — |
| `ods_loaded` | `abort` | `aborted` | — | — | — | — |

```mermaid
%% flow etl_lifecycle
stateDiagram-v2
  [*] --> draft
  draft --> extracted: extract_source / passes extract_gate / rule schema_drift_rule
  extracted --> validated: validate_reconcile / passes reconcile_gate / rule balance_reconcile_rule
  extracted --> draft: rework_extract / clears_gates extract_gate+reconcile_gate+ods_gate+dw_signoff / clears_rules schema_drift_rule+balance_reconcile_rule+ods_dw_commit_rule / budget rework_budget
  validated --> ods_loaded: load_ods / passes ods_gate / effect load_ods
  validated --> draft: rework_validation / clears_gates extract_gate+reconcile_gate+ods_gate+dw_signoff / clears_rules schema_drift_rule+balance_reconcile_rule+ods_dw_commit_rule / budget rework_budget
  ods_loaded --> dw_published: publish_dw / passes dw_signoff / rule ods_dw_commit_rule / effect publish_dw
  extracted --> quarantined: quarantine / effect quarantine_batch
  validated --> quarantined: quarantine / effect quarantine_batch
  ods_loaded --> quarantined: quarantine / effect quarantine_batch
  draft --> aborted: abort
  extracted --> aborted: abort
  validated --> aborted: abort
  ods_loaded --> aborted: abort
  dw_published --> [*]
  quarantined --> [*]
  aborted --> [*]
```
