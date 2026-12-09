# 基礎設施變更維度（infra_change）作業手冊

本手冊僅提供各階段最小必要操作指引；IaC Plan SHA 釘選、graphify 爆炸半徑限制與維護窗口簽核由 `policy.alang`（A-Lang + Z3）強制把關。

<!-- stage:planned -->
## 階段：planned（IaC Plan 釘選與爆炸半徑檢查）
1. 產出 IaC（Terraform/Bicep）執行計畫並計算 64 位 SHA-256 雜湊，確認無預期外狀態漂移（`plan_sha_matched=true`、`plan_sha_len=64`、`drift_check_passed=true`）。
2. 透過 graphify 拓撲檢查受影響節點數（`impacted_nodes <= max_allowed_nodes`），並執行 `phycord sense --module infra_change` 確認直接紅盾與上游依賴紅盾皆為 `0`。
3. 執行爆炸半徑過閘（須附驗證者 Capability Token）：`phycord gate --run-id <run-id> --action check_blast_radius --capability-token <verifier_cap> --targets <target> --params-json '{"plan_sha_matched":true,"plan_sha_len":64,"drift_check_passed":true,"impacted_nodes":3,"max_allowed_nodes":10}'` 推進至 `blast_checked`；若取消執行 `abort`。
<!-- /stage:planned -->

<!-- stage:blast_checked -->
## 階段：blast_checked（套用金絲雀變更前不戰契約）
1. 確認目前處於核准之維護窗口（`maintenance_window_open=true`）、已完成快照備份驗證（`backup_snapshot_verified=true`），並取得人工簽核與驗證者背書。
2. 再次確認目標與其上游相依節點無新增紅盾。
3. 執行金絲雀套用（須附人工簽核 Capability Token）：`phycord gate --run-id <run-id> --action apply_canary --capability-token <human_cap> --idempotency-key <key> --targets <target> --params-json '{"maintenance_window_open":true,"backup_snapshot_verified":true,"human_signoff":true,"verifier_attested":true}'` 推進至 `canary_applied`。
4. 若需修改 IaC 計畫執行 `rework_plan` 退回 `planned`（扣減 `rework_budget`）；若放棄變更執行 `abort`。
<!-- /stage:blast_checked -->

<!-- stage:canary_applied -->
## 階段：canary_applied（金絲雀觀測與驗證或回滾）
1. 觀測金絲雀節點健康指標、錯誤率、延遲與相依服務狀態。
2. 驗證通過後執行（須附驗證者 Capability Token）：`phycord gate --run-id <run-id> --action verify_infra --capability-token <verifier_cap> --idempotency-key <key>` 推進至 `verified` 完成變更。
3. 若發現異常立即執行：`phycord gate --run-id <run-id> --action rollback_infra --idempotency-key <key>` 回復至變更前快照。
<!-- /stage:canary_applied -->

<!-- stage:verified -->
## 階段：verified（基礎設施變更完成）
1. 變更已通過金絲雀驗證並正式完成。
2. 建議使用 `phycord mark --module infra_change --target <target> --symbol + --note "..."` 記錄順暢軌跡，或使用 `phycord note` 提交避坑筆記待審。
<!-- /stage:verified -->

<!-- stage:rolled_back -->
## 階段：rolled_back（已回滾至安全快照）
1. 確認基礎設施狀態與快照完全回復，並核對相依服務健康。
2. 請使用 `phycord mark --module infra_change --target <target> --symbol x --note "..."` 標記紅盾阻斷（待人工 `verify` 生效；修復後再以 `resolve` 解除）。
<!-- /stage:rolled_back -->

<!-- stage:aborted -->
## 階段：aborted（變更已中止）
1. 本次基礎設施變更已於套用前中止，正式環境未受影響。
2. 若因上游依賴紅盾或維護窗口受阻，可使用 `phycord mark` 記錄冷卻或摩擦訊號。
<!-- /stage:aborted -->
