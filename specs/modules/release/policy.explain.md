# 規格驗收說明：phycord_module_release

- **規格來源**：`policy.alang`（模組 `phycord_module_release`）
- **單元統計**：4 條檢核規則、0 條資料轉換、1 條狀態流程
- **驗證狀態**：✅ 已通過 Z3 數學驗證（含自動實例表）

## 1. 共用型別與值域定義

| 型別名稱 | 定義與合法範圍 |
| --- | --- |
| `FailedTestCount` | 整數 (0 ~ 10000) |
| `RedSignalCount` | 整數 (0 ~ 100) |

## 2. 商業規則與資料轉換

### 檢核規則 `test_pass_rule`

**輸入欄位**

| 欄位 | 型別與合法範圍 |
| --- | --- |
| `tests_passed` | 布林值（是 / 否） |
| `failed_tests` | 整數 (0 ~ 10000) |

**必須滿足的業務規則**

- tests_passed = 是（違反時回報 `tests_not_passed`）
- failed_tests = 0（違反時回報 `failed_tests_nonzero`）

**數學證明結果（Z3）**

- ✅ 所有規則條件可同時滿足（無互相矛盾）
- ✅ 無死規則或冗餘條件（每條皆有獨立把關作用）

**Z3 實例驗收表（拿來給業務／PM 核對）**

| 情境 | 預期結果 | 具體輸入範例 |
| --- | --- | --- |
| 正常案例（符合所有規則） | ✅ 應通過 | `failed_tests=0`, `tests_passed=true` |
| 違反 `tests_not_passed` | ❌ 應擋下（`tests_not_passed`） | `failed_tests=0`, `tests_passed=false` |
| 違反 `failed_tests_nonzero` | ❌ 應擋下（`failed_tests_nonzero`） | `failed_tests=1`, `tests_passed=true` |

### 檢核規則 `pr_ci_rule`

**輸入欄位**

| 欄位 | 型別與合法範圍 |
| --- | --- |
| `ci_green` | 布林值（是 / 否） |
| `head_sha_matched` | 布林值（是 / 否） |

**必須滿足的業務規則**

- ci_green = 是（違反時回報 `ci_not_green`）
- head_sha_matched = 是（違反時回報 `head_sha_mismatch`）

**數學證明結果（Z3）**

- ✅ 所有規則條件可同時滿足（無互相矛盾）
- ✅ 無死規則或冗餘條件（每條皆有獨立把關作用）

**Z3 實例驗收表（拿來給業務／PM 核對）**

| 情境 | 預期結果 | 具體輸入範例 |
| --- | --- | --- |
| 正常案例（符合所有規則） | ✅ 應通過 | `ci_green=true`, `head_sha_matched=true` |
| 違反 `ci_not_green` | ❌ 應擋下（`ci_not_green`） | `ci_green=false`, `head_sha_matched=true` |
| 違反 `head_sha_mismatch` | ❌ 應擋下（`head_sha_mismatch`） | `ci_green=true`, `head_sha_matched=false` |

### 檢核規則 `deploy_vow_rule`

**輸入欄位**

| 欄位 | 型別與合法範圍 |
| --- | --- |
| `human_signoff` | 布林值（是 / 否） |
| `maintenance_approved` | 布林值（是 / 否） |
| `traffic_drained` | 布林值（是 / 否） |
| `backup_verified` | 布林值（是 / 否） |
| `blocking_red_signals` | 整數 (0 ~ 100) |

**必須滿足的業務規則**

- human_signoff = 是（違反時回報 `human_signoff_required`）
- maintenance_approved = 是（違反時回報 `maintenance_approval_required`）
- traffic_drained = 是（違反時回報 `traffic_not_drained`）
- backup_verified = 是（違反時回報 `backup_not_verified`）
- blocking_red_signals = 0（違反時回報 `blocking_red_signals_present`）

**數學證明結果（Z3）**

- ✅ 所有規則條件可同時滿足（無互相矛盾）
- ✅ 無死規則或冗餘條件（每條皆有獨立把關作用）

**Z3 實例驗收表（拿來給業務／PM 核對）**

| 情境 | 預期結果 | 具體輸入範例 |
| --- | --- | --- |
| 正常案例（符合所有規則） | ✅ 應通過 | `backup_verified=true`, `blocking_red_signals=0`, `human_signoff=true`, `maintenance_approved=true`, `traffic_drained=true` |
| 違反 `human_signoff_required` | ❌ 應擋下（`human_signoff_required`） | `backup_verified=true`, `blocking_red_signals=0`, `human_signoff=false`, `maintenance_approved=true`, `traffic_drained=true` |
| 違反 `maintenance_approval_required` | ❌ 應擋下（`maintenance_approval_required`） | `backup_verified=true`, `blocking_red_signals=0`, `human_signoff=true`, `maintenance_approved=false`, `traffic_drained=true` |
| 違反 `traffic_not_drained` | ❌ 應擋下（`traffic_not_drained`） | `backup_verified=true`, `blocking_red_signals=0`, `human_signoff=true`, `maintenance_approved=true`, `traffic_drained=false` |
| 違反 `backup_not_verified` | ❌ 應擋下（`backup_not_verified`） | `backup_verified=false`, `blocking_red_signals=0`, `human_signoff=true`, `maintenance_approved=true`, `traffic_drained=true` |
| 違反 `blocking_red_signals_present` | ❌ 應擋下（`blocking_red_signals_present`） | `backup_verified=true`, `blocking_red_signals=1`, `human_signoff=true`, `maintenance_approved=true`, `traffic_drained=true` |

### 檢核規則 `rollback_rule`

**輸入欄位**

| 欄位 | 型別與合法範圍 |
| --- | --- |
| `snapshot_available` | 布林值（是 / 否） |
| `deploy_failed_or_aborted` | 布林值（是 / 否） |

**必須滿足的業務規則**

- snapshot_available = 是（違反時回報 `snapshot_unavailable`）
- deploy_failed_or_aborted = 是（違反時回報 `rollback_not_triggered`）

**數學證明結果（Z3）**

- ✅ 所有規則條件可同時滿足（無互相矛盾）
- ✅ 無死規則或冗餘條件（每條皆有獨立把關作用）

**Z3 實例驗收表（拿來給業務／PM 核對）**

| 情境 | 預期結果 | 具體輸入範例 |
| --- | --- | --- |
| 正常案例（符合所有規則） | ✅ 應通過 | `deploy_failed_or_aborted=true`, `snapshot_available=true` |
| 違反 `snapshot_unavailable` | ❌ 應擋下（`snapshot_unavailable`） | `deploy_failed_or_aborted=true`, `snapshot_available=false` |
| 違反 `rollback_not_triggered` | ❌ 應擋下（`rollback_not_triggered`） | `deploy_failed_or_aborted=false`, `snapshot_available=true` |

## 3. 狀態流程與安全保證

### 流程 `release_lifecycle`

- **起始狀態**：`draft`
- **終止狀態**：`verified`、`rolled_back`、`aborted`
- **宣告副作用**：`merge_to_main`、`deploy_prod`、`rollback_prod`
- **人工／安全閘門**：`tests_gate`、`ci_gate`、`signoff_gate`、`drain_gate`

**安全鐵律（靜態圖論證明）**

- ✅ 所有狀態皆從起點可達且無死胡同／孤兒狀態，所有循環路徑皆已設定最大次數上限。
- 🛡️ 觸發副作用 `merge_to_main` 前，所有執行路徑皆必經：閘門 `tests_gate`、`ci_gate` 且 規則 `test_pass_rule`、`pr_ci_rule`。
- 🛡️ 觸發副作用 `deploy_prod` 前，所有執行路徑皆必經：閘門 `tests_gate`、`ci_gate`、`signoff_gate`、`drain_gate` 且 規則 `test_pass_rule`、`pr_ci_rule`、`deploy_vow_rule`。
- 🛡️ 觸發副作用 `rollback_prod` 前，所有執行路徑皆必經：閘門 `drain_gate` 且 規則 `rollback_rule`。

**狀態轉移一覽表**

| 來源狀態 | 動作 | 目標狀態 | 檢核規則 | 通過閘門 | 觸發副作用 | 迴圈上限 |
| --- | --- | --- | --- | --- | --- | --- |
| `draft` | `pass_tests` | `tested` | `test_pass_rule` | `tests_gate` | — | — |
| `tested` | `rework_tests` | `draft` | — | — | — | 預算 `fix_cycle`；清除閘門 `tests_gate`, `ci_gate`, `signoff_gate`, `drain_gate`；清除規則 `test_pass_rule`, `pr_ci_rule`, `deploy_vow_rule` |
| `tested` | `pass_ci` | `pr_ci_passed` | `pr_ci_rule` | `ci_gate` | — | — |
| `pr_ci_passed` | `rework_pr` | `draft` | — | — | — | 預算 `fix_cycle`；清除閘門 `tests_gate`, `ci_gate`, `signoff_gate`, `drain_gate`；清除規則 `test_pass_rule`, `pr_ci_rule`, `deploy_vow_rule` |
| `pr_ci_passed` | `merge_main` | `merged_main` | — | — | `merge_to_main` | — |
| `merged_main` | `deploy_prod` | `prod_deployed` | `deploy_vow_rule` | `signoff_gate`, `drain_gate` | `deploy_prod` | — |
| `prod_deployed` | `verify_prod` | `verified` | — | — | — | — |
| `prod_deployed` | `rollback_prod` | `rolled_back` | `rollback_rule` | — | `rollback_prod` | — |
| `draft` | `abort` | `aborted` | — | — | — | — |
| `tested` | `abort` | `aborted` | — | — | — | — |
| `pr_ci_passed` | `abort` | `aborted` | — | — | — | — |
| `merged_main` | `abort` | `aborted` | — | — | — | — |

```mermaid
%% flow release_lifecycle
stateDiagram-v2
  [*] --> draft
  draft --> tested: pass_tests / passes tests_gate / rule test_pass_rule
  tested --> draft: rework_tests / clears_gates tests_gate+ci_gate+signoff_gate+drain_gate / clears_rules test_pass_rule+pr_ci_rule+deploy_vow_rule / budget fix_cycle
  tested --> pr_ci_passed: pass_ci / passes ci_gate / rule pr_ci_rule
  pr_ci_passed --> draft: rework_pr / clears_gates tests_gate+ci_gate+signoff_gate+drain_gate / clears_rules test_pass_rule+pr_ci_rule+deploy_vow_rule / budget fix_cycle
  pr_ci_passed --> merged_main: merge_main / effect merge_to_main
  merged_main --> prod_deployed: deploy_prod / passes signoff_gate+drain_gate / rule deploy_vow_rule / effect deploy_prod
  prod_deployed --> verified: verify_prod
  prod_deployed --> rolled_back: rollback_prod / rule rollback_rule / effect rollback_prod
  draft --> aborted: abort
  tested --> aborted: abort
  pr_ci_passed --> aborted: abort
  merged_main --> aborted: abort
  verified --> [*]
  rolled_back --> [*]
  aborted --> [*]
```
