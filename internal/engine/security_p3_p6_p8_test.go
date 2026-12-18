package engine

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Lin830326/phycord/internal/bionav"
	"github.com/Lin830326/phycord/internal/epistemic"
	"github.com/Lin830326/phycord/internal/mcpserver"
	"github.com/Lin830326/phycord/internal/signal"
	"github.com/Lin830326/phycord/internal/vow"
)

func TestSecurity_P3_EpistemicAncestryEchoChamber(t *testing.T) {
	opA := epistemic.OpinionPPM{Belief: 600_000, Disbelief: 100_000, Uncertainty: 300_000, BaseRate: 500_000, Ancestry: 0b001}
	opB := epistemic.OpinionPPM{Belief: 500_000, Disbelief: 100_000, Uncertainty: 400_000, BaseRate: 500_000, Ancestry: 0b010}

	fused, err := epistemic.CumulativeFuse(opA, opB)
	if err != nil {
		t.Fatalf("expected disjoint ancestry fuse to succeed: %v", err)
	}
	if fused.Ancestry != 0b011 {
		t.Fatalf("expected union ancestry 0b011, got 0x%x", fused.Ancestry)
	}

	// Re-fusing with overlapping upstream source 0b001 must fail with ErrEchoChamber.
	decayedA := epistemic.DecayOpinion(opA, 3600, 86400)
	if decayedA.Ancestry != 0b001 {
		t.Fatalf("DecayOpinion must preserve Ancestry, got 0x%x", decayedA.Ancestry)
	}
	if _, err := epistemic.CumulativeFuse(fused, decayedA); !errors.Is(err, epistemic.ErrEchoChamber) {
		t.Fatalf("expected ErrEchoChamber for overlapping ancestry, got %v", err)
	}

	// FuseEventsWithBaseRate must also suppress overlapping ancestry even without EvidenceHash.
	now := time.Now().UTC()
	res := epistemic.FuseEventsWithBaseRate([]epistemic.EvidenceEvent{
		{ID: "e1", Polarity: 1, Tier: epistemic.TierGrounded, Ancestry: 0b001, Timestamp: now},
		{ID: "e2", Polarity: 1, Tier: epistemic.TierGrounded, Ancestry: 0b010, Timestamp: now.Add(time.Second)},
		{ID: "e3", Polarity: 1, Tier: epistemic.TierGrounded, Ancestry: 0b011, Timestamp: now.Add(2 * time.Second)},
	}, now, epistemic.DefaultBaseRatePPM)
	if res.EchoSuppressedCount < 1 {
		t.Fatalf("expected FuseEvidence to suppress overlapping ancestry event, got %+v", res)
	}
	if res.Opinion.Ancestry != 0b011 {
		t.Fatalf("expected fused ancestry 0b011, got 0x%x", res.Opinion.Ancestry)
	}
}

func TestSecurity_P6_MarkPrivilegeEscalationAndCapabilityGuard(t *testing.T) {
	ws, eng := setupTestWorkspace(t)
	svc := NewMCPService(eng)

	// 1. Even without trust store, claiming epistemic_tier="verified" on a red shield with human_verified=false must fail.
	_, err := signal.MarkWithOptions(ws, signal.MarkOptions{
		Module:        "release",
		Target:        "api",
		Symbol:        "x",
		Note:          "spoofed verified red tier",
		Actor:         "rogue-agent",
		HumanVerified: false,
		EpistemicTier: epistemic.TierVerified,
	}, time.Now().UTC())
	if !errors.Is(err, signal.ErrTierPrivilegeEscalation) {
		t.Fatalf("expected ErrTierPrivilegeEscalation, got %v", err)
	}

	// 2. With trust store active, MCP phycord_mark(human_verified=true) without signed token must be rejected.
	privHex, _, err := eng.VowKeygen("ops-human", vow.RoleHuman, "lead")
	if err != nil {
		t.Fatalf("VowKeygen failed: %v", err)
	}
	if _, err := svc.Mark(context.Background(), mcpserver.MarkRequest{
		Module:        "release",
		Target:        "api",
		Symbol:        "x",
		Note:          "spoofed human red shield",
		HumanVerified: true,
	}); err == nil {
		t.Fatalf("expected unsigned human_verified=true mark to fail when trust store is active")
	}

	// 3. With valid human-signed capability token for mark_verified, mark succeeds.
	signed, err := eng.VowSign(privHex, "ops-human", vow.RoleHuman, "", "api", "release", "mark_verified", nil, 300, 0)
	if err != nil {
		t.Fatalf("VowSign failed: %v", err)
	}
	res, err := svc.Mark(context.Background(), mcpserver.MarkRequest{
		Module:           "release",
		Target:           "api",
		Symbol:           "x",
		Note:             "authorized red shield",
		HumanVerified:    true,
		CapabilityTokens: []string{signed.Token},
	})
	if err != nil {
		t.Fatalf("expected signed human_verified mark to succeed, got %v", err)
	}
	ent, ok := res.(signal.Entry)
	if !ok || ent.Status != signal.StatusVerified {
		t.Fatalf("expected verified signal entry, got %#v", res)
	}
}

func TestSecurity_P7_MCPGateParamsAlignedWithAdapters(t *testing.T) {
	_, eng := setupTestWorkspace(t)
	svc := NewMCPService(eng)

	// 1. infra_change real adapter params must be accepted by MCPService.Gate (no unknown gate param error).
	if _, err := eng.InitRun("infra_change", "infra-1"); err != nil {
		t.Fatalf("InitRun infra_change: %v", err)
	}
	reqFalse := false
	res, err := svc.Gate(context.Background(), mcpserver.GateRequest{
		Module:           "infra_change",
		RunID:            "infra-1",
		Action:           "verify_plan",
		RequireSignedVow: &reqFalse,
		Params: map[string]any{
			"plan_sha":          strings.Repeat("a", 64),
			"plan_sha_matched":  true,
			"drift_check_passed": true,
			"impacted_nodes":    3,
			"max_allowed_nodes": 10,
		},
	})
	if err != nil && strings.Contains(err.Error(), "unknown gate param") {
		t.Fatalf("infra_change real params should not be rejected as unknown: %v (res=%+v)", err, res)
	}

	// 2. sec_incident real adapter params must be accepted by MCPService.Gate.
	if _, err := eng.InitRun("sec_incident", "sec-1"); err != nil {
		t.Fatalf("InitRun sec_incident: %v", err)
	}
	res2, err2 := svc.Gate(context.Background(), mcpserver.GateRequest{
		Module:           "sec_incident",
		RunID:            "sec-1",
		Action:           "triage_incident",
		RequireSignedVow: &reqFalse,
		Params: map[string]any{
			"evidence_hash":    strings.Repeat("b", 64),
			"severity_level":   3,
			"affected_assets":  2,
			"iocs_verified":    true,
			"blast_scope_mapped": true,
		},
	})
	if err2 != nil && strings.Contains(err2.Error(), "unknown gate param") {
		t.Fatalf("sec_incident real params should not be rejected as unknown: %v (res=%+v)", err2, res2)
	}
}

func TestSecurity_P8_BionavNoiseRangeAndMonotonicLoopCounts(t *testing.T) {
	_, eng := setupTestWorkspace(t)
	now := time.Now().UTC()

	// 1. Negative or >PPM stepNoisePPM must be rejected (no silent clamping).
	axis, err := bionav.DeriveSemanticCompassVector("release", []string{"api"}, "anchor")
	if err != nil {
		t.Fatal(err)
	}
	sess, err := bionav.NewNavSession("r-noise", "release", axis, 500_000, "idle", "abc", now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sess.Advance("tests_passed", axis, -100, bionav.EnvironmentalGradient{}, bionav.SeismicNodeReport{}, 0, false, now); !errors.Is(err, bionav.ErrInvalidNoiseParam) {
		t.Fatalf("expected ErrInvalidNoiseParam for negative stepNoisePPM, got %v", err)
	}
	if _, err := sess.Advance("tests_passed", axis, bionav.PPM+1, bionav.EnvironmentalGradient{}, bionav.SeismicNodeReport{}, 0, false, now); !errors.Is(err, bionav.ErrInvalidNoiseParam) {
		t.Fatalf("expected ErrInvalidNoiseParam for >PPM stepNoisePPM, got %v", err)
	}

	// 2. gopher_backtrack must be strictly bounded by MaxTotalBacktracks (no infinite retry-budget reset loop).
	run, err := eng.InitRun("release", "r-backtrack-budget")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := eng.Navigate(NavigateRequest{Op: "align", RunID: run.RunID, Target: "api"}); err != nil {
		t.Fatalf("align failed: %v", err)
	}
	for i := 0; i < bionav.MaxTotalBacktracks; i++ {
		if _, err := eng.Navigate(NavigateRequest{Op: "fork_branch", RunID: run.RunID, BranchID: "try"}); err != nil {
			t.Fatalf("fork_branch #%d failed: %v", i, err)
		}
		if _, err := eng.Navigate(NavigateRequest{Op: "gopher_backtrack", RunID: run.RunID}); err != nil {
			t.Fatalf("gopher_backtrack #%d failed: %v", i, err)
		}
	}
	if _, err := eng.Navigate(NavigateRequest{Op: "fork_branch", RunID: run.RunID, BranchID: "try-over"}); err != nil {
		t.Fatalf("fork_branch over limit failed: %v", err)
	}
	if _, err := eng.Navigate(NavigateRequest{Op: "gopher_backtrack", RunID: run.RunID}); !errors.Is(err, bionav.ErrBacktrackLimitExceeded) {
		t.Fatalf("expected ErrBacktrackLimitExceeded after %d backtracks, got %v", bionav.MaxTotalBacktracks, err)
	}
}
