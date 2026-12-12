package signal

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Lin830326/phycord/internal/epistemic"
	"github.com/Lin830326/phycord/internal/sandbox"
)

func TestSignal_RedRequiresVerification(t *testing.T) {
	ws, err := sandbox.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()

	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

	entry, err := Mark(ws, "release", "billing-prod", "x", "", "deploy script failed", "agent-1", false, now)
	if err != nil {
		t.Fatalf("Mark failed: %v", err)
	}
	if entry.Status != StatusProposed {
		t.Fatalf("expected unverified red signal to be StatusProposed, got %q", entry.Status)
	}

	// Before verification, red must NOT block!
	summaries, err := Sense(ws, "release", now)
	if err != nil {
		t.Fatal(err)
	}
	if len(summaries) != 1 || summaries[0].HasVerifiedRed {
		t.Fatalf("expected unverified red not to block, got %+v", summaries)
	}
	if summaries[0].PendingRedCount != 1 {
		t.Fatalf("expected PendingRedCount=1, got %d", summaries[0].PendingRedCount)
	}

	// Verify it as human.
	verified, err := Verify(ws, entry.ID, true, "jl-lai", now.Add(time.Minute))
	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
	if verified.Status != StatusVerified {
		t.Fatalf("expected StatusVerified, got %q", verified.Status)
	}

	summaries, err = Sense(ws, "release", now.Add(2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if !summaries[0].HasVerifiedRed || summaries[0].RouteStatus != "red_blocked" {
		t.Fatalf("expected red_blocked after human verify, got %+v", summaries[0])
	}
	if len(summaries[0].ActiveRedIDs) != 1 || summaries[0].ActiveRedIDs[0] != entry.ID {
		t.Fatalf("expected ActiveRedIDs=[%s], got %+v", entry.ID, summaries[0].ActiveRedIDs)
	}

	// Agent without humanVerified cannot resolve red shield.
	if _, err := Resolve(ws, entry.ID, "fixed by agent", "agent-1", false, now.Add(3*time.Minute)); err == nil {
		t.Fatalf("expected unverified resolve to be rejected by signal_resolve_rule")
	}
	// Too short reason rejected.
	if _, err := Resolve(ws, entry.ID, "ok", "jl-lai", true, now.Add(3*time.Minute)); err == nil {
		t.Fatalf("expected short resolve reason to be rejected")
	}

	// Human resolves red shield -> unblocked while preserving audit history.
	resolved, err := Resolve(ws, entry.ID, "migration lock cleared", "jl-lai", true, now.Add(4*time.Minute))
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if resolved.Status != StatusResolved || resolved.ResolutionNote != "migration lock cleared" {
		t.Fatalf("unexpected resolved entry: %+v", resolved)
	}
	summaries, err = Sense(ws, "release", now.Add(5*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if summaries[0].HasVerifiedRed || summaries[0].RouteStatus != "healthy" {
		t.Fatalf("expected healthy after resolve, got %+v", summaries[0])
	}

	// Resolved red shield cannot be resurrected via Verify.
	if _, err := Verify(ws, entry.ID, true, "jl-lai", now.Add(6*time.Minute)); !errors.Is(err, ErrSignalAlreadyResolved) {
		t.Fatalf("expected ErrSignalAlreadyResolved when re-verifying resolved signal, got %v", err)
	}
}

func TestSignal_RejectedDoesNotPolluteSense(t *testing.T) {
	ws, err := sandbox.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()

	base := time.Date(2026, 8, 1, 10, 0, 0, 0, time.UTC)
	if _, err := Mark(ws, "release", "legacy-svc", "+", "", "old ok", "agent", false, base); err != nil {
		t.Fatal(err)
	}

	day100 := base.Add(100 * 24 * time.Hour)
	badSig, err := Mark(ws, "release", "legacy-svc", "x", "", "hallucinated outage", "agent", false, day100)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(ws, badSig.ID, false, "lead", day100.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	ghostSig, err := Mark(ws, "release", "ghost-target", "x", "", "false alarm", "agent", false, day100)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(ws, ghostSig.ID, false, "lead", day100.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	summaries, err := Sense(ws, "release", day100.Add(2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if len(summaries) != 1 {
		t.Fatalf("expected only legacy-svc (ghost-target rejected), got %+v", summaries)
	}
	if summaries[0].RouteStatus != "overgrown" || summaries[0].LastNote != "old ok" {
		t.Fatalf("rejected signal polluted overgrown target: %+v", summaries[0])
	}
}

func TestSignal_CooldownAndDecayAndOvergrown(t *testing.T) {
	ws, err := sandbox.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()

	base := time.Date(2026, 9, 1, 10, 0, 0, 0, time.UTC)

	if _, err := Mark(ws, "release", "target-cooldown", "~", "2026-09-05", "rate limited", "agent", false, base); err != nil {
		t.Fatal(err)
	}
	if _, err := Mark(ws, "release", "target-friction", "-", "", "flaky test", "agent", false, base); err != nil {
		t.Fatal(err)
	}
	if _, err := Mark(ws, "release", "target-old", "+", "", "ok long ago", "agent", false, base); err != nil {
		t.Fatal(err)
	}

	// Day +2: cooldown active, friction negative, old healthy.
	day2 := base.Add(48 * time.Hour)
	s2, err := Sense(ws, "release", day2)
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]TargetSummary{}
	for _, s := range s2 {
		byName[s.Target] = s
	}
	if byName["target-cooldown"].RouteStatus != "cooldown_active" {
		t.Fatalf("expected cooldown_active, got %+v", byName["target-cooldown"])
	}
	if byName["target-friction"].RouteStatus != "friction" {
		t.Fatalf("expected friction, got %+v", byName["target-friction"])
	}
	if byName["target-old"].RouteStatus != "healthy" {
		t.Fatalf("expected healthy, got %+v", byName["target-old"])
	}

	// Day +100: cooldown expired, target-old >= 90 days -> overgrown.
	day100 := base.Add(100 * 24 * time.Hour)
	s100, err := Sense(ws, "release", day100)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range s100 {
		byName[s.Target] = s
	}
	if byName["target-cooldown"].InCooldown {
		t.Fatalf("expected cooldown expired on day100, got %+v", byName["target-cooldown"])
	}
	if byName["target-old"].RouteStatus != "overgrown" {
		t.Fatalf("expected overgrown after 100 days, got %+v", byName["target-old"])
	}
}

func TestSignal_AppendOnlyWALAndLegacyCompatibility(t *testing.T) {
	ws, err := sandbox.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()

	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)

	// Write a legacy single-line JSON record (without record_type) directly.
	legacyLine := `{"id":"sig_legacy_1","module":"release","target":"legacy-api","symbol":"x","alang_symbol":"red","status":"proposed","note":"legacy red","actor":"agent-old","created_at":"2026-12-09T09:00:00Z"}`
	if err := ws.AppendLine(signalsFile, legacyLine); err != nil {
		t.Fatal(err)
	}

	// Mark a new WAL record with evidence provenance.
	marked, err := MarkWithEvidence(ws, "release", "new-api", "x", "", "schema mismatch", "agent-1", false, "sha256:abc123", epistemic.TierGrounded, now)
	if err != nil {
		t.Fatalf("MarkWithEvidence failed: %v", err)
	}
	if marked.RecordType != RecordMark || marked.EvidenceHash != "sha256:abc123" || marked.EpistemicTier != epistemic.TierGrounded {
		t.Fatalf("unexpected marked entry: %+v", marked)
	}

	rawAfterMark, err := ws.ReadFile(signalsFile)
	if err != nil {
		t.Fatal(err)
	}
	linesAfterMark := strings.Split(strings.TrimSpace(string(rawAfterMark)), "\n")
	if len(linesAfterMark) != 2 {
		t.Fatalf("expected 2 lines after mark, got %d", len(linesAfterMark))
	}

	// Verify both legacy and new signals via append-only WAL events.
	if _, err := Verify(ws, "sig_legacy_1", true, "jl-lai", now.Add(time.Minute)); err != nil {
		t.Fatalf("Verify legacy failed: %v", err)
	}
	if _, err := Verify(ws, marked.ID, true, "jl-lai", now.Add(2*time.Minute)); err != nil {
		t.Fatalf("Verify new failed: %v", err)
	}

	rawAfterVerify, err := ws.ReadFile(signalsFile)
	if err != nil {
		t.Fatal(err)
	}
	linesAfterVerify := strings.Split(strings.TrimSpace(string(rawAfterVerify)), "\n")
	if len(linesAfterVerify) != 4 {
		t.Fatalf("expected 4 WAL lines (zero overwrite), got %d", len(linesAfterVerify))
	}
	// Earlier lines must remain byte-for-byte identical.
	if linesAfterVerify[0] != linesAfterMark[0] || linesAfterVerify[1] != linesAfterMark[1] {
		t.Fatalf("WAL violated zero-overwrite guarantee on Verify")
	}

	// Resolve marked signal -> appends line 5 without overwriting lines 1..4.
	resolved, err := Resolve(ws, marked.ID, "schema migrated safely", "jl-lai", true, now.Add(3*time.Minute))
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if resolved.Status != StatusResolved {
		t.Fatalf("expected StatusResolved, got %q", resolved.Status)
	}

	rawAfterResolve, err := ws.ReadFile(signalsFile)
	if err != nil {
		t.Fatal(err)
	}
	linesAfterResolve := strings.Split(strings.TrimSpace(string(rawAfterResolve)), "\n")
	if len(linesAfterResolve) != 5 {
		t.Fatalf("expected 5 WAL lines, got %d", len(linesAfterResolve))
	}
	for i := 0; i < 4; i++ {
		if linesAfterResolve[i] != linesAfterVerify[i] {
			t.Fatalf("WAL overwrote line %d on Resolve", i)
		}
	}

	loaded, err := LoadAll(ws)
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	if len(loaded) != 2 {
		t.Fatalf("expected 2 folded entries, got %d", len(loaded))
	}
	if loaded[0].ID != "sig_legacy_1" || loaded[0].Status != StatusVerified {
		t.Fatalf("legacy signal folded incorrectly: %+v", loaded[0])
	}
	if loaded[1].ID != marked.ID || loaded[1].Status != StatusResolved || loaded[1].ResolutionNote != "schema migrated safely" {
		t.Fatalf("new signal folded incorrectly: %+v", loaded[1])
	}
}

func TestSignal_EchoSuppressionAndTopologyBlastRadius(t *testing.T) {
	ws, err := sandbox.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()

	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)

	// 4 same-lineage "-" reports on api-gw -> 3 suppressed in EchoSuppressedCount.
	for i, tier := range []epistemic.EpistemicTier{
		epistemic.TierUntrusted,
		epistemic.TierClaim,
		epistemic.TierVerified,
		epistemic.TierClaim,
	} {
		_, err := MarkWithEvidence(ws, "release", "api-gw", "-", "", "echo test", "agent", false, "hash-lineage-1", tier, now.Add(time.Duration(i)*time.Second))
		if err != nil {
			t.Fatal(err)
		}
	}

	// Topology: api-gw -> auth-svc -> db-core.
	topo := `{"edges":[
  {"from":"api-gw","to":"auth-svc","relation":"depends_on","weight_ppm":1000000},
  {"from":"auth-svc","to":"db-core","relation":"depends_on","weight_ppm":1000000}
]}`
	if err := ws.WriteFileAtomic(".phycord/topology.json", []byte(topo)); err != nil {
		t.Fatal(err)
	}

	// Mark verified red shield on db-core.
	redEntry, err := MarkWithEvidence(ws, "release", "db-core", "x", "", "connection pool exhausted", "jl-lai", true, "hash-db-red", epistemic.TierVerified, now)
	if err != nil {
		t.Fatal(err)
	}

	direct, upstream, chains, err := CountBlockingAll(ws, "release", now.Add(10*time.Second), 3)
	if err != nil {
		t.Fatalf("CountBlockingAll failed: %v", err)
	}
	if direct != 1 || upstream != 2 || len(chains) != 2 {
		t.Fatalf("CountBlockingAll = (%d, %d, %v), want (1, 2, 2 chains)", direct, upstream, chains)
	}

	summaries, err := SenseWithTopology(ws, "release", now.Add(10*time.Second), 3)
	if err != nil {
		t.Fatalf("SenseWithTopology failed: %v", err)
	}
	byTarget := map[string]TargetSummary{}
	for _, s := range summaries {
		byTarget[s.Target] = s
	}

	if byTarget["api-gw"].EchoSuppressedCount != 3 {
		t.Fatalf("api-gw EchoSuppressedCount = %d, want 3", byTarget["api-gw"].EchoSuppressedCount)
	}
	if !byTarget["api-gw"].UpstreamRedBlocked || byTarget["api-gw"].EffectiveConductancePPM != 0 {
		t.Fatalf("expected api-gw upstream red blocked with 0 conductance, got %+v", byTarget["api-gw"])
	}
	if !byTarget["auth-svc"].UpstreamRedBlocked || len(byTarget["auth-svc"].BlockingChain) != 2 {
		t.Fatalf("expected auth-svc upstream red blocked with 2-node chain, got %+v", byTarget["auth-svc"])
	}

	// Resolve db-core red shield -> upstream blocks clear too.
	if _, err := Resolve(ws, redEntry.ID, "pool resized and verified", "jl-lai", true, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	direct, upstream, _, err = CountBlockingAll(ws, "release", now.Add(2*time.Minute), 3)
	if err != nil {
		t.Fatal(err)
	}
	if direct != 0 || upstream != 0 {
		t.Fatalf("expected 0 direct and 0 upstream reds after resolve, got (%d, %d)", direct, upstream)
	}
}
