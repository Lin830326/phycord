# 企業資料 ETL 維度（data_etl）作業手冊

本手冊僅提供各階段最小必要操作指引；實際閘門、主體不可自簽限制與不可逆副作用由 `policy.alang`（A-Lang + Z3）強制把關。

<!-- stage:draft -->
## 階段：draft（來源檢核與萃取準備）
1. 核對來源資料表結構雜湊與目標表版本，確認無破壞性 Schema 漂移（`schema_hash_matched=true`、`breaking_drift_detected=false`、`target_schema_version >= source_schema_version`）。
2. 先執行 `phycord sense --module data_etl` 確認目標資料庫與管線無阻斷紅盾（`x`）。
3. 執行萃取過閘：`phycord gate --run-id <run-id> --action extract_source --params-json '{"schema_hash_matched":true,"breaking_drift_detected":false,"source_schema_version":1,"target_schema_version":1}'` 推進至 `extracted`；若取消執行 `abort`。
<!-- /stage:draft -->

<!-- stage:extracted -->
## 階段：extracted（筆數與金額零誤差對帳）
1. 由驗證者核對來源與暫存層之筆數差異（`row_count_diff=0`）與金額差異（`amount_diff_cents=0`），確認零誤差對帳完成（`reconcile_verified=true`）。
2. 確認無阻斷紅盾與上游爆炸半徑紅盾。
3. 執行對帳過閘（須附驗證者 Capability Token）：`phycord gate --run-id <run-id> --action validate_reconcile --capability-token <verifier_cap> --params-json '{"row_count_diff":0,"amount_diff_cents":0,"reconcile_verified":true}'` 推進至 `validated`。
4. 若發現來源資料需重新萃取，執行 `rework_extract` 退回 `draft`（扣減 `rework_budget`）；若資料異常須隔離，執行 `quarantine`。
<!-- /stage:extracted -->

<!-- stage:validated -->
## 階段：validated（寫入 ODS 操作資料儲存層）
1. 確認已完成 Schema 與對帳規則檢查，準備寫入不可逆之 ODS 儲存層。
2. 執行 ODS 寫入（須附驗證者 Capability Token 與冪等鍵）：`phycord gate --run-id <run-id> --action load_ods --capability-token <verifier_cap> --idempotency-key <key>` 推進至 `ods_loaded`。
3. 若對帳或品質須重做，執行 `rework_validation` 退回 `draft`；若批次回報異常，執行 `quarantine` 隔離或 `abort` 中止。
<!-- /stage:validated -->

<!-- stage:ods_loaded -->
## 階段：ods_loaded（發佈 DW 資料倉儲前不戰契約）
1. 確認人工簽核（`human_signoff=true`）、驗證者背書（`verifier_attested=true`）與備份快照就緒（`backup_snapshot_ready=true`）。
2. 確認直接紅盾與上游紅盾均為 `0`。
3. 執行 DW 正式發佈（須附人工簽核 Capability Token）：`phycord gate --run-id <run-id> --action publish_dw --capability-token <human_cap> --idempotency-key <key> --params-json '{"human_signoff":true,"verifier_attested":true,"backup_snapshot_ready":true}'` 推進至 `dw_published`；若需隔離或中止，分別執行 `quarantine` 或 `abort`。
<!-- /stage:ods_loaded -->

<!-- stage:dw_published -->
## 階段：dw_published（DW 發佈完成）
1. 本批次 ETL 已完成 ODS 寫入與 DW 正式發佈並結案。
2. 建議使用 `phycord mark --module data_etl --target <target> --symbol + --note "..."` 留下正向留痕，或使用 `phycord note` 提交避坑筆記待審。
<!-- /stage:dw_published -->

<!-- stage:quarantined -->
## 階段：quarantined（異常批次已隔離）
1. 異常資料批次已隔離至隔離區，未污染 DW 正式倉儲。
2. 請使用 `phycord mark --module data_etl --target <target> --symbol x --note "..."` 記錄異常來源（待人工 `verify` 生效，修復後再執行 `resolve`）。
<!-- /stage:quarantined -->

<!-- stage:aborted -->
## 階段：aborted（流程已中止）
1. 本次 ETL 流程已安全中止，未產生 DW 異動。
2. 若因上游依賴阻礙中止，可使用 `phycord mark` 記錄摩擦訊號（`-` 或 `~`）。
<!-- /stage:aborted -->
