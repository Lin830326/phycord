# Phycord v2.0

**黏菌座標（Stigmergy + 128-bit 主觀邏輯 + Ed25519 零信任誓約 + A-Lang Ω Z3 硬閘門程序性記憶引擎）**

`phycord` 是一款零外部第三方依賴的 Go 單一靜態執行檔 CLI、Native stdio MCP Server 與 HTTP Gate Server，結合：
- **128-bit 定點主觀邏輯與拓撲電導（`internal/epistemic` + `internal/signal`）**：五符號（`+` `-` `x` `~` `!`）以純整數查表半衰期衰減與 Jøsang Cumulative Belief Fusion 計算 `OpinionPPM`，支援 `EvidenceHash` 防回音室去重、60 秒負向次線性阻尼，以及 `graphify-out/graph.json` / `.phycord/topology.json` 上游爆炸半徑紅盾傳播。
- **零信任 Ed25519 Capability Token 與單調 Fencing（`internal/vow`）**：`.phycord/trust/keys.json` 僅存公鑰，高權限動作強制核對 `phcap_v1_...` 簽章、Scope/SpecSHA256/TargetDigest 綁定、500ms Fail-Closed 撤銷新鮮度與單調遞增 `FencingToken`。
- **通用維度 Adapter 註冊表與 MVCC/冪等儲存（`internal/module` + `internal/store`）**：內建 `release`、`data_etl`、`sec_incident`、`infra_change` 四大企業維度與通用 `lifecycle` fallback，支援 `SaveRunCAS` 樂觀鎖與 `IdempotencyKey` 防重複扣預算重播。
- **A-Lang Ω v2.2.1 + Z3 形式化規格與 Farkas 憑證（`specs/` + `.alang-cas/`）**：所有規則、狀態機、記憶不變量與多方協定均通過 `alang check specs/ --z3 --strict` 驗證並附帶 Farkas 證明憑證與 `.alang-cas` Merkle-DAG 結晶帳本。
- **OS 層級路徑沙盒（Go `os.Root`）**：所有讀寫強制鎖死於工作區內，從根源杜絕路徑穿越與 symlink 逃逸。

![無 Phycord vs. 有 Phycord v2.0 全景對照圖](docs/assets/phycord_vs_baseline.svg)

---

## 架構概覽

```text
phycord/
├── specs/
│   ├── core/                    # lifecycle, signal_policy, note_guard, coordinate_omega
│   ├── modules/                 # release, data_etl, sec_incident, infra_change
│   └── certs/                   # Farkas / A-Lang 形式化證明憑證 (*.cert.json)
├── .alang-cas/                  # Merkle-DAG 結晶記憶帳本與稽核日誌
├── skills/phycord/SKILL.md      # 條件觸發四腦區實戰技能
├── internal/
│   ├── generated/               # alang 編譯之零依賴 Go 程式碼
│   ├── sandbox/                 # Go os.Root 路徑沙盒與 atomic write
│   ├── vow/                     # Ed25519 Capability Token、撤銷帳本與單調 Fencing
│   ├── epistemic/               # 128-bit 定點主觀邏輯與 graphify 拓撲傳播
│   ├── signal/                  # 不可變 Event WAL 留痕與拓撲感知
│   ├── store/                   # RunState MVCC CAS 與 IdempotencyKey 持久化
│   ├── module/                  # 執行緒安全通用 Adapter 註冊表
│   ├── mcpserver/               # 零依賴 stdio MCP Server (14 tools) + HTTP Gate Server
│   └── engine/                  # 稀疏 Focus、多維度 Gate 裁決、零信任驗簽與 CAS 狀態
└── cmd/phycord/                 # CLI / MCP / HTTP 統一入口
```

---

## 快速開始

### 1. 驗證規格、測試與編譯（Windows PowerShell 5.1）

```powershell
$z3Bin = "$env:LOCALAPPDATA\Microsoft\WinGet\Packages\Microsoft.Z3_Microsoft.Winget.Source_8wekyb3d8bbwe\z3-5.1.0-x64-win\bin"
$env:PATH = "$z3Bin;C:\Program Files\Go\bin;C:\Users\JL.Lai\.local\bin;$env:PATH"
alang check specs/ --z3 --strict
go vet ./...
go test -count=1 -v ./...
go build -o bin/phycord.exe ./cmd/phycord
```

### 2. 常用 CLI 指令

```powershell
# 盤點已註冊維度模組與憑證狀態
./bin/phycord.exe modules

# 檢視 .alang-cas 結晶記憶帳本狀態
./bin/phycord.exe cas-status

# 初始化流程（鎖定當前 policy.alang SHA-256，支援 --tenant）
./bin/phycord.exe init-run --module release --run-id rel-001 --tenant yfy-prod

# 稀疏激活與拓撲感知
./bin/phycord.exe focus --module release --run-id rel-001
./bin/phycord.exe sense --module release

# 零信任金鑰註冊、簽發與撤銷
./bin/phycord.exe keygen --key-id lead-human --role human --actor alice
./bin/phycord.exe sign-vow --priv-seed <hex> --key-id lead-human --tenant yfy-prod --run-id rel-001 --module release --action deploy_prod --targets aimcp-prod

# 過閘（支援 --capability-token、--idempotency-key、--targets、--params-json）
./bin/phycord.exe gate --run-id rel-001 --action pass_tests --tests-passed
./bin/phycord.exe gate --run-id rel-001 --action deploy_prod --maintenance-approved --traffic-drained --backup-verified --targets aimcp-prod --capability-token phcap_v1_... --idempotency-key deploy-rel-001

# 留痕（支援 --evidence-hash 去重與 --epistemic-tier）
./bin/phycord.exe mark --module release --target db-core --symbol x --note "DB lock" --evidence-hash abc123 --epistemic-tier grounded

# 啟動 Native stdio MCP Server（14 支工具）或 HTTP Gate Server
./bin/phycord.exe mcp --workspace .
./bin/phycord.exe serve --workspace . --addr 127.0.0.1:8787
```

---

## 如何新增維度模組

1. 在 `specs/modules/<維度>/` 建立 `policy.alang` 與 `RUNBOOK.md`（使用 `<!-- stage:<state> -->` 標記各階段）。
2. 執行 `alang check specs/ --z3 --strict`、`alang build ... --target go --z3 --strict` 與 `alang cert issue`。
3. 在 `internal/engine/adapters.go` 實作 `module.Adapter` 並於 `NewDefaultRegistry()` 註冊。
