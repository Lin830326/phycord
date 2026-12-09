# 規格驗收說明：phycord_coordinate_omega

- **規格來源**：`coordinate_omega.alang`（模組 `phycord_coordinate_omega`）
- **單元統計**：0 條檢核規則、1 條資料轉換、1 條狀態流程、1 條結晶記憶、1 條多方協定
- **驗證狀態**：✅ 已通過 Z3 數學驗證（含自動實例表）

## 1. 共用型別與值域定義

| 型別名稱 | 定義與合法範圍 |
| --- | --- |
| `NoteCount` | 整數 (0 ~ 100) |
| `FenceCounter` | 整數 (0 ~ 1000000000) |
| `RedSignalCount` | 整數 (0 ~ 100) |
| `PpmValue` | 整數 (0 ~ 1000000) |
| `CoordinateProposal` | 記錄 { module_name: 字串（長度 1 ~ 64）; target_name: 字串（長度 1 ~ 128）; fencing_token: 別名 → `FenceCounter`; conductance_ppm: 別名 → `PpmValue` } |
| `CoordinateReject` | 記錄 { reason_code: 整數 (1 ~ 999); detail: 字串（長度 1 ~ 200） } |
| `CoordinateReceipt` | 記錄 { module_name: 字串（長度 1 ~ 64）; fencing_token: 別名 → `FenceCounter`; spec_sha256: 字串（長度 64 ~ 64） } |

## 2. 商業規則與資料轉換

### 資料轉換 `evaluate_target_conductance`

**輸入欄位**

| 欄位 | 型別與合法範圍 |
| --- | --- |
| `local_opinion` | 主觀邏輯意見 opinion (b, d, u, a ∈ [0..1000000], b+d+u=1000000) |
| `topology_opinion` | 主觀邏輯意見 opinion (b, d, u, a ∈ [0..1000000], b+d+u=1000000) |
| `quorum_op` | 主觀邏輯意見 opinion (b, d, u, a ∈ [0..1000000], b+d+u=1000000) |
| `raw_conductance_ppm` | 整數 (0 ~ 1000000) 〔認知等級：claim〕 |
| `min_conductance_ppm` | 整數 (0 ~ 1000000) |

**必須滿足的業務規則**

- (信任度(quorum_op) ≥ 700000) 且 (無知度(quorum_op) ≤ 200000)（違反時回報 `quorum_confidence_insufficient`）
- raw_conductance_ppm ≥ min_conductance_ppm（違反時回報 `conductance_below_threshold`）

**輸出欄位與計算公式**

| 輸出欄位 | 型別與合法範圍 | 計算／決策邏輯 |
| --- | --- | --- |
| `fused_opinion` | 主觀邏輯意見 opinion (b, d, u, a ∈ [0..1000000], b+d+u=1000000) | 共識融合(local_opinion ⊕ topology_opinion) |
| `expected_prob_ppm` | 整數 (0 ~ 1000000) | 期望機率(主觀意見(b=信任度(quorum_op), d=不信任度(quorum_op), u=無知度(quorum_op), a=500000)) |
| `grounded_conductance_ppm` | 整數 (0 ~ 1000000) | 共識晉升(raw_conductance_ppm; 意見=quorum_op, b≥700000, u≤200000) |
| `adjusted_conductance_ppm` | 整數 (0 ~ 1000000) | 定點比例乘(共識晉升(raw_conductance_ppm; 意見=quorum_op, b≥700000, u≤200000) × 9500 / 10000, round_half_even) |

**輸出後置保證（Ensures）**

- expected_prob_ppm ≥ 信任度(quorum_op)（違反時回報 `expected_prob_ge_belief`）
- adjusted_conductance_ppm ≤ grounded_conductance_ppm（違反時回報 `adjusted_le_grounded`）

**數學證明結果（Z3）**

- ✅ 所有規則條件可同時滿足（無互相矛盾）
- ✅ 無死規則或冗餘條件（每條皆有獨立把關作用）
- ✅ 輸出欄位 `expected_prob_ppm` 經數學證明永遠不超出宣告範圍
- ✅ 輸出欄位 `grounded_conductance_ppm` 經數學證明永遠不超出宣告範圍
- ✅ 輸出欄位 `adjusted_conductance_ppm` 經數學證明永遠不超出宣告範圍
- ✅ 後置條件 `expected_prob_ge_belief` 經數學證明對所有合法輸入皆成立
- ✅ 後置條件 `adjusted_le_grounded` 經數學證明對所有合法輸入皆成立
- ✅ 認知晉升閘門（`quorum`）經 Z3 形式化證明必然滿足
- ✅ 認知晉升閘門（`quorum`）經 Z3 形式化證明必然滿足

**Z3 實例驗收表（拿來給業務／PM 核對）**

| 情境 | 預期結果 | 具體輸入範例 |
| --- | --- | --- |
| 正常案例（符合所有規則） | ✅ 應通過 | `local_opinion={"a":0,"b":1000000,"d":0,"u":0}`, `min_conductance_ppm=0`, `quorum_op={"a":0,"b":700000,"d":300000,"u":0}`, `raw_conductance_ppm=0`, `topology_opinion={"a":0,"b":1000000,"d":0,"u":0}` |
| 違反 `quorum_confidence_insufficient` | ❌ 應擋下（`quorum_confidence_insufficient`） | `local_opinion={"a":0,"b":1000000,"d":0,"u":0}`, `min_conductance_ppm=0`, `quorum_op={"a":0,"b":699999,"d":300001,"u":0}`, `raw_conductance_ppm=0`, `topology_opinion={"a":0,"b":1000000,"d":0,"u":0}` |
| 違反 `conductance_below_threshold` | ❌ 應擋下（`conductance_below_threshold`） | `local_opinion={"a":0,"b":1000000,"d":0,"u":0}`, `min_conductance_ppm=1`, `quorum_op={"a":0,"b":700000,"d":300000,"u":0}`, `raw_conductance_ppm=0`, `topology_opinion={"a":0,"b":1000000,"d":0,"u":0}` |

## 3. 結晶記憶帳本（Memories）

### 記憶 `coordinate_safety_ledger`

- **紀元（epoch）**：`1`
- **父層雜湊（parent_hash）**：`genesis`
- **演化策略（evolution）**：`tighten`

**輸入欄位**

| 欄位 | 型別與合法範圍 |
| --- | --- |
| `active_verified_notes` | 整數 (0 ~ 100) |
| `fencing_token` | 整數 (0 ~ 1000000000) |
| `last_committed_fencing` | 整數 (0 ~ 1000000000) |
| `blocking_red_signals` | 整數 (0 ~ 100) |

**結晶不變量（Invariants 與溯源紀錄）**

- active_verified_notes ≤ 12（違反時回報 `verified_notes_cap_12`） — 已驗證避坑筆記上限鎖定 12 條，防止長對話記憶膨脹與注意力稀釋〔溯源授權：`principal:human:phycord_architect`〕
- fencing_token > last_committed_fencing（違反時回報 `fencing_token_must_increase`） — Fencing Token 必須嚴格大於已提交水位，徹底防堵過期視窗重放與雙腦寫入〔溯源授權：`principal:human:phycord_architect`〕
- blocking_red_signals = 0（違反時回報 `blocking_red_signals_present`） — 座標推進前不得存在未解除之阻斷性紅盾（含上游爆炸半徑傳播）〔溯源授權：`principal:human:phycord_architect`〕

**數學證明結果（Z3）**

- ✅ 所有規則條件可同時滿足（無互相矛盾）
- ✅ 無死規則或冗餘條件（每條皆有獨立把關作用）

**Z3 實例驗收表（拿來給業務／PM 核對）**

| 情境 | 預期結果 | 具體輸入範例 |
| --- | --- | --- |
| 正常案例（符合所有規則） | ✅ 應通過 | `active_verified_notes=0`, `blocking_red_signals=0`, `fencing_token=1`, `last_committed_fencing=0` |
| 違反 `verified_notes_cap_12` | ❌ 應擋下（`verified_notes_cap_12`） | `active_verified_notes=13`, `blocking_red_signals=0`, `fencing_token=1`, `last_committed_fencing=0` |
| 違反 `fencing_token_must_increase` | ❌ 應擋下（`fencing_token_must_increase`） | `active_verified_notes=12`, `blocking_red_signals=0`, `fencing_token=0`, `last_committed_fencing=0` |
| 違反 `blocking_red_signals_present` | ❌ 應擋下（`blocking_red_signals_present`） | `active_verified_notes=12`, `blocking_red_signals=1`, `fencing_token=1`, `last_committed_fencing=0` |

## 4. 狀態流程與安全保證

### 流程 `coordinate_execution_flow`

- **起始狀態**：`idle`
- **終止狀態**：`committed`、`aborted`
- **宣告副作用**：`commit_coordinate_action`
- **人工／安全閘門**：`agent_sense`（主體：`agent`）、`verifier_audit`（主體：`verifier`）、`human_vow`（主體：`human`）

**安全鐵律（靜態圖論證明）**

- ✅ 所有狀態皆從起點可達且無死胡同／孤兒狀態，所有循環路徑皆已設定最大次數上限。
- 🔐 主體綁定閘門（Principal-Bound Gates）：`agent_sense` → `agent`、`verifier_audit` → `verifier`、`human_vow` → `human`（僅對應授權主體可簽署放行）。
- 🛡️ 觸發副作用 `commit_coordinate_action` 前，所有執行路徑皆必經：閘門 `agent_sense`（主體：`agent`）、`verifier_audit`（主體：`verifier`）、`human_vow`（主體：`human`） 且 規則 `coordinate_safety_ledger`。

**狀態轉移一覽表**

| 來源狀態 | 動作 | 目標狀態 | 檢核規則 | 通過閘門 | 觸發副作用 | 迴圈上限 |
| --- | --- | --- | --- | --- | --- | --- |
| `idle` | `sense_and_propose` | `sense_checked` | `coordinate_safety_ledger` | `agent_sense` (agent) | — | — |
| `sense_checked` | `verifier_attest` | `verifier_audited` | — | `verifier_audit` (verifier) | — | — |
| `sense_checked` | `rework_sense` | `idle` | — | — | — | 預算 `rework_budget`；清除閘門 `agent_sense`, `verifier_audit`, `human_vow`；清除規則 `coordinate_safety_ledger` |
| `verifier_audited` | `human_sign_vow` | `human_authorized` | — | `human_vow` (human) | — | — |
| `verifier_audited` | `verifier_reject` | `idle` | — | — | — | 預算 `rework_budget`；清除閘門 `agent_sense`, `verifier_audit`, `human_vow`；清除規則 `coordinate_safety_ledger` |
| `human_authorized` | `commit_action` | `committed` | — | — | `commit_coordinate_action` | — |
| `idle` | `abort` | `aborted` | — | — | — | — |
| `sense_checked` | `abort` | `aborted` | — | — | — | — |
| `verifier_audited` | `abort` | `aborted` | — | — | — | — |
| `human_authorized` | `abort` | `aborted` | — | — | — | — |

```mermaid
%% flow coordinate_execution_flow
stateDiagram-v2
  [*] --> idle
  idle --> sense_checked: sense_and_propose / passes agent_sense / rule coordinate_safety_ledger
  sense_checked --> verifier_audited: verifier_attest / passes verifier_audit
  sense_checked --> idle: rework_sense / clears_gates agent_sense+verifier_audit+human_vow / clears_rules coordinate_safety_ledger / budget rework_budget
  verifier_audited --> human_authorized: human_sign_vow / passes human_vow
  verifier_audited --> idle: verifier_reject / clears_gates agent_sense+verifier_audit+human_vow / clears_rules coordinate_safety_ledger / budget rework_budget
  human_authorized --> committed: commit_action / effect commit_coordinate_action
  idle --> aborted: abort
  sense_checked --> aborted: abort
  verifier_audited --> aborted: abort
  human_authorized --> aborted: abort
  committed --> [*]
  aborted --> [*]
```

## 5. 多方會話協定（Protocols）

### 協定 `coordinate_swarm_handover`

- **參與角色**：`coordinator_agent`、`audit_verifier`、`human_approver`
- **協商預算**：`max_turns`（上限 6 次）
- **逾時限制（deadline_ms）**：`30000 ms`
- **安全保證**：✅ 已通過 MPST 因果可實現性檢查（無分散式死鎖）與有界迴圈驗證。

```mermaid
sequenceDiagram
  participant coordinator_agent
  participant audit_verifier
  participant human_approver
  coordinator_agent->>audit_verifier: s1: ProposeExecution (CoordinateProposal) [rule: coordinate_safety_ledger]
  alt audit_verifier: attest
    audit_verifier->>human_approver: s2: AttestProposal (CoordinateProposal)
    human_approver->>coordinator_agent: s3: IssueCapability (CoordinateReceipt)
  else audit_verifier: rework
    audit_verifier->>coordinator_agent: s_rework: RejectForRework (CoordinateReject)
    loop back to s1 [budget: max_turns]
      Note over coordinator_agent,human_approver: 回到步驟 s1（預算：max_turns）
    end
  else audit_verifier: abort
    audit_verifier->>coordinator_agent: s_abort: AbortExecution (CoordinateReject)
  end
```
