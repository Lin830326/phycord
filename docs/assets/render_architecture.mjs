#!/usr/bin/env node
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const telemetryPath = path.join(__dirname, '..', 'benchmarks', 'ab_telemetry.json');
const telemetry = JSON.parse(fs.readFileSync(telemetryPath, 'utf8'));
const casBytes = telemetry.context.phycord_cas_bytes.toLocaleString('en-US');
const casP50 = telemetry.latencies[1].p50_ms.toFixed(2);
const compX = telemetry.context.compression_vs_all_x;
const focusBytes = telemetry.context.phycord_focus_bytes.toLocaleString('en-US');
const focusP50 = telemetry.latencies[2].p50_ms.toFixed(2);
const gateP50 = telemetry.latencies[4].p50_ms.toFixed(2);

function esc(s) {
  return String(s)
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;');
}

const TEAL_CRYSTAL = {
  topLight: '#5EEAD4',
  topMid: '#2DD4BF',
  botMid: '#0D9488',
  botDark: '#084C61',
  outline: '#0F766E',
};

const SLATE_CRYSTAL = {
  topLight: '#CBD5E1',
  topMid: '#94A3B8',
  botMid: '#64748B',
  botDark: '#475569',
  outline: '#475569',
};

const AMBER_CRYSTAL = {
  topLight: '#FDE68A',
  topMid: '#F59E0B',
  botMid: '#D97706',
  botDark: '#92400E',
  outline: '#B45309',
};

/**
 * Miniature 4-facet hexagonal/diamond crystal step badge matching Phycord's logo.
 */
function crystalStepBadge(cx, cy, r, label, pal, textFill = '#FFFFFF') {
  const pts = [
    [cx, cy - r],
    [cx + r * 0.9, cy - r * 0.45],
    [cx + r * 0.9, cy + r * 0.45],
    [cx, cy + r],
    [cx - r * 0.9, cy + r * 0.45],
    [cx - r * 0.9, cy - r * 0.45],
  ];
  const polyStr = (arr) => arr.map(([x, y]) => `${x.toFixed(1)},${y.toFixed(1)}`).join(' ');
  const c = [cx, cy];
  return `<g>
    <polygon points="${polyStr([pts[0], c, pts[5]])}" fill="${pal.topLight}"/>
    <polygon points="${polyStr([pts[0], pts[1], c])}" fill="${pal.topMid}"/>
    <polygon points="${polyStr([pts[1], pts[2], c])}" fill="${pal.botMid}"/>
    <polygon points="${polyStr([pts[2], pts[3], pts[4], c])}" fill="${pal.botDark}"/>
    <polygon points="${polyStr([pts[4], pts[5], c])}" fill="${pal.botMid}"/>
    <polygon points="${polyStr(pts)}" fill="none" stroke="${pal.outline}" stroke-width="0.9" stroke-linejoin="round"/>
    <text x="${cx}" y="${cy + 3.5}" text-anchor="middle" class="m" font-size="9.5" font-weight="700" fill="${textFill}">${esc(label)}</text>
  </g>`;
}

function renderArchitecture(lang) {
  const isZh = lang === 'zh-TW';

  const copy = isZh
    ? {
        aria: 'Phycord v3.0 AI Agent 調用、仿生空間導航與零信任硬閘門架構圖',
        title: 'AI Agent 調用 Phycord v3.0 架構：仿生空間導航、記憶喚醒與零信任硬閘門',
        subtitle: '15 支 stdio MCP 工具 / CLI / HTTP · Go os.Root ＋ 跨行程核心鎖 · 四腦區記憶與仿生地下導航閉環',
        tag: '系統架構 · v3.0',
        aiTitle: 'AI 開發代理',
        aiSub: 'Antigravity · Claude · Codex',
        aiLines: [
          '依 SKILL.md 條件觸發',
          '僅啟動於跨視窗高風險流程：',
          'release / data_etl / sec / infra',
        ],
        aiCallLabel: '調用介面',
        aiPills: ['MCP (15)', 'CLI', 'HTTP'],
        ztTop: '零信任邊界',
        ztBot: '私鑰絕不進入工作區',
        humanTitle: '人類 / 驗證者主體',
        humanSub: 'Ed25519 離線私鑰簽核',
        humanLines: [
          '1. sign-vow：簽發範圍綁定',
          '   phcap_v1_... Capability Token',
          '2. verify / resolve：核可或駁回',
          '   proposed 隔離筆記與紅盾',
        ],
        runtimeTitle: 'Phycord v3.0 執行核心',
        sandboxBadge: 'Go os.Root ＋ OS 核心鎖 · 零外部依賴',
        // Node 01
        n1Head: '小腦喚醒 · cas-status',
        n1Sub: 'RFC-6962 Merkle 根驗算與憑證完整性',
        n1Lines: [
          '實算 .alang-cas/ Merkle-DAG 根與 6 條結晶',
          '喚醒 coordinate + subterranean 雙帳本不變量',
          'notes ≤ 12 · 地磁軸對齊 · 紅盾/共振保護',
          `實測：${casBytes} B · P50 ${casP50} ms`,
        ],
        // Node 02
        n2Head: '新皮質切片 · focus',
        n2Sub: `稀疏階段激活 (${compX}× 壓縮)`,
        n2Lines: [
          '依 run_id 鎖定 .phycord/runs/<id>.json',
          '僅切出 RUNBOOK 當前 <!-- stage:<state> -->',
          '載入 ≤ 12 條已驗證避坑筆記（過濾草稿）',
          `實測：${focusBytes} B · 0 階段洩漏 · P50 ${focusP50} ms`,
        ],
        // Node 03
        n3Head: '海馬迴感知與導航 · sense / navigate',
        n3Sub: '128-bit 仿生空間定向、梯度與波場',
        n3Lines: [
          '盲鼴鼠地磁軸切回 ＋ 裸鼴鼠授權磁極旋轉',
          '歐洲鼴鼠防震盪 (<200k) ＋ 囊鼠 COW 倒車',
          '白蟻深度 3..8 Hop / 四級 CO₂ 窒息背壓',
          '切葉蟻四通道費洛蒙 ＋ 金鼴震動波場共振',
          '實測：Sense P50 < 0.5 ms · 隔離 AI 紅盾',
        ],
        // Node 04
        n4Head: '前額葉＋前扣帶迴 · gate',
        n4Sub: 'A-Lang Ω + Z3 雙自動機、零信任驗簽與核心鎖',
        n4Lines: [
          '1. 核對 policy.alang 漂移、地磁偏角、狀態轉移與預算規則',
          '2. Ed25519 phcap_v1_、strict_mode ≤500ms 撤銷與單調 Fencing',
          '3. 目標子圖紅盾／金鼴震動共振 (≥800k)／白蟻 CO₂ (≥850k) 攔截',
          '4. 跨租戶冪等鍵 ＋ 先 SaveRunCAS 再 CommitFence 原子提交',
        ],
        n4Pass: `PASS · 推進與解鎖 (${gateP50} ms)`,
        n4Block: 'BLOCK (exit=2) · 物理拒收並回傳理由',
        // Node 05
        n5Head: '記憶寫回、抗刷分與自癒隔離 · mark / note → proposed → verify',
        n5LeftTitle: '四通道留痕、抗刷分與 Torn-WAL 自癒',
        n5LeftLines: [
          '• mark (+/-/~/!) 寫入 4 通道 WAL，正負對稱 60s √n 抗刷分阻尼',
          '• AI 紅盾 x 與 note 鎖入 proposed 池；WAL 斷電半寫自動修復',
        ],
        n5RightTitle: '人類簽核結晶與跨視窗回饋閉環',
        n5RightLines: [
          '• verify 核可後由 note_guard 嚴限 ≤ 12 條晉升（#13 起物理拒收）',
          '• 已驗證筆記與波場狀態自動回饋至下一視窗的 02 focus 與 03 sense',
        ],
        edgeWake: '1. 喚醒',
        edgeGate: '2. 過閘',
        edgeWrite: '3. 留痕',
        edgeSign: 'phcap_v1_ 簽章憑證',
        edgeVerify: 'verify',
        edgeLoop: '跨視窗記憶回饋',
        footerL: 'Phycord v3.0 · 仿生地下空間導航、四腦區記憶與零信任硬閘門架構',
        footerR: 'docs/assets/phycord-architecture.zh-TW.svg',
      }
    : {
        aria: 'Phycord v3.0 AI Agent Invocation, Bio-Navigation & Zero-Trust Gate Architecture',
        title: 'How AI Agents Invoke Phycord v3.0: Bio-Navigation, Memory Wake-Up & Zero-Trust Gate',
        subtitle: '15-tool stdio MCP / CLI / HTTP · Go os.Root + OS locks · 4-Brain memory & subterranean bio-nav loop',
        tag: 'Architecture · v3.0',
        aiTitle: 'AI Coding Agent',
        aiSub: 'Antigravity · Claude · Codex',
        aiLines: [
          'Triggered via skills/phycord/SKILL.md',
          'Active only on multi-step flows:',
          'release · data_etl · sec · infra',
        ],
        aiCallLabel: 'Interfaces',
        aiPills: ['MCP (15)', 'CLI', 'HTTP'],
        ztTop: 'Zero-Trust Boundary',
        ztBot: 'Private Key Off-Workspace',
        humanTitle: 'Human / Verifier',
        humanSub: 'Offline Ed25519 Signing Principal',
        humanLines: [
          '1. sign-vow: issues scoped',
          '   phcap_v1_... Capability Token',
          '2. verify / resolve: promotes',
          '   proposed notes & clears red shields',
        ],
        runtimeTitle: 'Phycord v3.0 Runtime',
        sandboxBadge: 'Go os.Root + OS Locks · 0 External Deps',
        // Node 01
        n1Head: 'Cerebellum · cas-status',
        n1Sub: 'RFC-6962 Merkle Root & Cert Integrity',
        n1Lines: [
          'Verifies .alang-cas/ Merkle root & 6 crystals',
          'Wakes coordinate + subterranean invariants:',
          'notes ≤ 12 · geomag axis · seismic/CO2 cap',
          `Measured: ${casBytes} B · P50 ${casP50} ms`,
        ],
        // Node 02
        n2Head: 'Neocortex · focus',
        n2Sub: `Sparse Stage Projection (${compX}× smaller)`,
        n2Lines: [
          'Loads run state from .phycord/runs/<id>.json',
          'Slices only active <!-- stage:<state> --> block',
          'Injects verified notes (≤ 12), filters drafts',
          `Measured: ${focusBytes} B · 0 leaked · P50 ${focusP50} ms`,
        ],
        // Node 03
        n3Head: 'Hippocampus · sense & navigate',
        n3Sub: '128-bit Bio-Nav, Gradients & Seismic',
        n3Lines: [
          '16-D Spalax geomag snapback & rotate_epoch',
          'Mole oscillation guard & Gopher COW branch',
          'Termite 3..8 Hop depth & 4-tier CO2 cap',
          '4-ch pheromones & Golden-Mole wavefield',
          'Measured: Sense P50 < 0.5 ms · AI isolated',
        ],
        // Node 04
        n4Head: 'Prefrontal + ACC · gate',
        n4Sub: 'A-Lang Ω + Z3 Automata, Zero-Trust & OS Locks',
        n4Lines: [
          '1. SpecSHA256 drift, geomag alignment & fix_cycle budget guard',
          '2. Ed25519 phcap_v1_, strict_mode ≤500ms Fail-Closed & Fencing',
          '3. Target-scoped red shields, seismic (≥800k) & CO2 (≥850k)',
          '4. Tenant-scoped Idempotency & CAS-first atomic CommitFence',
        ],
        n4Pass: `PASS · Advance & Commit (${gateP50} ms)`,
        n4Block: 'BLOCK (exit=2) · Structured Deny',
        // Node 05
        n5Head: 'Memory Write-Back, Anti-Mill & Healing · mark / note → verify',
        n5LeftTitle: '4-Ch Stigmergy, Anti-Mill & Torn-WAL Healing',
        n5LeftLines: [
          '• mark (+/-/~/!) writes 4-ch WAL with symmetric 60s √n damping',
          '• Unverified AI x/notes stay in proposed; torn WAL auto-heals',
        ],
        n5RightTitle: 'Human Promotion & Cross-Window Feedback Loop',
        n5RightLines: [
          '• verify promotes notes under ≤ 12 hard cap (#13+ denied)',
          '• Verified lessons & wavefields feed next 02 focus & 03 sense',
        ],
        edgeWake: '1. wake',
        edgeGate: '2. gate',
        edgeWrite: '3. mark',
        edgeSign: 'phcap_v1_ token',
        edgeVerify: 'verify',
        edgeLoop: 'Next-window recall',
        footerL: 'Phycord v3.0 · Subterranean Bio-Navigation, 4-Brain Memory & Zero-Trust Gate',
        footerR: 'docs/assets/phycord-architecture.en.svg',
      };

  return `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1200 700" width="1200" height="700" role="img" aria-label="${esc(copy.aria)}">
  <defs>
    <marker id="arrTeal" viewBox="0 0 10 10" refX="8.5" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
      <path d="M 0 1.5 L 9 5 L 0 8.5 z" fill="#0F766E"/>
    </marker>
    <marker id="arrSlate" viewBox="0 0 10 10" refX="8.5" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
      <path d="M 0 1.5 L 9 5 L 0 8.5 z" fill="#475569"/>
    </marker>
    <marker id="arrAmber" viewBox="0 0 10 10" refX="8.5" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
      <path d="M 0 1.5 L 9 5 L 0 8.5 z" fill="#B45309"/>
    </marker>
    <style>
      .s { font-family: 'Noto Sans TC', 'Microsoft JhengHei', 'Segoe UI', system-ui, -apple-system, sans-serif; }
      .m { font-family: 'JetBrains Mono', 'Cascadia Code', Consolas, monospace; }
    </style>
  </defs>

  <!-- Pure White Editorial Canvas -->
  <rect x="0" y="0" width="1200" height="700" fill="#FFFFFF"/>
  <rect x="0.5" y="0.5" width="1199" height="699" rx="4" fill="none" stroke="#E2E8F0" stroke-width="1"/>

  <!-- Header -->
  <text x="32" y="40" class="s" font-size="18.5" font-weight="700" fill="#0F172A">${esc(copy.title)}</text>
  <text x="32" y="63" class="s" font-size="12" fill="#64748B">${esc(copy.subtitle)}</text>
  <text x="1168" y="40" text-anchor="end" class="m" font-size="11.5" fill="#64748B">${esc(copy.tag)}</text>
  <line x1="32" y1="80" x2="1168" y2="80" stroke="#CBD5E1" stroke-width="1.2"/>

  <!-- ==================== LEFT COLUMN: CALLERS & TRUST BOUNDARY ==================== -->
  <!-- AI Coding Agent Card -->
  <rect x="32" y="102" width="214" height="172" rx="4" fill="#FFFFFF" stroke="#0F766E" stroke-width="1.4"/>
  <rect x="32" y="102" width="214" height="3.5" rx="1" fill="#0F766E"/>
  ${crystalStepBadge(52, 126, 11, 'AI', TEAL_CRYSTAL)}
  <text x="70" y="125" class="s" font-size="13" font-weight="700" fill="#0F172A">${esc(copy.aiTitle)}</text>
  <text x="70" y="140" class="m" font-size="10" fill="#64748B">${esc(copy.aiSub)}</text>
  <line x1="44" y1="150" x2="234" y2="150" stroke="#E2E8F0" stroke-width="1"/>
  <text x="44" y="168" class="s" font-size="11" fill="#334155">${esc(copy.aiLines[0])}</text>
  <text x="44" y="185" class="s" font-size="11" fill="#334155">${esc(copy.aiLines[1])}</text>
  <text x="44" y="202" class="m" font-size="10.2" font-weight="600" fill="#0F766E">${esc(copy.aiLines[2])}</text>
  <text x="44" y="226" class="s" font-size="10" font-weight="700" fill="#64748B">${esc(copy.aiCallLabel)}</text>
  <rect x="44" y="234" width="66" height="24" rx="2" fill="#F0FDFA" stroke="#99F6E4" stroke-width="1"/>
  <text x="77" y="250" text-anchor="middle" class="m" font-size="10.5" font-weight="700" fill="#0F766E">${esc(copy.aiPills[0])}</text>
  <rect x="116" y="234" width="48" height="24" rx="2" fill="#F8FAFC" stroke="#CBD5E1" stroke-width="1"/>
  <text x="140" y="250" text-anchor="middle" class="m" font-size="10.5" font-weight="600" fill="#334155">${esc(copy.aiPills[1])}</text>
  <rect x="170" y="234" width="54" height="24" rx="2" fill="#F8FAFC" stroke="#CBD5E1" stroke-width="1"/>
  <text x="197" y="250" text-anchor="middle" class="m" font-size="10.5" font-weight="600" fill="#334155">${esc(copy.aiPills[2])}</text>

  <!-- Zero-Trust Boundary -->
  <text x="139" y="348" text-anchor="middle" class="s" font-size="11" font-weight="700" fill="#B45309">${esc(copy.ztTop)}</text>
  <line x1="32" y1="358" x2="246" y2="358" stroke="#D97706" stroke-width="1.3" stroke-dasharray="5 4"/>
  <text x="139" y="374" text-anchor="middle" class="m" font-size="10" fill="#92400E">${esc(copy.ztBot)}</text>

  <!-- Human / Verifier Principal Card -->
  <rect x="32" y="466" width="214" height="174" rx="4" fill="#FFFFFF" stroke="#B45309" stroke-width="1.3"/>
  <rect x="32" y="466" width="214" height="3.5" rx="1" fill="#D97706"/>
  ${crystalStepBadge(52, 490, 11, 'PK', AMBER_CRYSTAL, '#FFFFFF')}
  <text x="70" y="489" class="s" font-size="13" font-weight="700" fill="#0F172A">${esc(copy.humanTitle)}</text>
  <text x="70" y="504" class="s" font-size="10" fill="#64748B">${esc(copy.humanSub)}</text>
  <line x1="44" y1="514" x2="234" y2="514" stroke="#E2E8F0" stroke-width="1"/>
  <text x="44" y="534" class="s" font-size="11" font-weight="600" fill="#0F172A">${esc(copy.humanLines[0])}</text>
  <text x="44" y="551" class="m" font-size="10.2" fill="#B45309">${esc(copy.humanLines[1])}</text>
  <text x="44" y="578" class="s" font-size="11" font-weight="600" fill="#0F172A">${esc(copy.humanLines[2])}</text>
  <text x="44" y="595" class="s" font-size="10.5" fill="#475569">${esc(copy.humanLines[3])}</text>
  <rect x="44" y="608" width="190" height="20" rx="2" fill="#FFFBEB" stroke="#FDE68A"/>
  <text x="139" y="622" text-anchor="middle" class="m" font-size="9" fill="#92400E">.phycord/trust/keys.json (pub)</text>

  <!-- ==================== RIGHT CONTAINER: PHYCORD RUNTIME ==================== -->
  <rect x="288" y="102" width="880" height="548" rx="4" fill="#F8FAFC" stroke="#CBD5E1" stroke-width="1.2"/>
  <text x="308" y="123" class="s" font-size="12" font-weight="700" fill="#0F172A">${esc(copy.runtimeTitle)}</text>
  <text x="1144" y="123" text-anchor="end" class="m" font-size="10.5" fill="#475569">${esc(copy.sandboxBadge)}</text>

  <!-- ROW 1: 01 Cerebellum (cas-status) + 02 Neocortex (focus) -->
  <!-- Node 01 -->
  <rect x="308" y="136" width="394" height="134" rx="4" fill="#FFFFFF" stroke="#CBD5E1" stroke-width="1.1"/>
  ${crystalStepBadge(328, 158, 11, '01', TEAL_CRYSTAL)}
  <text x="346" y="158" class="s" font-size="12.5" font-weight="700" fill="#0F172A">${esc(copy.n1Head)}</text>
  <text x="346" y="173" class="s" font-size="10.5" fill="#64748B">${esc(copy.n1Sub)}</text>
  <line x1="320" y1="183" x2="690" y2="183" stroke="#F1F5F9" stroke-width="1"/>
  <text x="320" y="200" class="s" font-size="11" fill="#334155">${esc(copy.n1Lines[0])}</text>
  <text x="320" y="217" class="s" font-size="11" fill="#334155">${esc(copy.n1Lines[1])}</text>
  <text x="320" y="234" class="m" font-size="10.2" fill="#0F172A">${esc(copy.n1Lines[2])}</text>
  <text x="320" y="255" class="m" font-size="10.2" font-weight="700" fill="#0F766E">${esc(copy.n1Lines[3])}</text>

  <!-- Node 02 -->
  <rect x="748" y="136" width="396" height="134" rx="4" fill="#FFFFFF" stroke="#CBD5E1" stroke-width="1.1"/>
  ${crystalStepBadge(768, 158, 11, '02', TEAL_CRYSTAL)}
  <text x="786" y="158" class="s" font-size="12.5" font-weight="700" fill="#0F172A">${esc(copy.n2Head)}</text>
  <text x="786" y="173" class="s" font-size="10.5" fill="#64748B">${esc(copy.n2Sub)}</text>
  <line x1="760" y1="183" x2="1132" y2="183" stroke="#F1F5F9" stroke-width="1"/>
  <text x="760" y="200" class="s" font-size="11" fill="#334155">${esc(copy.n2Lines[0])}</text>
  <text x="760" y="217" class="s" font-size="11" fill="#334155">${esc(copy.n2Lines[1])}</text>
  <text x="760" y="234" class="s" font-size="11" fill="#334155">${esc(copy.n2Lines[2])}</text>
  <text x="760" y="255" class="m" font-size="10.2" font-weight="700" fill="#0F766E">${esc(copy.n2Lines[3])}</text>

  <!-- ROW 2: 03 Hippocampus (sense) + 04 Prefrontal + ACC (gate) -->
  <!-- Node 03 -->
  <rect x="308" y="300" width="346" height="168" rx="4" fill="#FFFFFF" stroke="#CBD5E1" stroke-width="1.1"/>
  ${crystalStepBadge(328, 322, 11, '03', TEAL_CRYSTAL)}
  <text x="346" y="322" class="s" font-size="12.5" font-weight="700" fill="#0F172A">${esc(copy.n3Head)}</text>
  <text x="346" y="337" class="s" font-size="10.5" fill="#64748B">${esc(copy.n3Sub)}</text>
  <line x1="320" y1="347" x2="642" y2="347" stroke="#F1F5F9" stroke-width="1"/>
  <text x="320" y="365" class="s" font-size="11" fill="#334155">${esc(copy.n3Lines[0])}</text>
  <text x="320" y="383" class="s" font-size="11" fill="#334155">${esc(copy.n3Lines[1])}</text>
  <text x="320" y="401" class="s" font-size="11" fill="#334155">${esc(copy.n3Lines[2])}</text>
  <text x="320" y="419" class="s" font-size="11" fill="#334155">${esc(copy.n3Lines[3])}</text>
  <text x="320" y="447" class="m" font-size="10.2" font-weight="700" fill="#0F766E">${esc(copy.n3Lines[4])}</text>

  <!-- Node 04 -->
  <rect x="686" y="300" width="458" height="168" rx="4" fill="#FFFFFF" stroke="#0F766E" stroke-width="1.3"/>
  ${crystalStepBadge(706, 322, 11, '04', TEAL_CRYSTAL)}
  <text x="724" y="322" class="s" font-size="12.5" font-weight="700" fill="#0F172A">${esc(copy.n4Head)}</text>
  <text x="724" y="337" class="s" font-size="10.5" fill="#64748B">${esc(copy.n4Sub)}</text>
  <line x1="698" y1="347" x2="1132" y2="347" stroke="#F1F5F9" stroke-width="1"/>
  <text x="698" y="365" class="s" font-size="11" fill="#334155">${esc(copy.n4Lines[0])}</text>
  <text x="698" y="383" class="s" font-size="11" fill="#334155">${esc(copy.n4Lines[1])}</text>
  <text x="698" y="401" class="s" font-size="11" fill="#334155">${esc(copy.n4Lines[2])}</text>
  <text x="698" y="419" class="s" font-size="11" fill="#334155">${esc(copy.n4Lines[3])}</text>
  <rect x="698" y="432" width="218" height="24" rx="2" fill="#F0FDFA" stroke="#0F766E" stroke-width="1"/>
  <text x="807" y="448" text-anchor="middle" class="m" font-size="9.6" font-weight="700" fill="#0F766E">${esc(copy.n4Pass)}</text>
  <rect x="924" y="432" width="208" height="24" rx="2" fill="#F1F5F9" stroke="#94A3B8" stroke-width="1"/>
  <text x="1028" y="448" text-anchor="middle" class="m" font-size="9.6" font-weight="600" fill="#475569">${esc(copy.n4Block)}</text>

  <!-- ROW 3: 05 Memory Write-Back & Anti-Poisoning Quarantine -->
  <rect x="308" y="502" width="836" height="128" rx="4" fill="#FFFFFF" stroke="#CBD5E1" stroke-width="1.1"/>
  ${crystalStepBadge(328, 524, 11, '05', SLATE_CRYSTAL)}
  <text x="346" y="528" class="s" font-size="12.5" font-weight="700" fill="#0F172A">${esc(copy.n5Head)}</text>
  <line x1="320" y1="540" x2="1132" y2="540" stroke="#F1F5F9" stroke-width="1"/>

  <text x="320" y="560" class="s" font-size="11.5" font-weight="700" fill="#0F172A">${esc(copy.n5LeftTitle)}</text>
  <text x="320" y="580" class="s" font-size="10.8" fill="#334155">${esc(copy.n5LeftLines[0])}</text>
  <text x="320" y="600" class="s" font-size="10.8" fill="#334155">${esc(copy.n5LeftLines[1])}</text>

  <line x1="734" y1="548" x2="734" y2="618" stroke="#E2E8F0" stroke-width="1"/>

  <text x="750" y="560" class="s" font-size="11.5" font-weight="700" fill="#0F766E">${esc(copy.n5RightTitle)}</text>
  <text x="750" y="580" class="s" font-size="10.8" fill="#334155">${esc(copy.n5RightLines[0])}</text>
  <text x="750" y="600" class="s" font-size="10.8" fill="#334155">${esc(copy.n5RightLines[1])}</text>

  <!-- ==================== DIRECTIONAL ARROWS (ZERO CROSSING) ==================== -->
  <!-- AI Agent -> 01 cas-status -->
  <line x1="246" y1="186" x2="306" y2="186" stroke="#0F766E" stroke-width="1.6" marker-end="url(#arrTeal)"/>
  <text x="275" y="178" text-anchor="middle" class="m" font-size="9.5" font-weight="700" fill="#0F766E">${esc(copy.edgeWake)}</text>

  <!-- AI Agent -> 04 gate (clean orthogonal drop in left gutter x=264 along y=285 corridor) -->
  <path d="M 246 218 L 264 218 L 264 285 L 760 285 L 760 298" fill="none" stroke="#0F766E" stroke-width="1.4" marker-end="url(#arrTeal)"/>
  <text x="312" y="279" class="m" font-size="9.5" font-weight="700" fill="#0F766E">${esc(copy.edgeGate)}</text>

  <!-- AI Agent -> 05 mark/note (along outer left gutter x=256 down to y=566) -->
  <path d="M 246 244 L 256 244 L 256 566 L 306 566" fill="none" stroke="#475569" stroke-width="1.3" stroke-dasharray="4 3" marker-end="url(#arrSlate)"/>
  <text x="282" y="558" text-anchor="middle" class="m" font-size="9.2" fill="#475569">${esc(copy.edgeWrite)}</text>

  <!-- 01 -> 02 -->
  <line x1="702" y1="203" x2="746" y2="203" stroke="#0F766E" stroke-width="1.6" marker-end="url(#arrTeal)"/>

  <!-- 02 -> 03 (via y=285 corridor down to 03 top) -->
  <path d="M 946 270 L 946 285 L 481 285 L 481 298" fill="none" stroke="#0F766E" stroke-width="1.5" marker-end="url(#arrTeal)"/>

  <!-- 03 -> 04 -->
  <line x1="654" y1="384" x2="684" y2="384" stroke="#0F766E" stroke-width="1.6" marker-end="url(#arrTeal)"/>

  <!-- 04 -> 05 -->
  <line x1="1028" y1="468" x2="1028" y2="500" stroke="#475569" stroke-width="1.5" marker-end="url(#arrSlate)"/>

  <!-- Human Principal -> 04 (via y=485 clean corridor between Row 2 and Row 3) -->
  <path d="M 246 532 L 268 532 L 268 485 L 807 485 L 807 470" fill="none" stroke="#B45309" stroke-width="1.4" stroke-dasharray="4 3" marker-end="url(#arrAmber)"/>
  <text x="536" y="480" text-anchor="middle" class="m" font-size="9.5" font-weight="700" fill="#B45309">${esc(copy.edgeSign)}</text>

  <!-- Human Principal -> 05 (verify / resolve) -->
  <line x1="246" y1="590" x2="306" y2="590" stroke="#B45309" stroke-width="1.4" stroke-dasharray="4 3" marker-end="url(#arrAmber)"/>
  <text x="276" y="605" text-anchor="middle" class="m" font-size="9" font-weight="700" fill="#B45309">${esc(copy.edgeVerify)}</text>

  <!-- 05 -> 02 / 03 Cross-Window Recall Loop along right gutter x=1156 -->
  <path d="M 1144 566 L 1157 566 L 1157 203 L 1146 203" fill="none" stroke="#0F766E" stroke-width="1.3" stroke-dasharray="4 3" marker-end="url(#arrTeal)"/>
  <text x="1152" y="384" text-anchor="middle" transform="rotate(-90 1152 384)" class="m" font-size="9.5" font-weight="600" fill="#0F766E">${esc(copy.edgeLoop)}</text>

  <!-- Footer -->
  <line x1="32" y1="664" x2="1168" y2="664" stroke="#E2E8F0" stroke-width="1"/>
  <text x="32" y="684" class="m" font-size="11" fill="#64748B">${esc(copy.footerL)}</text>
  <text x="1168" y="684" text-anchor="end" class="m" font-size="11" fill="#64748B">${esc(copy.footerR)}</text>
</svg>
`;
}

fs.writeFileSync(path.join(__dirname, 'phycord-architecture.en.svg'), renderArchitecture('en'), 'utf8');
fs.writeFileSync(path.join(__dirname, 'phycord-architecture.zh-TW.svg'), renderArchitecture('zh-TW'), 'utf8');
console.log('Generated phycord-architecture.en.svg and phycord-architecture.zh-TW.svg');
