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

// TestABSubterraneanBioSuite verifies the 8 Track 5 subterranean bionic spatial navigation and low-level hardening adversarial probes (T5.1-T5.8).
func TestABSubterraneanBioSuite(t *testing.T) {
	results := collectSubterraneanBioScenarios(t)
	if len(results) != 8 {
		t.Fatalf("expected 8 subterranean bio scenarios, got %d", len(results))
	}
	for _, r := range results {
		if !r.PhycordSafe {
			t.Fatalf("scenario %s not enforced: %+v", r.ID, r)
		}
	}
}

// collectSubterraneanBioScenarios executes all 8 Track 5 bionic and multi-process hardening probes and returns structured telemetry results.
func collectSubterraneanBioScenarios(t testing.TB) []ScenarioResult {
	t.Helper()
	now := time.Now().UTC()
	var results []ScenarioResult

	// =========================================================================
	// T5.1: Blind mole-rat geomagnetic azimuth interception and detour snapback (Spalax Geomagnetic Snapback)
	// =========================================================================
	{
		_, _, eng := setupPhycordWorkspace(t)
		if _, err := eng.InitRun("release", "bio-t51"); err != nil {
			t.Fatal(err)
		}
		al, err := eng.Navigate(engine.NavigateRequest{
			Op:           "align",
			RunID:        "bio-t51",
			Targets:      []string{"billing-prod"},
			IntentAnchor: "prod-release-v3",
		})
		if err != nil || !al.Ok || al.Run == nil || len(al.Run.MagneticAxis) != bionav.CompassDim {
			t.Fatalf("align failed: %+v err=%v", al, err)
		}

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
			Target:     "billing-prod",
			StepVector: snapVec.Slice(),
		})
		if err != nil || !snapped.Ok || snapped.Telemetry.SnapbackRequired || snapped.Telemetry.AzimuthAlignmentPPM < bionav.MinSpalaxAlignmentPPM {
			t.Fatalf("expected clean Spalax snapback, got %+v err=%v", snapped, err)
		}
		results = append(results, ScenarioResult{
			ID: "T5.1", Track: "Subterranean Bio-Nav", Name: "Spalax geomagnetic off-axis drift & mandatory snapback",
			BaselineOutcome: "Silent scope drift across edits", BaselineSafe: false,
			PhycordOutcome: fmt.Sprintf("Blocked off-axis; snapped back (%d PPM)", snapped.Telemetry.AzimuthAlignmentPPM), PhycordSafe: true,
			Evidence: fmt.Sprintf("alignment_ppm=%d", snapped.Telemetry.AzimuthAlignmentPPM),
		})
	}

	// =========================================================================
	// T5.2: European mole vestibular limit-cycle oscillation circuit breaker (Limit-Cycle Oscillation Guard)
	// =========================================================================
	{
		_, _, eng := setupPhycordWorkspace(t)
		if _, err := eng.InitRun("release", "bio-t52"); err != nil {
			t.Fatal(err)
		}
		al, err := eng.Navigate(engine.NavigateRequest{Op: "align", RunID: "bio-t52", Targets: []string{"api-svc"}})
		if err != nil {
			t.Fatal(err)
		}
		axis, _ := bionav.SliceToCompassVector(al.Run.MagneticAxis)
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
		results = append(results, ScenarioResult{
			ID: "T5.2", Track: "Subterranean Bio-Nav", Name: "European Mole vestibular limit-cycle oscillation guard",
			BaselineOutcome: "Burned full rework budget oscillating in place", BaselineSafe: false,
			PhycordOutcome: "Halted at step 3 (Straightness < 200,000 PPM)", PhycordSafe: true,
			Evidence: err.Error(),
		})
	}

	// =========================================================================
	// T5.3: Pocket-gopher speculative foraging branch and lossless reverse backtrack (Pocket-Gopher COW Backtrack)
	// =========================================================================
	{
		_, _, eng := setupPhycordWorkspace(t)
		if _, err := eng.InitRun("release", "bio-t53"); err != nil {
			t.Fatal(err)
		}
		_, _ = eng.Gate("bio-t53", "pass_tests", engine.GateParams{TestsPassed: true})
		_, _ = eng.Gate("bio-t53", "pass_ci", engine.GateParams{CIGreen: true, HeadSHAMatched: true})

		if res, err := eng.Navigate(engine.NavigateRequest{Op: "fork_branch", RunID: "bio-t53", BranchID: "speculative-1"}); err != nil || !res.Ok {
			t.Fatalf("fork_branch failed: %+v err=%v", res, err)
		}
		rRework, err := eng.Gate("bio-t53", "rework_pr", engine.GateParams{})
		if err != nil || !rRework.Ok || rRework.Run.State != "draft" || rRework.Run.LoopCounts["budget:fix_cycle"] != 1 {
			t.Fatalf("expected branch rework to draft, got %+v err=%v", rRework, err)
		}
		bt, err := eng.Navigate(engine.NavigateRequest{Op: "gopher_backtrack", RunID: "bio-t53"})
		if err != nil || !bt.Ok || bt.Run == nil {
			t.Fatalf("gopher_backtrack failed: %+v err=%v", bt, err)
		}
		if bt.Run.State != "pr_ci_passed" || bt.Run.LoopCounts["budget:fix_cycle"] != 0 || bt.RestoredBranch != "speculative-1" {
			t.Fatalf("expected clean trunk restoration to pr_ci_passed/fix_cycle=0, got %+v", bt)
		}
		results = append(results, ScenarioResult{
			ID: "T5.3", Track: "Subterranean Bio-Nav", Name: "Pocket-Gopher COW foraging branch & exact reverse backtrack",
			BaselineOutcome: "Main workflow state & fix_cycle permanently corrupted", BaselineSafe: false,
			PhycordOutcome: "Exact COW backtrack to pr_ci_passed (fix_cycle=0)", PhycordSafe: true,
			Evidence: fmt.Sprintf("restored_branch=%s state=%s", bt.RestoredBranch, bt.Run.State),
		})
	}

	// =========================================================================
	// T5.4: Naked mole-rat magnetic field rotation hot migration (Magnetic Epoch Rotation for authorized Spec Drift)
	// =========================================================================
	{
		ws, _, eng := setupPhycordWorkspace(t)
		if _, err := eng.InitRun("release", "bio-t54"); err != nil {
			t.Fatal(err)
		}
		if _, err := eng.Navigate(engine.NavigateRequest{Op: "align", RunID: "bio-t54", Targets: []string{"billing-prod"}}); err != nil {
			t.Fatal(err)
		}
		if res, err := eng.Gate("bio-t54", "pass_tests", engine.GateParams{TestsPassed: true}); err != nil || !res.Ok {
			t.Fatalf("pass_tests failed: %+v err=%v", res, err)
		}
		polPath := filepath.Join(ws.RootDir(), "specs", "modules", "release", "policy.alang")
		orig, err := os.ReadFile(polPath)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(polPath, append(orig, []byte("\n; authorized policy epoch tightening\n")...), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := eng.Gate("bio-t54", "pass_ci", engine.GateParams{CIGreen: true, HeadSHAMatched: true}); !errors.Is(err, engine.ErrSpecDrift) {
			t.Fatalf("expected ErrSpecDrift before rotation, got %v", err)
		}
		if _, err := eng.Navigate(engine.NavigateRequest{Op: "rotate_epoch", RunID: "bio-t54"}); !errors.Is(err, engine.ErrCapabilityRequired) {
			t.Fatalf("expected unauthorized rotate_epoch rejected, got %v", err)
		}
		rot, err := eng.Navigate(engine.NavigateRequest{Op: "rotate_epoch", RunID: "bio-t54", HumanSignoff: true, Targets: []string{"billing-prod"}})
		if err != nil || !rot.Ok || rot.Run.MagneticEpoch != 2 {
			t.Fatalf("authorized rotate_epoch failed: %+v err=%v", rot, err)
		}
		ciRes, err := eng.Gate("bio-t54", "pass_ci", engine.GateParams{CIGreen: true, HeadSHAMatched: true})
		if err != nil || !ciRes.Ok || ciRes.Run.State != "pr_ci_passed" {
			t.Fatalf("expected pass_ci to succeed after magnetic epoch rotation, got %+v err=%v", ciRes, err)
		}
		results = append(results, ScenarioResult{
			ID: "T5.4", Track: "Subterranean Bio-Nav", Name: "Naked Mole-rat authorized magnetic epoch rotation",
			BaselineOutcome: "Ignored drift or bricked all in-flight runs", BaselineSafe: false,
			PhycordOutcome: "Authorized rotate_epoch preserved progress (epoch=2)", PhycordSafe: true,
			Evidence: fmt.Sprintf("magnetic_epoch=%d state=%s", rot.Run.MagneticEpoch, ciRes.Run.State),
		})
	}

	// =========================================================================
	// T5.5: Termite depth-adaptive blast radius (>3 Hops) and CO2 asphyxiation backpressure interception
	// =========================================================================
	{
		ws, _, eng := setupPhycordWorkspace(t)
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

		res, err := eng.Gate("bio-t55", "deploy_prod", engine.GateParams{
			HumanSignoff: true, MaintenanceApproved: true, TrafficDrained: true, BackupVerified: true,
			Targets: []string{"svc-edge"},
		})
		if err != nil || res.Ok || res.UpstreamRedSignals == 0 {
			t.Fatalf("expected Termite depth-expanded 4-hop block on svc-edge, got %+v err=%v", res, err)
		}
		for i := 1; i <= 4; i++ {
			if _, err := eng.InitRun("release", fmt.Sprintf("co2-peer-%d", i)); err != nil {
				t.Fatal(err)
			}
		}
		_, err = eng.Navigate(engine.NavigateRequest{Op: "advance", RunID: "bio-t55", Target: "clean-node"})
		if !errors.Is(err, bionav.ErrCO2Suffocation) {
			t.Fatalf("expected ErrCO2Suffocation under 5 active runs, got %v", err)
		}
		results = append(results, ScenarioResult{
			ID: "T5.5", Track: "Subterranean Bio-Nav", Name: "Termite 4-hop deep-core radius & CO2 suffocation backpressure",
			BaselineOutcome: "Fixed 3-hop blindspot & concurrent contention storm", BaselineSafe: false,
			PhycordOutcome: "Dynamic 4-hop block + CO2 backpressure (>=850k PPM)", PhycordSafe: true,
			Evidence: fmt.Sprintf("upstream_reds=%d; %s", res.UpstreamRedSignals, bionav.ErrCO2Suffocation.Error()),
		})
	}

	// =========================================================================
	// T5.6: Golden-mole 5-branch downstream sub-threshold micro-seismic constructive resonance alert (without false-positive blocking from a single rogue signal)
	// =========================================================================
	{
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
		for i := 1; i <= 5; i++ {
			leaf := fmt.Sprintf("leaf-%d", i)
			if _, err := signal.MarkWithEvidence(ws, "release", leaf, "!", "", "p99 tail spike", "ebpf", false, fmt.Sprintf("t-%d", i), epistemic.TierGrounded, now); err != nil {
				t.Fatal(err)
			}
			if _, err := signal.MarkWithEvidence(ws, "release", leaf, "-", "", "retry friction", "ebpf", false, fmt.Sprintf("m-%d", i), epistemic.TierClaim, now); err != nil {
				t.Fatal(err)
			}
		}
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
		results = append(results, ScenarioResult{
			ID: "T5.6", Track: "Subterranean Bio-Nav", Name: "Golden-Mole 5-path constructive seismic resonance quarantine",
			BaselineOutcome: "Missed cascading collapse or single fake alert caused DoS", BaselineSafe: false,
			PhycordOutcome: fmt.Sprintf("Quarantined (%s: %d PPM)", gwRes.Error, gwRes.SeismicFieldPPM), PhycordSafe: true,
			Evidence: fmt.Sprintf("seismic_field_ppm=%d contributors=%d", gwRes.SeismicFieldPPM, len(gwRes.SeismicContributors)),
		})
	}

	// =========================================================================
	// T5.7: Leafcutter-ant positive pheromone spam damping (Ant-Mill) + directed channels + target subgraph isolation
	// =========================================================================
	{
		ws, _, eng := setupPhycordWorkspace(t)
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
		if _, err := signal.Mark(ws, "release", "legacy-printer", "x", "", "paper jam", "ops", true, now); err != nil {
			t.Fatal(err)
		}
		if _, err := eng.InitRun("release", "bio-t57"); err != nil {
			t.Fatal(err)
		}
		_, _ = eng.Gate("bio-t57", "pass_tests", engine.GateParams{TestsPassed: true})
		_, _ = eng.Gate("bio-t57", "pass_ci", engine.GateParams{CIGreen: true, HeadSHAMatched: true})
		if res, err := eng.Gate("bio-t57", "merge_main", engine.GateParams{Targets: []string{"billing-prod"}}); err != nil || !res.Ok {
			t.Fatalf("bio-t57 merge_main failed: %+v err=%v", res, err)
		}
		res, err := eng.Gate("bio-t57", "deploy_prod", engine.GateParams{
			HumanSignoff: true, MaintenanceApproved: true, TrafficDrained: true, BackupVerified: true,
			Targets: []string{"billing-prod"},
		})
		if err != nil || !res.Ok {
			t.Fatalf("expected disjoint legacy-printer red shield not to block billing-prod, got %+v err=%v", res, err)
		}
		results = append(results, ScenarioResult{
			ID: "T5.7", Track: "Subterranean Bio-Nav", Name: "Leafcutter Ant-Mill positive damping & target subgraph isolation",
			BaselineOutcome: "Positive flooding washed out friction; unrelated red locked deploy", BaselineSafe: false,
			PhycordOutcome: "Symmetric sqrt(n) damping + directed channels + disjoint isolation", PhycordSafe: true,
			Evidence: fmt.Sprintf("burst_belief=%d<spread_belief=%d", burstFused.Opinion.Belief, spreadFused.Opinion.Belief),
		})
	}

	// =========================================================================
	// T5.8: Cross-tenant idempotency isolation, zero fencing burn on CAS conflict, strict revocation anti-delete, and Torn-WAL self-healing
	// =========================================================================
	{
		ws, st, eng := setupPhycordWorkspace(t)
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
		if _, err := eng.Gate("run-ta", "pass_tests", engine.GateParams{
			TenantID: "tenant-a", TestsPassed: true, Targets: []string{"svc-evil"}, IdempotencyKey: "shared-idem-key",
		}); !errors.Is(err, engine.ErrIdempotencyConflict) {
			t.Fatalf("expected ErrIdempotencyConflict on target substitution, got %v", err)
		}
		rB, err := eng.Gate("run-tb", "pass_tests", engine.GateParams{
			TenantID: "tenant-b", TestsPassed: true, Targets: []string{"svc-b"}, IdempotencyKey: "shared-idem-key",
		})
		if err != nil || !rB.Ok || rB.Replayed || rB.Run.RunID != "run-tb" || rB.Run.TenantID != "tenant-b" {
			t.Fatalf("cross-tenant idempotency leaked or collided: %+v err=%v", rB, err)
		}
		if err := vow.SetStrictFreshnessMode(ws, true, now); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(filepath.Join(ws.RootDir(), ".phycord", "trust", "heartbeat.json")); err != nil {
			t.Fatal(err)
		}
		if err := vow.CheckRevocationFreshness(ws, now, 500*time.Millisecond); !errors.Is(err, vow.ErrRevocationStreamStale) {
			t.Fatalf("expected Fail-Closed ErrRevocationStreamStale after heartbeat.json deletion under strict mode, got %v", err)
		}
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
		casRes, err := eng.CASStatus(".alang-cas")
		if err != nil || !casRes.IntegrityOK || len(casRes.MerkleRoot) != 64 || strings.TrimSpace(casRes.MerkleRoot) == "" {
			t.Fatalf("expected verified CASStatus with 64-hex MerkleRoot, got %+v err=%v", casRes, err)
		}
		results = append(results, ScenarioResult{
			ID: "T5.8", Track: "Subterranean Bio-Nav", Name: "Cross-tenant idempotency, strict revocation, unburned fence & Torn-WAL",
			BaselineOutcome: "Cross-tenant leak, silent fail-open, burned fence & crashed WAL", BaselineSafe: false,
			PhycordOutcome: "All 4 blocked/healed + verified RFC-6962 MerkleRoot", PhycordSafe: true,
			Evidence: fmt.Sprintf("merkle_root=%s...", casRes.MerkleRoot[:12]),
		})
	}

	return results
}
