---
name: phycord
description: Phycord v3.0 仿生地下空間導航、黏菌座標與零信任硬閘門實戰作業技能。僅在執行跨視窗／多步驟之「軟體發版（release）」、「企業資料 ETL（data_etl）」、「資安事件隔離與鑑識（sec_incident）」或「基礎設施變更（infra_change）」流程時條件觸發；一般閒聊、單純問答、純排版或單檔微調不載入。涵蓋四腦區喚醒（cas-status → focus → sense → navigate → gate → mark/note）、地下生物導航（地磁切回／囊鼠倒車／白蟻梯度／金鼴震動掃描）與 Ed25519 Capability Token ＋ Fencing Token 簽核閉環。
---

# Phycord v3.0 實戰手冊（四腦區喚醒、仿生空間導航與零信任閘門閉環）

## 1. 條件觸發邊界與跨專案呼叫規則

- **必須啟動**：跨視窗／多步驟高風險作業，包含 `release`（測試／PR／正式部署與回滾）、`data_etl`（Schema 漂移／對帳／ODS／DW 落盤）、`sec_incident`（分級／隔離防誤殺／WORM 鑑識鎖定／復原）、`infra_change`（IaC Plan SHA 釘選／graphify 爆炸半徑／維護窗口套用與回滾）。
- **嚴禁載入**：日常閒聊、純概念問答、單一文件閱讀或無狀態小改動，保持上下文精煉。
- **跨專案全域 MCP 鐵則**：呼叫任何 `phycord_*` MCP 工具時，**務必填入 `"workspace": "<當前專案根目錄絕對路徑>"`**（CLI 則帶 `--workspace <路徑>`），確保全域常駐的 `phycord mcp` 嚴格在目標專案的 `os.Root` 沙盒內讀寫 `.phycord/`。
- **開箱即用內嵌規格**：`phycord` 已內嵌官方 v3.0 四大維度 `policy.alang` 與 `RUNBOOK.md`；即使目標專案尚未建立 `specs/modules/` 也能直接執行 `phycord_init_run` / `phycord_focus` / `phycord_gate`（若專案有自訂 `specs/modules/<module>/`，會自動優先讀取工作區版本）。

## 2. 四腦區喚醒閉環（每次跨視窗進場必跑）

1. **小腦喚醒（CAS 結晶記憶）**：
   - CLI：`phycord cas-status`（或 `alang cas status --store .alang-cas`）；MCP：`phycord_cas_status`。
   - 立即讀回 `coordinate_safety_ledger`（筆記上限 ≤ 12、Fencing 單調遞增、紅盾＝0）與各維度最新 Spec Hash，不翻長對話紀錄。
2. **新皮質稀疏激活（Focus）**：
   - 新建流程：`phycord init-run --module <module> --run-id <run-id>`（鎖定 `policy.alang` SHA-256）。
   - 續接或進場：`phycord focus --module <module> [--run-id <run-id>]`（MCP：`phycord_focus`），僅載入當前階段 `RUNBOOK.md` 的 `<!-- stage:<state> -->` 片段與已驗證避坑筆記。
3. **海馬迴拓撲感知（Sense）**：
   - `phycord sense --module <module>`（MCP：`phycord_sense`）。
   - 檢查目標電導率（128-bit 定點主觀邏輯 `OpinionPPM`）、直接紅盾（`x`）與 `graphify-out/graph.json` 上游依賴傳播之 `UpstreamRedSignals` / `BlockingChain`。
4. **前額葉＋前扣帶迴過閘（Gate）**：
   - `phycord gate --run-id <run-id> --action <action> [--params-json '{...}'] [--targets <t>] [--idempotency-key <key>] [--capability-token <phcap_v1_...>]`（MCP：`phycord_gate`）。
   - 若啟用信任庫（`.phycord/trust/keys.json`）或動作需要 `human` / `verifier` 閘門，**AI 絕不可自簽**，必須向對應主體取得合法 `phcap_v1_...` Capability Token 與遞增 `FencingToken`。
5. **仿生地下空間導航（Navigate）**：
   - 地磁錨定與推進：`phycord navigate --op align --run-id <run-id> --targets <t>` / `--op advance`（MCP：`phycord_navigate`），以 128-bit 定點向量防止盲鼴鼠偏離主軸與歐洲鼴鼠極限環鬼打牆。
   - 投機探索與無損回退：嘗試不確定修復前先 `--op fork_branch --branch-id <id>` 建立囊鼠 COW 檢查點；若走入死胡同立即 `--op gopher_backtrack` 零污染還原主幹道狀態與重工預算。
   - 授權磁極旋轉：若 `policy.alang` 經授權收緊演進，透過 `--op rotate_epoch`（搭配 `human`/`verifier` 憑證）平滑遷移在途 Run，避免報廢前置進度。
   - 震動與梯度全圖掃描：不可逆上線前可執行 `--op seismic_scan --module <module>` 確認白蟻 $\text{CO}_2$ 濃度與金鼴低頻震動波場無建設性共振預警。
6. **留痕與避坑沉澱（Mark / Note）**：
   - 順暢、摩擦或有向通道訊號：`phycord mark --module <module> [--from-target <src>] --target <target> [--channel safety|latency|integrity|throughput] --symbol <+|-|x|~|!> [--evidence-hash <sha256>] [--epistemic-tier <tier>] --note "..."`（未帶 `--human-verified` 之紅盾 `x` 強制進 `proposed` 防污染）。
   - 踩坑經驗：`phycord note --module <module> --content "..."`（經人工 `phycord verify --kind note` 後才進入結晶池，上限 12 條）。

## 3. 零信任 Capability Token 簽核閉環

1. **建立信任庫公鑰**（僅在 `.phycord/trust/keys.json` 存公鑰，私鑰由主體自行保管）：
   - `phycord keygen --key-id <id> --role <human|verifier|agent> --actor <name>`（MCP：`phycord_vow_keygen`）。
2. **簽發單次動作憑證**（綁定 `TenantID` / `RunID` / `Module` / `SpecSHA256` / `Action` / `TargetDigest` / 遞增 `FencingToken` 與有效期限）：
   - `phycord sign-vow --key-id <id> --priv-seed <hex> --run-id <run-id> --module <module> --action <action> [--targets <t>]`（MCP：`phycord_vow_sign`）。
3. **過閘驗簽與防重放**：
   - 帶入 `--capability-token <phcap_v1_...>` 執行 `gate`；系統同步校驗 Ed25519 簽章、撤銷日誌新鮮度（Fail-Closed ≤ 500ms）與嚴格單調 `FencingToken`。
   - 同一動作重試時務必重用相同 `--idempotency-key`，避免重複扣減 `rework_budget` / `fix_cycle`。
4. **金鑰／憑證緊急撤銷**：
   - `phycord revoke-vow [--key-id <id>] [--token-id <num>] --reason "..." --actor <name>`（MCP：`phycord_vow_revoke`）。

## 4. 四大企業維度速查

| 維度（`--module`） | 起始狀態 | 核心紅線（A-Lang + Z3） | 終止狀態 |
| :--- | :--- | :--- | :--- |
| `release` | `draft` | 測試全過、CI 綠燈與 SHA 一致、人工簽核／維護窗／排空／備份／零紅盾 | `verified` / `rolled_back` / `aborted` |
| `data_etl` | `draft` | `schema_drift_rule`、筆數與金額零誤差 `balance_reconcile_rule`、人工＋驗證者 `ods_dw_commit_rule` | `dw_published` / `quarantined` / `aborted` |
| `sec_incident` | `reported` | `triage_severity_rule`、防誤殺 `containment_vow_rule`、WORM 鑑識鎖定 `forensic_lock_rule` | `recovered` / `escalated` / `aborted` |
| `infra_change` | `planned` | `plan_pin_rule`（64-hex SHA）、graphify `blast_radius_rule`（零直接／上游紅盾）、維護窗＋備份＋雙簽 `apply_vow_rule` | `verified` / `rolled_back` / `aborted` |
