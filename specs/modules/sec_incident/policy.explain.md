# 規格驗收說明：phycord_module_sec_incident

- **規格來源**：`policy.alang`（模組 `phycord_module_sec_incident`）
- **單元統計**：3 條檢核規則、0 條資料轉換、1 條狀態流程
- **驗證狀態**：✅ 已通過 Z3 數學驗證（含自動實例表）

## 1. 共用型別與值域定義

| 型別名稱 | 定義與合法範圍 |
| --- | --- |
| `SeverityLevel` | 整數 (0 ~ 5) |
| `AffectedAssetsCount` | 整數 (0 ~ 100000) |
| `RedSignalCount` | 整數 (0 ~ 100) |
| `EvidenceDigestLen` | 整數 (0 ~ 256) |

## 2. 商業規則與資料轉換

### 檢核規則 `triage_severity_rule`

**輸入欄位**

| 欄位 | 型別與合法範圍 |
| --- | --- |
| `severity_level` | 整數 (0 ~ 5) |
| `affected_assets` | 整數 (0 ~ 100000) |
| `iocs_verified` | 布林值（是 / 否） |
| `blast_scope_mapped` | 布林值（是 / 否） |

**必須滿足的業務規則**

- severity_level ≥ 1（違反時回報 `severity_unclassified`）
- affected_assets ≥ 1（違反時回報 `no_affected_assets_identified`）
- iocs_verified = 是（違反時回報 `iocs_not_verified`）
- blast_scope_mapped = 是（違反時回報 `blast_scope_not_mapped`）

**數學證明結果（Z3）**

- ✅ 所有規則條件可同時滿足（無互相矛盾）
- ✅ 無死規則或冗餘條件（每條皆有獨立把關作用）

**Z3 實例驗收表（拿來給業務／PM 核對）**

| 情境 | 預期結果 | 具體輸入範例 |
| --- | --- | --- |
| 正常案例（符合所有規則） | ✅ 應通過 | `affected_assets=1`, `blast_scope_mapped=true`, `iocs_verified=true`, `severity_level=1` |
| 違反 `severity_unclassified` | ❌ 應擋下（`severity_unclassified`） | `affected_assets=1`, `blast_scope_mapped=true`, `iocs_verified=true`, `severity_level=0` |
| 違反 `no_affected_assets_identified` | ❌ 應擋下（`no_affected_assets_identified`） | `affected_assets=0`, `blast_scope_mapped=true`, `iocs_verified=true`, `severity_level=1` |
| 違反 `iocs_not_verified` | ❌ 應擋下（`iocs_not_verified`） | `affected_assets=1`, `blast_scope_mapped=true`, `iocs_verified=false`, `severity_level=1` |
| 違反 `blast_scope_not_mapped` | ❌ 應擋下（`blast_scope_not_mapped`） | `affected_assets=1`, `blast_scope_mapped=false`, `iocs_verified=true`, `severity_level=1` |

### 檢核規則 `containment_vow_rule`

**輸入欄位**

| 欄位 | 型別與合法範圍 |
| --- | --- |
| `false_positive_checked` | 布林值（是 / 否） |
| `critical_service_impact_assessed` | 布林值（是 / 否） |
| `verifier_attested` | 布林值（是 / 否） |
| `human_signoff` | 布林值（是 / 否） |
| `blocking_red_signals` | 整數 (0 ~ 100) |

**必須滿足的業務規則**

- false_positive_checked = 是（違反時回報 `false_positive_check_required`）
- critical_service_impact_assessed = 是（違反時回報 `critical_impact_not_assessed`）
- verifier_attested = 是（違反時回報 `verifier_attestation_required`）
- human_signoff = 是（違反時回報 `human_signoff_required`）
- blocking_red_signals = 0（違反時回報 `blocking_red_signals_present`）

**數學證明結果（Z3）**

- ✅ 所有規則條件可同時滿足（無互相矛盾）
- ✅ 無死規則或冗餘條件（每條皆有獨立把關作用）

**Z3 實例驗收表（拿來給業務／PM 核對）**

| 情境 | 預期結果 | 具體輸入範例 |
| --- | --- | --- |
| 正常案例（符合所有規則） | ✅ 應通過 | `blocking_red_signals=0`, `critical_service_impact_assessed=true`, `false_positive_checked=true`, `human_signoff=true`, `verifier_attested=true` |
| 違反 `false_positive_check_required` | ❌ 應擋下（`false_positive_check_required`） | `blocking_red_signals=0`, `critical_service_impact_assessed=true`, `false_positive_checked=false`, `human_signoff=true`, `verifier_attested=true` |
| 違反 `critical_impact_not_assessed` | ❌ 應擋下（`critical_impact_not_assessed`） | `blocking_red_signals=0`, `critical_service_impact_assessed=false`, `false_positive_checked=true`, `human_signoff=true`, `verifier_attested=true` |
| 違反 `verifier_attestation_required` | ❌ 應擋下（`verifier_attestation_required`） | `blocking_red_signals=0`, `critical_service_impact_assessed=true`, `false_positive_checked=true`, `human_signoff=true`, `verifier_attested=false` |
| 違反 `human_signoff_required` | ❌ 應擋下（`human_signoff_required`） | `blocking_red_signals=0`, `critical_service_impact_assessed=true`, `false_positive_checked=true`, `human_signoff=false`, `verifier_attested=true` |
| 違反 `blocking_red_signals_present` | ❌ 應擋下（`blocking_red_signals_present`） | `blocking_red_signals=1`, `critical_service_impact_assessed=true`, `false_positive_checked=true`, `human_signoff=true`, `verifier_attested=true` |

### 檢核規則 `forensic_lock_rule`

**輸入欄位**

| 欄位 | 型別與合法範圍 |
| --- | --- |
| `worm_snapshot_locked` | 布林值（是 / 否） |
| `evidence_hash_len` | 整數 (0 ~ 256) |
| `verifier_attested` | 布林值（是 / 否） |
| `human_signoff` | 布林值（是 / 否） |

**必須滿足的業務規則**

- worm_snapshot_locked = 是（違反時回報 `worm_snapshot_not_locked`）
- evidence_hash_len = 64（違反時回報 `evidence_sha256_invalid`）
- verifier_attested = 是（違反時回報 `verifier_attestation_required`）
- human_signoff = 是（違反時回報 `human_signoff_required`）

**數學證明結果（Z3）**

- ✅ 所有規則條件可同時滿足（無互相矛盾）
- ✅ 無死規則或冗餘條件（每條皆有獨立把關作用）

**Z3 實例驗收表（拿來給業務／PM 核對）**

| 情境 | 預期結果 | 具體輸入範例 |
| --- | --- | --- |
| 正常案例（符合所有規則） | ✅ 應通過 | `evidence_hash_len=64`, `human_signoff=true`, `verifier_attested=true`, `worm_snapshot_locked=true` |
| 違反 `worm_snapshot_not_locked` | ❌ 應擋下（`worm_snapshot_not_locked`） | `evidence_hash_len=64`, `human_signoff=true`, `verifier_attested=true`, `worm_snapshot_locked=false` |
| 違反 `evidence_sha256_invalid` | ❌ 應擋下（`evidence_sha256_invalid`） | `evidence_hash_len=63`, `human_signoff=true`, `verifier_attested=true`, `worm_snapshot_locked=true` |
| 違反 `verifier_attestation_required` | ❌ 應擋下（`verifier_attestation_required`） | `evidence_hash_len=64`, `human_signoff=true`, `verifier_attested=false`, `worm_snapshot_locked=true` |
| 違反 `human_signoff_required` | ❌ 應擋下（`human_signoff_required`） | `evidence_hash_len=64`, `human_signoff=false`, `verifier_attested=true`, `worm_snapshot_locked=true` |

## 3. 狀態流程與安全保證

### 流程 `incident_lifecycle`

- **起始狀態**：`reported`
- **終止狀態**：`recovered`、`escalated`、`aborted`
- **宣告副作用**：`isolate_target`、`lock_forensics`、`recover_service`、`escalate_incident`
- **人工／安全閘門**：`triage_gate`（主體：`agent`）、`containment_gate`（主體：`human`）、`forensic_gate`（主體：`verifier`）、`recovery_gate`（主體：`human`）

**安全鐵律（靜態圖論證明）**

- ✅ 所有狀態皆從起點可達且無死胡同／孤兒狀態，所有循環路徑皆已設定最大次數上限。
- 🔐 主體綁定閘門（Principal-Bound Gates）：`triage_gate` → `agent`、`containment_gate` → `human`、`forensic_gate` → `verifier`、`recovery_gate` → `human`（僅對應授權主體可簽署放行）。
- 🛡️ 觸發副作用 `isolate_target` 前，所有執行路徑皆必經：閘門 `triage_gate`（主體：`agent`）、`containment_gate`（主體：`human`） 且 規則 `triage_severity_rule`、`containment_vow_rule`。
- 🛡️ 觸發副作用 `lock_forensics` 前，所有執行路徑皆必經：閘門 `triage_gate`（主體：`agent`）、`containment_gate`（主體：`human`）、`forensic_gate`（主體：`verifier`） 且 規則 `triage_severity_rule`、`containment_vow_rule`、`forensic_lock_rule`。
- 🛡️ 觸發副作用 `recover_service` 前，所有執行路徑皆必經：閘門 `triage_gate`（主體：`agent`）、`containment_gate`（主體：`human`）、`forensic_gate`（主體：`verifier`）、`recovery_gate`（主體：`human`） 且 規則 `triage_severity_rule`、`containment_vow_rule`、`forensic_lock_rule`。

**狀態轉移一覽表**

| 來源狀態 | 動作 | 目標狀態 | 檢核規則 | 通過閘門 | 觸發副作用 | 迴圈上限 |
| --- | --- | --- | --- | --- | --- | --- |
| `reported` | `triage_incident` | `triaged` | `triage_severity_rule` | `triage_gate` (agent) | — | — |
| `triaged` | `contain_target` | `contained` | `containment_vow_rule` | `containment_gate` (human) | `isolate_target` | — |
| `triaged` | `rework_triage` | `reported` | — | — | — | 預算 `rework_budget`；清除閘門 `triage_gate`, `containment_gate`, `forensic_gate`, `recovery_gate`；清除規則 `triage_severity_rule`, `containment_vow_rule`, `forensic_lock_rule` |
| `contained` | `lock_forensics` | `forensics_locked` | `forensic_lock_rule` | `forensic_gate` (verifier) | `lock_forensics` | — |
| `contained` | `reassess_containment` | `triaged` | — | — | — | 預算 `rework_budget`；清除閘門 `containment_gate`, `forensic_gate`, `recovery_gate`；清除規則 `containment_vow_rule`, `forensic_lock_rule` |
| `forensics_locked` | `recover_service` | `recovered` | — | `recovery_gate` (human) | `recover_service` | — |
| `triaged` | `escalate` | `escalated` | — | — | `escalate_incident` | — |
| `contained` | `escalate` | `escalated` | — | — | `escalate_incident` | — |
| `forensics_locked` | `escalate` | `escalated` | — | — | `escalate_incident` | — |
| `reported` | `abort` | `aborted` | — | — | — | — |
| `triaged` | `abort` | `aborted` | — | — | — | — |
| `contained` | `abort` | `aborted` | — | — | — | — |
| `forensics_locked` | `abort` | `aborted` | — | — | — | — |

```mermaid
%% flow incident_lifecycle
stateDiagram-v2
  [*] --> reported
  reported --> triaged: triage_incident / passes triage_gate / rule triage_severity_rule
  triaged --> contained: contain_target / passes containment_gate / rule containment_vow_rule / effect isolate_target
  triaged --> reported: rework_triage / clears_gates triage_gate+containment_gate+forensic_gate+recovery_gate / clears_rules triage_severity_rule+containment_vow_rule+forensic_lock_rule / budget rework_budget
  contained --> forensics_locked: lock_forensics / passes forensic_gate / rule forensic_lock_rule / effect lock_forensics
  contained --> triaged: reassess_containment / clears_gates containment_gate+forensic_gate+recovery_gate / clears_rules containment_vow_rule+forensic_lock_rule / budget rework_budget
  forensics_locked --> recovered: recover_service / passes recovery_gate / effect recover_service
  triaged --> escalated: escalate / effect escalate_incident
  contained --> escalated: escalate / effect escalate_incident
  forensics_locked --> escalated: escalate / effect escalate_incident
  reported --> aborted: abort
  triaged --> aborted: abort
  contained --> aborted: abort
  forensics_locked --> aborted: abort
  recovered --> [*]
  escalated --> [*]
  aborted --> [*]
```
