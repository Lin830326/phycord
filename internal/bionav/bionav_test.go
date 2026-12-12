package bionav

import (
	"errors"
	"testing"
	"time"
)

func TestGeomag_128BitMathAndCosineAlignment(t *testing.T) {
	axis, err := DeriveSemanticCompassVector("release", []string{"billing-prod", "db-core"}, "deploy-v3")
	if err != nil {
		t.Fatalf("DeriveSemanticCompassVector failed: %v", err)
	}
	norm := VectorNormPPM(axis)
	if absInt64(norm-PPM) > 20 {
		t.Fatalf("expected normalized axis norm ~%d, got %d", PPM, norm)
	}

	// Self alignment must be ~PPM.
	selfCos, err := CosineAlignmentPPM(axis, axis)
	if err != nil {
		t.Fatal(err)
	}
	if absInt64(selfCos-PPM) > 5 {
		t.Fatalf("expected self cosine ~%d, got %d", PPM, selfCos)
	}

	// Orthogonal vector alignment must be ~0.
	ortho, err := OrthogonalUnitVector(axis)
	if err != nil {
		t.Fatal(err)
	}
	orthoCos, err := CosineAlignmentPPM(axis, ortho)
	if err != nil {
		t.Fatal(err)
	}
	if absInt64(orthoCos) > 50 {
		t.Fatalf("expected orthogonal cosine ~0, got %d", orthoCos)
	}

	// Opposite vector alignment must be ~-PPM.
	var negAxis CompassVector
	for i := range axis {
		negAxis[i] = -axis[i]
	}
	negCos, err := CosineAlignmentPPM(axis, negAxis)
	if err != nil {
		t.Fatal(err)
	}
	if absInt64(negCos+PPM) > 5 {
		t.Fatalf("expected opposite cosine ~-%d, got %d", PPM, negCos)
	}
}

func TestPathInt_SpalaxDetourSnapbackAndMoleOscillationAndGopherBacktrack(t *testing.T) {
	now := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	axis, err := DeriveSemanticCompassVector("release", []string{"app-api"}, "prod-rollout")
	if err != nil {
		t.Fatal(err)
	}
	sess, err := NewNavSession("run-1", "release", axis, 500_000, "draft", "spec-hash-1", now)
	if err != nil {
		t.Fatal(err)
	}

	healthyEnv := ComputeNodeGradient("app-api", 300_000, 1, 0, 1)
	calmSeismic := SeismicNodeReport{Node: "app-api", LocalTremorPPM: 0, ResonantFieldPPM: 0}

	// 1. Forward aligned step succeeds.
	fwd, err := DeriveActionStepVector(axis, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	tel, err := sess.Advance("tested", fwd, 100_000, healthyEnv, calmSeismic, 0, false, now)
	if err != nil || tel.AzimuthAlignmentPPM < MinSpalaxAlignmentPPM {
		t.Fatalf("expected aligned forward step to succeed, got tel=%+v err=%v", tel, err)
	}

	// 2. Orthogonal step without detour flag must fail Spalax geomagnetic guard.
	ortho, err := OrthogonalUnitVector(axis)
	if err != nil {
		t.Fatal(err)
	}
	// Make a strong orthogonal push so cumulative alignment drops below 750_000.
	var bigOrtho CompassVector
	for i := range ortho {
		bigOrtho[i] = ortho[i] * 2
	}
	if _, err := sess.Advance("off-track", bigOrtho, 50_000, healthyEnv, calmSeismic, 0, false, now); !errors.Is(err, ErrGeomagneticDeviation) {
		t.Fatalf("expected ErrGeomagneticDeviation without allowDetour, got %v", err)
	}

	// 3. With allowDetour=true, Spalax detour is allowed and flags SnapbackRequired=true.
	telDetour, err := sess.Advance("detour-node", bigOrtho, 50_000, healthyEnv, calmSeismic, 0, true, now)
	if err != nil || !telDetour.SnapbackRequired {
		t.Fatalf("expected detour allowed with SnapbackRequired=true, got tel=%+v err=%v", telDetour, err)
	}

	// 4. Snapback: compensate orthogonal drift + advance along axis -> alignment >= 750_000 clears SnapbackRequired.
	var snapStep CompassVector
	for i := range axis {
		snapStep[i] = axis[i]*2 - bigOrtho[i]
	}
	telSnap, err := sess.Advance("pr_ci_passed", snapStep, 50_000, healthyEnv, calmSeismic, 0, false, now)
	if err != nil || telSnap.SnapbackRequired || telSnap.AzimuthAlignmentPPM < MinSpalaxAlignmentPPM {
		t.Fatalf("expected successful Spalax snapback, got tel=%+v err=%v", telSnap, err)
	}

	// 5. Pocket Gopher: fork foraging branch, wander, then backtrack cleanly with zero trunk pollution.
	trunkBefore := sess.Telemetry(300_000)
	err = sess.ForkForagingBranch("exp-1", BranchRunSnapshot{
		State:       "pr_ci_passed",
		PassedGates: []string{"tests_gate", "ci_gate"},
		LoopCounts:  map[string]int{"budget:fix_cycle": 1},
	}, now)
	if err != nil {
		t.Fatalf("ForkForagingBranch failed: %v", err)
	}
	if _, err := sess.Advance("speculative-deadend", ortho, 100_000, healthyEnv, calmSeismic, 0, true, now); err != nil {
		t.Fatalf("branch step failed: %v", err)
	}
	cp, err := sess.GopherReverseBacktrack(now)
	if err != nil {
		t.Fatalf("GopherReverseBacktrack failed: %v", err)
	}
	if cp.JunctionRunState.State != "pr_ci_passed" || cp.JunctionRunState.LoopCounts["budget:fix_cycle"] != 1 {
		t.Fatalf("unexpected restored junction snapshot: %+v", cp.JunctionRunState)
	}
	trunkAfter := sess.Telemetry(300_000)
	if trunkAfter.StepCount != trunkBefore.StepCount || trunkAfter.CurrentNode != trunkBefore.CurrentNode || trunkAfter.IsForagingBranch {
		t.Fatalf("trunk polluted after GopherReverseBacktrack: before=%+v after=%+v", trunkBefore, trunkAfter)
	}

	// 6. European Mole Limit-Cycle Oscillation guard: ping-pong forward/backward triggers ErrOscillationDetected on step 3.
	oscSess, err := NewNavSession("run-osc", "release", axis, 500_000, "draft", "spec-1", now)
	if err != nil {
		t.Fatal(err)
	}
	rev, err := DeriveActionStepVector(axis, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := oscSess.Advance("s1", fwd, 50_000, healthyEnv, calmSeismic, 0, true, now); err != nil {
		t.Fatal(err)
	}
	if _, err := oscSess.Advance("s2", rev, 50_000, healthyEnv, calmSeismic, 0, true, now); err != nil {
		t.Fatal(err)
	}
	var tinyFwd CompassVector
	for i := range fwd {
		tinyFwd[i] = fwd[i] / 5
	}
	if _, err := oscSess.Advance("s3", tinyFwd, 50_000, healthyEnv, calmSeismic, 0, true, now); !errors.Is(err, ErrOscillationDetected) {
		t.Fatalf("expected ErrOscillationDetected on ping-pong oscillation, got %v", err)
	}
}

func TestGradient_TermiteDepthAndCO2(t *testing.T) {
	// Chain: edge-ui -> api-gw -> auth-svc -> db-core (db-core is deepest).
	edges := []WeightedEdge{
		{From: "edge-ui", To: "api-gw", WeightPPM: PPM},
		{From: "api-gw", To: "auth-svc", WeightPPM: PPM},
		{From: "auth-svc", To: "db-core", WeightPPM: PPM},
	}
	depths := ComputeTopologyDepths(edges)
	if !(depths["db-core"] > depths["auth-svc"] && depths["auth-svc"] > depths["api-gw"] && depths["api-gw"] > depths["edge-ui"]) {
		t.Fatalf("expected strictly deeper centrality toward db-core, got %+v", depths)
	}

	gSurface := ComputeNodeGradient("edge-ui", depths["edge-ui"], 0, 0, 0)
	gCore := ComputeNodeGradient("db-core", depths["db-core"], 5, 1, 10)
	if gCore.DynamicMaxHops <= gSurface.DynamicMaxHops {
		t.Fatalf("expected deeper core DynamicMaxHops (%d) > surface (%d)", gCore.DynamicMaxHops, gSurface.DynamicMaxHops)
	}
	if gCore.ConservativePriorPPM >= gSurface.ConservativePriorPPM {
		t.Fatalf("expected deeper core prior (%d) more conservative than surface (%d)", gCore.ConservativePriorPPM, gSurface.ConservativePriorPPM)
	}
	if gCore.VentilationZone != VentilationRed {
		t.Fatalf("expected suffocation_red for high CO2=%d, got %s", gCore.CO2ConcentrationPPM, gCore.VentilationZone)
	}
}

func TestSeismic_GoldenMoleConstructiveInterference(t *testing.T) {
	// app-gateway depends on 5 leaf services. Each has sub-threshold tremor 250_000 PPM.
	// Single-edge max would see 250_000 PPM (safe), but Golden-Mole wavefield sums 5 * 250_000 * 0.75 = 937_500 >= 800_000!
	edges := []WeightedEdge{
		{From: "app-gateway", To: "svc-1", WeightPPM: PPM},
		{From: "app-gateway", To: "svc-2", WeightPPM: PPM},
		{From: "app-gateway", To: "svc-3", WeightPPM: PPM},
		{From: "app-gateway", To: "svc-4", WeightPPM: PPM},
		{From: "app-gateway", To: "svc-5", WeightPPM: PPM},
	}
	tremors := map[string]int64{
		"svc-1": 250_000,
		"svc-2": 250_000,
		"svc-3": 250_000,
		"svc-4": 250_000,
		"svc-5": 250_000,
	}
	reports := SolveSeismicWavefield(tremors, edges, 4, DefaultSeismicDampPPM)
	gw := reports["app-gateway"]
	if !gw.QuarantineAdvised || gw.ResonantFieldPPM < SeismicAlertPPM {
		t.Fatalf("expected constructive seismic resonance >= %d on app-gateway, got %+v", SeismicAlertPPM, gw)
	}
	if len(gw.ContributingPeers) != 5 {
		t.Fatalf("expected 5 seismic contributing peers, got %v", gw.ContributingPeers)
	}
	// Each leaf alone must NOT be quarantined.
	if reports["svc-1"].QuarantineAdvised {
		t.Fatalf("expected single leaf svc-1 below quarantine threshold, got %+v", reports["svc-1"])
	}
}
