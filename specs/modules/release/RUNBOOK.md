# 軟體發版維度（release）作業手冊

本手冊僅提供各階段最小必要操作指引；實際閘門與不可逆副作用由 `policy.alang`（A-Lang + Z3）強制把關。

<!-- stage:draft -->
## 階段：draft（開發與單元測試）
1. 確認 `git status` 與目標分支乾淨，只納入本次變更的明確檔案。
2. 執行單元測試與靜態檢查，確認所有測試通過且失敗數為 `0`。
3. 完成後執行 `phycord gate --run-id <run-id> --action pass_tests --tests-passed --failed-tests 0` 推進至 `tested`。
<!-- /stage:draft -->

<!-- stage:tested -->
## 階段：tested（PR 與 CI 驗證）
1. 建立或更新 Pull Request，確認目標為最新 `HEAD` commit SHA。
2. 等待完整 CI pipeline 轉綠，並核對遠端 SHA 與本機一致；完成後執行 `phycord gate --run-id <run-id> --action pass_ci --ci-green --head-sha-matched` 推進至 `pr_ci_passed`。
3. 若 CI 失敗需修改程式碼重測，執行 `phycord gate --run-id <run-id> --action rework_tests` 退回 `draft`（將清除舊閘門憑證並扣減 `fix_cycle` 預算）。
<!-- /stage:tested -->

<!-- stage:pr_ci_passed -->
## 階段：pr_ci_passed（合併 main）
1. 再次確認無未解決的 PR 審查意見；若需退回修改，執行 `phycord gate --run-id <run-id> --action rework_pr`（清除舊憑證並扣減 `fix_cycle` 預算）。
2. 確認合併目標 SHA 正確，執行 `phycord gate --run-id <run-id> --action merge_main` 推進至 `merged_main`。
<!-- /stage:pr_ci_passed -->

<!-- stage:merged_main -->
## 階段：merged_main（正式機部署前不戰契約檢查）
1. 取得人工簽核（`--human-signoff`）與維護窗口核准（`--maintenance-approved`）。
2. 確認在途任務與流量已實際排空（`--traffic-drained`），不可憑推測放行。
3. 確認正式機快照／備份已完成（`--backup-verified`），且 `phycord sense --module release` 無未解除的紅盾（`x`）。
4. 全部備妥後執行 `phycord gate --run-id <run-id> --action deploy_prod --human-signoff --maintenance-approved --traffic-drained --backup-verified` 推進至 `prod_deployed`；若決定取消本次發版，執行 `phycord gate --run-id <run-id> --action abort`。
<!-- /stage:merged_main -->

<!-- stage:prod_deployed -->
## 階段：prod_deployed（上線驗證或回滾）
1. 核對正式機部署版本 SHA、服務健康檢查與核心業務功能。
2. 驗證全部通過後執行 `phycord gate --run-id <run-id> --action verify_prod` 完成發版。
3. 若驗證失敗或發生異常，立即執行 `phycord gate --run-id <run-id> --action rollback_prod --snapshot-available --deploy-failed-or-aborted` 回復至已驗證快照。
<!-- /stage:prod_deployed -->

<!-- stage:verified -->
## 階段：verified（發版完成）
1. 本次發版已通過所有驗證並結案。
2. 建議使用 `phycord mark --module release --target <target> --symbol + --note "..."` 記錄正向訊號，或使用 `phycord note --module release --content "..."` 提交避坑筆記待審。
<!-- /stage:verified -->

<!-- stage:rolled_back -->
## 階段：rolled_back（已回滾）
1. 確認正式機已回復至前一可用快照且服務健康。
2. 使用 `phycord mark --module release --target <target> --symbol x --note "..."` 記錄此次失敗原因（待人工 `verify` 審核；問題修復後再由人工執行 `phycord resolve` 解除紅盾），並提交避坑筆記。
<!-- /stage:rolled_back -->

<!-- stage:aborted -->
## 階段：aborted（已中止）
1. 本次發版流程已明確中止，未變更正式機狀態。
2. 若因外部環境阻礙而中止，可使用 `phycord mark` 記錄環境摩擦訊號（`-` 或 `~`）。
<!-- /stage:aborted -->
