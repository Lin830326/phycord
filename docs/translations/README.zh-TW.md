<div align="center">

<p>
  <img src="../../docs/assets/phycord-banner.png" alt="Phycord Logo Banner" width="860"/>
</p>

<h1>Phycord（<code>phycord</code>）</h1>

<p><b>給多視窗 AI Agent 的零信任硬閘門、階段切片記憶與仿生地下空間導航引擎。</b></p>

<p>
  <a href="#30-秒快速上手"><b>30 秒上手</b></a>
  ·
  <a href="../benchmarks/AB_BENCHMARK_REPORT.zh-TW.md"><b>A/B 實測報告</b></a>
  ·
  <a href="../../skills/phycord/SKILL.md"><code>SKILL.md</code></a>
  ·
  <a href="../../llms.txt"><code>llms.txt</code></a>
  ·
  <a href="../../AGENTS.md"><code>AGENTS.md</code></a>
  ·
  <a href="../../README.md">English</a>
  ·
  <a href="README.zh-TW.md"><b>繁體中文</b></a>
</p>

<p>
  <a href="https://github.com/Lin830326/phycord/actions/workflows/ci.yml"><img src="https://github.com/Lin830326/phycord/actions/workflows/ci.yml/badge.svg" alt="CI"/></a>
  <a href="https://github.com/Lin830326/phycord/releases/latest"><img src="https://img.shields.io/github/v/release/Lin830326/phycord?color=0b7285" alt="Latest Release"/></a>
  <a href="../../go.mod"><img src="https://img.shields.io/badge/Go-1.25%2B%20(0%20deps)-00ADD8?logo=go&logoColor=white" alt="Go 1.25+ 零依賴"/></a>
  <a href="../../internal/mcpserver/mcp.go"><img src="https://img.shields.io/badge/MCP-15%20Tools-1f2937" alt="MCP 15 支工具"/></a>
  <a href="https://glama.ai/mcp/servers/Lin830326/phycord"><img src="https://glama.ai/mcp/servers/Lin830326/phycord/badges/score.svg" alt="Glama MCP 評分"/></a>
  <a href="../../specs/"><img src="https://img.shields.io/badge/A--Lang%20%CE%A9-Z3%20%2B%20Farkas-118d4f" alt="A-Lang Omega Z3 + Farkas"/></a>
  <a href="#授權"><img src="https://img.shields.io/badge/%E6%8E%88%E6%AC%8A-MIT%20%2F%20Apache--2.0-3b4248" alt="授權：MIT / Apache-2.0"/></a>
</p>

</div>

---

> **100% 本地執行 · 零遙測 · 零外部執行期依賴。** 單一靜態 Go 執行檔整合 CLI、15 支工具 stdio MCP Server 與 HTTP Gate Server，內嵌 Z3 證明之狀態機，並以 Go `os.Root` 沙盒與跨行程核心鎖（`LockFileEx` / `flock`）鎖死讀寫邊界。

AI Agent 很擅長讀程式碼與探索專案，但只要歷經 **跨視窗交接**、**`/compact` 壓縮** 或 **多代理平行協作**，依然常出現 **上下文失憶**、**跳過人工簽核**、**原地鬼打牆震盪**、**回音室重複報錯** 與 **跨行程雙腦覆寫**。

**Phycord** 專為高風險多步驟工程流程（`release`、`data_etl`、`sec_incident`、`infra_change`）提供確定性安全護欄——結合 **階段切片記憶**、**Ed25519 人類簽核硬閘門**、**Z3 驗證之 A-Lang Ω 狀態機** 與 **四大地下生物空間導航機制**。

### 為什麼團隊與 AI Agent 需要 Phycord

- **喚醒體積縮減 12×，終結失憶稅（`cas-status` + `focus` + `step`）。** `/compact` 或新視窗進場時先驗算 `.alang-cas` RFC-6962 Merkle 不變量，再只投影當前 `<!-- stage:<state> -->` 切片（縮減 `12.07×`、無關階段 `0` 洩漏、`P50 1.82 ms`），並置頂 `actionable_checklist`（合併口述 `[RUN_TODO]` 臨時政策與筆記）及顯式子步驟追蹤（`phycord step --done/--todo`）。
- **不可自簽的零信任簽核硬閘門（`gate` + `sign-vow`）。** 高風險過閘動作（`deploy_prod`、`publish_dw`、`contain_target`、`apply_canary`）跨 CLI 與 MCP **預設強制驗核 Ed25519 Capability Token（`phcap_v1_...`）**，拒收 Agent 自簽、`≤ 500 ms` Fail-Closed 撤銷新鮮度、跨租戶隔離 `IdempotencyKey`、Torn-WAL 自癒與先 `SaveRunCAS` 再 `CommitFence` 原子提交。
- **仿生防偏航與鬼打牆熔斷（`navigate`）。** 以 16 維定點地磁軸提供繞障切回與授權磁極旋轉（`rotate_epoch`），用 128-bit 路徑整合在 3 步內熔斷原地震盪（`Straightness < 200,000 PPM`），並支援 Copy-on-Write 支道分岔與無損倒車（`fork_branch` / `gopher_backtrack`）。
- **拓撲爆炸半徑與微震預警隔離（`sense`）。** 依反向結構深度動態擴展爆炸半徑（`3..8` Hops）並收緊先驗、實施四級 $\text{CO}_2$ 背壓（`≥ 850,000 PPM`）、彙整四通道有向費洛蒙，並以圖拉普拉斯波場求解器在紅盾爆發前攔截多路次門檻微震共振。

---

## 地下生物空間定位機制 × Phycord v3.0 對照表

| 地下定位機制 | 代表生物原型 | Phycord v3.0 核心實作模組 | Z3 與執行期硬保證 |
|---|---|---|---|
| **1. 地磁感應**<br>*(全域方向與旋轉)* | 裸鼴鼠、安氏隱鼠、盲鼴鼠 (*Spalax*) | 16 維 128-bit 定點 `CompassVector`（`internal/bionav/geomag.go`）、`align`、繞障切回與授權 `rotate_epoch` | 主幹道偏角 `< 750,000 PPM` 物理攔截；授權策略收緊時平滑旋轉在途 Run，免於 Spec Drift 報廢 |
| **2. 路徑整合**<br>*(前庭積分與倒車)* | 歐洲鼴鼠、囊鼠 (*Pocket Gopher*) | 128-bit 淨位移／總路程比 `StraightnessIndexPPM`、`VerifierLandmarkFix`、COW `fork_branch` / `gopher_backtrack`（`pathint.go`） | 第 3 步起直線率 `< 200,000 PPM` 熔斷鬼打牆震盪；囊鼠倒車 100% 還原主幹道閘門與預算 |
| **3. 環境梯度**<br>*(深度、$\text{CO}_2$、熱度)* | 白蟻、穴居甲蟲 | 反向 Katz 結構深度 $D(v)$、動態 `3..8` Hops、Z3 `compute_gradient_policy`、四級 $\text{CO}_2$ 背壓（`gradient.go`） | 深層核心先驗自動收緊（`500k → 200k PPM`）；$\text{CO}_2 \ge 850,000$ PPM 觸發窒息背壓阻斷 |
| **4. 化學路標與震動**<br>*(有向費洛蒙與波場)* | 切葉蟻、白蟻、金鼴 (*Golden Mole*) | 四通道有向邊張量、正負對稱 60 秒 $\sqrt{n}$ 抗刷分阻尼、圖拉普拉斯 `SolveSeismicWavefield`（`seismic.go`） | 多路次門檻微震共振 `≥ 800,000 PPM` 提前預警隔離；單一未驗證惡意訊號封頂防 DoS 誤殺 |

---

## 實機 A/B 對照測試：無 Phycord vs. 有 Phycord v3.0

以下所有數據皆由 [`bench/ab/ab_benchmark_test.go`](../../bench/ab/ab_benchmark_test.go) 與 [`bench/ab/bionav_ab_test.go`](../../bench/ab/bionav_ab_test.go)（[`ab_telemetry.json`](../benchmarks/ab_telemetry.json)，Go `1.27.4`、零外部依賴）實機跑出，正面比較 **無 Phycord（純 Markdown 作業手冊＋JSON 狀態＋CLI 旗標）** 與 **有 Phycord v3.0**：

| 對照測試軌道 | 無 Phycord（對照組） | 有 Phycord v3.0（實驗組） | 實測優勢 |
|---|---|---|---|
| **軌道 1 · 跨視窗喚醒上下文體積** | `78,693 B`（`~19,674 tok`，4 維度＋筆記＋歷史） | `6,520 B`（`CAS + Focus + Sense`，`~1,630 tok`） | **縮減 `12.07×`**（單獨 `Focus` 達 **`16.17×`**：`4,868 B`，`P50 1.82 ms`） |
| **軌道 1 · 階段隔離與筆記防膨脹** | 洩漏 `7` 個無關階段 · `20` 條筆記無上限 | **`0` 個無關階段洩漏** · **`12` 條硬上限** | 第 13–20 條共 `8` 條溢位筆記全由 `note_guard` 擋下 |
| **軌道 2 · 狀態機與跨維度規則** | `0 / 8` 結構攔截 | **`8 / 8`（100%）物理阻斷** | 跳關、重工未重測 CI、`fix_cycle` 額度、Spec 漂移、4 維度紅線 |
| **軌道 3 · 主觀邏輯與 2-Hop 拓撲** | `0 / 4` 防護（`0` 筆回音抑制） | **`4 / 4`（100%）防護**（`4/5` 回音抑制） | `db-core -> cache-proxy -> app-api` 連鎖阻斷＋`proposed` 隔離 |
| **軌道 4 · 零信任、Fencing、CAS 與 `os.Root`** | `0 / 8` 防護 | **`8 / 8`（100%）物理擋下**（`Gate P50 7.73 ms`） | Prompt Injection 自簽、提權、撤銷、Fencing、MVCC、`../` 逃逸 |
| **軌道 5 · 仿生地下空間導航與底層強化** | `0 / 8` 防護 | **`8 / 8`（100%）物理擋下** | 盲鼴鼠切回、歐洲鼴鼠防震盪、囊鼠倒車、裸鼴鼠磁極旋轉、白蟻 4-Hop/$\text{CO}_2$、金鼴共振、抗刷分與 Torn-WAL 自癒 |
| **總計（28 項實機治理與對抗探針）** | **`0 / 28`（0% 結構防護）** | **`28 / 28`（100% 物理強制攔截）** | 毫秒級確定性安全與仿生導航護欄 |

<p align="center">
  <img src="../benchmarks/charts/ab_phycord_vs_baseline.zh-TW.svg" alt="無 Phycord vs. 有 Phycord 實機 A/B 對照測試結果圖" width="880"/>
</p>

完整 28 項探針明細、P50/P95 延遲剖析與誠實方法論說明，請見 [`docs/benchmarks/AB_BENCHMARK_REPORT.zh-TW.md`](../benchmarks/AB_BENCHMARK_REPORT.zh-TW.md) 與 [`ab_telemetry.json`](../benchmarks/ab_telemetry.json)。

---

## 記憶水晶與拓撲座標架構

| 系統分層 | Phycord 對應載體 | 負責任務 | 喚醒與執行方式 |
|---|---|---|---|
| **1. 階段切片層** | `RUNBOOK.md`（`<!-- stage:<state> -->`）、[`SKILL.md`](../../skills/phycord/SKILL.md) | 當前階段指引與已驗證避坑筆記（硬限 `≤ 12` 條） | `phycord focus`（P50 `1.82 ms`） |
| **2. 拓撲與訊號層** | 工作區拓撲 JSON（`graphify-out/graph.json`）＋ `.phycord/signals.jsonl` | 128-bit 主觀邏輯、`EvidenceHash` 去重與 3-Hop 爆炸半徑 | `phycord sense`（P50 `<0.5 ms`） |
| **3. 零信任硬閘門層** | `specs/**/*.alang` ＋ `internal/vow`（`Ed25519` ＋ `Fencing`） | Z3 證明狀態機、不可自簽人類閘門與撤銷帳本 | `phycord gate`（P50 `7.73 ms`） |
| **4. 結晶帳本層** | `.alang-cas/` ＋ `specs/certs/*.cert.json` ＋ `internal/generated/` | RFC-6962 Merkle 不變量、Farkas 憑證與零依賴 Go 反射碼 | `phycord cas-status`（P50 `2.45 ms`） |

<p align="center">
  <img src="../../docs/assets/phycord-architecture.zh-TW.svg" alt="AI Agent 調用 Phycord v3.0 架構：仿生空間導航、記憶喚醒與零信任硬閘門" width="880"/>
</p>

---

## 30 秒快速上手

Phycord 編譯為**單一零依賴 Go 執行檔**，已內嵌經 Z3 證明的狀態機（`internal/generated/`）與預設企業維度規格——**執行時不需要預先安裝 Z3 或 `alang`**。

### 1. 安裝（`macOS` / `Linux` / `Windows`）

可直接從 [GitHub Releases](https://github.com/Lin830326/phycord/releases/latest) 下載預編譯靜態執行檔（附 `SHA256SUMS.txt` 校驗碼），或透過 Go 安裝：

```bash
go install github.com/Lin830326/phycord/cmd/phycord@latest
```

或從原始碼編譯：

```bash
git clone https://github.com/Lin830326/phycord.git
cd phycord
go build -o bin/phycord ./cmd/phycord   # Windows 請改為 bin/phycord.exe
```

### 2. 接入 15 支工具的 MCP Server（Claude Desktop / Cursor / Antigravity）

將以下設定加入你的 MCP 客戶端（`mcpServers`）。15 支工具皆支援選填 `workspace` 參數以進行跨工作區協作：

```json
{
  "mcpServers": {
    "phycord": {
      "command": "phycord",
      "args": ["mcp", "--workspace", "/path/to/your/repo"]
    }
  }
}
```

想在安裝前先瀏覽 15 支 MCP 工具定義？可至 **[Glama 上的 Phycord 頁面](https://glama.ai/mcp/servers/Lin830326/phycord)** 查看工具規格與品質評分，或透過 [MCP Inspector](https://glama.ai/mcp/inspector) 線上測試。

### 3. 核心 CLI、零信任簽核與仿生導航工作流

```bash
# 盤點已註冊企業維度模組、憑證與 .alang-cas 結晶帳本
phycord modules
phycord cas-status

# 初始化租戶流程（鎖定 policy.alang SHA-256），並僅喚醒當前階段指引
phycord init-run --module release --run-id rel-001 --tenant acme-prod
phycord focus --module release --run-id rel-001
phycord sense --module release

# 建立 .phycord/trust/keys.json 公鑰庫並簽發單次動作 Capability Token
phycord keygen --key-id lead-human --role human --actor alice
phycord sign-vow --priv-seed <hex> --key-id lead-human --tenant acme-prod --run-id rel-001 --module release --action deploy_prod --targets billing-prod

# 過閘（支援 Capability Token、IdempotencyKey 與目標爆炸半徑紅盾檢查）
phycord gate --run-id rel-001 --action pass_tests --tests-passed
phycord gate --run-id rel-001 --action deploy_prod --maintenance-approved --traffic-drained --backup-verified --targets billing-prod --capability-token phcap_v1_... --idempotency-key deploy-rel-001

# 留痕（支援有向邊、四通道費洛蒙與 EvidenceHash 回音去重）與提報避坑筆記
phycord mark --module release --from-target app-api --target db-core --channel latency --symbol ! --note "P99 tail spike" --evidence-hash abc123 --epistemic-tier grounded
phycord note --module release --content "藍綠切換前務必確認連線池已完全排空"

# 仿生地下空間導航：地磁錨定、囊鼠分岔與無損倒車、金鼴震動波場掃描
phycord navigate --op align --run-id rel-001 --targets billing-prod --intent-anchor "prod-rollout"
phycord navigate --op fork_branch --run-id rel-001 --branch-id speculative-fix
phycord navigate --op gopher_backtrack --run-id rel-001
phycord navigate --op seismic_scan --module release

# 啟動 15 支工具的 Native stdio MCP Server 或 HTTP Gate Server（含 POST /navigate）
phycord mcp --workspace .
phycord serve --workspace . --addr 127.0.0.1:8787
```

### 4. 在本機重跑實機 A/B 對照測試

```bash
go test -count=1 -v ./bench/ab
go test -bench=BenchmarkAB_ -benchmem ./bench/ab
```

### 5. 選用：使用 Z3 與 A-Lang 重驗形式化規格（貢獻者適用）

若有修改 `specs/**/*.alang`，請確認 `z3`（例如 `brew install z3`、`apt install z3` 或 `winget install Microsoft.Z3`）與 `alang` 已加入 `PATH`，再執行重驗與完整測試：

```bash
alang check specs/ --z3 --strict
go vet ./...
go test -count=1 -v ./...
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

| 能力支柱 | Phycord v3.0 如何落實保證 |
|---|---|
| **零外部依賴跨平台單檔** | 純 Go（`go.mod` `1.25`）支援 Windows 與 Linux 零外部依賴靜態編譯，內建 **15 支 stdio MCP 工具**與 HTTP Gate Server（含 `POST /navigate`）。 |
| **128-bit 主觀邏輯與仿生算術** | 全程禁用浮點數：純整數半衰期查表、Jøsang `OpinionPPM` 融合、正負對稱 60 秒次線性抗刷分阻尼、`EvidenceHash` 去重與 16 維 `isqrt128` 地磁餘弦對齊。 |
| **白蟻動態梯度與金鼴震動預警** | 依反向 Katz 結構深度動態擴展爆炸半徑（`3..8` Hops）並收緊核心先驗；金鼴圖拉普拉斯求解器捕捉多路次門檻微震共振（`≥ 800,000 PPM`）並做目標子圖精確隔離。 |
| **零信任 Ed25519 與原子 Fencing** | `.phycord/trust/keys.json` 僅存公鑰；驗證 `phcap_v1_...` Scope/SpecSHA256/TargetDigest、`strict_mode.json` 防刪檔 `500 ms` Fail-Closed 撤銷，且先 `SaveRunCAS` 再 `CommitFence` 零燒毀憑證。 |
| **跨行程核心鎖、MVCC 與 Torn-WAL** | 以 OS 鎖（`LockFileEx` / `flock`）消除多視窗 TOCTOU 雙腦寫入；跨租戶隔離之 `IdempotencyKey` 杜絕撞鍵洩漏；`signals.jsonl` 具備斷電半寫尾行自動自癒能力。 |
| **OS 層級 `os.Root` 與 RFC-6962 CAS** | 所有工作區讀寫鎖定於 Go `os.Root` 內杜絕 `../` 與 symlink 逃逸；`cas-status` 實算真實 RFC-6962 Merkle 根雜湊並驗算 `.albc`/`.json` 完整性。 |

---

## 專案目錄結構

```text
phycord/
├── cmd/phycord/                 # CLI、15 支工具 stdio MCP Server 與 HTTP Gate Server 統一入口
├── internal/
│   ├── bionav/                  # 128-bit 地磁羅盤、前庭路徑整合與囊鼠回退、白蟻梯度與金鼴震動波場
│   ├── generated/               # alang 編譯之零依賴 Go 狀態機與規則引擎（含 subterraneanbio）
│   ├── engine/                  # 稀疏 Focus、目標子圖 Gate 裁決、Vow 驗簽、Navigate 與 RFC-6962 CAS 狀態
│   ├── epistemic/               # 128-bit 定點主觀邏輯、對稱抗刷分阻尼與 graphify 拓撲電導
│   ├── signal/                  # 跨行程鎖定 Event WAL (.phycord/signals.jsonl)、Torn-WAL 自癒與有向費洛蒙
│   ├── vow/                     # Ed25519 Capability Token、防刪檔嚴格撤銷帳本與單調 Fencing
│   ├── store/                   # 跨行程鎖定 RunState MVCC CAS、筆記上限管理與 IdempotencyKey 持久化
│   ├── module/                  # 執行緒安全通用維度 Adapter 註冊表
│   ├── mcpserver/               # 零依賴 stdio MCP Server（15 tools）＋ HTTP Gate Server（含 POST /navigate）
│   └── sandbox/                 # Go os.Root 路徑沙盒、atomic write 與跨平台核心鎖（LockFileEx / flock）
├── specs/
│   ├── core/                    # lifecycle, signal_policy, note_guard, coordinate_omega, subterranean_bio_omega (.alang)
│   ├── modules/                 # release, data_etl, sec_incident, infra_change (policy.alang + RUNBOOK.md)
│   └── certs/                   # Farkas / A-Lang 形式化證明憑證 (*.cert.json)
├── .alang-cas/                  # RFC-6962 Merkle-DAG 結晶記憶帳本與稽核日誌（6 葉節點、2 核心記憶）
├── bench/ab/                    # 5 軌道、28 項探針實機 A/B 對照測試套件 (ab_benchmark_test.go + bionav_ab_test.go)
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

## 生態系關聯

| 專案 | 定位 |
|---|---|
| **[State-Loop](https://github.com/Lin830326/state-loop)** | **旗艦 AI 執行與治理核心（`Engine v0.1`）** — 單檔 Rust + SQLite WAL 狀態引擎（`state-loop-client@0.1.0` 已上架 npm/PyPI，支援 `npx -y state-loop-client demo`），提供 `State over Action`、`Dual-Loop`、`$untrusted` 隔離、不可自審、1 秒回滾與 A-Lang Ω 規則閘門。 |
| **[A-Lang Ω](https://github.com/Lin830326/alang)** | 形式化規格語言（`.alang`）、Z3 驗證引擎、結晶 Merkle 記憶（`.alang-cas`）與多目標編譯器（`WASM` / `TS` / `Py` / `Go` / `Rust`），負責證明並編譯 Phycord 的流程規格。 |
| **Phycord** *（本專案）* | 單一 Go 靜態執行檔與 15 支 MCP 工具，為高風險工程流程提供階段切片記憶、Ed25519 人類簽核硬閘門與仿生空間導航。 |
| **[UI Geometry Audit](https://github.com/Lin830326/ui-geometry-audit)** · **[Gemcast](https://github.com/Lin830326/gemcast)** · **[Agy Doctor](https://github.com/Lin830326/agy-doctor)** | A-Lang Ω 伴隨工具矩陣，涵蓋無截圖 Chrome CDP UI 幾何與功能驗收、零瀏覽器 Token Gemini Web 委派、以及 Antigravity 外掛健康診斷。 |

---

## 延伸閱讀

- **Agent 快速索引**：[`llms.txt`](../../llms.txt) · [`AGENTS.md`](../../AGENTS.md)
- **A/B 實測報告**：[`docs/benchmarks/AB_BENCHMARK_REPORT.zh-TW.md`](../benchmarks/AB_BENCHMARK_REPORT.zh-TW.md) · [`ab_telemetry.json`](../benchmarks/ab_telemetry.json) · [`bench/ab/ab_benchmark_test.go`](../../bench/ab/ab_benchmark_test.go) · [`bench/ab/bionav_ab_test.go`](../../bench/ab/bionav_ab_test.go)
- **規格與技能**：[`skills/phycord/SKILL.md`](../../skills/phycord/SKILL.md) · [`specs/core/coordinate_omega.alang`](../../specs/core/coordinate_omega.alang) · [`specs/core/subterranean_bio_omega.alang`](../../specs/core/subterranean_bio_omega.alang)
- **語言切換**：[English](../../README.md) · [繁體中文](README.zh-TW.md)

---

## 開源邊界與企業導入

Phycord 核心引擎——單檔零依賴 Go 執行檔、仿生導航核心（`bionav`）、CLI、15 支 MCP 工具、內建範例維度與可重現之 A/B Benchmark——維持 **MIT / Apache-2.0** 開源授權。

若您的團隊評估將 Phycord 導入正式環境，並需要**企業級整合或客製導入**——例如 Web 簽核控制台（串接 SSO / Teams / Slack）、中央 `500 ms` 撤銷心跳控制面、合規稽核報表（ISO 27001／內控軌跡）、產業專用 `.alang` 規則包或私有化部署協助——歡迎[建立企業導入詢問單](https://github.com/Lin830326/phycord/issues/new?title=%5BEnterprise%20Inquiry%5D+)簡述您的流程需求（若不便公開細節，僅留下聯絡方式即可轉私下聯繫）。

---

## 授權

採用 [MIT License](../../LICENSE-MIT) 與 [Apache License, Version 2.0](../../LICENSE-APACHE) 雙授權（可自由二擇一），版權聲明詳見 [NOTICE](../../NOTICE)。

安全漏洞回報與貢獻規範請見 [SECURITY.md](../../SECURITY.md) 與 [CONTRIBUTING.md](../../CONTRIBUTING.md)。
