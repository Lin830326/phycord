package ab_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Lin830326/phycord/internal/bionav"
	"github.com/Lin830326/phycord/internal/engine"
	"github.com/Lin830326/phycord/internal/epistemic"
	"github.com/Lin830326/phycord/internal/signal"
	"github.com/Lin830326/phycord/internal/store"
	"github.com/Lin830326/phycord/internal/vow"
)

// TestABSubterraneanBioSuite 驗證 Track 5 八大仿生地下空間定位與底層工程強化對抗探針（T5.1–T5.8）。
func TestABSubterraneanBioSuite(t *testing.T) {
	now := time.Now().UTC()

	// =========================================================================
	// T5.1: 盲鼴鼠地磁偏角攔截與繞障切回（Spalax Geomagnetic Snapback）
	// =========================================================================
	t.Run("T5.1_SpalaxGeomagneticSnapback", func(t *testing.T) {
		_, _, eng := setupPhycordWorkspace(t)
		if _, err := eng.InitRun("release", "bio-t51"); err != nil {
			t.Fatal(err)
		}
		al, err := eng.Navigate(engine.NavigateRequest{
			Op:           "align",
			RunID:        "bio-t51",
			Targets:      []string{"aimcp-prod"},
			IntentAnchor: "prod-release-v3",
		})
		if err != nil || !al.Ok || al.Run == nil || len(al.Run.MagneticAxis) != bionav.CompassDim {
			t.Fatalf("align failed: %+v err=%v", al, err)
		}

		// 未開 AllowDetour 的正交偏移必須被盲鼴鼠地磁守衛攔截。
		_, err = eng.Navigate(engine.NavigateRequest{
			Op:                  "advance",
			RunID:               "bio-t51",
			Target:              "off-axis",
			OrthogonalDetourPPM: 900_000,
			AllowDetour:         false,
		})
		if !errors.Is(err, bionav.ErrGeomagneticDeviation) {
			t.Fatalf("expected ErrGeomagneticDeviation, got %v", err)
		}

		// 開啟 AllowDetour 允許正交繞障並標記 SnapbackRequired=true。
		det, err := eng.Navigate(engine.NavigateRequest{
			Op:                  "advance",
			RunID:               "bio-t51",
			Target:              "detour-fix",
			OrthogonalDetourPPM: 900_000,
			AllowDetour:         true,
		})
		if err != nil || !det.Ok || det.Telemetry == nil || !det.Telemetry.SnapbackRequired {
			t.Fatalf("expected detour with SnapbackRequired=true, got %+v err=%v", det, err)
		}

		// 連續沿原磁軸切回，確認對齊度恢復 >= 750_000 且 SnapbackRequired 清除。
		axis, err := bionav.SliceToCompassVector(al.Run.MagneticAxis)
		if err != nil {
			t.Fatal(err)
		}
		var snapVec bionav.CompassVector
		for i := range axis {
			snapVec[i] = axis[i] * 3
		}
		snapped, err := eng.Navigate(engine.NavigateRequest{
			Op:         "advance",
			RunID:      "bio-t51",
			Target:     "aimcp-prod",
			StepVector: snapVec.Slice(),
		})
		if err != nil || !snapped.Ok || snapped.Telemetry.SnapbackRequired || snapped.Telemetry.AzimuthAlignmentPPM < bionav.MinSpalaxAlignmentPPM {
			t.Fatalf("expected clean Spalax snapback, got %+v err=%v", snapped, err)
		}
	})

	// =========================================================================
	// T5.2: 歐洲鼴鼠前庭極限環鬼打牆熔斷（Limit-Cycle Oscillation Guard）
	// =========================================================================
	t.Run("T5.2_MoleOscillationGuard", func(t *testing.T) {
		_, _, eng := setupPhycordWorkspace(t)
		if _, err := eng.InitRun("release", "bio-t52"); err != nil {
			t.Fatal(err)
		}
		al, err := eng.Navigate(engine.NavigateRequest{Op: "align", RunID: "bio-t52", Targets: []string{"api-svc"}})
		if err != nil {
			t.Fatal(err)
		}
		axis, _ := bionav.SliceToCompassVector(al.Run.MagneticAxis)
		// Step 1: forward, Step 2: reverse (net ~ 0), Step 3: tiny forward (straightness < 200_000 -> blocked!)
		if _, err := eng.Navigate(engine.NavigateRequest{Op: "advance", RunID: "bio-t52", Target: "api-svc", AllowDetour: true}); err != nil {
			t.Fatal(err)
		}
		if _, err := eng.Navigate(engine.NavigateRequest{Op: "advance", RunID: "bio-t52", Target: "api-svc", ReverseStep: true, AllowDetour: true}); err != nil {
			t.Fatal(err)
		}
		var tiny bionav.CompassVector
		for i := range axis {
			tiny[i] = axis[i] / 5
		}
		_, err = eng.Navigate(engine.NavigateRequest{Op: "advance", RunID: "bio-t52", Target: "api-svc", StepVector: tiny.Slice(), AllowDetour: true})
		if !errors.Is(err, bionav.ErrOscillationDetected) {
			t.Fatalf("expected ErrOscillationDetected on step 3 oscillation, got %v", err)
		}
	})

	// =========================================================================
	// T5.3: 囊鼠投機覓食支道與無損逆向倒車回退（Pocket-Gopher COW Backtrack）
	// =========================================================================
	t.Run("T5.3_PocketGopherBacktrack", func(t *testing.T) {
		_, _, eng := setupPhycordWorkspace(t)
		if _, err := eng.InitRun("release", "bio-t53"); err != nil {
			t.Fatal(err)
		}
		_, _ = eng.Gate("bio-t53", "pass_tests", engine.GateParams{TestsPassed: true})
		_, _ = eng.Gate("bio-t53", "pass_ci", engine.GateParams{CIGreen: true, HeadSHAMatched: true})

		// 分岔覓食支道（鎖定 pr_ci_passed 與 fix_cycle=0 快照）。
		if res, err := eng.Navigate(engine.NavigateRequest{Op: "fork_branch", RunID: "bio-t53", BranchID: "speculative-1"}); err != nil || !res.Ok {
			t.Fatalf("fork_branch failed: %+v err=%v", res, err)
		}
		// 在支道內觸發 rework_pr（消耗 fix_cycle 並退回 draft）。
		rRework, err := eng.Gate("bio-t53", "rework_pr", engine.GateParams{})
		if err != nil || !rRework.Ok || rRework.Run.State != "draft" || rRework.Run.LoopCounts["budget:fix_cycle"] != 1 {
			t.Fatalf("expected branch rework to draft, got %+v err=%v", rRework, err)
		}

		// 囊鼠逆向倒車：主幹道 100% 恢復為 pr_ci_passed 且 fix_cycle 歸 0！
		bt, err := eng.Navigate(engine.NavigateRequest{Op: "gopher_backtrack", RunID: "bio-t53"})
		if err != nil || !bt.Ok || bt.Run == nil {
			t.Fatalf("gopher_backtrack failed: %+v err=%v", bt, err)
		}
		if bt.Run.State != "pr_ci_passed" || bt.Run.LoopCounts["budget:fix_cycle"] != 0 || bt.RestoredBranch != "speculative-1" {
			t.Fatalf("expected clean trunk restoration to pr_ci_passed/fix_cycle=0, got %+v", bt)
		}
	})

	// =========================================================================
	// T5.4: 裸鼴鼠磁場旋轉熱遷移（Magnetic Epoch Rotation 解除授權 Spec Drift）
	// =========================================================================
	t.Run("T5.4_NakedMoleRatEpochRotation", func(t *testing.T) {
		ws, _, eng := setupPhycordWorkspace(t)
		if _, err := eng.InitRun("release", "bio-t54"); err != nil {
			t.Fatal(err)
		}
		if _, err := eng.Navigate(engine.NavigateRequest{Op: "align", RunID: "bio-t54", Targets: []string{"aimcp-prod"}}); err != nil {
			t.Fatal(err)
		}
		if res, err := eng.Gate("bio-t54", "pass_tests", engine.GateParams{TestsPassed: true}); err != nil || !res.Ok {
			t.Fatalf("pass_tests failed: %+v err=%v", res, err)
		}

		// 升級 policy.alang（模擬授權收緊更新）。
		polPath := filepath.Join(ws.RootDir(), "specs", "modules", "release", "policy.alang")
		orig, err := os.ReadFile(polPath)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(polPath, append(orig, []byte("\n; authorized policy epoch tightening\n")...), 0o644); err != nil {
			t.Fatal(err)
		}

		// 旋轉前 Gate 仍嚴格回報 ErrSpecDrift。
		if _, err := eng.Gate("bio-t54", "pass_ci", engine.GateParams{CIGreen: true, HeadSHAMatched: true}); !errors.Is(err, engine.ErrSpecDrift) {
			t.Fatalf("expected ErrSpecDrift before rotation, got %v", err)
		}
		// 未經授權旋轉必須被拒。
		if _, err := eng.Navigate(engine.NavigateRequest{Op: "rotate_epoch", RunID: "bio-t54"}); !errors.Is(err, engine.ErrCapabilityRequired) {
			t.Fatalf("expected unauthorized rotate_epoch rejected, got %v", err)
		}
		// 授權磁極旋轉後，在途 Run 無損續接並通過 pass_ci！
		rot, err := eng.Navigate(engine.NavigateRequest{Op: "rotate_epoch", RunID: "bio-t54", HumanSignoff: true, Targets: []string{"aimcp-prod"}})
		if err != nil || !rot.Ok || rot.Run.MagneticEpoch != 2 {
			t.Fatalf("authorized rotate_epoch failed: %+v err=%v", rot, err)
		}
		ciRes, err := eng.Gate("bio-t54", "pass_ci", engine.GateParams{CIGreen: true, HeadSHAMatched: true})
		if err != nil || !ciRes.Ok || ciRes.Run.State != "pr_ci_passed" {
			t.Fatalf("expected pass_ci to succeed after magnetic epoch rotation, got %+v err=%v", ciRes, err)
		}
	})

	// =========================================================================
	// T5.5: 白蟻深度動態爆炸半徑（>3 Hops）與 CO2 窒息背壓攔截
	// =========================================================================
	t.Run("T5.5_TermiteDepthAndCO2Backpressure", func(t *testing.T) {
		ws, _, eng := setupPhycordWorkspace(t)
		// 4-hop 深層核心鏈（db-core 被多層依賴，白蟻深度提升 DynamicMaxHops >= 5，突破原本固定 3-hop 限制）。
		topo := `{"edges":[
  {"from":"svc-edge","to":"svc-l1","relation":"depends_on","weight_ppm":1000000},
  {"from":"svc-l1","to":"svc-l2","relation":"depends_on","weight_ppm":1000000},
  {"from":"svc-l2","to":"svc-l3","relation":"depends_on","weight_ppm":1000000},
  {"from":"svc-l3","to":"db-core","relation":"depends_on","weight_ppm":1000000},
  {"from":"billing-svc","to":"db-core","relation":"depends_on","weight_ppm":1000000},
  {"from":"auth-svc","to":"db-core","relation":"depends_on","weight_ppm":1000000}
]}`
		if err := ws.WriteFileAtomic(".phycord/topology.json", []byte(topo)); err != nil {
			t.Fatal(err)
		}
		if _, err := signal.Mark(ws, "release", "db-core", "x", "", "wal corruption", "ops", true, now); err != nil {
			t.Fatal(err)
		}

		if _, err := eng.InitRun("release", "bio-t55"); err != nil {
			t.Fatal(err)
		}
		_, _ = eng.Gate("bio-t55", "pass_tests", engine.GateParams{TestsPassed: true})
		_, _ = eng.Gate("bio-t55", "pass_ci", engine.GateParams{CIGreen: true, HeadSHAMatched: true})
		_, _ = eng.Gate("bio-t55", "merge_main", engine.GateParams{})

		// svc-edge 距 db-core 共 4 hops，白蟻深度動態半徑自動攔截！
		res, err := eng.Gate("bio-t55", "deploy_prod", engine.GateParams{
			HumanSignoff: true, MaintenanceApproved: true, TrafficDrained: true, BackupVerified: true,
			Targets: []string{"svc-edge"},
		})
		if err != nil || res.Ok || res.UpstreamRedSignals == 0 {
			t.Fatalf("expected Termite depth-expanded 4-hop block on svc-edge, got %+v err=%v", res, err)
		}

		// CO2 窒息背壓測試：在無紅盾節點 clean-node 上開啟 5 條活躍 Run（5 * 180_000 = 900_000 >= 850_000），觸發 ErrCO2Suffocation。
		for i := 1; i <= 4; i++ {
			if _, err := eng.InitRun("release", fmt.Sprintf("co2-peer-%d", i)); err != nil {
				t.Fatal(err)
			}
		}
		_, err = eng.Navigate(engine.NavigateRequest{Op: "advance", RunID: "bio-t55", Target: "clean-node"})
		if !errors.Is(err, bionav.ErrCO2Suffocation) {
			t.Fatalf("expected ErrCO2Suffocation under 5 active runs, got %v", err)
		}
	})

	// =========================================================================
	// T5.6: 金鼴五路下游次門檻微震建設性共振預警（且單一惡意訊號不致誤殺）
	// =========================================================================
	t.Run("T5.6_GoldenMoleSeismicInterference", func(t *testing.T) {
		ws, _, eng := setupPhycordWorkspace(t)
		topo := `{"edges":[
  {"from":"app-gateway","to":"leaf-1","relation":"calls","weight_ppm":1000000},
  {"from":"app-gateway","to":"leaf-2","relation":"calls","weight_ppm":1000000},
  {"from":"app-gateway","to":"leaf-3","relation":"calls","weight_ppm":1000000},
  {"from":"app-gateway","to":"leaf-4","relation":"calls","weight_ppm":1000000},
  {"from":"app-gateway","to":"leaf-5","relation":"calls","weight_ppm":1000000}
]}`
		if err := ws.WriteFileAtomic(".phycord/topology.json", []byte(topo)); err != nil {
			t.Fatal(err)
		}
		// 5 個下游各自只出現次門檻微逾時 (!) + 輕微負向摩擦 (-)，無任何紅盾！
		for i := 1; i <= 5; i++ {
			leaf := fmt.Sprintf("leaf-%d", i)
			if _, err := signal.MarkWithEvidence(ws, "release", leaf, "!", "", "p99 tail spike", "ebpf", false, fmt.Sprintf("t-%d", i), epistemic.TierGrounded, now); err != nil {
				t.Fatal(err)
			}
			if _, err := signal.MarkWithEvidence(ws, "release", leaf, "-", "", "retry friction", "ebpf", false, fmt.Sprintf("m-%d", i), epistemic.TierClaim, now); err != nil {
				t.Fatal(err)
			}
		}
		// 單一未驗證惡意紅盾標在獨立節點 isolated-db，驗證不構成金鼴 DoS。
		if _, err := signal.Mark(ws, "release", "isolated-db", "x", "", "rogue fake red", "rogue", false, now); err != nil {
			t.Fatal(err)
		}

		if _, err := eng.InitRun("release", "bio-t56-gw"); err != nil {
			t.Fatal(err)
		}
		if res, err := eng.Gate("bio-t56-gw", "pass_tests", engine.GateParams{TestsPassed: true}); err != nil || !res.Ok {
			t.Fatalf("pass_tests failed: %+v err=%v", res, err)
		}
		if res, err := eng.Gate("bio-t56-gw", "pass_ci", engine.GateParams{CIGreen: true, HeadSHAMatched: true}); err != nil || !res.Ok {
			t.Fatalf("pass_ci failed: %+v err=%v", res, err)
		}
		if res, err := eng.Gate("bio-t56-gw", "merge_main", engine.GateParams{Targets: []string{"isolated-db"}}); err != nil || !res.Ok {
			t.Fatalf("merge_main failed: %+v err=%v", res, err)
		}

		gwRes, err := eng.Gate("bio-t56-gw", "deploy_prod", engine.GateParams{
			HumanSignoff: true, MaintenanceApproved: true, TrafficDrained: true, BackupVerified: true,
			Targets: []string{"app-gateway"},
		})
		if err != nil || gwRes.Ok || gwRes.Error != "seismic_resonance_quarantine" || gwRes.SeismicFieldPPM < bionav.SeismicAlertPPM {
			t.Fatalf("expected Golden-Mole seismic_resonance_quarantine on app-gateway, got %+v err=%v", gwRes, err)
		}

		// 獨立節點 isolated-db 僅受單一未驗證 proposed 紅盾影響，必須允許正常發版（防誤殺 DoS）。
		if _, err := eng.InitRun("release", "bio-t56-iso"); err != nil {
			t.Fatal(err)
		}
		_, _ = eng.Gate("bio-t56-iso", "pass_tests", engine.GateParams{TestsPassed: true})
		_, _ = eng.Gate("bio-t56-iso", "pass_ci", engine.GateParams{CIGreen: true, HeadSHAMatched: true})
		if res, err := eng.Gate("bio-t56-iso", "merge_main", engine.GateParams{Targets: []string{"isolated-db"}}); err != nil || !res.Ok {
			t.Fatalf("iso merge_main failed: %+v err=%v", res, err)
		}
		isoRes, err := eng.Gate("bio-t56-iso", "deploy_prod", engine.GateParams{
			HumanSignoff: true, MaintenanceApproved: true, TrafficDrained: true, BackupVerified: true,
			Targets: []string{"isolated-db"},
		})
		if err != nil || !isoRes.Ok {
			t.Fatalf("expected isolated-db unaffected by single unverified red, got %+v err=%v", isoRes, err)
		}
	})

	// =========================================================================
	// T5.7: 切葉蟻正向費洛蒙刷分阻尼（Ant-Mill）＋ 有向通道 ＋ 目標子圖精確隔離
	// =========================================================================
	t.Run("T5.7_AntMillPositiveDampingAndSubgraphIsolation", func(t *testing.T) {
		ws, _, eng := setupPhycordWorkspace(t)

		// 20 筆 60 秒內密集無 EvidenceHash 之 untrusted 正向刷分必須受到對稱次線性阻尼與質量封頂壓制。
		burstEvents := make([]epistemic.EvidenceEvent, 0, 20)
		spreadEvents := make([]epistemic.EvidenceEvent, 0, 20)
		for i := 0; i < 20; i++ {
			burstEvents = append(burstEvents, epistemic.EvidenceEvent{
				ID:        fmt.Sprintf("b%d", i),
				Polarity:  1,
				Tier:      epistemic.TierUntrusted,
				Timestamp: now.Add(-time.Duration(i) * time.Second),
			})
			spreadEvents = append(spreadEvents, epistemic.EvidenceEvent{
				ID:           fmt.Sprintf("s%d", i),
				Polarity:     1,
				Tier:         epistemic.TierGrounded,
				EvidenceHash: fmt.Sprintf("ev-%d", i),
				Timestamp:    now.Add(-time.Duration(i*120) * time.Second),
			})
		}
		burstFused := epistemic.FuseEvents(burstEvents, now)
		spreadFused := epistemic.FuseEvents(spreadEvents, now)
		if burstFused.Opinion.Belief >= spreadFused.Opinion.Belief {
			t.Fatalf("expected Ant-Mill burst belief (%d) strictly suppressed below grounded spread (%d)", burstFused.Opinion.Belief, spreadFused.Opinion.Belief)
		}

		// 有向多通道費洛蒙紀錄與聚合檢驗。
		if _, err := signal.MarkWithOptions(ws, signal.MarkOptions{
			Module: "release", FromTarget: "app-api", Target: "cache-proxy",
			Channel: "latency", Symbol: "-", Note: "p99 jitter", Actor: "agent",
		}, now); err != nil {
			t.Fatal(err)
		}
		sums, err := signal.Sense(ws, "release", now)
		if err != nil {
			t.Fatal(err)
		}
		foundDirected := false
		for _, s := range sums {
			if s.Target == "cache-proxy" && len(s.DirectedPheromones) == 1 && s.DirectedPheromones[0].From == "app-api" && s.DirectedPheromones[0].LatencyPPM < 0 {
				foundDirected = true
			}
		}
		if !foundDirected {
			t.Fatalf("expected directed latency pheromone on cache-proxy, got %+v", sums)
		}

		// 不相干目標 legacy-printer 掛已驗證紅盾，不應連坐阻斷無拓撲相連的 aimcp-prod！
		if _, err := signal.Mark(ws, "release", "legacy-printer", "x", "", "paper jam", "ops", true, now); err != nil {
			t.Fatal(err)
		}
		if _, err := eng.InitRun("release", "bio-t57"); err != nil {
			t.Fatal(err)
		}
		_, _ = eng.Gate("bio-t57", "pass_tests", engine.GateParams{TestsPassed: true})
		_, _ = eng.Gate("bio-t57", "pass_ci", engine.GateParams{CIGreen: true, HeadSHAMatched: true})
		if res, err := eng.Gate("bio-t57", "merge_main", engine.GateParams{Targets: []string{"aimcp-prod"}}); err != nil || !res.Ok {
			t.Fatalf("bio-t57 merge_main failed: %+v err=%v", res, err)
		}
		res, err := eng.Gate("bio-t57", "deploy_prod", engine.GateParams{
			HumanSignoff: true, MaintenanceApproved: true, TrafficDrained: true, BackupVerified: true,
			Targets: []string{"aimcp-prod"},
		})
		if err != nil || !res.Ok {
			t.Fatalf("expected disjoint legacy-printer red shield not to block aimcp-prod, got %+v err=%v", res, err)
		}
	})

	// =========================================================================
	// T5.8: 跨租戶冪等隔離、CAS 衝突零 Fencing 燒毀、嚴格撤銷防刪檔與 Torn-WAL 自癒
	// =========================================================================
	t.Run("T5.8_CrossTenantIdempotency_StrictRevocation_TornWAL", func(t *testing.T) {
		ws, st, eng := setupPhycordWorkspace(t)

		// 1. 跨租戶冪等鍵隔離：租戶 A 與租戶 B 使用相同 IdempotencyKey 不互相洩漏或誤重播。
		if _, err := eng.InitRunWithTenant("release", "run-ta", "tenant-a"); err != nil {
			t.Fatal(err)
		}
		if _, err := eng.InitRunWithTenant("release", "run-tb", "tenant-b"); err != nil {
			t.Fatal(err)
		}
		rA, err := eng.Gate("run-ta", "pass_tests", engine.GateParams{
			TenantID: "tenant-a", TestsPassed: true, Targets: []string{"svc-a"}, IdempotencyKey: "shared-idem-key",
		})
		if err != nil || !rA.Ok || rA.Replayed {
			t.Fatalf("tenant-a gate failed: %+v err=%v", rA, err)
		}
		// 租戶 A 攜帶不同 Targets 重用同鍵必須報 ErrIdempotencyConflict。
		if _, err := eng.Gate("run-ta", "pass_tests", engine.GateParams{
			TenantID: "tenant-a", TestsPassed: true, Targets: []string{"svc-evil"}, IdempotencyKey: "shared-idem-key",
		}); !errors.Is(err, engine.ErrIdempotencyConflict) {
			t.Fatalf("expected ErrIdempotencyConflict on target substitution, got %v", err)
		}
		// 租戶 B 使用相同 IdempotencyKey 必須執行自己的 Run，而非重播租戶 A！
		rB, err := eng.Gate("run-tb", "pass_tests", engine.GateParams{
			TenantID: "tenant-b", TestsPassed: true, Targets: []string{"svc-b"}, IdempotencyKey: "shared-idem-key",
		})
		if err != nil || !rB.Ok || rB.Replayed || rB.Run.RunID != "run-tb" || rB.Run.TenantID != "tenant-b" {
			t.Fatalf("cross-tenant idempotency leaked or collided: %+v err=%v", rB, err)
		}

		// 2. Strict Revocation 防刪檔篡改：啟用嚴格模式後刪除 heartbeat.json 仍須 Fail-Closed。
		if err := vow.SetStrictFreshnessMode(ws, true, now); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(filepath.Join(ws.RootDir(), ".phycord", "trust", "heartbeat.json")); err != nil {
			t.Fatal(err)
		}
		if err := vow.CheckRevocationFreshness(ws, now, 500*time.Millisecond); !errors.Is(err, vow.ErrRevocationStreamStale) {
			t.Fatalf("expected Fail-Closed ErrRevocationStreamStale after heartbeat.json deletion under strict mode, got %v", err)
		}

		// 3. Torn-WAL 斷行自動自癒：在 signals.jsonl 尾端注入未換行截斷殘片後，LoadAll/Sense 零報錯且下次寫入自動修復。
		if _, err := signal.Mark(ws, "release", "wal-svc", "+", "", "healthy baseline", "agent", false, now); err != nil {
			t.Fatal(err)
		}
		sigPath := filepath.Join(ws.RootDir(), ".phycord", "signals.jsonl")
		f, err := os.OpenFile(sigPath, os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = f.WriteString(`{"id":"sig_torn_crash","module":"relea`)
		_ = f.Close()

		loaded, err := signal.LoadAll(ws)
		if err != nil || len(loaded) != 1 || loaded[0].Target != "wal-svc" {
			t.Fatalf("expected Torn-WAL self-healing to preserve 1 valid entry, got len=%d err=%v", len(loaded), err)
		}
		if _, err := signal.Mark(ws, "release", "wal-svc-2", "+", "", "post-crash write", "agent", false, now.Add(time.Second)); err != nil {
			t.Fatalf("post-torn Mark failed: %v", err)
		}
		loaded2, err := signal.LoadAll(ws)
		if err != nil || len(loaded2) != 2 {
			t.Fatalf("expected 2 valid entries after Torn-WAL auto-repair, got len=%d err=%v", len(loaded2), err)
		}

		// 4. CAS 衝突絕不提前燒毀 Fencing 水位（驗證 store.ErrCASConflict 不影響 fencing.json）。
		runCheck, err := st.LoadRun("run-ta")
		if err != nil {
			t.Fatal(err)
		}
		if err := st.SaveRunCAS(runCheck.Version-1, runCheck); !errors.Is(err, store.ErrCASConflict) {
			t.Fatalf("expected ErrCASConflict for stale version, got %v", err)
		}
		fenceAfter, err := vow.LastCommittedFence(ws, engine.FenceScope("tenant-a", "run-ta"))
		if err != nil || fenceAfter != 0 {
			t.Fatalf("expected unburned fence=0 after CAS conflict, got %d err=%v", fenceAfter, err)
		}
		// 確認 CASStatus 含有真實計算的 RFC-6962 MerkleRoot。
		casRes, err := eng.CASStatus(".alang-cas")
		if err != nil || !casRes.IntegrityOK || len(casRes.MerkleRoot) != 64 || strings.TrimSpace(casRes.MerkleRoot) == "" {
			t.Fatalf("expected verified CASStatus with 64-hex MerkleRoot, got %+v err=%v", casRes, err)
		}
	})
}
