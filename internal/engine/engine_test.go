package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Lin830326/phycord/internal/mcpserver"
	"github.com/Lin830326/phycord/internal/sandbox"
	"github.com/Lin830326/phycord/internal/signal"
	"github.com/Lin830326/phycord/internal/store"
	"github.com/Lin830326/phycord/internal/vow"
)

func setupTestWorkspace(t *testing.T) (*sandbox.WorkspaceFS, *Engine) {
	t.Helper()
	dir := t.TempDir()

	// Copy specs/ from repo root into temp workspace.
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	copyFile := func(rel string) {
		src := filepath.Join(repoRoot, filepath.FromSlash(rel))
		data, err := os.ReadFile(src)
		if err != nil {
			t.Fatalf("read %s: %v", src, err)
		}
		dst := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	copyFile("specs/core/lifecycle.alang")
	copyFile("specs/modules/release/policy.alang")
	copyFile("specs/modules/release/RUNBOOK.md")

	ws, err := sandbox.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ws.Close() })

	st := store.NewFileStore(ws)
	eng := New(ws, st)
	eng.nowFn = func() time.Time { return time.Date(2026, 12, 7, 14, 0, 0, 0, time.UTC) }
	return ws, eng
}

func TestRelease_HappyPathAndSparseFocus(t *testing.T) {
	_, eng := setupTestWorkspace(t)

	run, err := eng.InitRun("release", "rel-1")
	if err != nil {
		t.Fatalf("InitRun failed: %v", err)
	}
	if run.State != "draft" {
		t.Fatalf("expected initial state draft, got %q", run.State)
	}

	// Sparse focus in draft: must include draft section and NOT prod_deployed section.
	f1, err := eng.Focus("release", "rel-1")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(f1.StageGuidance, "draft") {
		t.Fatalf("expected draft guidance, got %q", f1.StageGuidance)
	}
	if strings.Contains(f1.StageGuidance, "prod_deployed") {
		t.Fatalf("sparse focus leaked prod_deployed guidance")
	}

	steps := []struct {
		action string
		params GateParams
		want   string
	}{
		{"pass_tests", GateParams{TestsPassed: true, FailedTests: 0}, "tested"},
		{"pass_ci", GateParams{CIGreen: true, HeadSHAMatched: true}, "pr_ci_passed"},
		{"merge_main", GateParams{}, "merged_main"},
		{"deploy_prod", GateParams{HumanSignoff: true, MaintenanceApproved: true, TrafficDrained: true, BackupVerified: true}, "prod_deployed"},
		{"verify_prod", GateParams{}, "verified"},
	}

	for _, st := range steps {
		res, err := eng.Gate("rel-1", st.action, st.params)
		if err != nil {
			t.Fatalf("action %s error: %v", st.action, err)
		}
		if !res.Ok || res.Run.State != st.want {
			t.Fatalf("action %s expected state %s, got ok=%v state=%s err=%s ruleErr=%v", st.action, st.want, res.Ok, res.Run.State, res.Error, res.RuleErrors)
		}
	}
}

func TestRelease_HardVowBlocksUnsafeDeploy(t *testing.T) {
	ws, eng := setupTestWorkspace(t)
	if _, err := eng.InitRun("release", "rel-vow"); err != nil {
		t.Fatal(err)
	}

	if res, err := eng.Gate("rel-vow", "pass_tests", GateParams{TestsPassed: true}); err != nil || !res.Ok {
		t.Fatalf("pass_tests failed: %+v %v", res, err)
	}
	if res, err := eng.Gate("rel-vow", "pass_ci", GateParams{CIGreen: true, HeadSHAMatched: true}); err != nil || !res.Ok {
		t.Fatalf("pass_ci failed: %+v %v", res, err)
	}
	if res, err := eng.Gate("rel-vow", "merge_main", GateParams{}); err != nil || !res.Ok {
		t.Fatalf("merge_main failed: %+v %v", res, err)
	}

	// 1. Missing human signoff -> blocked.
	res, err := eng.Gate("rel-vow", "deploy_prod", GateParams{
		HumanSignoff:        false,
		MaintenanceApproved: true,
		TrafficDrained:      true,
		BackupVerified:      true,
	})
	if err != nil || res.Ok {
		t.Fatalf("expected deploy_prod without human signoff to be blocked, got %+v %v", res, err)
	}

	// 2. Missing traffic drain -> blocked.
	res, err = eng.Gate("rel-vow", "deploy_prod", GateParams{
		HumanSignoff:        true,
		MaintenanceApproved: true,
		TrafficDrained:      false,
		BackupVerified:      true,
	})
	if err != nil || res.Ok {
		t.Fatalf("expected deploy_prod without drain to be blocked, got %+v %v", res, err)
	}

	// 3. Verified red signal on release -> blocked even if all booleans true.
	sig, err := signal.Mark(ws, "release", "billing-prod", "x", "", "broken migration", "ops", false, eng.nowFn())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := signal.Verify(ws, sig.ID, true, "lead", eng.nowFn()); err != nil {
		t.Fatal(err)
	}
	res, err = eng.Gate("rel-vow", "deploy_prod", GateParams{
		HumanSignoff:        true,
		MaintenanceApproved: true,
		TrafficDrained:      true,
		BackupVerified:      true,
	})
	if err != nil || res.Ok || res.BlockingRedSignals != 1 {
		t.Fatalf("expected deploy_prod blocked by verified red signal, got %+v %v", res, err)
	}

	// 4. Resolving the red signal unblocks deploy_prod.
	if _, err := signal.Resolve(ws, sig.ID, "broken migration fixed", "lead", true, eng.nowFn()); err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	res, err = eng.Gate("rel-vow", "deploy_prod", GateParams{
		HumanSignoff:        true,
		MaintenanceApproved: true,
		TrafficDrained:      true,
		BackupVerified:      true,
	})
	if err != nil || !res.Ok || res.Run.State != "prod_deployed" {
		t.Fatalf("expected deploy_prod allowed after resolving red signal, got %+v %v", res, err)
	}
}

func TestRelease_ReworkClearsGatesAndRespectsBudget(t *testing.T) {
	_, eng := setupTestWorkspace(t)
	if _, err := eng.InitRun("release", "rel-rework"); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 5; i++ {
		if res, err := eng.Gate("rel-rework", "pass_tests", GateParams{TestsPassed: true}); err != nil || !res.Ok {
			t.Fatalf("iter %d pass_tests failed: %+v %v", i, res, err)
		}
		if res, err := eng.Gate("rel-rework", "pass_ci", GateParams{CIGreen: true, HeadSHAMatched: true}); err != nil || !res.Ok {
			t.Fatalf("iter %d pass_ci failed: %+v %v", i, res, err)
		}
		res, err := eng.Gate("rel-rework", "rework_pr", GateParams{})
		if err != nil || !res.Ok || res.Run.State != "draft" {
			t.Fatalf("iter %d rework_pr failed: %+v %v", i, res, err)
		}
		if len(res.Run.PassedGates) != 0 {
			t.Fatalf("expected PassedGates cleared after rework, got %v", res.Run.PassedGates)
		}
	}

	// 6th rework must exceed fix_cycle budget (5).
	_, _ = eng.Gate("rel-rework", "pass_tests", GateParams{TestsPassed: true})
	_, _ = eng.Gate("rel-rework", "pass_ci", GateParams{CIGreen: true, HeadSHAMatched: true})
	res, err := eng.Gate("rel-rework", "rework_pr", GateParams{})
	if err != nil || res.Ok || res.Error != "loop_limit_exceeded" {
		t.Fatalf("expected loop_limit_exceeded on 6th rework, got %+v %v", res, err)
	}
}

func TestRelease_RollbackPath(t *testing.T) {
	_, eng := setupTestWorkspace(t)
	if _, err := eng.InitRun("release", "rel-rb"); err != nil {
		t.Fatal(err)
	}
	_, _ = eng.Gate("rel-rb", "pass_tests", GateParams{TestsPassed: true})
	_, _ = eng.Gate("rel-rb", "pass_ci", GateParams{CIGreen: true, HeadSHAMatched: true})
	_, _ = eng.Gate("rel-rb", "merge_main", GateParams{})
	_, _ = eng.Gate("rel-rb", "deploy_prod", GateParams{HumanSignoff: true, MaintenanceApproved: true, TrafficDrained: true, BackupVerified: true})

	res, err := eng.Gate("rel-rb", "rollback_prod", GateParams{SnapshotAvailable: true, DeployFailedOrAborted: true})
	if err != nil || !res.Ok || res.Run.State != "rolled_back" {
		t.Fatalf("expected rolled_back, got %+v %v", res, err)
	}
}

func TestNotes_EnforcesMax12Cap(t *testing.T) {
	_, eng := setupTestWorkspace(t)

	// Pre-check rejects too-short notes at propose time.
	if _, err := eng.ProposeNote("release", "abc"); err == nil {
		t.Fatalf("expected too-short note to be rejected at ProposeNote")
	}

	var lastID string
	for i := 0; i < 12; i++ {
		n, err := eng.ProposeNote("release", fmt.Sprintf("Verified lesson #%02d for release", i+1))
		if err != nil {
			t.Fatal(err)
		}
		lastID = n.ID
		if _, err := eng.VerifyNote("release", n.ID, true, "lead"); err != nil {
			t.Fatalf("VerifyNote #%d failed: %v", i+1, err)
		}
	}

	// Idempotent re-verify of an already verified note at cap=12 must succeed.
	if _, err := eng.VerifyNote("release", lastID, true, "lead"); err != nil {
		t.Fatalf("expected idempotent VerifyNote on 12th note to succeed, got %v", err)
	}

	// 13th must fail A-Lang verify_note_rule.
	n13, err := eng.ProposeNote("release", "13th lesson should be rejected by cap")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := eng.VerifyNote("release", n13.ID, true, "lead"); err == nil {
		t.Fatalf("expected 13th verified note to fail note_limit_reached")
	}
}

func TestRelease_ReworkTestsAndMergedAbortAndPendingAndModuleMismatch(t *testing.T) {
	ws, eng := setupTestWorkspace(t)

	// Add a second dummy module spec to test module mismatch in Focus.
	dummySpec := filepath.Join(ws.RootDir(), "specs", "modules", "ops", "policy.alang")
	if err := os.MkdirAll(filepath.Dir(dummySpec), 0o755); err != nil {
		t.Fatal(err)
	}
	srcData, err := os.ReadFile(filepath.Join(ws.RootDir(), "specs", "core", "lifecycle.alang"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dummySpec, srcData, 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := eng.InitRun("ops", "ops-1"); err != nil {
		t.Fatalf("InitRun ops failed: %v", err)
	}
	if _, err := eng.Focus("release", "ops-1"); err == nil {
		t.Fatalf("expected Focus module mismatch error when querying ops-1 under release")
	}

	// Test rework_tests (tested -> draft) and merged_main -> aborted.
	if _, err := eng.InitRun("release", "rel-edges"); err != nil {
		t.Fatal(err)
	}
	if res, err := eng.Gate("rel-edges", "pass_tests", GateParams{TestsPassed: true}); err != nil || !res.Ok {
		t.Fatalf("pass_tests failed: %+v %v", res, err)
	}
	if res, err := eng.Gate("rel-edges", "rework_tests", GateParams{}); err != nil || !res.Ok || res.Run.State != "draft" {
		t.Fatalf("rework_tests expected draft, got %+v %v", res, err)
	}
	_, _ = eng.Gate("rel-edges", "pass_tests", GateParams{TestsPassed: true})
	_, _ = eng.Gate("rel-edges", "pass_ci", GateParams{CIGreen: true, HeadSHAMatched: true})
	_, _ = eng.Gate("rel-edges", "merge_main", GateParams{})
	if res, err := eng.Gate("rel-edges", "abort", GateParams{}); err != nil || !res.Ok || res.Run.State != "aborted" {
		t.Fatalf("abort from merged_main expected aborted, got %+v %v", res, err)
	}

	// Pending lists proposed signals/notes without leaking unverified notes into Focus.
	sig, err := signal.Mark(ws, "release", "db-prod", "x", "", "schema lock", "agent", false, eng.nowFn())
	if err != nil {
		t.Fatal(err)
	}
	note, err := eng.ProposeNote("release", "Unverified lesson must not leak into Focus")
	if err != nil {
		t.Fatal(err)
	}
	pend, err := eng.Pending("release")
	if err != nil {
		t.Fatalf("Pending failed: %v", err)
	}
	if len(pend.ProposedSignals) != 1 || pend.ProposedSignals[0].ID != sig.ID {
		t.Fatalf("expected ProposedSignals to contain %s, got %+v", sig.ID, pend.ProposedSignals)
	}
	if len(pend.ProposedNotes) != 1 || pend.ProposedNotes[0].ID != note.ID {
		t.Fatalf("expected ProposedNotes to contain %s, got %+v", note.ID, pend.ProposedNotes)
	}
	f, err := eng.Focus("release", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(f.VerifiedNotes) != 0 {
		t.Fatalf("expected 0 VerifiedNotes in Focus before verify, got %+v", f.VerifiedNotes)
	}
}

func TestRelease_SpecDriftReturnsStructuredResult(t *testing.T) {
	ws, eng := setupTestWorkspace(t)
	if _, err := eng.InitRun("release", "rel-drift"); err != nil {
		t.Fatal(err)
	}

	// Mutate policy.alang after InitRun to simulate spec drift.
	policyPath := filepath.Join(ws.RootDir(), "specs", "modules", "release", "policy.alang")
	orig, err := os.ReadFile(policyPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(policyPath, append(orig, []byte("\n; drift comment\n")...), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := eng.Gate("rel-drift", "pass_tests", GateParams{TestsPassed: true})
	if !errors.Is(err, ErrSpecDrift) {
		t.Fatalf("expected ErrSpecDrift, got err=%v res=%+v", err, res)
	}
	if res.Ok || res.Error != "spec_hash_mismatch" {
		t.Fatalf("expected structured spec_hash_mismatch result, got %+v", res)
	}
}

func setupFullWorkspace(t *testing.T) (*sandbox.WorkspaceFS, *Engine) {
	t.Helper()
	dir := t.TempDir()
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	copyTree := func(relRoot string) {
		srcRoot := filepath.Join(repoRoot, filepath.FromSlash(relRoot))
		err := filepath.Walk(srcRoot, func(p string, info os.FileInfo, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			rel, err := filepath.Rel(repoRoot, p)
			if err != nil {
				return err
			}
			dst := filepath.Join(dir, rel)
			if info.IsDir() {
				return os.MkdirAll(dst, 0o755)
			}
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return err
			}
			return os.WriteFile(dst, data, 0o644)
		})
		if err != nil {
			t.Fatalf("copyTree %s: %v", relRoot, err)
		}
	}
	copyTree("specs")
	copyTree(".alang-cas")

	ws, err := sandbox.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ws.Close() })

	st := store.NewFileStore(ws)
	eng := New(ws, st)
	eng.nowFn = func() time.Time { return time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC) }
	return ws, eng
}

func TestZeroTrust_Ed25519Vow_Fencing_RevocationFreshness_And_Replay(t *testing.T) {
	ws, eng := setupFullWorkspace(t)

	run, err := eng.InitRunWithTenant("release", "rel-zt", "acme-prod")
	if err != nil {
		t.Fatal(err)
	}
	if run.Version != 1 || run.TenantID != "acme-prod" {
		t.Fatalf("unexpected initial run: %+v", run)
	}

	// Register human key in trust store.
	privHex, _, err := eng.VowKeygen("human-lead", vow.RoleHuman, "alice")
	if err != nil {
		t.Fatal(err)
	}

	// Advance to merged_main (agent actions).
	if res, err := eng.Gate("rel-zt", "pass_tests", GateParams{TestsPassed: true}); err != nil || !res.Ok {
		t.Fatalf("pass_tests failed: %+v %v", res, err)
	}
	if res, err := eng.Gate("rel-zt", "pass_ci", GateParams{CIGreen: true, HeadSHAMatched: true}); err != nil || !res.Ok {
		t.Fatalf("pass_ci failed: %+v %v", res, err)
	}
	if res, err := eng.Gate("rel-zt", "merge_main", GateParams{}); err != nil || !res.Ok {
		t.Fatalf("merge_main failed: %+v %v", res, err)
	}

	// 1. Unsigned deploy_prod (even with HumanSignoff: true) must be rejected when trust store exists.
	res, err := eng.Gate("rel-zt", "deploy_prod", GateParams{
		HumanSignoff:        true,
		MaintenanceApproved: true,
		TrafficDrained:      true,
		BackupVerified:      true,
		Targets:             []string{"billing-prod"},
	})
	if !errors.Is(err, ErrCapabilityRequired) || res.Ok {
		t.Fatalf("expected ErrCapabilityRequired, got err=%v res=%+v", err, res)
	}

	// 2. Sign valid capability token #1 (fence=1).
	v1, err := eng.VowSign(privHex, "human-lead", vow.RoleHuman, "acme-prod", "rel-zt", "release", "deploy_prod", []string{"billing-prod"}, 300, 0)
	if err != nil {
		t.Fatal(err)
	}
	// Sign token #2 (fence=2) to test fencing regression later.
	v2, err := eng.VowSign(privHex, "human-lead", vow.RoleHuman, "acme-prod", "rel-zt", "release", "deploy_prod", []string{"billing-prod"}, 300, 0)
	if err != nil {
		t.Fatal(err)
	}
	if v2.FencingToken <= v1.FencingToken {
		t.Fatalf("expected strictly increasing fence: v1=%d v2=%d", v1.FencingToken, v2.FencingToken)
	}

	// 3. Stale revocation heartbeat (>500ms) must fail closed.
	if err := vow.UpdateHeartbeat(ws, eng.nowFn().Add(-600*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	res, err = eng.Gate("rel-zt", "deploy_prod", GateParams{
		MaintenanceApproved: true,
		TrafficDrained:      true,
		BackupVerified:      true,
		Targets:             []string{"billing-prod"},
		CapabilityTokens:    []string{v2.Token},
	})
	if !errors.Is(err, vow.ErrRevocationStreamStale) || res.Ok {
		t.Fatalf("expected ErrRevocationStreamStale, got err=%v res=%+v", err, res)
	}

	// Refresh heartbeat within 500ms.
	if err := vow.UpdateHeartbeat(ws, eng.nowFn().Add(-100*time.Millisecond)); err != nil {
		t.Fatal(err)
	}

	// 4. Valid v2 token (fence=2) passes deploy_prod and commits fence=2 + idempotency key.
	res, err = eng.Gate("rel-zt", "deploy_prod", GateParams{
		MaintenanceApproved: true,
		TrafficDrained:      true,
		BackupVerified:      true,
		Targets:             []string{"billing-prod"},
		CapabilityTokens:    []string{v2.Token},
		IdempotencyKey:      "idem-deploy-1",
	})
	if err != nil || !res.Ok || res.Run.State != "prod_deployed" || res.Run.LastCommittedFence != v2.FencingToken {
		t.Fatalf("expected deploy_prod pass with v2 token, got err=%v res=%+v", err, res)
	}

	// 5. IdempotencyKey replay returns Replayed=true without mutating state or failing fencing.
	replayRes, err := eng.Gate("rel-zt", "deploy_prod", GateParams{
		IdempotencyKey: "idem-deploy-1",
	})
	if err != nil || !replayRes.Ok || !replayRes.Replayed || replayRes.Run.State != "prod_deployed" {
		t.Fatalf("expected idempotent replay, got err=%v res=%+v", err, replayRes)
	}

	// 6. Fencing regression: using v1 (fence=1 <= committed 2) on another run? Same run is in prod_deployed,
	// so test v1 on a fresh run with committed fence=2 or test rollback/re-verify:
	// Create run rel-fence, commit fence=2 directly, then present fence=1 token.
	if _, err := eng.InitRunWithTenant("release", "rel-fence", "acme-prod"); err != nil {
		t.Fatal(err)
	}
	_, _ = eng.Gate("rel-fence", "pass_tests", GateParams{TestsPassed: true})
	_, _ = eng.Gate("rel-fence", "pass_ci", GateParams{CIGreen: true, HeadSHAMatched: true})
	_, _ = eng.Gate("rel-fence", "merge_main", GateParams{})
	vf1, err := eng.VowSign(privHex, "human-lead", vow.RoleHuman, "acme-prod", "rel-fence", "release", "deploy_prod", nil, 300, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := vow.CommitFence(ws, FenceScope("acme-prod", "rel-fence"), 2); err != nil {
		t.Fatal(err)
	}
	res, err = eng.Gate("rel-fence", "deploy_prod", GateParams{
		MaintenanceApproved: true,
		TrafficDrained:      true,
		BackupVerified:      true,
		CapabilityTokens:    []string{vf1.Token},
	})
	if !errors.Is(err, vow.ErrFencingRegression) || res.Ok {
		t.Fatalf("expected ErrFencingRegression, got err=%v res=%+v", err, res)
	}

	// 7. Revoked token must be rejected.
	vf3, err := eng.VowSign(privHex, "human-lead", vow.RoleHuman, "acme-prod", "rel-fence", "release", "deploy_prod", nil, 300, 3)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.VowRevoke("", vf3.TokenID, "compromised token", "secops"); err != nil {
		t.Fatal(err)
	}
	res, err = eng.Gate("rel-fence", "deploy_prod", GateParams{
		MaintenanceApproved: true,
		TrafficDrained:      true,
		BackupVerified:      true,
		CapabilityTokens:    []string{vf3.Token},
	})
	if !errors.Is(err, vow.ErrTokenRevoked) || res.Ok {
		t.Fatalf("expected ErrTokenRevoked, got err=%v res=%+v", err, res)
	}
}

func TestIdempotency_DoesNotConsumeReworkBudget(t *testing.T) {
	_, eng := setupFullWorkspace(t)
	if _, err := eng.InitRun("release", "rel-idem-budget"); err != nil {
		t.Fatal(err)
	}
	_, _ = eng.Gate("rel-idem-budget", "pass_tests", GateParams{TestsPassed: true})
	_, _ = eng.Gate("rel-idem-budget", "pass_ci", GateParams{CIGreen: true, HeadSHAMatched: true})

	r1, err := eng.Gate("rel-idem-budget", "rework_pr", GateParams{IdempotencyKey: "rework-1"})
	if err != nil || !r1.Ok || r1.Run.LoopCounts["budget:fix_cycle"] != 1 {
		t.Fatalf("first rework failed: err=%v res=%+v", err, r1)
	}
	r2, err := eng.Gate("rel-idem-budget", "rework_pr", GateParams{IdempotencyKey: "rework-1"})
	if err != nil || !r2.Ok || !r2.Replayed || r2.Run.LoopCounts["budget:fix_cycle"] != 1 {
		t.Fatalf("replayed rework should not increment budget: err=%v res=%+v", err, r2)
	}
}

func TestGraphify_UpstreamRedSignalBlocksDeploy(t *testing.T) {
	ws, eng := setupFullWorkspace(t)
	if _, err := eng.InitRun("release", "rel-graph"); err != nil {
		t.Fatal(err)
	}
	_, _ = eng.Gate("rel-graph", "pass_tests", GateParams{TestsPassed: true})
	_, _ = eng.Gate("rel-graph", "pass_ci", GateParams{CIGreen: true, HeadSHAMatched: true})
	_, _ = eng.Gate("rel-graph", "merge_main", GateParams{})

	graphJSON := `{
  "nodes": [{"id": "app-api"}, {"id": "db-core"}],
  "links": [{"source": "app-api", "target": "db-core", "relation": "EXTRACTED"}]
}`
	if err := ws.WriteFileAtomic("graphify-out/graph.json", []byte(graphJSON)); err != nil {
		t.Fatal(err)
	}
	sig, err := signal.Mark(ws, "release", "db-core", "x", "", "replication lag", "ops", false, eng.nowFn())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := signal.Verify(ws, sig.ID, true, "lead", eng.nowFn()); err != nil {
		t.Fatal(err)
	}

	res, err := eng.Gate("rel-graph", "deploy_prod", GateParams{
		HumanSignoff:        true,
		MaintenanceApproved: true,
		TrafficDrained:      true,
		BackupVerified:      true,
		Targets:             []string{"app-api"},
	})
	if err != nil || res.Ok || res.UpstreamRedSignals == 0 || len(res.BlockingChains) == 0 {
		t.Fatalf("expected upstream red signal block with chain, got err=%v res=%+v", err, res)
	}
	if strings.Join(res.BlockingChains[0], "->") != "app-api->db-core" {
		t.Fatalf("unexpected blocking chain: %v", res.BlockingChains)
	}
}

func TestDimensions_DataETL_SecIncident_InfraChange_EndToEnd(t *testing.T) {
	ws, eng := setupFullWorkspace(t)

	// Verify ListModules and CASStatus.
	mods, err := eng.ListModules()
	if err != nil || len(mods) < 4 {
		t.Fatalf("ListModules expected >=4 modules, got %+v err=%v", mods, err)
	}
	cas, err := eng.CASStatus(".alang-cas")
	if err != nil || !cas.Exists || !cas.IntegrityOK || cas.TreeSize < 5 {
		t.Fatalf("CASStatus unexpected: %+v err=%v", cas, err)
	}

	// 1. data_etl end-to-end
	if _, err := eng.InitRun("data_etl", "etl-1"); err != nil {
		t.Fatal(err)
	}
	if res, err := eng.Gate("etl-1", "extract_source", GateParams{
		ParamsJSON: map[string]any{
			"schema_hash_matched":     true,
			"breaking_drift_detected": false,
			"source_schema_version":   2,
			"target_schema_version":   2,
		},
	}); err != nil || !res.Ok || res.Run.State != "extracted" {
		t.Fatalf("data_etl extract_source failed: %+v %v", res, err)
	}
	// Balance diff > 0 must block validate_reconcile.
	if res, err := eng.Gate("etl-1", "validate_reconcile", GateParams{
		ParamsJSON: map[string]any{
			"row_count_diff":     3,
			"amount_diff_cents":  0,
			"reconcile_verified": true,
		},
	}); err != nil || res.Ok {
		t.Fatalf("expected non-zero row_count_diff to fail reconcile, got %+v %v", res, err)
	}
	if res, err := eng.Gate("etl-1", "validate_reconcile", GateParams{
		ParamsJSON: map[string]any{
			"row_count_diff":     0,
			"amount_diff_cents":  0,
			"reconcile_verified": true,
		},
	}); err != nil || !res.Ok || res.Run.State != "validated" {
		t.Fatalf("data_etl validate_reconcile failed: %+v %v", res, err)
	}
	if res, err := eng.Gate("etl-1", "load_ods", GateParams{}); err != nil || !res.Ok || res.Run.State != "ods_loaded" {
		t.Fatalf("data_etl load_ods failed: %+v %v", res, err)
	}
	if res, err := eng.Gate("etl-1", "publish_dw", GateParams{
		HumanSignoff:     true,
		VerifierAttested: true,
		ParamsJSON: map[string]any{
			"backup_snapshot_ready": true,
		},
	}); err != nil || !res.Ok || res.Run.State != "dw_published" {
		t.Fatalf("data_etl publish_dw failed: %+v %v", res, err)
	}

	// 2. sec_incident end-to-end
	if _, err := eng.InitRun("sec_incident", "inc-1"); err != nil {
		t.Fatal(err)
	}
	if res, err := eng.Gate("inc-1", "triage_incident", GateParams{
		ParamsJSON: map[string]any{
			"severity_level":     4,
			"affected_assets":    2,
			"iocs_verified":      true,
			"blast_scope_mapped": true,
		},
	}); err != nil || !res.Ok || res.Run.State != "triaged" {
		t.Fatalf("sec_incident triage failed: %+v %v", res, err)
	}
	if res, err := eng.Gate("inc-1", "contain_target", GateParams{
		HumanSignoff:     true,
		VerifierAttested: true,
		ParamsJSON: map[string]any{
			"false_positive_checked":          true,
			"critical_service_impact_assessed": true,
		},
	}); err != nil || !res.Ok || res.Run.State != "contained" {
		t.Fatalf("sec_incident contain_target failed: %+v %v", res, err)
	}
	// Invalid evidence hash length must fail forensic_lock_rule.
	if res, err := eng.Gate("inc-1", "lock_forensics", GateParams{
		HumanSignoff:     true,
		VerifierAttested: true,
		ParamsJSON: map[string]any{
			"worm_snapshot_locked": true,
			"evidence_hash_len":    12,
		},
	}); err != nil || res.Ok {
		t.Fatalf("expected invalid evidence_hash_len to fail lock_forensics, got %+v %v", res, err)
	}
	if res, err := eng.Gate("inc-1", "lock_forensics", GateParams{
		HumanSignoff:     true,
		VerifierAttested: true,
		ParamsJSON: map[string]any{
			"worm_snapshot_locked": true,
			"evidence_hash_len":    64,
		},
	}); err != nil || !res.Ok || res.Run.State != "forensics_locked" {
		t.Fatalf("sec_incident lock_forensics failed: %+v %v", res, err)
	}
	if res, err := eng.Gate("inc-1", "recover_service", GateParams{HumanSignoff: true}); err != nil || !res.Ok || res.Run.State != "recovered" {
		t.Fatalf("sec_incident recover_service failed: %+v %v", res, err)
	}

	// 3. infra_change end-to-end
	if _, err := eng.InitRun("infra_change", "inf-1"); err != nil {
		t.Fatal(err)
	}
	if res, err := eng.Gate("inf-1", "check_blast_radius", GateParams{
		ParamsJSON: map[string]any{
			"plan_sha_matched":   true,
			"plan_sha_len":       64,
			"drift_check_passed": true,
			"impacted_nodes":     3,
			"max_allowed_nodes":  10,
		},
	}); err != nil || !res.Ok || res.Run.State != "blast_checked" {
		t.Fatalf("infra_change check_blast_radius failed: %+v %v", res, err)
	}
	if res, err := eng.Gate("inf-1", "apply_canary", GateParams{
		HumanSignoff:     true,
		VerifierAttested: true,
		ParamsJSON: map[string]any{
			"maintenance_window_open":  true,
			"backup_snapshot_verified": true,
		},
	}); err != nil || !res.Ok || res.Run.State != "canary_applied" {
		t.Fatalf("infra_change apply_canary failed: %+v %v", res, err)
	}
	if res, err := eng.Gate("inf-1", "verify_infra", GateParams{VerifierAttested: true}); err != nil || !res.Ok || res.Run.State != "verified" {
		t.Fatalf("infra_change verify_infra failed: %+v %v", res, err)
	}

	// Verify MCPService wiring with real Engine.
	svc := NewMCPService(eng)
	srv := mcpserver.NewServer(svc)
	_ = ws
	resp := srv.HandleJSONRPC(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"phycord_modules","arguments":{}}}`))
	b, _ := json.Marshal(resp)
	if !strings.Contains(string(b), "data_etl") || !strings.Contains(string(b), "infra_change") {
		t.Fatalf("expected MCP phycord_modules to list new modules, got %s", string(b))
	}
}

func TestMultiWorkspaceMCP_AndEmbeddedSpecsFallback(t *testing.T) {
	// Create two completely empty target workspaces (no specs/ files) to verify global MCP cross-project support and embedded spec fallback.
	defaultDir := t.TempDir()
	dirA := t.TempDir()
	dirB := t.TempDir()

	defaultWS, err := sandbox.Open(defaultDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = defaultWS.Close() })
	defaultEng := New(defaultWS, store.NewFileStore(defaultWS))

	// 1. Verify standard HTTP locked mode (NewMCPService) strictly rejects dynamic workspace overrides.
	pinnedSvc := NewMCPService(defaultEng)
	if _, err := pinnedSvc.ListModules(context.Background(), mcpserver.ModulesRequest{Workspace: dirA}); !errors.Is(err, ErrWorkspaceOverrideDisabled) {
		t.Fatalf("expected ErrWorkspaceOverrideDisabled on pinned service, got %v", err)
	}

	// 2. Verify multi-workspace stdio MCP mode (NewMultiWorkspaceMCPService) works out of the box in an empty project without specs/.
	multiSvc := NewMultiWorkspaceMCPService(defaultEng)
	modsRaw, err := multiSvc.ListModules(context.Background(), mcpserver.ModulesRequest{Workspace: dirA})
	if err != nil {
		t.Fatalf("ListModules on empty dirA failed: %v", err)
	}
	mods, ok := modsRaw.([]ModuleInfo)
	if !ok || len(mods) < 4 {
		t.Fatalf("expected >=4 embedded modules on empty dirA, got %+v", modsRaw)
	}

	if _, err := multiSvc.InitRun(context.Background(), mcpserver.InitRunRequest{
		Workspace: dirA,
		Module:    "release",
		RunID:     "ws-a-run",
	}); err != nil {
		t.Fatalf("InitRun on dirA failed: %v", err)
	}
	focusRaw, err := multiSvc.Focus(context.Background(), mcpserver.FocusRequest{
		Workspace: dirA,
		Module:    "release",
		RunID:     "ws-a-run",
	})
	if err != nil {
		t.Fatalf("Focus on dirA failed: %v", err)
	}
	focusRes := focusRaw.(FocusResult)
	if !strings.Contains(focusRes.StageGuidance, "draft") {
		t.Fatalf("expected embedded draft RUNBOOK guidance, got %q", focusRes.StageGuidance)
	}
	gateRaw, err := multiSvc.Gate(context.Background(), mcpserver.GateRequest{
		Workspace: dirA,
		RunID:     "ws-a-run",
		Action:    "pass_tests",
		Params:    map[string]any{"tests_passed": true, "failed_tests": 0},
	})
	if err != nil {
		t.Fatalf("Gate on dirA failed: %v", err)
	}
	if !gateRaw.(GateResult).Ok || gateRaw.(GateResult).Run.State != "tested" {
		t.Fatalf("unexpected GateResult on dirA: %+v", gateRaw)
	}

	// 3. Verify dirB and dirA state are completely isolated, and dirB can also initialize independently using embedded specs.
	if _, err := multiSvc.Focus(context.Background(), mcpserver.FocusRequest{
		Workspace: dirB,
		Module:    "release",
		RunID:     "ws-a-run",
	}); err == nil {
		t.Fatalf("expected dirB not to see dirA run ws-a-run")
	}
	if _, err := multiSvc.InitRun(context.Background(), mcpserver.InitRunRequest{
		Workspace: dirB,
		Module:    "infra_change",
		RunID:     "ws-b-run",
	}); err != nil {
		t.Fatalf("InitRun on dirB failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dirA, ".phycord", "runs", "ws-a-run.json")); err != nil {
		t.Fatalf("expected dirA run file to exist: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dirB, ".phycord", "runs", "ws-b-run.json")); err != nil {
		t.Fatalf("expected dirB run file to exist: %v", err)
	}
}
