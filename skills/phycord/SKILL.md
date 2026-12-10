---
name: phycord
description: Phycord v3.1 仿生空間導航、子步驟追蹤、Run 內臨時政策與零信任硬閘門實戰技能。僅在執行跨視窗／多步驟之 release、data_etl、sec_incident 或 infra_change 時觸發；一般閒聊或單檔小改動不載入。
---

# Phycord v3.1 實戰手冊（精簡版）

## 1. 觸發邊界與跨專案鐵則
- **僅在多步驟高風險流程觸發**：`release`、`data_etl`、`sec_incident`、`infra_change`。日常問答與小修改勿載入。
- **跨專案呼叫**：MCP 必帶 `"workspace": "<專案絕對路徑>"`；CLI 帶 `--workspace <路徑>`。`run-id` 支援版本號句點（如 `v1.1.0`）。

## 2. 極簡喚醒與防重複閉環（降低固定 Token）
1. **略過無意義檢查**：工作區**沒有 `.alang-cas/` 時，不要呼叫 `cas-status`**。
2. **稀疏聚焦（`focus` 預設省去完整 history）**：
   - `phycord focus --module <m> [--run-id <id>]`（MCP：`phycord_focus`；需要完整歷史才帶 `--verbose`）。
   - **第一眼必讀最頂端的兩欄**：
     - `actionable_checklist`：包含本 Run 即時生效的 `[RUN_TODO]` 口述政策、已審核 `[VERIFIED]` 與未審核 `[UNVERIFIED]` 做法筆記，全部照辦（不因未審核就忽視口頭政策）。
     - `completed_stage_steps`：本階段已完成子步驟清單（如 `drain`、`backup`），**已完成的子步驟絕不重跑**！
3. **記錄子步驟與口述新政策（立刻生效，不必等人工審核）**：
   - 做完閘門間子步驟立刻記帳：`phycord step --run-id <id> --done <drain|backup|pool_drain>`（或 `phycord mark --run-id <id> --step <name>`）。
   - 使用者口述新限制（例如「部署前必須跑 `security_scan`」）立刻寫入：`phycord step --run-id <id> --todo "BEFORE deploy_prod: run security_scan"`（MCP：`phycord_note{run_todo:true, run_id:..., content:...}`）。
   - 跨週期避坑筆記一律寫成**做法格式**：`phycord note --module <m> --stage <stage> --content "BEFORE <action>: DO <command>"`（不要只寫事後經過）。
4. **拓撲感知與硬閘門執行**：
   - 不可逆操作前跑 `phycord sense --module <m>` 檢查直接／上游紅盾。
   - 過閘同時支援 `--module` 校驗與 `-- <cmd...>` 綁定執行（閘門過了才跑實際部署）：
     `phycord gate --module <m> --run-id <id> --action <act> [--capability-token <token_or_file>] [flags...] -- <deploy_cmd>`
   - **預設零信任**：CLI 與 MCP 對 `human`/`verifier` 動作預設強制驗簽；若工作區尚未建立 `.phycord/trust/keys.json`，會直接回 `trust_store_required` 拒絕，絕不允許代理只帶 `--human-signoff` 過關。失敗時 `error`、`rule_errors`、`missing_flags` 位在 JSON 最前面。
   - MCP `phycord_gate` 僅接受精確參數名（例如 `head_sha_matched`），未知參數會直接報錯並給拼寫提示。
5. **仿生導航與簽核**：
   - 探索高風險修復前用 `phycord navigate --op fork_branch` / `gopher_backtrack`；核發憑證由人類執行 `phycord keygen --out-priv <file>` 與 `phycord sign-vow`。
