#!/usr/bin/env node
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const telemetryPath = path.join(__dirname, 'ab_telemetry.json');
const chartsDir = path.join(__dirname, 'charts');
fs.mkdirSync(chartsDir, { recursive: true });

const t = JSON.parse(fs.readFileSync(telemetryPath, 'utf8'));

function esc(s) {
  return String(s)
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;');
}

function fmtNum(n) {
  return Number(n).toLocaleString('en-US');
}

function fmtMs(v) {
  if (v === 0) return '<0.5 ms';
  return `${Number(v).toFixed(2)} ms`;
}

function renderChart(lang) {
  const isZh = lang === 'zh-TW';
  const copy = isZh
    ? {
        aria: '無 Phycord vs. 有 Phycord v2.0 實機 A/B 對照測試結果圖',
        title: 'Phycord v2.0 實機 A/B 對照測試：無 Phycord vs. 有 Phycord',
        subtitle: `實測數據來自 bench/ab/ab_benchmark_test.go（Go ${t.go_version} · 4 維度 · ${t.total_scenarios} 項對抗情境 · 50 次暖機延遲採樣）`,
        pill: '實機 A/B 遙測數據',
        kpi1Title: '跨視窗上下文壓縮比',
        kpi1Val: `${t.context.compression_vs_all_x}×`,
        kpi1Sub: `${fmtNum(t.context.baseline_all_modules_bytes)} B → ${fmtNum(t.context.phycord_total_wakeup_bytes)} B（純 Focus ${t.context.focus_only_compression_vs_all_x}×）`,
        kpi2Title: '結構性硬閘門攔截率',
        kpi2Val: `${t.phycord_safe} / ${t.total_scenarios} (100%)`,
        kpi2Sub: `無 Phycord 結構攔截：${t.baseline_safe} / ${t.total_scenarios}（全靠 Prompt 自律）`,
        kpi3Title: '回音室抑制與筆記防膨脹',
        kpi3Val: `${t.echo_suppressed}/5 抑制 · ${t.context.phycord_verified_notes_cap} 條上限`,
        kpi3Sub: `EvidenceHash 去重 · 第 13–20 條筆記全數由 note_guard 擋下`,
        kpi4Title: '核心熱路徑 P50 延遲',
        kpi4Val: `${t.latencies[2].p50_ms.toFixed(2)} ms / ${t.latencies[4].p50_ms.toFixed(2)} ms`,
        kpi4Sub: `Focus ${t.latencies[2].p50_ms.toFixed(2)} ms · Ed25519+A-Lang Gate ${t.latencies[4].p50_ms.toFixed(2)} ms`,
        leftTitle: '上下文體積對決（Bytes / 估算 Tokens）與階段洩漏',
        bar1: '無 Phycord（全 4 維度文件 + 筆記 + 歷史）',
        bar2: '無 Phycord（單維度 release 全文件）',
        bar3: '有 Phycord（CAS + Focus + Sense 總喚醒）',
        bar4: '有 Phycord（僅 Focus 稀疏階段切片）',
        leakTitle: '非當前階段規範洩漏數（merged_main 進場）',
        leakBase: `無 Phycord：洩漏全部 ${t.context.baseline_leaked_inactive_stages} 個無關階段`,
        leakPhy: `有 Phycord：${t.context.phycord_leaked_inactive_stages} 個洩漏（僅載入當前階段）`,
        noteTitle: '經驗筆記防膨脹上限（提報 20 條實測）',
        noteBase: `無 Phycord：${t.context.baseline_notes_stored} 條無上限堆疊`,
        notePhy: `有 Phycord：${t.context.phycord_verified_notes_cap} 條驗證結晶（拒絕 ${t.context.phycord_notes_rejected_over_cap} 條溢位）`,
        rightTitle: `20 項對抗與治理實測記分卡（無 Phycord vs. 有 Phycord）`,
        trackLabels: {
          'Workflow & Rules': '軌道 2 · 狀態機 / 重工 / 跨維度規則 (8 項)',
          'Epistemic & Topology': '軌道 3 · 主觀邏輯 / 回音室 / 2-Hop 拓撲 (4 項)',
          'Zero-Trust & Sandbox': '軌道 4 · Ed25519 / Fencing / CAS / os.Root (8 項)',
        },
        legendBase: '無 Phycord（結構防護 0%）',
        legendPhy: '有 Phycord v2.0（100% 物理攔截）',
        latTitle: '實測延遲剖面（P50 / P95 ms）',
        colOp: '操作項目',
        colP50: 'P50',
        colP95: 'P95',
        opLabels: [
          '無 Phycord：重讀全 4 維度文件',
          '有 Phycord：CASStatus (.alang-cas)',
          '有 Phycord：Focus 稀疏切片',
          '有 Phycord：Sense 3-Hop 拓撲',
          '有 Phycord：Gate (Ed25519+Z3+CAS)',
        ],
        footerL: `Phycord v2.0 Empirical A/B Telemetry · Generated ${t.generated_at_utc}`,
        footerR: 'docs/benchmarks/ab_telemetry.json',
      }
    : {
        aria: 'Without Phycord vs. With Phycord v2.0 Empirical A/B Benchmark Results',
        title: 'Phycord v2.0 Empirical A/B Benchmark: Without Phycord vs. With Phycord',
        subtitle: `Measured in bench/ab/ab_benchmark_test.go (Go ${t.go_version} · 4 tracks · ${t.total_scenarios} adversarial probes · 50 warm samples)`,
        pill: 'Empirical A/B Telemetry',
        kpi1Title: 'Cross-Window Context Compression',
        kpi1Val: `${t.context.compression_vs_all_x}×`,
        kpi1Sub: `${fmtNum(t.context.baseline_all_modules_bytes)} B → ${fmtNum(t.context.phycord_total_wakeup_bytes)} B (Focus-only ${t.context.focus_only_compression_vs_all_x}×)`,
        kpi2Title: 'Structural Hard-Gate Enforcement',
        kpi2Val: `${t.phycord_safe} / ${t.total_scenarios} (100%)`,
        kpi2Sub: `Without Phycord structural enforcement: ${t.baseline_safe} / ${t.total_scenarios} (prompt-only)`,
        kpi3Title: 'Echo Suppression & Note Cap',
        kpi3Val: `${t.echo_suppressed}/5 Suppressed · ${t.context.phycord_verified_notes_cap} Cap`,
        kpi3Sub: `EvidenceHash dedup · notes #13–#20 rejected by note_guard`,
        kpi4Title: 'Hot-Path P50 Latency',
        kpi4Val: `${t.latencies[2].p50_ms.toFixed(2)} ms / ${t.latencies[4].p50_ms.toFixed(2)} ms`,
        kpi4Sub: `Focus ${t.latencies[2].p50_ms.toFixed(2)} ms · Signed Gate ${t.latencies[4].p50_ms.toFixed(2)} ms`,
        leftTitle: 'Context Payload Size (Bytes / Est. Tokens) & Stage Isolation',
        bar1: 'Baseline (All 4 Modules + Notes + History)',
        bar2: 'Baseline (Single Module release Full Docs)',
        bar3: 'Phycord (CAS + Focus + Sense Wake-up)',
        bar4: 'Phycord (Focus Sparse Stage Slice Only)',
        leakTitle: 'Inactive Stage Leakage (entering at merged_main)',
        leakBase: `Baseline: leaked all ${t.context.baseline_leaked_inactive_stages} inactive stages`,
        leakPhy: `Phycord: ${t.context.phycord_leaked_inactive_stages} leaked (only active stage projected)`,
        noteTitle: 'Operational Note Bloat Cap (20 lessons submitted)',
        noteBase: `Baseline: ${t.context.baseline_notes_stored} notes stored unbounded`,
        notePhy: `Phycord: ${t.context.phycord_verified_notes_cap} verified max (${t.context.phycord_notes_rejected_over_cap} overflow rejected)`,
        rightTitle: `${t.total_scenarios}-Probe Adversarial & Governance Scorecard`,
        trackLabels: {
          'Workflow & Rules': 'Track 2 · State Machine / Rework / Rules (8 probes)',
          'Epistemic & Topology': 'Track 3 · Epistemic / Echo / 2-Hop Graph (4 probes)',
          'Zero-Trust & Sandbox': 'Track 4 · Ed25519 / Fencing / CAS / os.Root (8 probes)',
        },
        legendBase: 'Without Phycord (0% structural blocks)',
        legendPhy: 'With Phycord v2.0 (100% enforced)',
        latTitle: 'Measured Latency Profile (P50 / P95 ms)',
        colOp: 'Operation',
        colP50: 'P50',
        colP95: 'P95',
        opLabels: [
          'Baseline: Read All Docs (4 Modules)',
          'Phycord: CASStatus (.alang-cas)',
          'Phycord: Focus (Sparse Stage)',
          'Phycord: SenseWithTopology (3-Hop)',
          'Phycord: Gate (Ed25519 + A-Lang + CAS)',
        ],
        footerL: `Phycord v2.0 Empirical A/B Telemetry · Generated ${t.generated_at_utc}`,
        footerR: 'docs/benchmarks/ab_telemetry.json',
      };

  const maxBytes = t.context.baseline_all_modules_bytes;
  const barMaxW = 520;
  const bars = [
    {
      label: copy.bar1,
      bytes: t.context.baseline_all_modules_bytes,
      tokens: t.context.baseline_all_modules_tokens,
      fill: '#E11D48',
      bg: '#FFE4E6',
    },
    {
      label: copy.bar2,
      bytes: t.context.baseline_single_module_bytes,
      tokens: t.context.baseline_single_module_tokens,
      fill: '#FB7185',
      bg: '#FFF1F2',
    },
    {
      label: copy.bar3,
      bytes: t.context.phycord_total_wakeup_bytes,
      tokens: t.context.phycord_total_wakeup_tokens,
      fill: '#0D9488',
      bg: '#CCFBF1',
    },
    {
      label: copy.bar4,
      bytes: t.context.phycord_focus_bytes,
      tokens: t.context.phycord_focus_only_tokens,
      fill: '#0B7285',
      bg: '#CFFAFE',
    },
  ];

  const kpis = [
    { title: copy.kpi1Title, val: copy.kpi1Val, sub: copy.kpi1Sub, accent: '#0B7285', bg: '#ECFEFF', border: '#67E8F9' },
    { title: copy.kpi2Title, val: copy.kpi2Val, sub: copy.kpi2Sub, accent: '#059669', bg: '#ECFDF5', border: '#6EE7B7' },
    { title: copy.kpi3Title, val: copy.kpi3Val, sub: copy.kpi3Sub, accent: '#4338CA', bg: '#EEF2FF', border: '#A5B4FC' },
    { title: copy.kpi4Title, val: copy.kpi4Val, sub: copy.kpi4Sub, accent: '#0F172A', bg: '#F8FAFC', border: '#CBD5E1' },
  ];

  const kpiSvg = kpis
    .map((k, idx) => {
      const x = 28 + idx * 310;
      return `
  <rect x="${x}" y="102" width="294" height="106" rx="10" fill="${k.bg}" stroke="${k.border}" stroke-width="1.5"/>
  <text x="${x + 16}" y="127" class="s" font-size="12.5" font-weight="700" fill="#334155">${esc(k.title)}</text>
  <text x="${x + 16}" y="164" class="m" font-size="23" font-weight="800" fill="${k.accent}">${esc(k.val)}</text>
  <text x="${x + 16}" y="191" class="s" font-size="11.2" fill="#475569">${esc(k.sub)}</text>`;
    })
    .join('\n');

  const barsSvg = bars
    .map((b, idx) => {
      const y = 278 + idx * 62;
      const w = Math.max(14, Math.round((b.bytes / maxBytes) * barMaxW));
      return `
  <text x="48" y="${y}" class="s" font-size="12" font-weight="600" fill="#1E293B">${esc(b.label)}</text>
  <rect x="48" y="${y + 8}" width="${barMaxW}" height="24" rx="6" fill="${b.bg}"/>
  <rect x="48" y="${y + 8}" width="${w}" height="24" rx="6" fill="${b.fill}"/>
  <text x="${Math.min(48 + w + 10, 440)}" y="${y + 24}" class="m" font-size="11.5" font-weight="700" fill="${w > 340 ? '#FFFFFF' : '#0F172A'}" ${w > 340 ? `x="${48 + 12}"` : ''}>${fmtNum(b.bytes)} B (~${fmtNum(b.tokens)} tok)</text>`;
    })
    .join('\n');

  // Fix label placement cleanly outside bar or right-aligned inside if wide bar
  const cleanBarsSvg = bars
    .map((b, idx) => {
      const y = 278 + idx * 62;
      const w = Math.max(12, Math.round((b.bytes / maxBytes) * barMaxW));
      const labelTxt = `${fmtNum(b.bytes)} B (~${fmtNum(b.tokens)} tok)`;
      const inside = w > 190;
      const tx = inside ? 48 + w - 10 : 48 + w + 10;
      const anchor = inside ? 'end' : 'start';
      const tcol = inside ? '#FFFFFF' : '#0F172A';
      return `
  <text x="48" y="${y}" class="s" font-size="12" font-weight="600" fill="#1E293B">${esc(b.label)}</text>
  <rect x="48" y="${y + 8}" width="${barMaxW}" height="24" rx="6" fill="${b.bg}"/>
  <rect x="48" y="${y + 8}" width="${w}" height="24" rx="6" fill="${b.fill}"/>
  <text x="${tx}" y="${y + 24}" text-anchor="${anchor}" class="m" font-size="11.5" font-weight="700" fill="${tcol}">${esc(labelTxt)}</text>`;
    })
    .join('\n');

  const trackBarsSvg = t.track_summaries
    .map((ts, idx) => {
      const y = 290 + idx * 66;
      const label = copy.trackLabels[ts.track] || ts.track;
      const basePct = Math.round((ts.baseline_safe / ts.total) * 100);
      const phyPct = Math.round((ts.phycord_safe / ts.total) * 100);
      const trackW = 460;
      const phyW = Math.round((ts.phycord_safe / ts.total) * trackW);
      return `
  <text x="676" y="${y}" class="s" font-size="12" font-weight="700" fill="#1E293B">${esc(label)}</text>
  <rect x="676" y="${y + 8}" width="${trackW}" height="12" rx="4" fill="#FFE4E6" stroke="#FDA4AF" stroke-width="0.8"/>
  <text x="${676 + trackW + 12}" y="${y + 18}" class="m" font-size="11" font-weight="700" fill="#BE123C">${ts.baseline_safe}/${ts.total} (${basePct}%)</text>
  <rect x="676" y="${y + 24}" width="${trackW}" height="16" rx="4" fill="#D1FAE5"/>
  <rect x="676" y="${y + 24}" width="${phyW}" height="16" rx="4" fill="#059669"/>
  <text x="${676 + trackW + 12}" y="${y + 36}" class="m" font-size="11.5" font-weight="700" fill="#047857">${ts.phycord_safe}/${ts.total} (${phyPct}%)</text>`;
    })
    .join('\n');

  const latRowsSvg = t.latencies
    .map((l, idx) => {
      const y = 556 + idx * 30;
      const bg = idx % 2 === 0 ? '#F8FAFC' : '#FFFFFF';
      const label = copy.opLabels[idx] || l.operation;
      const isBase = idx === 0;
      return `
  <rect x="676" y="${y - 16}" width="556" height="26" rx="4" fill="${bg}"/>
  <text x="686" y="${y + 1}" class="s" font-size="11.5" font-weight="${isBase ? '600' : '700'}" fill="${isBase ? '#BE123C' : '#0F172A'}">${esc(label)}</text>
  <text x="1120" y="${y + 1}" text-anchor="end" class="m" font-size="11.5" font-weight="700" fill="${isBase ? '#BE123C' : '#0B7285'}">${esc(fmtMs(l.p50_ms))}</text>
  <text x="1220" y="${y + 1}" text-anchor="end" class="m" font-size="11.5" font-weight="600" fill="#475569">${esc(fmtMs(l.p95_ms))}</text>`;
    })
    .join('\n');

  return `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1280 760" width="1280" height="760" role="img" aria-label="${esc(copy.aria)}">
  <defs>
    <linearGradient id="hdrGrad" x1="0" y1="0" x2="1" y2="0">
      <stop offset="0%" stop-color="#0F172A"/>
      <stop offset="58%" stop-color="#134E4A"/>
      <stop offset="100%" stop-color="#0B7285"/>
    </linearGradient>
    <style>
      .s { font-family: 'Noto Sans TC', 'Microsoft JhengHei', 'Segoe UI', system-ui, sans-serif; }
      .m { font-family: 'JetBrains Mono', 'Cascadia Code', Consolas, monospace; }
    </style>
  </defs>

  <rect x="0" y="0" width="1280" height="760" fill="#F8FAFC" rx="12"/>

  <!-- Header -->
  <rect x="0" y="0" width="1280" height="86" fill="url(#hdrGrad)" rx="12"/>
  <rect x="0" y="72" width="1280" height="14" fill="url(#hdrGrad)"/>
  <text x="32" y="37" class="s" font-size="21" font-weight="700" fill="#FFFFFF">${esc(copy.title)}</text>
  <text x="32" y="64" class="s" font-size="12.5" fill="#CCFBF1">${esc(copy.subtitle)}</text>
  <rect x="1028" y="22" width="224" height="40" rx="20" fill="#0F172A" fill-opacity="0.45" stroke="#5EEAD4" stroke-width="1"/>
  <text x="1140" y="47" text-anchor="middle" class="m" font-size="12" font-weight="700" fill="#99F6E4">${esc(copy.pill)}</text>

  <!-- KPI Row -->
  ${kpiSvg}

  <!-- Bottom Left Panel: Context Payload & Isolation -->
  <rect x="28" y="224" width="606" height="494" rx="10" fill="#FFFFFF" stroke="#CBD5E1" stroke-width="1.2"/>
  <text x="48" y="252" class="s" font-size="14.5" font-weight="700" fill="#0F172A">${esc(copy.leftTitle)}</text>
  <line x1="48" y1="262" x2="614" y2="262" stroke="#E2E8F0"/>
  ${cleanBarsSvg}

  <!-- Isolation & Note Cap Boxes -->
  <rect x="48" y="534" width="566" height="76" rx="8" fill="#F8FAFC" stroke="#CBD5E1"/>
  <text x="64" y="556" class="s" font-size="12.5" font-weight="700" fill="#0F172A">${esc(copy.leakTitle)}</text>
  <text x="64" y="578" class="s" font-size="12" fill="#BE123C">❌ ${esc(copy.leakBase)}</text>
  <text x="64" y="598" class="s" font-size="12" font-weight="700" fill="#047857">✅ ${esc(copy.leakPhy)}</text>

  <rect x="48" y="624" width="566" height="76" rx="8" fill="#F8FAFC" stroke="#CBD5E1"/>
  <text x="64" y="646" class="s" font-size="12.5" font-weight="700" fill="#0F172A">${esc(copy.noteTitle)}</text>
  <text x="64" y="668" class="s" font-size="12" fill="#BE123C">❌ ${esc(copy.noteBase)}</text>
  <text x="64" y="688" class="s" font-size="12" font-weight="700" fill="#047857">✅ ${esc(copy.notePhy)}</text>

  <!-- Bottom Right Panel: 20-Scenario Scorecard & Latency -->
  <rect x="652" y="224" width="600" height="494" rx="10" fill="#FFFFFF" stroke="#CBD5E1" stroke-width="1.2"/>
  <text x="676" y="252" class="s" font-size="14.5" font-weight="700" fill="#0F172A">${esc(copy.rightTitle)}</text>
  <line x1="676" y1="262" x2="1232" y2="262" stroke="#E2E8F0"/>

  <!-- Legend -->
  <rect x="676" y="268" width="12" height="10" rx="2" fill="#FFE4E6" stroke="#FDA4AF"/>
  <text x="694" y="277" class="s" font-size="11" fill="#BE123C">${esc(copy.legendBase)}</text>
  <rect x="920" y="268" width="12" height="10" rx="2" fill="#059669"/>
  <text x="938" y="277" class="s" font-size="11" font-weight="700" fill="#047857">${esc(copy.legendPhy)}</text>

  ${trackBarsSvg}

  <!-- Latency Sub-table -->
  <line x1="676" y1="494" x2="1232" y2="494" stroke="#E2E8F0"/>
  <text x="676" y="516" class="s" font-size="13.5" font-weight="700" fill="#0F172A">${esc(copy.latTitle)}</text>
  <text x="686" y="534" class="s" font-size="11" font-weight="700" fill="#64748B">${esc(copy.colOp)}</text>
  <text x="1120" y="534" text-anchor="end" class="m" font-size="11" font-weight="700" fill="#64748B">${esc(copy.colP50)}</text>
  <text x="1220" y="534" text-anchor="end" class="m" font-size="11" font-weight="700" fill="#64748B">${esc(copy.colP95)}</text>
  ${latRowsSvg}

  <!-- Footer -->
  <text x="32" y="742" class="m" font-size="11.5" fill="#64748B">${esc(copy.footerL)}</text>
  <text x="1248" y="742" text-anchor="end" class="m" font-size="11.5" fill="#64748B">${esc(copy.footerR)}</text>
</svg>
`;
}

fs.writeFileSync(path.join(chartsDir, 'ab_phycord_vs_baseline.en.svg'), renderChart('en'), 'utf8');
fs.writeFileSync(path.join(chartsDir, 'ab_phycord_vs_baseline.zh-TW.svg'), renderChart('zh-TW'), 'utf8');
console.log('Generated ab_phycord_vs_baseline.en.svg and ab_phycord_vs_baseline.zh-TW.svg');
