<div align="center">

<p>
  <img src="../../docs/assets/phycord-banner.png" alt="Phycord v2.0 Logo Banner" width="860"/>
</p>

<h1>Phycord v2.0（<code>phycord</code>）</h1>

<p><b>黏菌座標程序性記憶、128-bit 定點主觀邏輯，與 Ed25519 零信任誓約 ＋ A-Lang Ω Z3 硬閘門引擎。</b></p>

<p>
  <a href="../benchmarks/AB_BENCHMARK_REPORT.zh-TW.md"><b>A/B 實測對照報告</b></a>
  ·
  <a href="../../skills/phycord/SKILL.md"><code>SKILL.md</code></a>
  ·
  <a href="../../README.md">English</a>
  ·
  <a href="README.zh-TW.md">繁體中文</a>
</p>

<p>
  <a href="../../specs/core/coordinate_omega.alang"><img src="https://img.shields.io/badge/version-2.0-0b7285" alt="Version 2.0"/></a>
  <a href="../../go.mod"><img src="https://img.shields.io/badge/Go-1.25%2B%20(0%20external%20deps)-00ADD8?logo=go&logoColor=white" alt="Go 1.25+ Zero Deps"/></a>
  <a href="../../internal/mcpserver/mcp.go"><img src="https://img.shields.io/badge/MCP-14%20Built--in%20Tools-1f2937" alt="MCP 14 Built-in Tools"/></a>
  <a href="../../specs/"><img src="https://img.shields.io/badge/A--Lang%20%CE%A9-Z3%20%2B%20Farkas%20Certs-118d4f" alt="A-Lang Omega Z3 + Farkas"/></a>
  <a href="../../specs/modules/"><img src="https://img.shields.io/badge/Dimensions-4%20Enterprise%20Modules-4338ca" alt="4 Enterprise Modules"/></a>
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/%E6%8E%88%E6%AC%8A-MIT%20%2F%20Apache--2.0-3b4248" alt="授權：MIT / Apache-2.0"/></a>
</p>

</div>

---

AI Agent 很擅長讀程式碼與快速探索專案，但只要歷經 **跨視窗交接**、**`/compact` 上下文壓縮** 或 **多代理平行協作**，依然常出現「**失憶重翻全檔**」、「**急著結案跳過人工簽核**」、「**Subagent 回音室重複報錯**」與「**殭屍代理遲到覆蓋最新正式狀態**」等問題。

**Phycord v2.0** 將黏菌環境留痕（Stigmergy）與 **A-Lang Ω v2.2.1 ＋ Z3 形式化狀態機**、**128-bit 定點主觀邏輯** 及 **Ed25519 主體綁定 Capability Token（`phcap_v1_...`）** 整合進單一零依賴 Go 靜態執行檔——同時提供 CLI、**14 支內建工具的 stdio MCP Server** 與 HTTP Gate Server，並以 OS 層級 `os.Root` 沙盒鎖死讀寫邊界。

### 為什麼團隊與 AI Agent 需要 Phycord v2.0

- **終結失憶稅與上下文稀釋（`cas-status` + `focus`）。** `/compact` 或新視窗進場時不必再重讀數十 KB 的全量 Runbook 與歷史日誌；Phycord 先喚醒 `.alang-cas` Merkle 結晶不變量，再精準切出當前 `<!-- stage:<state> -->` 階段指引與已驗證筆記（**體積縮減 `12.07×`**、**無關階段 `0` 洩漏**、`Focus` P50 **`1.82 ms`**）。
- **128-bit 定點主觀邏輯與 3-Hop 拓撲電導（`sense`）。** 五符號（`+` `-` `x` `~` `!`）以純整數查表半衰期衰減與 Jøsang Cumulative Belief Fusion 計算 `OpinionPPM`，透過 `EvidenceHash` 自動壓制回音室重複報錯、將未驗證 AI 紅盾 `x` 隔離於 `proposed` 池防誤殺，並沿 `graphify-out/graph.json` 傳播上游爆炸半徑紅盾。
- **零信任 Ed25519 誓約、單調 Fencing 與 `os.Root` 沙盒（`gate`）。** 啟用 `.phycord/trust/keys.json` 後，高風險不可逆動作（`deploy_prod`、`publish_dw`、`contain_target`、`apply_canary`）物理拒收 Agent 自簽 `--human-signoff` 旗標，強制核對綁定 Scope/SpecSHA256/TargetDigest 之 `phcap_v1_...` 簽章、`≤ 500 ms` Fail-Closed 撤銷新鮮度、單調 `FencingToken`、`IdempotencyKey` 冪等重播與 MVCC `SaveRunCAS`。

---

## 實機 A/B 對照測試：無 Phycord vs. 有 Phycord v2.0

以下所有數據皆由 [`bench/ab/ab_benchmark_test.go`](../../bench/ab/ab_benchmark_test.go)（[`ab_telemetry.json`](../benchmarks/ab_telemetry.json)，Go `1.27.4`、零外部依賴）實機跑出，正面比較 **無 Phycord（純 Markdown 作業手冊＋JSON 狀態＋CLI 旗標）** 與 **有 Phycord v2.0**：

| 對照測試軌道 | 無 Phycord（對照組） | 有 Phycord v2.0（實驗組） | 實測優勢 |
|---|---|---|---|
| **軌道 1 · 跨視窗喚醒上下文體積** | `78,693 B`（`~19,674 tok`，4 維度＋筆記＋歷史） | `6,520 B`（`CAS + Focus + Sense`，`~1,630 tok`） | **縮減 `12.07×`**（單獨 `Focus` 達 **`16.17×`**：`4,868 B`，`P50 1.82 ms`） |
| **軌道 1 · 階段隔離與筆記防膨脹** | 洩漏 `7` 個無關階段 · `20` 條筆記無上限 | **`0` 個無關階段洩漏** · **`12` 條硬上限** | 第 13–20 條共 `8` 條溢位筆記全由 `note_guard` 擋下 |
| **軌道 2 · 狀態機與跨維度規則** | `0 / 8` 結構攔截 | **`8 / 8`（100%）物理阻斷** | 跳關、重工未重測 CI、`fix_cycle` 額度、Spec 漂移、4 維度紅線 |
| **軌道 3 · 主觀邏輯與 2-Hop 拓撲** | `0 / 4` 防護（`0` 筆回音抑制） | **`4 / 4`（100%）防護**（`4/5` 回音抑制） | `db-core -> cache-proxy -> app-api` 連鎖阻斷＋`proposed` 隔離 |
| **軌道 4 · 零信任、Fencing、CAS 與 `os.Root`** | `0 / 8` 防護 | **`8 / 8`（100%）物理擋下**（`Gate P50 7.73 ms`） | Prompt Injection 自簽、提權、撤銷、Fencing、MVCC、`../` 逃逸 |
| **總計（20 項實機治理與對抗探針）** | **`0 / 20`（0% 結構防護）** | **`20 / 20`（100% 物理強制攔截）** | 毫秒級確定性安全護欄 |

<p align="center">
  <img src="../benchmarks/charts/ab_phycord_vs_baseline.zh-TW.svg" alt="無 Phycord vs. 有 Phycord v2.0 實機 A/B 對照測試結果圖" width="880"/>
</p>

完整 20 項探針明細、P50/P95 延遲剖析與誠實方法論說明，請見 [`docs/benchmarks/AB_BENCHMARK_REPORT.zh-TW.md`](../benchmarks/AB_BENCHMARK_REPORT.zh-TW.md) 與 [`ab_telemetry.json`](../benchmarks/ab_telemetry.json)。

---

## 記憶水晶與拓撲座標架構

| 系統分層 | Phycord 對應載體 | 負責任務 | 喚醒與執行方式 |
|---|---|---|---|
| **1. 階段切片層** | `RUNBOOK.md`（`<!-- stage:<state> -->`）、[`SKILL.md`](../../skills/phycord/SKILL.md) | 當前階段指引與已驗證避坑筆記（硬限 `≤ 12` 條） | `phycord focus`（P50 `1.82 ms`） |
| **2. 拓撲與訊號層** | 工作區拓撲 JSON（`graphify-out/graph.json`）＋ `.phycord/signals.jsonl` | 128-bit 主觀邏輯、`EvidenceHash` 去重與 3-Hop 爆炸半徑 | `phycord sense`（P50 `<0.5 ms`） |
| **3. 零信任硬閘門層** | `specs/**/*.alang` ＋ `internal/vow`（`Ed25519` ＋ `Fencing`） | Z3 證明狀態機、不可自簽人類閘門與撤銷帳本 | `phycord gate`（P50 `7.73 ms`） |
| **4. 結晶帳本層** | `.alang-cas/` ＋ `specs/certs/*.cert.json` ＋ `internal/generated/` | RFC-6962 Merkle 不變量、Farkas 憑證與零依賴 Go 反射碼 | `phycord cas-status`（P50 `2.45 ms`） |

<p align="center">
  <img src="../../docs/assets/phycord-architecture.zh-TW.svg" alt="AI Agent 調用 Phycord v2.0 架構：記憶喚醒、拓撲判斷與零信任硬閘門" width="880"/>
</p>

---

## 30 秒快速上手

### 1. 驗證形式化規格、執行測試與編譯（Windows PowerShell 5.1）

```powershell
$z3Bin = "$env:LOCALAPPDATA\Microsoft\WinGet\Packages\Microsoft.Z3_Microsoft.Winget.Source_8wekyb3d8bbwe\z3-5.1.0-x64-win\bin"
$env:PATH = "$z3Bin;C:\Program Files\Go\bin;$env:USERPROFILE\.local\bin;$env:PATH"
alang check specs/ --z3 --strict
go vet ./...
go test -count=1 -v ./...
go build -o bin/phycord.exe ./cmd/phycord
```

### 2. 核心 CLI、零信任簽核與 MCP 工作流

```powershell
# 盤點已註冊企業維度模組、憑證與 .alang-cas 結晶帳本
./bin/phycord.exe modules
./bin/phycord.exe cas-status

# 初始化租戶流程（鎖定 policy.alang SHA-256），並僅喚醒當前階段指引
./bin/phycord.exe init-run --module release --run-id rel-001 --tenant yfy-prod
./bin/phycord.exe focus --module release --run-id rel-001
./bin/phycord.exe sense --module release

# 建立 .phycord/trust/keys.json 公鑰庫並簽發單次動作 Capability Token
./bin/phycord.exe keygen --key-id lead-human --role human --actor alice
./bin/phycord.exe sign-vow --priv-seed <hex> --key-id lead-human --tenant yfy-prod --run-id rel-001 --module release --action deploy_prod --targets aimcp-prod

# 過閘（支援 Capability Token、IdempotencyKey 與目標爆炸半徑紅盾檢查）
./bin/phycord.exe gate --run-id rel-001 --action pass_tests --tests-passed
./bin/phycord.exe gate --run-id rel-001 --action deploy_prod --maintenance-approved --traffic-drained --backup-verified --targets aimcp-prod --capability-token phcap_v1_... --idempotency-key deploy-rel-001

# 留痕（支援 EvidenceHash 回音去重）與提報避坑筆記
./bin/phycord.exe mark --module release --target db-core --symbol x --note "DB lock" --evidence-hash abc123 --epistemic-tier grounded
./bin/phycord.exe note --module release --content "藍綠切換前務必確認連線池已完全排空"

# 啟動 14 支工具的 Native stdio MCP Server 或 HTTP Gate Server
./bin/phycord.exe mcp --workspace .
./bin/phycord.exe serve --workspace . --addr 127.0.0.1:8787
```

### 3. 在本機重跑實機 A/B 對照測試

```powershell
go test -count=1 -v ./bench/ab
go test -bench=BenchmarkAB_ -benchmem ./bench/ab
```

---

## 一眼看懂規格與契約

每個企業維度皆由通過 Z3 驗證與 Farkas 憑證簽發的 `.alang` 規格驅動。節錄自 [`specs/modules/release/policy.alang`](../../specs/modules/release/policy.alang)：

```lisp
(rule deploy_vow_rule
  (inputs
    (human_signoff bool)
    (maintenance_approved bool)
    (traffic_drained bool)
    (backup_verified bool)
    (blocking_red_signals RedSignalCount))
  (require (= human_signoff true) "human_signoff_required")
  (require (= maintenance_approved true) "maintenance_approval_required")
  (require (= traffic_drained true) "traffic_not_drained")
  (require (= backup_verified true) "backup_not_verified")
  (require (= blocking_red_signals 0) "blocking_red_signals_present"))

(flow release_lifecycle
  (states draft tested pr_ci_passed merged_main prod_deployed verified rolled_back aborted)
  (start draft)
  (ends verified rolled_back aborted)
  (effects merge_to_main deploy_prod rollback_prod)
  (gates tests_gate ci_gate signoff_gate drain_gate)
  (budget fix_cycle 5)
  (require_gate deploy_prod tests_gate)
  (require_gate deploy_prod ci_gate)
  (require_gate deploy_prod signoff_gate)
  (require_gate deploy_prod drain_gate)
  (require_rule deploy_prod deploy_vow_rule))
```

### 內建四大企業維度模組

| 維度（`--module`） | 起始狀態 | Z3 與執行期核心紅線 | 終止狀態 | 規格檔 |
|---|---|---|---|---|
| **`release`** | `draft` | 測試全過（`failed_tests=0`）、CI 綠燈＋SHA 一致、人工簽核／維護窗／排空／備份／零紅盾 | `verified` / `rolled_back` / `aborted` | [`specs/modules/release/policy.alang`](../../specs/modules/release/policy.alang) |
| **`data_etl`** | `draft` | Schema 雜湊與非破壞性漂移檢查、筆數與金額零誤差對帳、人工＋驗證者雙簽寫入 DW | `dw_published` / `quarantined` / `aborted` | [`specs/modules/data_etl/policy.alang`](../../specs/modules/data_etl/policy.alang) |
| **`sec_incident`** | `reported` | 嚴重度與 IOC 分級、誤殺檢查、64-hex WORM 鑑識鎖定與人工復原簽核 | `recovered` / `escalated` / `aborted` | [`specs/modules/sec_incident/policy.alang`](../../specs/modules/sec_incident/policy.alang) |
| **`infra_change`** | `planned` | 64-hex IaC Plan SHA 釘選、`graphify` 爆炸半徑節點上限、維護窗＋備份＋雙簽套用 | `verified` / `rolled_back` / `aborted` | [`specs/modules/infra_change/policy.alang`](../../specs/modules/infra_change/policy.alang) |

---

## 核心形式化保證一覽

| 能力支柱 | Phycord v2.0 如何落實保證 |
|---|---|
| **零外部依賴單一執行檔** | 純 Go（`go.mod` `1.25`）編譯為零外部依賴靜態執行檔，內建 14 支 stdio MCP 工具與 HTTP Gate Server。 |
| **128-bit 主觀邏輯與電導** | 純整數查表半衰期衰減、Jøsang `OpinionPPM` 融合、60 秒負向次線性阻尼，以及 `EvidenceHash` 防回音室去重。 |
| **拓撲爆炸半徑紅盾連鎖** | 讀取 `graphify-out/graph.json` / `.phycord/topology.json`（最深 3-Hop），當上游依賴存在已驗證紅盾時自動阻斷下游上線。 |
| **零信任 Ed25519 與單調 Fencing** | `.phycord/trust/keys.json` 僅存公鑰；驗證 `phcap_v1_...` Scope/SpecSHA256/TargetDigest 綁定、`500 ms` Fail-Closed 撤銷新鮮度與單調 `FencingToken`。 |
| **MVCC CAS 與冪等重試** | `SaveRunCAS` 防止併發互相覆寫（`ErrCASConflict`）；`IdempotencyKey` 原樣重播不重複扣減 `fix_cycle`／重工預算。 |
| **OS 層級 `os.Root` 路徑沙盒** | 所有工作區讀寫、Atomic Write 與純追加 WAL（`signals.jsonl`）皆鎖定於 Go `os.Root` 內，從根源杜絕 `../` 與 symlink 逃逸。 |

---

## 專案目錄結構

```text
phycord/
├── cmd/phycord/                 # CLI、14 支工具 stdio MCP Server 與 HTTP Gate Server 統一入口
├── internal/
│   ├── generated/               # alang 編譯之零依賴 Go 狀態機與規則引擎
│   ├── engine/                  # 稀疏 Focus、多維度 Gate 裁決、Vow 驗簽與 CAS 狀態查詢
│   ├── epistemic/               # 128-bit 定點主觀邏輯與 graphify 拓撲電導
│   ├── signal/                  # 不可變 Event WAL (.phycord/signals.jsonl) 留痕與拓撲感知
│   ├── vow/                     # Ed25519 Capability Token、撤銷帳本與單調 Fencing
│   ├── store/                   # RunState MVCC CAS、筆記上限管理與 IdempotencyKey 持久化
│   ├── module/                  # 執行緒安全通用維度 Adapter 註冊表
│   ├── mcpserver/               # 零依賴 stdio MCP Server（14 tools）＋ HTTP Gate Server
│   └── sandbox/                 # Go os.Root 路徑沙盒與 atomic write
├── specs/
│   ├── core/                    # lifecycle, signal_policy, note_guard, coordinate_omega (.alang)
│   ├── modules/                 # release, data_etl, sec_incident, infra_change (policy.alang + RUNBOOK.md)
│   └── certs/                   # Farkas / A-Lang 形式化證明憑證 (*.cert.json)
├── .alang-cas/                  # RFC-6962 Merkle-DAG 結晶記憶帳本與稽核日誌
├── bench/ab/                    # 4 軌道、20 項探針實機 A/B 對照測試套件 (ab_benchmark_test.go)
├── skills/phycord/SKILL.md      # 條件觸發 AI Agent 實戰技能手冊
└── docs/
    ├── assets/                  # 透明 Logo、Hero Banner 與 AI 調用架構圖
    ├── benchmarks/              # A/B 實測遙測 JSON、雙語報告與 SVG 圖表
    └── translations/            # 繁體中文說明文件鏡像 (README.zh-TW.md)
```

---

## 誠實的邊界限制

- **僅適用於高風險多步驟流程**：Phycord 專為跨視窗、不可逆工程流程（`release`、`data_etl`、`sec_incident`、`infra_change`）設計；單純問答、純排版或單檔微調不應載入狀態機與簽核憑證。
- **控制面心跳維護責任**：啟用 `.phycord/trust/keys.json` 後，`vow` 會嚴格檢查 `500 ms` Fail-Closed 撤銷日誌新鮮度（`revocation_stream_stale`），操作端或本機控制面在觸發高權限 `gate` 前須保持心跳更新。
- **工作區 `os.Root` 沙盒邊界**：所有規格、公鑰庫與拓撲檔案（`graphify-out/graph.json`）皆須位於開啟的工作區根目錄內，沙盒外的路徑將被物理拒收。

---

## 延伸閱讀

- **A/B 實測報告**：[`docs/benchmarks/AB_BENCHMARK_REPORT.zh-TW.md`](../benchmarks/AB_BENCHMARK_REPORT.zh-TW.md) · [`ab_telemetry.json`](../benchmarks/ab_telemetry.json) · [`bench/ab/ab_benchmark_test.go`](../../bench/ab/ab_benchmark_test.go)
- **規格與技能**：[`skills/phycord/SKILL.md`](../../skills/phycord/SKILL.md) · [`specs/core/coordinate_omega.alang`](../../specs/core/coordinate_omega.alang)
- **語言切換**：[English](../../README.md) · [繁體中文](README.zh-TW.md)

---

## 授權

採用 [MIT License](../../LICENSE-MIT) 與 [Apache License, Version 2.0](../../LICENSE-APACHE) 雙授權（可自由二擇一），版權聲明詳見 [NOTICE](../../NOTICE)。

安全漏洞回報與貢獻規範請見 [SECURITY.md](../../SECURITY.md) 與 [CONTRIBUTING.md](../../CONTRIBUTING.md)。
