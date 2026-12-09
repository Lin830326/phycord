package epistemic

import (
	"testing"
	"time"

	"github.com/Lin830326/phycord/internal/sandbox"
)

func absInt64(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func TestOpinionPPM_ValidateAndExpectedProb(t *testing.T) {
	op := OpinionPPM{
		Belief:      600_000,
		Disbelief:   100_000,
		Uncertainty: 300_000,
		BaseRate:    500_000,
	}
	if err := op.Validate(); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	// E = 600_000 + 0.5 * 300_000 = 750_000
	if got := op.ExpectedProbPPM(); got != 750_000 {
		t.Fatalf("ExpectedProbPPM = %d, want 750000", got)
	}

	// Round-half-even check: 1 * 500_000 / 1_000_000 = 0.5 -> rounds to even (0),
	// whereas Belief=1 makes BaseRate*Uncertainty/PPM tie at 1 + 0.5 -> wait:
	// ExpectedProbPPM rounds (BaseRate * Uncertainty) / PPM:
	// BaseRate=1, Uncertainty=500_000 -> 0.5 -> rounds to 0;
	// BaseRate=3, Uncertainty=500_000 -> 1.5 -> rounds to 2.
	opTieEven := OpinionPPM{Belief: 100, Disbelief: 499_900, Uncertainty: 500_000, BaseRate: 1}
	if got := opTieEven.ExpectedProbPPM(); got != 100 {
		t.Fatalf("expected round-half-even to 0, got %d", got)
	}
	opTieOdd := OpinionPPM{Belief: 100, Disbelief: 499_900, Uncertainty: 500_000, BaseRate: 3}
	if got := opTieOdd.ExpectedProbPPM(); got != 102 {
		t.Fatalf("expected round-half-even to 2, got %d", got)
	}

	bad := OpinionPPM{Belief: 500_000, Disbelief: 500_000, Uncertainty: 1, BaseRate: 500_000}
	if err := bad.Validate(); err == nil {
		t.Fatalf("expected validation error for sum != PPM")
	}
	neg := OpinionPPM{Belief: -1, Disbelief: 500_000, Uncertainty: 500_001, BaseRate: 500_000}
	if err := neg.Validate(); err == nil {
		t.Fatalf("expected validation error for negative mass")
	}
}

func TestDecayOpinion_FixedPointAccuracyAndInvariants(t *testing.T) {
	op := OpinionPPM{
		Belief:      800_000,
		Disbelief:   200_000,
		Uncertainty: 0,
		BaseRate:    500_000,
	}
	const halfLife int64 = 1000

	// Exact integer half-lives: 0, 1, 2, 3.
	tests := []struct {
		elapsed int64
		wantB   int64
		wantD   int64
		tol     int64
	}{
		{0, 800_000, 200_000, 0},
		{1000, 400_000, 100_000, 0},
		{2000, 200_000, 50_000, 0},
		{3000, 100_000, 25_000, 0},
		// 0.5 half-life: 2^(-0.5) = 0.70710678... -> 565685, 141421
		{500, 565_685, 141_421, 1},
		// 0.25 half-life: 2^(-0.25) = 0.84089641... -> 672717, 168179
		{250, 672_717, 168_179, 1},
		// Non-grid point: 333 / 1000 -> 2^(-0.333) = 0.79388424... -> 635107, 158777
		// 65-point linear interpolation worst-case error is < 15 PPM.
		{333, 635_107, 158_777, 15},
		// 1.5 half-life: 2^(-1.5) = 0.35355339... -> 282843, 70711
		{1500, 282_843, 70_711, 1},
	}

	for _, tc := range tests {
		got := DecayOpinion(op, tc.elapsed, halfLife)
		if err := got.Validate(); err != nil {
			t.Fatalf("elapsed=%d: Validate failed: %v", tc.elapsed, err)
		}
		if absInt64(got.Belief-tc.wantB) > tc.tol {
			t.Errorf("elapsed=%d: Belief=%d, want %d (+/-%d)", tc.elapsed, got.Belief, tc.wantB, tc.tol)
		}
		if absInt64(got.Disbelief-tc.wantD) > tc.tol {
			t.Errorf("elapsed=%d: Disbelief=%d, want %d (+/-%d)", tc.elapsed, got.Disbelief, tc.wantD, tc.tol)
		}
	}

	// Semigroup consistency across arbitrary split: Decay(Decay(op, 123), 456) ~= Decay(op, 579).
	seq := DecayOpinion(DecayOpinion(op, 123, halfLife), 456, halfLife)
	direct := DecayOpinion(op, 579, halfLife)
	if absInt64(seq.Belief-direct.Belief) > 20 || absInt64(seq.Disbelief-direct.Disbelief) > 20 {
		t.Fatalf("semigroup mismatch: seq=%+v direct=%+v", seq, direct)
	}

	// Huge half-life (30 days in seconds) must not overflow.
	huge := DecayOpinion(op, 15*86400, 30*86400)
	if err := huge.Validate(); err != nil {
		t.Fatalf("huge elapsed/halfLife invalid: %v", err)
	}
	if absInt64(huge.Belief-565_685) > 1 {
		t.Fatalf("15d/30d half-life Belief=%d, want ~565685", huge.Belief)
	}

	// >= 64 half-lives decays completely to vacuous.
	full := DecayOpinion(op, 64*halfLife, halfLife)
	if full.Uncertainty != PPM || full.Belief != 0 || full.Disbelief != 0 {
		t.Fatalf("expected full decay to vacuous, got %+v", full)
	}
}

func TestFuseEvents_EchoChamberSuppression(t *testing.T) {
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	lineageHash := "sha256:deadbeef01"

	// 5 copies of the same EvidenceHash across untrusted/claim/grounded/verified.
	// Only the highest tier (TierVerified, latest timestamp) must survive.
	events := []EvidenceEvent{
		{ID: "e1", Polarity: -1, Tier: TierUntrusted, EvidenceHash: lineageHash, Timestamp: now.Add(-10 * time.Second)},
		{ID: "e2", Polarity: -1, Tier: TierClaim, EvidenceHash: lineageHash, Timestamp: now.Add(-5 * time.Second)},
		{ID: "e3", Polarity: -1, Tier: TierVerified, EvidenceHash: lineageHash, Timestamp: now.Add(-30 * time.Second)},
		{ID: "e4", Polarity: -1, Tier: TierGrounded, EvidenceHash: lineageHash, Timestamp: now.Add(-1 * time.Second)},
		{ID: "e5", Polarity: -1, Tier: TierClaim, EvidenceHash: lineageHash, Timestamp: now},
	}

	res := FuseEvents(events, now)
	if res.EchoSuppressedCount != 4 {
		t.Fatalf("EchoSuppressedCount = %d, want 4", res.EchoSuppressedCount)
	}
	if res.EffectiveEventCount != 1 {
		t.Fatalf("EffectiveEventCount = %d, want 1", res.EffectiveEventCount)
	}
	if err := res.Opinion.Validate(); err != nil {
		t.Fatalf("invalid fused opinion: %v", err)
	}

	single := FuseEvents([]EvidenceEvent{events[2]}, now)
	if res.Opinion != single.Opinion || res.ScoreMilli != single.ScoreMilli {
		t.Fatalf("echo chamber amplified opinion: multi=%+v single=%+v", res, single)
	}
}

func TestFuseEvents_60sWindowSublinearDamping(t *testing.T) {
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)

	// 1 independent negative event.
	one := FuseEvents([]EvidenceEvent{
		{ID: "n1", Polarity: -1, WeightPPM: 500_000, Tier: TierClaim, Timestamp: now.Add(-10 * time.Second)},
	}, now)

	// 4 independent negative events within 60s (no shared EvidenceHash).
	burst4 := FuseEvents([]EvidenceEvent{
		{ID: "b1", Polarity: -1, WeightPPM: 500_000, Tier: TierClaim, Timestamp: now.Add(-40 * time.Second)},
		{ID: "b2", Polarity: -1, WeightPPM: 500_000, Tier: TierClaim, Timestamp: now.Add(-30 * time.Second)},
		{ID: "b3", Polarity: -1, WeightPPM: 500_000, Tier: TierClaim, Timestamp: now.Add(-20 * time.Second)},
		{ID: "b4", Polarity: -1, WeightPPM: 500_000, Tier: TierClaim, Timestamp: now.Add(-10 * time.Second)},
	}, now)

	// 4 independent negative events spread across 4 separate >60s windows (undamped).
	spread4 := FuseEvents([]EvidenceEvent{
		{ID: "s1", Polarity: -1, WeightPPM: 500_000, Tier: TierClaim, Timestamp: now.Add(-300 * time.Second)},
		{ID: "s2", Polarity: -1, WeightPPM: 500_000, Tier: TierClaim, Timestamp: now.Add(-200 * time.Second)},
		{ID: "s3", Polarity: -1, WeightPPM: 500_000, Tier: TierClaim, Timestamp: now.Add(-100 * time.Second)},
		{ID: "s4", Polarity: -1, WeightPPM: 500_000, Tier: TierClaim, Timestamp: now.Add(-10 * time.Second)},
	}, now)

	if burst4.EchoSuppressedCount != 0 {
		t.Fatalf("expected 0 echo suppressed for independent events, got %d", burst4.EchoSuppressedCount)
	}
	if burst4.Opinion.Disbelief <= one.Opinion.Disbelief {
		t.Fatalf("expected burst4 disbelief (%d) > single (%d)", burst4.Opinion.Disbelief, one.Opinion.Disbelief)
	}
	if burst4.Opinion.Disbelief >= spread4.Opinion.Disbelief {
		t.Fatalf("expected 60s sublinear damped burst4 disbelief (%d) < spread4 disbelief (%d)",
			burst4.Opinion.Disbelief, spread4.Opinion.Disbelief)
	}
	// Exact check for 4 events with weight 500_000 damped by sqrt(4)/4 = 0.5 -> 250_000 each:
	// 4 * (0.25/0.75) / (1 + 4*(0.25/0.75)) = 4/7 = 571429 PPM.
	if absInt64(burst4.Opinion.Disbelief-571_429) > 5 {
		t.Fatalf("expected damped 4-event disbelief ~571429, got %d", burst4.Opinion.Disbelief)
	}

	// Verify "-" burst in same 60s window cannot dilute a verified red shield.
	withRed := FuseEvents([]EvidenceEvent{
		{ID: "r1", Polarity: -1, IsRed: true, WeightPPM: 900_000, Tier: TierVerified, Timestamp: now.Add(-20 * time.Second)},
		{ID: "m1", Polarity: -1, WeightPPM: 500_000, Tier: TierClaim, Timestamp: now.Add(-15 * time.Second)},
		{ID: "m2", Polarity: -1, WeightPPM: 500_000, Tier: TierClaim, Timestamp: now.Add(-10 * time.Second)},
		{ID: "m3", Polarity: -1, WeightPPM: 500_000, Tier: TierClaim, Timestamp: now.Add(-5 * time.Second)},
	}, now)
	if withRed.Opinion.Disbelief < 900_000 {
		t.Fatalf("red shield disbelief was diluted below 900000: got %d", withRed.Opinion.Disbelief)
	}
}

func TestLoadTopologyAndPropagateBlastRadius_3HopGraphify(t *testing.T) {
	ws, err := sandbox.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()

	// Chain: hop4 -> hop3 -> hop2 -> hop1 -> db-core (db-core is direct red)
	// Also: inferred-svc -> db-core with INFERRED confidence (700_000)
	// Also: cycle-a -> cycle-b -> cycle-a (cycle termination safety)
	graphJSON := `{
  "nodes": [
    {"id": "hop4"},
    {"id": "hop3"},
    {"id": "hop2"},
    {"id": "hop1"},
    {"id": "inferred-svc"},
    {"id": "db-core"},
    {"id": "cycle-a"},
    {"id": "cycle-b"}
  ],
  "links": [
    {"source": "hop4", "target": "hop3", "relation": "calls", "confidence": "EXTRACTED"},
    {"source": "hop3", "target": "hop2", "relation": "calls", "confidence": "EXTRACTED"},
    {"source": "hop2", "target": "hop1", "relation": "calls", "confidence": "EXTRACTED"},
    {"source": "hop1", "target": "db-core", "relation": "queries", "confidence": "EXTRACTED"},
    {"source": "inferred-svc", "target": "db-core", "relation": "likely_uses", "confidence": "INFERRED"},
    {"source": "cycle-a", "target": "cycle-b", "relation": "calls", "confidence": "EXTRACTED"},
    {"source": "cycle-b", "target": "cycle-a", "relation": "calls", "confidence": "EXTRACTED"}
  ]
}`
	if err := ws.WriteFileAtomic("graphify-out/graph.json", []byte(graphJSON)); err != nil {
		t.Fatal(err)
	}

	edges, err := LoadTopology(ws)
	if err != nil {
		t.Fatalf("LoadTopology failed: %v", err)
	}
	if len(edges) != 7 {
		t.Fatalf("expected 7 edges, got %d", len(edges))
	}

	weightByPair := map[string]int64{}
	for _, e := range edges {
		weightByPair[e.From+"->"+e.To] = e.WeightPPM
	}
	if weightByPair["hop1->db-core"] != 1_000_000 {
		t.Fatalf("expected EXTRACTED weight 1000000, got %d", weightByPair["hop1->db-core"])
	}
	if weightByPair["inferred-svc->db-core"] != 700_000 {
		t.Fatalf("expected INFERRED weight 700000, got %d", weightByPair["inferred-svc->db-core"])
	}

	local := map[string]LocalTargetState{
		"db-core": {
			Target:       "db-core",
			HasDirectRed: true,
			ScoreMilli:   -90000,
			Opinion:      OpinionPPM{Disbelief: 900_000, Uncertainty: 100_000, BaseRate: 500_000},
		},
		"hop4": {
			Target:     "hop4",
			ScoreMilli: 50000,
			Opinion:    OpinionPPM{Belief: 500_000, Uncertainty: 500_000, BaseRate: 500_000},
		},
	}

	res := PropagateBlastRadius(local, edges, 3)

	if res["db-core"].EffectiveConductancePPM != 0 || res["db-core"].UpstreamRedBlocked {
		t.Fatalf("unexpected db-core state: %+v", res["db-core"])
	}
	for _, want := range []struct {
		node  string
		chain []string
		cond  int64
	}{
		{"hop1", []string{"hop1", "db-core"}, 0},
		{"hop2", []string{"hop2", "hop1", "db-core"}, 0},
		{"hop3", []string{"hop3", "hop2", "hop1", "db-core"}, 0},
		{"inferred-svc", []string{"inferred-svc", "db-core"}, 300_000},
	} {
		pt, ok := res[want.node]
		if !ok {
			t.Fatalf("missing propagated node %s", want.node)
		}
		if !pt.UpstreamRedBlocked {
			t.Errorf("%s: expected UpstreamRedBlocked=true", want.node)
		}
		if pt.EffectiveConductancePPM != want.cond {
			t.Errorf("%s: EffectiveConductancePPM=%d, want %d", want.node, pt.EffectiveConductancePPM, want.cond)
		}
		if len(pt.BlockingChain) != len(want.chain) {
			t.Errorf("%s: BlockingChain=%v, want %v", want.node, pt.BlockingChain, want.chain)
		} else {
			for i := range want.chain {
				if pt.BlockingChain[i] != want.chain[i] {
					t.Errorf("%s: BlockingChain[%d]=%s, want %s", want.node, i, pt.BlockingChain[i], want.chain[i])
				}
			}
		}
	}

	// hop4 is 4 hops away -> NOT blocked when maxHops=3.
	if res["hop4"].UpstreamRedBlocked {
		t.Fatalf("expected hop4 not blocked at maxHops=3, got %+v", res["hop4"])
	}
	if res["hop4"].EffectiveConductancePPM != 1_000_000 {
		t.Fatalf("expected hop4 conductance 1000000, got %d", res["hop4"].EffectiveConductancePPM)
	}
}
