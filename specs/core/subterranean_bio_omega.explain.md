# 規格驗收說明：phycord_subterranean_bio_omega

- **規格來源**：`subterranean_bio_omega.alang`（模組 `phycord_subterranean_bio_omega`）
- **單元統計**：0 條檢核規則、1 條資料轉換、1 條狀態流程、1 條結晶記憶
- **驗證狀態**：✅ 已通過 Z3 數學驗證（含自動實例表）

## 1. 共用型別與值域定義

| 型別名稱 | 定義與合法範圍 |
| --- | --- |
| `Ppm` | 整數 (0 ~ 1000000) |
| `SignedPpm` | 整數 (-1000000 ~ 1000000) |
| `StepCount` | 整數 (0 ~ 10000) |
| `RedCount` | 整數 (0 ~ 1000) |

## 2. 商業規則與資料轉換

### 資料轉換 `compute_gradient_policy`

**輸入欄位**

| 欄位 | 型別與合法範圍 |
| --- | --- |
| `depth_ppm` | 整數 (0 ~ 1000000) |
| `co2_ppm` | 整數 (0 ~ 1000000) |
| `thermal_churn_ppm` | 整數 (0 ~ 1000000) |

**必須滿足的業務規則**

- （無額外前置條件）

**輸出欄位與計算公式**

| 輸出欄位 | 型別與合法範圍 | 計算／決策邏輯 |
| --- | --- | --- |
| `effective_prior_ppm` | 整數 (0 ~ 1000000) | 500000 - 定點比例乘(depth_ppm × 300000 / 1000000, round_half_even) |
| `min_required_conductance_ppm` | 整數 (0 ~ 1000000) | 600000 + 定點比例乘(depth_ppm × 300000 / 1000000, round_half_even) |

**輸出後置保證（Ensures）**

- (effective_prior_ppm ≥ 200000) 且 (effective_prior_ppm ≤ 500000)（違反時回報 `prior_bounded`）
- (min_required_conductance_ppm ≥ 600000) 且 (min_required_conductance_ppm ≤ 900000)（違反時回報 `conductance_floor_bounded`）

**數學證明結果（Z3）**

- ✅ 所有規則條件可同時滿足（無互相矛盾）
- ✅ 輸出欄位 `effective_prior_ppm` 經數學證明永遠不超出宣告範圍
- ✅ 輸出欄位 `min_required_conductance_ppm` 經數學證明永遠不超出宣告範圍
- ✅ 後置條件 `prior_bounded` 經數學證明對所有合法輸入皆成立
- ✅ 後置條件 `conductance_floor_bounded` 經數學證明對所有合法輸入皆成立

**Z3 實例驗收表（拿來給業務／PM 核對）**

| 情境 | 預期結果 | 具體輸入範例 |
| --- | --- | --- |
| 正常案例（符合所有規則） | ✅ 應通過 | `co2_ppm=0`, `depth_ppm=0`, `thermal_churn_ppm=0` |

## 3. 結晶記憶帳本（Memories）

### 記憶 `subterranean_safety_invariants`

- **紀元（epoch）**：`1`
- **父層雜湊（parent_hash）**：`genesis`
- **演化策略（evolution）**：`tighten`

**輸入欄位**

| 欄位 | 型別與合法範圍 |
| --- | --- |
| `azimuth_alignment_ppm` | 整數 (-1000000 ~ 1000000) |
| `tortuosity_straightness_ppm` | 整數 (0 ~ 1000000) |
| `step_count` | 整數 (0 ~ 10000) |
| `co2_concentration_ppm` | 整數 (0 ~ 1000000) |
| `seismic_amplitude_ppm` | 整數 (0 ~ 1000000) |
| `blocking_red_signals` | 整數 (0 ~ 1000) |

**結晶不變量（Invariants 與溯源紀錄）**

- blocking_red_signals = 0（違反時回報 `zero_blocking_red_shields`） — 直接或上游拓撲爆炸半徑內不得存在任何未解除之已驗證紅盾〔溯源授權：`principal:human:phycord_architect`〕
- seismic_amplitude_ppm < 800000（違反時回報 `golden_mole_seismic_resonance_guard`） — 金鼴低頻震動波場振幅達 800,000 PPM 代表多路下游微震建設性共振，強制先期避險隔離〔溯源授權：`principal:human:phycord_architect`〕
- co2_concentration_ppm < 850000（違反時回報 `termite_co2_suffocation_guard`） — 白蟻巢室 CO2 併發爭用濃度達 850,000 PPM 時啟動通風背壓，阻斷新不可逆寫入〔溯源授權：`principal:human:phycord_architect`〕
- 若 (step_count ≥ 3) 則 (tortuosity_straightness_ppm ≥ 200000)（違反時回報 `vestibular_anti_oscillation_guard`） — 歐洲鼴鼠路徑整合防鬼打牆：達 3 步以上且直線效率低於 0.20 判定為極限環震盪〔溯源授權：`principal:human:phycord_architect`〕
- azimuth_alignment_ppm ≥ 750000（違反時回報 `spalax_geomagnetic_axis_guard`） — 盲鼴鼠地磁方位角對齊度低於 0.75 時禁止主幹道不可逆提交，須先執行切回校準〔溯源授權：`principal:human:phycord_architect`〕

**數學證明結果（Z3）**

- ✅ 所有規則條件可同時滿足（無互相矛盾）
- ✅ 無死規則或冗餘條件（每條皆有獨立把關作用）

**Z3 實例驗收表（拿來給業務／PM 核對）**

| 情境 | 預期結果 | 具體輸入範例 |
| --- | --- | --- |
| 正常案例（符合所有規則） | ✅ 應通過 | `azimuth_alignment_ppm=750000`, `blocking_red_signals=0`, `co2_concentration_ppm=0`, `seismic_amplitude_ppm=0`, `step_count=0`, `tortuosity_straightness_ppm=0` |
| 違反 `zero_blocking_red_shields` | ❌ 應擋下（`zero_blocking_red_shields`） | `azimuth_alignment_ppm=750000`, `blocking_red_signals=1`, `co2_concentration_ppm=0`, `seismic_amplitude_ppm=0`, `step_count=0`, `tortuosity_straightness_ppm=0` |
| 違反 `golden_mole_seismic_resonance_guard` | ❌ 應擋下（`golden_mole_seismic_resonance_guard`） | `azimuth_alignment_ppm=750000`, `blocking_red_signals=0`, `co2_concentration_ppm=0`, `seismic_amplitude_ppm=800000`, `step_count=0`, `tortuosity_straightness_ppm=0` |
| 違反 `termite_co2_suffocation_guard` | ❌ 應擋下（`termite_co2_suffocation_guard`） | `azimuth_alignment_ppm=750000`, `blocking_red_signals=0`, `co2_concentration_ppm=850000`, `seismic_amplitude_ppm=799999`, `step_count=0`, `tortuosity_straightness_ppm=0` |
| 違反 `vestibular_anti_oscillation_guard` | ❌ 應擋下（`vestibular_anti_oscillation_guard`） | `azimuth_alignment_ppm=750000`, `blocking_red_signals=0`, `co2_concentration_ppm=849999`, `seismic_amplitude_ppm=799999`, `step_count=3`, `tortuosity_straightness_ppm=0` |
| 違反 `spalax_geomagnetic_axis_guard` | ❌ 應擋下（`spalax_geomagnetic_axis_guard`） | `azimuth_alignment_ppm=749999`, `blocking_red_signals=0`, `co2_concentration_ppm=849999`, `seismic_amplitude_ppm=799999`, `step_count=2`, `tortuosity_straightness_ppm=0` |

## 4. 狀態流程與安全保證

### 流程 `subterranean_navigation_flow`

- **起始狀態**：`nest_origin`
- **終止狀態**：`crystallized_commit`、`aborted`
- **宣告副作用**：`commit_irreversible_excavation`、`promote_branch_to_highway`
- **人工／安全閘門**：`proprioceptive_fix`（主體：`verifier`）、`geomagnetic_lock`（主體：`agent`）、`human_threshold_vow`（主體：`human`）

**安全鐵律（靜態圖論證明）**

- ✅ 所有狀態皆從起點可達且無死胡同／孤兒狀態，所有循環路徑皆已設定最大次數上限。
- 🔐 主體綁定閘門（Principal-Bound Gates）：`proprioceptive_fix` → `verifier`、`geomagnetic_lock` → `agent`、`human_threshold_vow` → `human`（僅對應授權主體可簽署放行）。
- 🛡️ 觸發副作用 `commit_irreversible_excavation` 前，所有執行路徑皆必經：閘門 `geomagnetic_lock`（主體：`agent`）、`proprioceptive_fix`（主體：`verifier`）、`human_threshold_vow`（主體：`human`） 且 規則 `subterranean_safety_invariants`。
- 🛡️ 觸發副作用 `promote_branch_to_highway` 前，所有執行路徑皆必經：閘門 `geomagnetic_lock`（主體：`agent`）、`proprioceptive_fix`（主體：`verifier`） 且 規則 `subterranean_safety_invariants`。

**狀態轉移一覽表**

| 來源狀態 | 動作 | 目標狀態 | 檢核規則 | 通過閘門 | 觸發副作用 | 迴圈上限 |
| --- | --- | --- | --- | --- | --- | --- |
| `nest_origin` | `align_geomagnetic_axis` | `highway_cruising` | `subterranean_safety_invariants` | `geomagnetic_lock` (agent) | — | — |
| `highway_cruising` | `fork_foraging_tunnel` | `foraging_branch` | — | — | — | 預算 `branch_forage_budget` |
| `foraging_branch` | `gopher_reverse_backtrack` | `highway_cruising` | — | — | — | — |
| `foraging_branch` | `merge_verified_forage` | `highway_cruising` | `subterranean_safety_invariants` | `proprioceptive_fix` (verifier) | `promote_branch_to_highway` | — |
| `highway_cruising` | `enter_obstacle_detour` | `obstacle_detour` | — | — | — | 預算 `detour_budget`；清除閘門 `geomagnetic_lock`, `proprioceptive_fix`, `human_threshold_vow`；清除規則 `subterranean_safety_invariants` |
| `obstacle_detour` | `reacquire_magnetic_axis` | `spalax_snapback_ready` | `subterranean_safety_invariants` | `geomagnetic_lock` (agent) | — | — |
| `spalax_snapback_ready` | `verifier_landmark_rezero` | `highway_cruising` | — | `proprioceptive_fix` (verifier) | — | — |
| `highway_cruising` | `trigger_seismic_shelter` | `seismic_quarantine` | — | — | — | 預算 `seismic_shelter_budget`；清除閘門 `proprioceptive_fix`, `human_threshold_vow`；清除規則 `subterranean_safety_invariants` |
| `seismic_quarantine` | `clear_seismic_resonance` | `highway_cruising` | `subterranean_safety_invariants` | `proprioceptive_fix` (verifier) | — | — |
| `highway_cruising` | `attest_and_authorize` | `human_vow_authorized` | `subterranean_safety_invariants` | `proprioceptive_fix` (verifier), `human_threshold_vow` (human) | — | — |
| `human_vow_authorized` | `commit_excavation` | `crystallized_commit` | — | — | `commit_irreversible_excavation` | — |
| `nest_origin` | `abort` | `aborted` | — | — | — | — |
| `highway_cruising` | `abort` | `aborted` | — | — | — | — |
| `foraging_branch` | `abort` | `aborted` | — | — | — | — |
| `obstacle_detour` | `abort` | `aborted` | — | — | — | — |
| `spalax_snapback_ready` | `abort` | `aborted` | — | — | — | — |
| `seismic_quarantine` | `abort` | `aborted` | — | — | — | — |
| `human_vow_authorized` | `abort` | `aborted` | — | — | — | — |

```mermaid
%% flow subterranean_navigation_flow
stateDiagram-v2
  [*] --> nest_origin
  nest_origin --> highway_cruising: align_geomagnetic_axis / passes geomagnetic_lock / rule subterranean_safety_invariants
  highway_cruising --> foraging_branch: fork_foraging_tunnel / budget branch_forage_budget
  foraging_branch --> highway_cruising: gopher_reverse_backtrack
  foraging_branch --> highway_cruising: merge_verified_forage / passes proprioceptive_fix / rule subterranean_safety_invariants / effect promote_branch_to_highway
  highway_cruising --> obstacle_detour: enter_obstacle_detour / clears_gates geomagnetic_lock+proprioceptive_fix+human_threshold_vow / clears_rules subterranean_safety_invariants / budget detour_budget
  obstacle_detour --> spalax_snapback_ready: reacquire_magnetic_axis / passes geomagnetic_lock / rule subterranean_safety_invariants
  spalax_snapback_ready --> highway_cruising: verifier_landmark_rezero / passes proprioceptive_fix
  highway_cruising --> seismic_quarantine: trigger_seismic_shelter / clears_gates proprioceptive_fix+human_threshold_vow / clears_rules subterranean_safety_invariants / budget seismic_shelter_budget
  seismic_quarantine --> highway_cruising: clear_seismic_resonance / passes proprioceptive_fix / rule subterranean_safety_invariants
  highway_cruising --> human_vow_authorized: attest_and_authorize / passes proprioceptive_fix+human_threshold_vow / rule subterranean_safety_invariants
  human_vow_authorized --> crystallized_commit: commit_excavation / effect commit_irreversible_excavation
  nest_origin --> aborted: abort
  highway_cruising --> aborted: abort
  foraging_branch --> aborted: abort
  obstacle_detour --> aborted: abort
  spalax_snapback_ready --> aborted: abort
  seismic_quarantine --> aborted: abort
  human_vow_authorized --> aborted: abort
  crystallized_commit --> [*]
  aborted --> [*]
```
