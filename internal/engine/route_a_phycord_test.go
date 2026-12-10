package engine

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Lin830326/phycord/internal/mcpserver"
	"github.com/Lin830326/phycord/internal/store"
	"github.com/Lin830326/phycord/internal/vow"
)

func TestRouteA_PhycordSemverStepsTodosAndCompactFocus(t *testing.T) {
	_, eng := setupTestWorkspace(t)

	// 1. Semver run-id with dots must be allowed, while traversal/leading-dot remains blocked.
	run, err := eng.InitRun("release", "v1.1.0")
	if err != nil {
		t.Fatalf("InitRun v1.1.0 failed: %v", err)
	}
	if run.RunID != "v1.1.0" {
		t.Fatalf("unexpected run id: %s", run.RunID)
	}
	for _, bad := range []string{"../escape", ".hidden", "v1..0", "v1."} {
		if err := store.ValidateID(bad); err == nil {
			t.Fatalf("expected ValidateID(%q) to fail", bad)
		}
	}

	// 2. Advance to merged_main, record sub-steps + oral policy todo + unverified proposed note.
	if res, err := eng.Gate("v1.1.0", "pass_tests", GateParams{Module: "release", TestsPassed: true}); err != nil || !res.Ok {
		t.Fatalf("pass_tests failed: %+v %v", res, err)
	}
	if res, err := eng.Gate("v1.1.0", "pass_ci", GateParams{Module: "release", CIGreen: true, HeadSHAMatched: true}); err != nil || !res.Ok {
		t.Fatalf("pass_ci failed: %+v %v", res, err)
	}
	if res, err := eng.Gate("v1.1.0", "merge_main", GateParams{Module: "release"}); err != nil || !res.Ok {
		t.Fatalf("merge_main failed: %+v %v", res, err)
	}

	if _, err := eng.RecordStageStep("v1.1.0", "drain"); err != nil {
		t.Fatalf("RecordStageStep drain failed: %v", err)
	}
	if _, err := eng.RecordStageStep("v1.1.0", "backup"); err != nil {
		t.Fatalf("RecordStageStep backup failed: %v", err)
	}
	if _, err := eng.AddRunTodo("v1.1.0", "BEFORE deploy_prod: run security_scan"); err != nil {
		t.Fatalf("AddRunTodo failed: %v", err)
	}
	if _, err := eng.ProposeNoteWithMeta("release", "BEFORE deploy_prod: run pool_drain", "merged_main", "deploy_prod"); err != nil {
		t.Fatalf("ProposeNoteWithMeta failed: %v", err)
	}

	// 3. Default Focus must omit run.history, surface checklist & completed steps, and show [UNVERIFIED] proposed notes.
	fCompact, err := eng.Focus("release", "v1.1.0")
	if err != nil {
		t.Fatalf("Focus failed: %v", err)
	}
	if fCompact.Run == nil || len(fCompact.Run.History) != 0 {
		t.Fatalf("default Focus should omit run.history to save tokens, got %d items", len(fCompact.Run.History))
	}
	if len(fCompact.CompletedStageSteps) != 2 {
		t.Fatalf("expected 2 completed stage steps, got %v", fCompact.CompletedStageSteps)
	}
	joinedChecklist := strings.Join(fCompact.ActionableChecklist, "\n")
	if !strings.Contains(joinedChecklist, "[RUN_TODO] BEFORE deploy_prod: run security_scan") {
		t.Fatalf("expected run todo in actionable_checklist, got %v", fCompact.ActionableChecklist)
	}
	if !strings.Contains(joinedChecklist, "[UNVERIFIED] BEFORE deploy_prod: run pool_drain") {
		t.Fatalf("expected proposed note surfaced with [UNVERIFIED] tag, got %v", fCompact.ActionableChecklist)
	}

	// Verbose focus includes history
	fVerbose, err := eng.FocusWithOptions("release", "v1.1.0", true)
	if err != nil || fVerbose.Run == nil || len(fVerbose.Run.History) != 3 {
		t.Fatalf("verbose Focus should include 3 history items, got %+v %v", fVerbose.Run, err)
	}
}

func TestRouteA_PhycordGateTrustErrorOrderTokenFileAndMCPValidation(t *testing.T) {
	ws, eng := setupTestWorkspace(t)
	if _, err := eng.InitRun("release", "v1.2.0"); err != nil {
		t.Fatal(err)
	}
	_, _ = eng.Gate("v1.2.0", "pass_tests", GateParams{TestsPassed: true})
	_, _ = eng.Gate("v1.2.0", "pass_ci", GateParams{CIGreen: true, HeadSHAMatched: true})
	_, _ = eng.Gate("v1.2.0", "merge_main", GateParams{})

	// 1. Module mismatch check
	if res, err := eng.Gate("v1.2.0", "deploy_prod", GateParams{Module: "data_etl"}); err == nil || res.Error != "module_mismatch" {
		t.Fatalf("expected module_mismatch, got %+v %v", res, err)
	}

	// 2. Without trust store + RequireSignedVow=true -> trust_store_required (default CLI/MCP protection)
	resTrust, err := eng.Gate("v1.2.0", "deploy_prod", GateParams{
		HumanSignoff:        true,
		MaintenanceApproved: true,
		TrafficDrained:      true,
		BackupVerified:      true,
		RequireSignedVow:    true,
	})
	if err == nil || resTrust.Ok || resTrust.Error != "trust_store_required" {
		t.Fatalf("expected trust_store_required without trust store, got %+v %v", resTrust, err)
	}
	// Verify JSON puts error & rule_errors BEFORE run
	rawJSON, _ := json.Marshal(resTrust)
	sJSON := string(rawJSON)
	if strings.Index(sJSON, `"error"`) > strings.Index(sJSON, `"run"`) {
		t.Fatalf("expected error before run in GateResult JSON: %s", sJSON)
	}

	// 3. MCPService rejects misspelled param sha_match with helpful suggestion
	svc := NewMCPService(eng)
	_, mcpErr := svc.Gate(context.Background(), mcpserver.GateRequest{
		RunID:  "v1.2.0",
		Action: "pass_ci",
		Params: map[string]any{"ci_green": true, "sha_match": true},
	})
	if mcpErr == nil || !strings.Contains(mcpErr.Error(), "head_sha_matched") {
		t.Fatalf("expected MCP unknown param hint for head_sha_matched, got %v", mcpErr)
	}

	// 4. Token file path auto-loading on deploy_prod
	privHex, _, err := eng.VowKeygen("ops-human", vow.RoleHuman, "lead")
	if err != nil {
		t.Fatal(err)
	}
	signed, err := eng.VowSign(privHex, "ops-human", vow.RoleHuman, "", "v1.2.0", "release", "deploy_prod", nil, 300, 0)
	if err != nil {
		t.Fatal(err)
	}
	tokFile := filepath.Join(ws.RootDir(), "deploy.token")
	if err := os.WriteFile(tokFile, []byte(signed.Token+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	resOk, err := eng.Gate("v1.2.0", "deploy_prod", GateParams{
		Module:              "release",
		MaintenanceApproved: true,
		TrafficDrained:      true,
		BackupVerified:      true,
		CapabilityTokens:    []string{tokFile},
		RequireSignedVow:    true,
	})
	if err != nil || !resOk.Ok || resOk.Run.State != "prod_deployed" {
		t.Fatalf("expected deploy_prod via token file path to succeed, got %+v %v", resOk, err)
	}
}
