package engine

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Lin830326/phycord/internal/mcpserver"
	"github.com/Lin830326/phycord/internal/signal"
	"github.com/Lin830326/phycord/internal/vow"
)

func TestP1_AdaptersRejectOutOfRangeInsteadOfClamping(t *testing.T) {
	_, eng := setupFullWorkspace(t)
	svc := NewMCPService(eng)
	ctx := context.Background()

	// 1. data_etl: negative row_count_diff / amount_diff_cents must NOT clamp to 0 and pass
	if _, err := eng.InitRun("data_etl", "p1-etl"); err != nil {
		t.Fatal(err)
	}
	if res, err := eng.Gate("p1-etl", "extract_source", GateParams{
		ParamsJSON: map[string]any{
			"schema_hash_matched":     true,
			"breaking_drift_detected": false,
			"source_schema_version":   1,
			"target_schema_version":   1,
		},
	}); err != nil || !res.Ok {
		t.Fatalf("extract_source failed: %+v %v", res, err)
	}
	resNegETL, err := eng.Gate("p1-etl", "validate_reconcile", GateParams{
		ParamsJSON: map[string]any{
			"row_count_diff":     -5,
			"amount_diff_cents":  -100,
			"reconcile_verified": true,
		},
	})
	if err != nil || resNegETL.Ok || !strings.Contains(strings.Join(resNegETL.RuleErrors, ","), "out_of_range") {
		t.Fatalf("expected negative ETL diffs rejected with out_of_range, got res=%+v err=%v", resNegETL, err)
	}

	// 2. release: negative failed_tests must NOT clamp to 0 and pass
	if _, err := eng.InitRun("release", "p1-rel"); err != nil {
		t.Fatal(err)
	}
	resNegRel, err := eng.Gate("p1-rel", "pass_tests", GateParams{
		TestsPassed: true,
		FailedTests: -3,
	})
	if err != nil || resNegRel.Ok || !strings.Contains(strings.Join(resNegRel.RuleErrors, ","), "failed_tests:out_of_range") {
		t.Fatalf("expected negative failed_tests rejected, got res=%+v err=%v", resNegRel, err)
	}

	// 3. infra_change via MCP (P-7 + P-1): negative impacted_nodes and overflow pair must NOT clamp
	if _, err := eng.InitRun("infra_change", "p1-inf"); err != nil {
		t.Fatal(err)
	}
	noVow := false
	resNegInf, err := svc.Gate(ctx, mcpserver.GateRequest{
		RunID:            "p1-inf",
		Action:           "check_blast_radius",
		RequireSignedVow: &noVow,
		Params: map[string]any{
			"plan_sha_matched":   true,
			"plan_sha_len":       64,
			"drift_check_passed": true,
			"impacted_nodes":     -10,
			"max_allowed_nodes":  5,
		},
	})
	if err != nil || resNegInf.(GateResult).Ok || !strings.Contains(strings.Join(resNegInf.(GateResult).RuleErrors, ","), "impacted_nodes:out_of_range") {
		t.Fatalf("expected negative impacted_nodes rejected with out_of_range, got %+v err=%v", resNegInf, err)
	}
	resOverInf, err := svc.Gate(ctx, mcpserver.GateRequest{
		RunID:            "p1-inf",
		Action:           "check_blast_radius",
		RequireSignedVow: &noVow,
		Params: map[string]any{
			"plan_sha_matched":   true,
			"plan_sha_len":       64,
			"drift_check_passed": true,
			"impacted_nodes":     20000,
			"max_allowed_nodes":  15000,
		},
	})
	if err != nil || resOverInf.(GateResult).Ok || !strings.Contains(strings.Join(resOverInf.(GateResult).RuleErrors, ","), "out_of_range") {
		t.Fatalf("expected overflow impacted_nodes/max_allowed_nodes rejected with out_of_range, got %+v err=%v", resOverInf, err)
	}

	// 4. generic fallback: attempt=20, max_attempts=15 must NOT clamp to 10<=10
	ws, eng2 := setupFullWorkspace(t)
	if lcBytes, rErr := ws.ReadFile("specs/core/lifecycle.alang"); rErr == nil {
		_ = ws.WriteFileAtomic("specs/modules/custom_sop/policy.alang", lcBytes)
	} else {
		t.Fatal(rErr)
	}
	if _, err := eng2.InitRun("custom_sop", "p1-sop"); err != nil {
		t.Fatal(err)
	}
	if startRes, err := eng2.Gate("p1-sop", "start", GateParams{}); err != nil || !startRes.Ok {
		t.Fatalf("start failed: %+v %v", startRes, err)
	}
	resOverSOP, err := eng2.Gate("p1-sop", "verify_step", GateParams{
		ArtifactsValid: true,
		Attempt:        20,
		MaxAttempts:    15,
	})
	if err != nil || resOverSOP.Ok || !strings.Contains(strings.Join(resOverSOP.RuleErrors, ","), "out_of_range") {
		t.Fatalf("expected overflow attempt/max_attempts rejected with out_of_range, got %+v err=%v", resOverSOP, err)
	}
}

func TestP2_VerifyActionCapabilityRejectsEmptyWildcardClaims(t *testing.T) {
	ws, eng := setupFullWorkspace(t)
	privHex, _, err := eng.VowKeygen("human-p2", vow.RoleHuman, "lead")
	if err != nil {
		t.Fatal(err)
	}
	sig, err := signal.Mark(ws, "release", "billing", "x", "", "prod incident", "ops", false, eng.nowFn())
	if err != nil {
		t.Fatal(err)
	}
	specHash, err := eng.computeSpecHash("release")
	if err != nil {
		t.Fatal(err)
	}
	now := eng.nowFn()
	exp := now.Add(5 * time.Minute)

	// 1. Token missing RunID must be rejected for VerifySignal
	noRunTok, _, err := vow.SignCapability(privHex, vow.CapabilityToken{
		KeyID:        "human-p2",
		Role:         vow.RoleHuman,
		Module:       "release",
		SpecSHA256:   specHash,
		Action:       "verify",
		FencingToken: 1,
		IssuedAtNs:   now.UnixNano(),
		ExpiresAtNs:  exp.UnixNano(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := eng.VerifySignal(sig.ID, true, "lead", []string{noRunTok}, true); !errors.Is(err, vow.ErrScopeMismatch) {
		t.Fatalf("expected token missing run_id rejected with ErrScopeMismatch, got %v", err)
	}

	// 2. Token missing SpecSHA256 must be rejected
	noSpecTok, _, err := vow.SignCapability(privHex, vow.CapabilityToken{
		KeyID:        "human-p2",
		Role:         vow.RoleHuman,
		RunID:        sig.ID,
		Module:       "release",
		Action:       "verify",
		FencingToken: 2,
		IssuedAtNs:   now.UnixNano(),
		ExpiresAtNs:  exp.UnixNano(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := eng.VerifySignal(sig.ID, true, "lead", []string{noSpecTok}, true); !errors.Is(err, vow.ErrScopeMismatch) {
		t.Fatalf("expected token missing spec_sha256 rejected with ErrScopeMismatch, got %v", err)
	}

	// 3. Token with foreign TenantID must be rejected
	foreignTenantTok, _, err := vow.SignCapability(privHex, vow.CapabilityToken{
		KeyID:        "human-p2",
		Role:         vow.RoleHuman,
		TenantID:     "other-tenant",
		RunID:        sig.ID,
		Module:       "release",
		SpecSHA256:   specHash,
		Action:       "verify",
		FencingToken: 3,
		IssuedAtNs:   now.UnixNano(),
		ExpiresAtNs:  exp.UnixNano(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := eng.VerifySignal(sig.ID, true, "lead", []string{foreignTenantTok}, true); !errors.Is(err, vow.ErrScopeMismatch) {
		t.Fatalf("expected token with unexpected tenant_id rejected, got %v", err)
	}

	// 4. Properly scoped token succeeds
	goodTok, err := eng.VowSign(privHex, "human-p2", vow.RoleHuman, "", sig.ID, "release", "verify", nil, 300, 0)
	if err != nil {
		t.Fatal(err)
	}
	if vSig, err := eng.VerifySignal(sig.ID, true, "lead", []string{goodTok.Token}, true); err != nil || vSig.Status != signal.StatusVerified {
		t.Fatalf("expected properly scoped VerifySignal to succeed, got %+v err=%v", vSig, err)
	}
}

func TestP4_P5_TokenPathConfinement_MergePrecedence_And_ALBCIntegrity(t *testing.T) {
	ws, eng := setupFullWorkspace(t)

	// P-4a: Outside-workspace token file must NOT be read by resolveCapabilityTokenString
	privHex, _, err := eng.VowKeygen("human-p4", vow.RoleHuman, "lead")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := eng.InitRun("release", "p4-run"); err != nil {
		t.Fatal(err)
	}
	_, _ = eng.Gate("p4-run", "pass_tests", GateParams{TestsPassed: true})
	_, _ = eng.Gate("p4-run", "pass_ci", GateParams{CIGreen: true, HeadSHAMatched: true})
	_, _ = eng.Gate("p4-run", "merge_main", GateParams{})

	signed, err := eng.VowSign(privHex, "human-p4", vow.RoleHuman, "", "p4-run", "release", "deploy_prod", nil, 300, 0)
	if err != nil {
		t.Fatal(err)
	}
	outsideDir := t.TempDir()
	outsideTokFile := filepath.Join(outsideDir, "outside.token")
	if err := os.WriteFile(outsideTokFile, []byte(signed.Token), 0o600); err != nil {
		t.Fatal(err)
	}
	resOutside, err := eng.Gate("p4-run", "deploy_prod", GateParams{
		MaintenanceApproved: true,
		TrafficDrained:      true,
		BackupVerified:      true,
		CapabilityTokens:    []string{outsideTokFile},
		RequireSignedVow:    true,
	})
	if err == nil || resOutside.Ok || resOutside.Error != "invalid_capability_token" {
		t.Fatalf("expected outside-workspace token path rejected, got res=%+v err=%v", resOutside, err)
	}

	// P-4b: Typed GateParams.FailedTests must NOT be masked by stale ParamsJSON["failed_tests"] = 0
	if _, err := eng.InitRun("release", "p4-merge"); err != nil {
		t.Fatal(err)
	}
	resMerge, err := eng.Gate("p4-merge", "pass_tests", GateParams{
		TestsPassed: true,
		FailedTests: 2,
		ParamsJSON:  map[string]any{"failed_tests": 0},
	})
	if err != nil || resMerge.Ok {
		t.Fatalf("expected explicit GateParams.FailedTests=2 to override ParamsJSON, got %+v err=%v", resMerge, err)
	}

	// P-5: CASStatus must detect 1-byte tampering inside .alang-cas/objects/*.albc
	casOK, err := eng.CASStatus(".alang-cas")
	if err != nil || !casOK.Exists || !casOK.IntegrityOK || len(casOK.Entries) == 0 {
		t.Fatalf("expected clean .alang-cas IntegrityOK=true, got %+v err=%v", casOK, err)
	}
	targetRel := filepath.ToSlash(filepath.Join(".alang-cas", "objects", casOK.Entries[0].ObjectHash+".albc"))
	rawALBC, err := ws.ReadFile(targetRel)
	if err != nil || len(rawALBC) < 45 {
		t.Fatalf("read albc failed: %v len=%d", err, len(rawALBC))
	}
	rawALBC[len(rawALBC)-1] ^= 0xFF
	if err := ws.WriteFileAtomic(targetRel, rawALBC); err != nil {
		t.Fatal(err)
	}
	casTampered, err := eng.CASStatus(".alang-cas")
	if err != nil {
		t.Fatal(err)
	}
	if casTampered.IntegrityOK {
		t.Fatalf("expected 1-byte ALBC flip to mark CASStatus IntegrityOK=false")
	}
}
