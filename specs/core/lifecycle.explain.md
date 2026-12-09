# 規格驗收說明：phycord_core_lifecycle

- **規格來源**：`lifecycle.alang`（模組 `phycord_core_lifecycle`）
- **單元統計**：2 條檢核規則、0 條資料轉換、1 條狀態流程
- **驗證狀態**：✅ 已通過 Z3 數學驗證（含自動實例表）

## 1. 共用型別與值域定義

| 型別名稱 | 定義與合法範圍 |
| --- | --- |
| `AttemptCount` | 整數 (1 ~ 10) |
| `RedSignalCount` | 整數 (0 ~ 100) |

## 2. 商業規則與資料轉換

### 檢核規則 `step_gate_rule`

**輸入欄位**

| 欄位 | 型別與合法範圍 |
| --- | --- |
| `artifacts_valid` | 布林值（是 / 否） |
| `blocking_red_signals` | 整數 (0 ~ 100) |
| `attempt` | 整數 (1 ~ 10) |
| `max_attempts` | 整數 (1 ~ 10) |

**必須滿足的業務規則**

- artifacts_valid = 是（違反時回報 `artifacts_invalid`）
- blocking_red_signals = 0（違反時回報 `blocking_red_signals_present`）
- attempt ≤ max_attempts（違反時回報 `attempt_budget_exceeded`）

**數學證明結果（Z3）**

- ✅ 所有規則條件可同時滿足（無互相矛盾）
- ✅ 無死規則或冗餘條件（每條皆有獨立把關作用）

**Z3 實例驗收表（拿來給業務／PM 核對）**

| 情境 | 預期結果 | 具體輸入範例 |
| --- | --- | --- |
| 正常案例（符合所有規則） | ✅ 應通過 | `artifacts_valid=true`, `attempt=1`, `blocking_red_signals=0`, `max_attempts=1` |
| 違反 `artifacts_invalid` | ❌ 應擋下（`artifacts_invalid`） | `artifacts_valid=false`, `attempt=1`, `blocking_red_signals=0`, `max_attempts=1` |
| 違反 `blocking_red_signals_present` | ❌ 應擋下（`blocking_red_signals_present`） | `artifacts_valid=true`, `attempt=1`, `blocking_red_signals=1`, `max_attempts=1` |
| 違反 `attempt_budget_exceeded` | ❌ 應擋下（`attempt_budget_exceeded`） | `artifacts_valid=true`, `attempt=2`, `blocking_red_signals=0`, `max_attempts=1` |

### 檢核規則 `signoff_policy_rule`

**輸入欄位**

| 欄位 | 型別與合法範圍 |
| --- | --- |
| `requires_human_signoff` | 布林值（是 / 否） |
| `human_signed_off` | 布林值（是 / 否） |
| `spec_hash_matched` | 布林值（是 / 否） |

**必須滿足的業務規則**

- spec_hash_matched = 是（違反時回報 `spec_hash_mismatch`）
- 若 requires_human_signoff 則 human_signed_off（違反時回報 `human_signoff_required`）

**數學證明結果（Z3）**

- ✅ 所有規則條件可同時滿足（無互相矛盾）
- ✅ 無死規則或冗餘條件（每條皆有獨立把關作用）

**Z3 實例驗收表（拿來給業務／PM 核對）**

| 情境 | 預期結果 | 具體輸入範例 |
| --- | --- | --- |
| 正常案例（符合所有規則） | ✅ 應通過 | `human_signed_off=false`, `requires_human_signoff=false`, `spec_hash_matched=true` |
| 違反 `spec_hash_mismatch` | ❌ 應擋下（`spec_hash_mismatch`） | `human_signed_off=false`, `requires_human_signoff=false`, `spec_hash_matched=false` |
| 違反 `human_signoff_required` | ❌ 應擋下（`human_signoff_required`） | `human_signed_off=false`, `requires_human_signoff=true`, `spec_hash_matched=true` |

## 3. 狀態流程與安全保證

### 流程 `sop_lifecycle`

- **起始狀態**：`idle`
- **終止狀態**：`completed`、`aborted`
- **宣告副作用**：`advance_step`、`commit_irreversible`
- **人工／安全閘門**：`step_verified`、`checkpoint_passed`、`human_signoff`

**安全鐵律（靜態圖論證明）**

- ✅ 所有狀態皆從起點可達且無死胡同／孤兒狀態，所有循環路徑皆已設定最大次數上限。
- 🛡️ 觸發副作用 `advance_step` 前，所有執行路徑皆必經：閘門 `step_verified` 且 規則 `step_gate_rule`。
- 🛡️ 觸發副作用 `commit_irreversible` 前，所有執行路徑皆必經：閘門 `step_verified`、`checkpoint_passed`、`human_signoff` 且 規則 `step_gate_rule`、`signoff_policy_rule`。

**狀態轉移一覽表**

| 來源狀態 | 動作 | 目標狀態 | 檢核規則 | 通過閘門 | 觸發副作用 | 迴圈上限 |
| --- | --- | --- | --- | --- | --- | --- |
| `idle` | `start` | `active` | — | — | — | — |
| `active` | `verify_step` | `awaiting_checkpoint` | `step_gate_rule` | `step_verified` | `advance_step` | — |
| `awaiting_checkpoint` | `rework_from_checkpoint` | `active` | — | — | — | 預算 `rework`；清除閘門 `step_verified`, `checkpoint_passed`, `human_signoff`；清除規則 `step_gate_rule`, `signoff_policy_rule` |
| `awaiting_checkpoint` | `pass_checkpoint` | `awaiting_signoff` | — | `checkpoint_passed` | — | — |
| `awaiting_signoff` | `reject_signoff` | `active` | — | — | — | 預算 `rework`；清除閘門 `step_verified`, `checkpoint_passed`, `human_signoff`；清除規則 `step_gate_rule`, `signoff_policy_rule` |
| `awaiting_signoff` | `approve_and_commit` | `completed` | `signoff_policy_rule` | `human_signoff` | `commit_irreversible` | — |
| `active` | `mark_blocked` | `blocked` | — | — | — | — |
| `blocked` | `resume_blocked` | `active` | — | — | — | 5 次 |
| `idle` | `abort` | `aborted` | — | — | — | — |
| `active` | `abort` | `aborted` | — | — | — | — |
| `blocked` | `abort` | `aborted` | — | — | — | — |

```mermaid
%% flow sop_lifecycle
stateDiagram-v2
  [*] --> idle
  idle --> active: start
  active --> awaiting_checkpoint: verify_step / passes step_verified / rule step_gate_rule / effect advance_step
  awaiting_checkpoint --> active: rework_from_checkpoint / clears_gates step_verified+checkpoint_passed+human_signoff / clears_rules step_gate_rule+signoff_policy_rule / budget rework
  awaiting_checkpoint --> awaiting_signoff: pass_checkpoint / passes checkpoint_passed
  awaiting_signoff --> active: reject_signoff / clears_gates step_verified+checkpoint_passed+human_signoff / clears_rules step_gate_rule+signoff_policy_rule / budget rework
  awaiting_signoff --> completed: approve_and_commit / passes human_signoff / rule signoff_policy_rule / effect commit_irreversible
  active --> blocked: mark_blocked
  blocked --> active: resume_blocked / max 5
  idle --> aborted: abort
  active --> aborted: abort
  blocked --> aborted: abort
  completed --> [*]
  aborted --> [*]
```
