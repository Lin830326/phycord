# 企業資安事件處置維度（sec_incident）作業手冊

本手冊僅提供各階段最小必要操作指引；隔離防誤殺與 WORM 鑑識證據鎖定由 `policy.alang`（A-Lang + Z3）強制把關。

<!-- stage:reported -->
## 階段：reported（事件通報與初始研判）
1. 確認告警來源、受影響資產清單與初步侵害指標（IOC），嚴禁未經研判直接刪除或重建主機。
2. 執行 `phycord sense --module sec_incident` 檢視目標節點訊號與拓撲依賴關係。
3. 完成分級研判後執行：`phycord gate --run-id <run-id> --action triage_incident --params-json '{"severity_level":3,"affected_assets":2,"iocs_verified":true,"blast_scope_mapped":true}'` 推進至 `triaged`；若確認為誤報可執行 `abort`。
<!-- /stage:reported -->

<!-- stage:triaged -->
## 階段：triaged（隔離與封鎖憑證前防誤殺檢查）
1. 執行隔離前必須完成防誤殺複核（`false_positive_checked=true`）與核心服務影響評估（`critical_service_impact_assessed=true`），並取得驗證者背書與人工簽核。
2. 確認直接紅盾與上游紅盾均為 `0`。
3. 執行隔離過閘（須附人工 Capability Token）：`phycord gate --run-id <run-id> --action contain_target --capability-token <human_cap> --idempotency-key <key> --params-json '{"false_positive_checked":true,"critical_service_impact_assessed":true,"verifier_attested":true,"human_signoff":true}'` 推進至 `contained`。
4. 若需重新研判執行 `rework_triage` 退回 `reported`；若超出現有處置權限執行 `escalate` 升級。
<!-- /stage:triaged -->

<!-- stage:contained -->
## 階段：contained（WORM 鑑識快照與證據鎖定）
1. 在銷毀、重置或復原任何受駭容器／節點前，必須先完成不可變 WORM 鑑識快照（`worm_snapshot_locked=true`）並計算 64 位 SHA-256 證據雜湊（`evidence_hash_len=64`）。
2. 取得驗證者與人工授權後執行：`phycord gate --run-id <run-id> --action lock_forensics --capability-token <verifier_cap> --idempotency-key <key> --params-json '{"worm_snapshot_locked":true,"evidence_hash_len":64,"verifier_attested":true,"human_signoff":true}'` 推進至 `forensics_locked`。
3. 若須重評隔離範圍執行 `reassess_containment`；若事態擴大執行 `escalate`。
<!-- /stage:contained -->

<!-- stage:forensics_locked -->
## 階段：forensics_locked（證據已封存，準備服務復原）
1. 核對 WORM 鑑識快照雜湊與憑證撤銷狀態，確認安全風險已根除且無殘留紅盾。
2. 取得人工授權執行復原：`phycord gate --run-id <run-id> --action recover_service --capability-token <human_cap> --idempotency-key <key>` 推進至 `recovered`；或依權責執行 `escalate` / `abort`。
<!-- /stage:forensics_locked -->

<!-- stage:recovered -->
## 階段：recovered（服務已安全復原）
1. 資安事件已完成隔離、WORM 鑑識留存與服務復原結案。
2. 請將根因與防禦經驗透過 `phycord note --module sec_incident --content "..."` 提交避坑筆記待審，並以 `phycord mark` 更新目標訊號。
<!-- /stage:recovered -->

<!-- stage:escalated -->
## 階段：escalated（已升級至高階應變小組）
1. 事件已升級交由高階資安應變（CSIRT）與決策主管接手，保留現行隔離與證據狀態。
2. 使用 `phycord mark --module sec_incident --target <target> --symbol x --note "..."` 標記紅盾並送審，待結案後再由人工 `resolve`。
<!-- /stage:escalated -->

<!-- stage:aborted -->
## 階段：aborted（事件處置已中止）
1. 本次資安處置流程已中止（例如確認為測試演練或誤報）。
2. 如需紀錄告警雜訊，可使用 `phycord mark --symbol ~` 或 `-` 記錄摩擦訊號。
<!-- /stage:aborted -->
