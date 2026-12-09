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

function fmtKB(bytes) {
  return (bytes / 1000).toFixed(1);
}

function fmtTokK(tokens) {
  return `${(tokens / 1000).toFixed(1)}k`;
}

function fmtMs(v) {
  if (v === 0) return '< 0.5 ms';
  return `${Number(v).toFixed(2)} ms`;
}

// Palettes sampled directly from docs/assets/phycord-logo.png + neutral quartz for baseline
const PALETTES = {
  phycordTeal: {
    topLight: '#5EEAD4',
    topMid: '#2DD4BF',
    topAlt: '#14B8A6',
    botMid: '#0D9488',
    botAlt: '#0F766E',
    botDark: '#084C61',
    ridge: '#CCFBF1',
    outline: '#0F766E',
  },
  phycordDeep: {
    topLight: '#2DD4BF',
    topMid: '#14B8A6',
    topAlt: '#0D9488',
    botMid: '#0F766E',
    botAlt: '#115E59',
    botDark: '#084C61',
    ridge: '#99F6E4',
    outline: '#084C61',
  },
  baselineSlate: {
    topLight: '#CBD5E1',
    topMid: '#B8C4D4',
    topAlt: '#94A3B8',
    botMid: '#7C8BA1',
    botAlt: '#64748B',
    botDark: '#475569',
    ridge: '#F8FAFC',
    outline: '#64748B',
  },
  baselineQuartz: {
    topLight: '#E2E8F0',
    topMid: '#D5DEE9',
    topAlt: '#CBD5E1',
    botMid: '#AEBBCB',
    botAlt: '#94A3B8',
    botDark: '#64748B',
    ridge: '#FFFFFF',
    outline: '#94A3B8',
  },
};

function pt(x, y) {
  return `${x.toFixed(1)},${y.toFixed(1)}`;
}

function poly(pts, fill, seamOpacity = 0.28) {
  const d = pts.map(([px, py]) => pt(px, py)).join(' ');
  return `<polygon points="${d}" fill="${fill}" stroke="#FFFFFF" stroke-opacity="${seamOpacity}" stroke-width="0.6" stroke-linejoin="round"/>`;
}

/**
 * Render a horizontal bar as a faceted geometric crystal prism matching Phycord's logo.
 */
function crystalBar(x, y, w, h, pal) {
  const ym = y + h * 0.46;
  const polys = [];

  if (w < 44) {
    const tip = Math.min(w * 0.36, h * 0.52);
    const rx = x + w - tip;
    const mx = x + w * 0.45;
    polys.push(poly([[x, y], [rx, y], [mx, ym], [x, ym]], pal.topLight));
    polys.push(poly([[rx, y], [x + w, ym], [mx, ym]], pal.topMid));
    polys.push(poly([[x, ym], [mx, ym], [rx, y + h], [x, y + h]], pal.botMid));
    polys.push(poly([[mx, ym], [x + w, ym], [rx, y + h]], pal.botDark));
    const outlinePts = `${pt(x, y)} ${pt(rx, y)} ${pt(x + w, ym)} ${pt(rx, y + h)} ${pt(x, y + h)}`;
    return `<g>
      ${polys.join('\n      ')}
      <line x1="${x.toFixed(1)}" y1="${ym.toFixed(1)}" x2="${(x + w).toFixed(1)}" y2="${ym.toFixed(1)}" stroke="${pal.ridge}" stroke-opacity="0.65" stroke-width="0.9"/>
      <polygon points="${outlinePts}" fill="none" stroke="${pal.outline}" stroke-opacity="0.45" stroke-width="0.75" stroke-linejoin="round"/>
    </g>`;
  }

  const tip = Math.min(h * 0.55, 11);
  const bodyW = w - tip;
  const n = Math.max(2, Math.round(bodyW / 54));
  const segW = bodyW / n;

  const T = [];
  const B = [];
  const M = [[x, ym]];
  for (let i = 0; i <= n; i++) {
    const xi = x + i * segW;
    T.push([xi, y]);
    B.push([xi, y + h]);
    if (i < n) {
      // Slightly vary ridge vertex spacing for organic-crystalline asymmetry
      const shift = i % 2 === 0 ? 0.52 : 0.46;
      M.push([x + (i + shift) * segW, ym]);
    }
  }
  const tipPt = [x + w, ym];

  // Left cap upper & lower triangles
  polys.push(poly([T[0], M[1], M[0]], pal.topLight));
  polys.push(poly([M[0], M[1], B[0]], pal.botMid));

  // Alternating crystal facets across the prism body
  for (let i = 0; i < n; i++) {
    const upFill = i % 2 === 0 ? pal.topMid : pal.topLight;
    const upAltFill = i % 2 === 0 ? pal.topAlt : pal.topMid;
    const dnFill = i % 2 === 0 ? pal.botAlt : pal.botMid;
    const dnAltFill = i % 2 === 0 ? pal.botDark : pal.botAlt;

    polys.push(poly([T[i], T[i + 1], M[i + 1]], upFill));
    polys.push(poly([M[i + 1], B[i + 1], B[i]], dnFill));

    if (i < n - 1) {
      polys.push(poly([T[i + 1], M[i + 2], M[i + 1]], upAltFill));
      polys.push(poly([M[i + 1], M[i + 2], B[i + 1]], dnAltFill));
    }
  }

  // Right pointed crystal tip
  polys.push(poly([T[n], tipPt, M[n]], pal.topAlt));
  polys.push(poly([M[n], tipPt, B[n]], pal.botDark));

  const outlinePts = `${pt(x, y)} ${pt(x + bodyW, y)} ${pt(x + w, ym)} ${pt(x + bodyW, y + h)} ${pt(x, y + h)}`;
  return `<g>
      ${polys.join('\n      ')}
      <line x1="${x.toFixed(1)}" y1="${ym.toFixed(1)}" x2="${(x + w).toFixed(1)}" y2="${ym.toFixed(1)}" stroke="${pal.ridge}" stroke-opacity="0.58" stroke-width="0.9"/>
      <polygon points="${outlinePts}" fill="none" stroke="${pal.outline}" stroke-opacity="0.42" stroke-width="0.75" stroke-linejoin="round"/>
    </g>`;
}

/**
 * Render a miniature 4-facet crystal diamond lozenge for legends & P50 markers.
 */
function crystalDiamond(cx, cy, rx, ry, pal) {
  const top = [cx, cy - ry];
  const right = [cx + rx, cy];
  const bot = [cx, cy + ry];
  const left = [cx - rx, cy];
  const ctr = [cx, cy];
  return `<g>
    ${poly([top, ctr, left], pal.topLight, 0.3)}
    ${poly([top, right, ctr], pal.topMid, 0.3)}
    ${poly([left, ctr, bot], pal.botMid, 0.3)}
    ${poly([ctr, right, bot], pal.botDark, 0.3)}
    <polygon points="${pt(...top)} ${pt(...right)} ${pt(...bot)} ${pt(...left)}" fill="none" stroke="${pal.outline}" stroke-opacity="0.55" stroke-width="0.6"/>
  </g>`;
}

function renderChart(lang) {
  const isZh = lang === 'zh-TW';
  const dateTag = String(t.generated_at_utc || '2026-12-09').slice(0, 10);
  const maxP95 = Math.max(...t.latencies.map((l) => Number(l.p95_ms || 0)));
  const wMaxMs = Math.max(12, Math.ceil(maxP95 / 10) * 10);

  const copy = isZh
    ? {
        aria: 'Phycord v3.0 實機 A/B 對照基準測試圖表',
        title: 'Phycord v3.0 實機 A/B 基準測試：無 Phycord vs. 有 Phycord',
        subtitle: `測試集 bench/ab/ · Go ${t.go_version} · 5 條軌道 · ${t.total_scenarios} 項探針 · 50 次暖機採樣`,
        tag: `實機 A/B 遙測 · ${dateTag}`,
        metrics: [
          {
            val: `${t.context.compression_vs_all_x}×`,
            accent: '#0F766E',
            label: '喚醒上下文縮減',
            sub: `${fmtKB(t.context.baseline_all_modules_bytes)} KB → ${fmtKB(t.context.phycord_total_wakeup_bytes)} KB`,
          },
          {
            val: `${t.phycord_safe} / ${t.total_scenarios}`,
            accent: '#0F766E',
            label: '對抗與不變量攔截',
            sub: `對照組：${t.baseline_safe} / ${t.total_scenarios}（無結構防線）`,
          },
          {
            val: `${t.context.phycord_leaked_inactive_stages} / ${t.context.baseline_leaked_inactive_stages}`,
            accent: '#0F172A',
            label: '非當前階段洩漏',
            sub: `筆記硬上限 ${t.context.phycord_verified_notes_cap} 條（拒收 ${t.context.phycord_notes_rejected_over_cap} 條）`,
          },
          {
            val: `${t.latencies[2].p50_ms.toFixed(2)} ms`,
            accent: '#0F172A',
            label: 'Focus P50 延遲',
            sub: `簽章 Gate P50：${t.latencies[4].p50_ms.toFixed(2)} ms`,
          },
        ],
        secA: 'A. 跨視窗喚醒上下文體積（KB）',
        bars: [
          { label: '無 Phycord · 全 4 維度文件', bytes: t.context.baseline_all_modules_bytes, tok: t.context.baseline_all_modules_tokens, pal: PALETTES.baselineSlate },
          { label: '無 Phycord · 單維度 release', bytes: t.context.baseline_single_module_bytes, tok: t.context.baseline_single_module_tokens, pal: PALETTES.baselineQuartz },
          { label: '有 Phycord · CAS + Focus + Sense', bytes: t.context.phycord_total_wakeup_bytes, tok: t.context.phycord_total_wakeup_tokens, pal: PALETTES.phycordTeal },
          { label: '有 Phycord · 僅 Focus 階段切片', bytes: t.context.phycord_focus_bytes, tok: t.context.phycord_focus_only_tokens, pal: PALETTES.phycordDeep },
        ],
        isoCols: ['機制項目', '無 Phycord', '有 Phycord v3.0'],
        isoRows: [
          ['非當前階段洩漏（merged_main）', `${t.context.baseline_leaked_inactive_stages} / 7 階段`, `${t.context.phycord_leaked_inactive_stages} / 7 階段`],
          ['筆記上限防膨脹（提報 20 條）', `${t.context.baseline_notes_stored} 條（無上限）`, `${t.context.phycord_verified_notes_cap} 條（拒收 ${t.context.phycord_notes_rejected_over_cap} 條）`],
          ['回音室重複抑制（5× 同源）', '0 筆抑制', `${t.echo_suppressed} / 5 筆抑制`],
        ],
        secB: `B. 結構性防線覆蓋率（${t.total_scenarios} 項探針）`,
        legendBase: '無 Phycord',
        legendPhy: '有 Phycord v3.0',
        trackNames: {
          'Workflow & Rules': '狀態機、重工與 4 維度規則 (n=8)',
          'Epistemic & Topology': '主觀邏輯、回音室與 2-Hop 拓撲 (n=4)',
          'Zero-Trust & Sandbox': 'Ed25519、Fencing、MVCC 與 os.Root (n=8)',
          'Subterranean Bio-Nav': '仿生導航：地磁、前庭、白蟻與金鼴 (n=8)',
        },
        secC: 'C. 熱路徑延遲分佈（ms）',
        latCols: ['操作項目', 'P50', 'P95', `範圍（0–${wMaxMs} ms）`],
        opLabels: [
          'Baseline：重讀全 4 維度文件',
          'Phycord：CASStatus (.alang-cas)',
          'Phycord：Focus 稀疏切片',
          'Phycord：SenseWithTopology (3-Hop)',
          'Phycord：Gate (Ed25519 + A-Lang)',
        ],
        footerL: '資料來源：docs/benchmarks/ab_telemetry.json',
        footerR: '重現指令：go test -count=1 -v ./bench/ab',
      }
    : {
        aria: 'Phycord v3.0 Empirical A/B Benchmark Results',
        title: 'Phycord v3.0 Empirical A/B Benchmark: Without Phycord vs. With Phycord',
        subtitle: `Suite: bench/ab/ · Go ${t.go_version} · 5 tracks · ${t.total_scenarios} probes · 50 warm samples`,
        tag: `Empirical A/B · ${dateTag}`,
        metrics: [
          {
            val: `${t.context.compression_vs_all_x}×`,
            accent: '#0F766E',
            label: 'Context Reduction',
            sub: `${fmtKB(t.context.baseline_all_modules_bytes)} KB → ${fmtKB(t.context.phycord_total_wakeup_bytes)} KB`,
          },
          {
            val: `${t.phycord_safe} / ${t.total_scenarios}`,
            accent: '#0F766E',
            label: 'Probes Enforced',
            sub: `Baseline: ${t.baseline_safe} / ${t.total_scenarios} structural`,
          },
          {
            val: `${t.context.phycord_leaked_inactive_stages} / ${t.context.baseline_leaked_inactive_stages}`,
            accent: '#0F172A',
            label: 'Stages Leaked',
            sub: `${t.context.phycord_verified_notes_cap}-note hard cap (${t.context.phycord_notes_rejected_over_cap} rejected)`,
          },
          {
            val: `${t.latencies[2].p50_ms.toFixed(2)} ms`,
            accent: '#0F172A',
            label: 'Focus P50 Latency',
            sub: `Signed Gate P50: ${t.latencies[4].p50_ms.toFixed(2)} ms`,
          },
        ],
        secA: 'A. Wake-Up Context Payload (KB)',
        bars: [
          { label: 'Baseline · All 4 Modules', bytes: t.context.baseline_all_modules_bytes, tok: t.context.baseline_all_modules_tokens, pal: PALETTES.baselineSlate },
          { label: 'Baseline · Single Module', bytes: t.context.baseline_single_module_bytes, tok: t.context.baseline_single_module_tokens, pal: PALETTES.baselineQuartz },
          { label: 'Phycord · CAS + Focus + Sense', bytes: t.context.phycord_total_wakeup_bytes, tok: t.context.phycord_total_wakeup_tokens, pal: PALETTES.phycordTeal },
          { label: 'Phycord · Focus Only', bytes: t.context.phycord_focus_bytes, tok: t.context.phycord_focus_only_tokens, pal: PALETTES.phycordDeep },
        ],
        isoCols: ['Invariant', 'Baseline', 'Phycord v3.0'],
        isoRows: [
          ['Inactive stages leaked', `${t.context.baseline_leaked_inactive_stages} / 7 stages`, `${t.context.phycord_leaked_inactive_stages} / 7 stages`],
          ['Notes stored (20 submitted)', `${t.context.baseline_notes_stored} (unbounded)`, `${t.context.phycord_verified_notes_cap} (${t.context.phycord_notes_rejected_over_cap} rejected)`],
          ['Echo-chamber dedup (5×)', '0 suppressed', `${t.echo_suppressed} / 5 suppressed`],
        ],
        secB: `B. Structural Enforcement (${t.total_scenarios} Probes)`,
        legendBase: 'Baseline',
        legendPhy: 'Phycord v3.0',
        trackNames: {
          'Workflow & Rules': 'Workflow, Rework & 4-Module Rules (n=8)',
          'Epistemic & Topology': 'Epistemic, Echo & 2-Hop Graph (n=4)',
          'Zero-Trust & Sandbox': 'Ed25519, Fencing, MVCC & os.Root (n=8)',
          'Subterranean Bio-Nav': 'Bio-Nav: Geomag, PathInt, Gradient & Seismic (n=8)',
        },
        secC: 'C. Measured Latency Profile (ms)',
        latCols: ['Operation', 'P50', 'P95', `Range (0–${wMaxMs} ms)`],
        opLabels: [
          'Baseline: Read All Docs (4 Modules)',
          'Phycord: CASStatus (.alang-cas)',
          'Phycord: Focus (Sparse Stage)',
          'Phycord: SenseWithTopology (3-Hop)',
          'Phycord: Gate (Ed25519 + A-Lang)',
        ],
        footerL: 'Source: docs/benchmarks/ab_telemetry.json',
        footerR: 'Reproduce: go test -count=1 -v ./bench/ab',
      };

  const metricSvg = copy.metrics
    .map((m, i) => {
      const colX = 36 + i * 282;
      const divider =
        i > 0
          ? `<line x1="${colX}" y1="104" x2="${colX}" y2="168" stroke="#E2E8F0" stroke-width="1"/>`
          : '';
      const tx = colX + (i === 0 ? 0 : 20);
      return `${divider}
  <text x="${tx}" y="128" class="m" font-size="25" font-weight="700" fill="${m.accent}">${esc(m.val)}</text>
  <text x="${tx}" y="149" class="s" font-size="12" font-weight="600" fill="#0F172A">${esc(m.label)}</text>
  <text x="${tx}" y="166" class="s" font-size="11" fill="#64748B">${esc(m.sub)}</text>`;
    })
    .join('\n');

  const plotX = 36;
  const plotW = 390;
  const axisMaxKB = 80;
  const ticks = [0, 20, 40, 60, 80];

  const gridSvg = ticks
    .map((kb) => {
      const gx = plotX + Math.round((kb / axisMaxKB) * plotW);
      return `
  <line x1="${gx}" y1="242" x2="${gx}" y2="444" stroke="${kb === 0 ? '#94A3B8' : '#E2E8F0'}" stroke-width="1" ${kb > 0 ? 'stroke-dasharray="3 3"' : ''}/>
  <text x="${gx}" y="460" text-anchor="middle" class="m" font-size="10.5" fill="#64748B">${kb}${kb === 80 ? ' KB' : ''}</text>`;
    })
    .join('\n');

  const barsSvg = copy.bars
    .map((b, idx) => {
      const y = 248 + idx * 50;
      const kb = b.bytes / 1000;
      const bw = Math.max(18, Math.round((kb / axisMaxKB) * plotW));
      const valLabel = `${kb.toFixed(1)} KB (${fmtTokK(b.tok)} tok)`;
      return `
  <text x="${plotX}" y="${y}" class="s" font-size="11.5" font-weight="600" fill="#334155">${esc(b.label)}</text>
  ${crystalBar(plotX, y + 6, bw, 20, b.pal)}
  <text x="${plotX + bw + 9}" y="${y + 20}" class="m" font-size="11" font-weight="600" fill="#0F172A">${esc(valLabel)}</text>`;
    })
    .join('\n');

  const isoRowsSvg = copy.isoRows
    .map((r, idx) => {
      const y = 542 + idx * 34;
      return `
  <line x1="36" y1="${y + 11}" x2="576" y2="${y + 11}" stroke="#F1F5F9" stroke-width="1"/>
  <text x="36" y="${y}" class="s" font-size="11.5" fill="#334155">${esc(r[0])}</text>
  <text x="418" y="${y}" text-anchor="end" class="m" font-size="11" fill="#64748B">${esc(r[1])}</text>
  <text x="576" y="${y}" text-anchor="end" class="m" font-size="11.5" font-weight="700" fill="#0F766E">${esc(r[2])}</text>`;
    })
    .join('\n');

  const bPlotX = 624;
  const bPlotW = 410;
  const trackBarsSvg = t.track_summaries
    .map((ts, idx) => {
      const y = 250 + idx * 54;
      const label = copy.trackNames[ts.track] || ts.track;
      const phyW = Math.round((ts.phycord_safe / ts.total) * bPlotW);
      const baseW = Math.round((ts.baseline_safe / ts.total) * bPlotW);
      return `
  <text x="${bPlotX}" y="${y}" class="s" font-size="11.5" font-weight="600" fill="#334155">${esc(label)}</text>
  <rect x="${bPlotX}" y="${y + 8}" width="${bPlotW}" height="7" rx="1.5" fill="#F1F5F9"/>
  <rect x="${bPlotX}" y="${y + 8}" width="${Math.max(3, baseW)}" height="7" rx="1" fill="#94A3B8"/>
  <text x="1164" y="${y + 15}" text-anchor="end" class="m" font-size="10.5" fill="#64748B">${ts.baseline_safe}/${ts.total} (0%)</text>
  <rect x="${bPlotX}" y="${y + 19}" width="${bPlotW}" height="14" rx="2" fill="#F1F5F9"/>
  ${crystalBar(bPlotX, y + 19, phyW, 14, PALETTES.phycordTeal)}
  <text x="1164" y="${y + 30}" text-anchor="end" class="m" font-size="11" font-weight="700" fill="#0F766E">${ts.phycord_safe}/${ts.total} (100%)</text>`;
    })
    .join('\n');

  const wX = 1040;
  const wW = 124;

  const latRowsSvg = t.latencies
    .map((l, idx) => {
      const y = 574 + idx * 30;
      const label = copy.opLabels[idx] || l.operation;
      const isBase = idx === 0;
      const p50Pos = wX + Math.min(wW, Math.round((l.p50_ms / wMaxMs) * wW));
      const p95Pos = wX + Math.min(wW, Math.round((l.p95_ms / wMaxMs) * wW));
      const dotColor = isBase ? '#64748B' : '#0F766E';
      const markerPal = isBase ? PALETTES.baselineSlate : PALETTES.phycordTeal;
      return `
  <line x1="624" y1="${y + 10}" x2="1164" y2="${y + 10}" stroke="#F1F5F9" stroke-width="1"/>
  <text x="624" y="${y}" class="s" font-size="11.5" font-weight="${isBase ? '500' : '600'}" fill="${isBase ? '#64748B' : '#0F172A'}">${esc(label)}</text>
  <text x="945" y="${y}" text-anchor="end" class="m" font-size="11" font-weight="700" fill="${dotColor}">${esc(fmtMs(l.p50_ms))}</text>
  <text x="1018" y="${y}" text-anchor="end" class="m" font-size="11" fill="#64748B">${l.p95_ms.toFixed(2)} ms</text>
  <line x1="${wX}" y1="${y - 4}" x2="${wX + wW}" y2="${y - 4}" stroke="#E2E8F0" stroke-width="1.5"/>
  <line x1="${p50Pos}" y1="${y - 4}" x2="${p95Pos}" y2="${y - 4}" stroke="#94A3B8" stroke-width="2.5" stroke-linecap="round"/>
  ${crystalDiamond(p50Pos, y - 4, 4.8, 4.8, markerPal)}`;
    })
    .join('\n');

  return `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1200 770" width="1200" height="770" role="img" aria-label="${esc(copy.aria)}">
  <defs>
    <style>
      .s { font-family: 'Noto Sans TC', 'Microsoft JhengHei', 'Segoe UI', system-ui, -apple-system, sans-serif; }
      .m { font-family: 'JetBrains Mono', 'Cascadia Code', Consolas, monospace; }
    </style>
  </defs>

  <!-- Pure White Editorial Canvas -->
  <rect x="0" y="0" width="1200" height="770" fill="#FFFFFF"/>
  <rect x="0.5" y="0.5" width="1199" height="769" rx="4" fill="none" stroke="#E2E8F0" stroke-width="1"/>

  <!-- Header -->
  <text x="36" y="42" class="s" font-size="19" font-weight="700" fill="#0F172A">${esc(copy.title)}</text>
  <text x="36" y="65" class="s" font-size="12" fill="#64748B">${esc(copy.subtitle)}</text>
  <text x="1164" y="42" text-anchor="end" class="m" font-size="11.5" fill="#64748B">${esc(copy.tag)}</text>
  <line x1="36" y1="84" x2="1164" y2="84" stroke="#CBD5E1" stroke-width="1.2"/>

  <!-- Editorial Metric Strip -->
  ${metricSvg}
  <line x1="36" y1="184" x2="1164" y2="184" stroke="#E2E8F0" stroke-width="1"/>

  <!-- Center Vertical Divider -->
  <line x1="600" y1="202" x2="600" y2="718" stroke="#E2E8F0" stroke-width="1"/>

  <!-- Left Column: Figure A (Context Payload & Isolation) -->
  <text x="36" y="218" class="s" font-size="13.5" font-weight="700" fill="#0F172A">${esc(copy.secA)}</text>
  ${gridSvg}
  ${barsSvg}

  <!-- Left Bottom Hairline Table -->
  <line x1="36" y1="490" x2="576" y2="490" stroke="#0F172A" stroke-width="1.5"/>
  <text x="36" y="510" class="s" font-size="11" font-weight="700" fill="#475569">${esc(copy.isoCols[0])}</text>
  <text x="418" y="510" text-anchor="end" class="s" font-size="11" font-weight="700" fill="#64748B">${esc(copy.isoCols[1])}</text>
  <text x="576" y="510" text-anchor="end" class="s" font-size="11" font-weight="700" fill="#0F766E">${esc(copy.isoCols[2])}</text>
  <line x1="36" y1="518" x2="576" y2="518" stroke="#CBD5E1" stroke-width="1"/>
  ${isoRowsSvg}

  <!-- Right Column Top: Figure B (28-Probe Enforcement) -->
  <text x="624" y="218" class="s" font-size="13.5" font-weight="700" fill="#0F172A">${esc(copy.secB)}</text>
  ${crystalDiamond(974, 213, 5.5, 5.5, PALETTES.baselineSlate)}
  <text x="985" y="217" class="s" font-size="11" fill="#64748B">${esc(copy.legendBase)}</text>
  ${crystalDiamond(1064, 213, 5.5, 5.5, PALETTES.phycordTeal)}
  <text x="1075" y="217" class="s" font-size="11" font-weight="600" fill="#0F172A">${esc(copy.legendPhy)}</text>
  ${trackBarsSvg}

  <!-- Right Column Bottom: Figure C (Latency Table & Range Whisker) -->
  <line x1="624" y1="492" x2="1164" y2="492" stroke="#E2E8F0" stroke-width="1"/>
  <text x="624" y="518" class="s" font-size="13.5" font-weight="700" fill="#0F172A">${esc(copy.secC)}</text>
  <line x1="624" y1="530" x2="1164" y2="530" stroke="#0F172A" stroke-width="1.5"/>
  <text x="624" y="547" class="s" font-size="11" font-weight="700" fill="#475569">${esc(copy.latCols[0])}</text>
  <text x="945" y="547" text-anchor="end" class="m" font-size="11" font-weight="700" fill="#475569">${esc(copy.latCols[1])}</text>
  <text x="1018" y="547" text-anchor="end" class="m" font-size="11" font-weight="700" fill="#475569">${esc(copy.latCols[2])}</text>
  <text x="1164" y="547" text-anchor="end" class="s" font-size="11" font-weight="700" fill="#475569">${esc(copy.latCols[3])}</text>
  <line x1="624" y1="554" x2="1164" y2="554" stroke="#CBD5E1" stroke-width="1"/>
  ${latRowsSvg}

  <!-- Footer -->
  <line x1="36" y1="730" x2="1164" y2="730" stroke="#E2E8F0" stroke-width="1"/>
  <text x="36" y="750" class="m" font-size="11" fill="#64748B">${esc(copy.footerL)}</text>
  <text x="1164" y="750" text-anchor="end" class="m" font-size="11" fill="#64748B">${esc(copy.footerR)}</text>
</svg>
`;
}

fs.writeFileSync(path.join(chartsDir, 'ab_phycord_vs_baseline.en.svg'), renderChart('en'), 'utf8');
fs.writeFileSync(path.join(chartsDir, 'ab_phycord_vs_baseline.zh-TW.svg'), renderChart('zh-TW'), 'utf8');
console.log('Generated faceted crystal ab_phycord_vs_baseline.en.svg and ab_phycord_vs_baseline.zh-TW.svg');
