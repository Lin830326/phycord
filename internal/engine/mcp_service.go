package engine

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Lin830326/phycord/internal/epistemic"
	"github.com/Lin830326/phycord/internal/mcpserver"
	"github.com/Lin830326/phycord/internal/module"
	"github.com/Lin830326/phycord/internal/sandbox"
	"github.com/Lin830326/phycord/internal/signal"
	"github.com/Lin830326/phycord/internal/store"
	"github.com/Lin830326/phycord/internal/vow"
)

// ErrWorkspaceOverrideDisabled indicates this endpoint (e.g. HTTP Gate Server) is locked to its startup workspace and forbids dynamic workspace switching.
var ErrWorkspaceOverrideDisabled = errors.New("engine: dynamic workspace override is disabled on this endpoint")

// MCPService adapts *Engine to mcpserver.Service for stdio MCP and HTTP Gate servers.
type MCPService struct {
	eng                   *Engine
	allowDynamicWorkspace bool
}

// NewMCPService returns an mcpserver.Service pinned strictly to eng's workspace (safe for HTTP serve).
func NewMCPService(eng *Engine) *MCPService {
	return &MCPService{
		eng:                   eng,
		allowDynamicWorkspace: false,
	}
}

// NewMultiWorkspaceMCPService returns an mcpserver.Service for local stdio MCP servers that
// allows each tool call to target a specific project workspace inside its own os.Root sandbox.
func NewMultiWorkspaceMCPService(eng *Engine) *MCPService {
	return &MCPService{
		eng:                   eng,
		allowDynamicWorkspace: true,
	}
}

func (s *MCPService) withEngine(workspace string, fn func(eng *Engine) (any, error)) (any, error) {
	wsDir := strings.TrimSpace(workspace)
	if wsDir == "" {
		return fn(s.eng)
	}
	if !s.allowDynamicWorkspace {
		return nil, ErrWorkspaceOverrideDisabled
	}
	ws, err := sandbox.Open(wsDir)
	if err != nil {
		return nil, err
	}
	defer ws.Close()
	tmpEng := New(ws, store.NewFileStore(ws))
	if s.eng != nil && s.eng.nowFn != nil {
		tmpEng.nowFn = s.eng.nowFn
	}
	return fn(tmpEng)
}

func (s *MCPService) ListModules(ctx context.Context, req mcpserver.ModulesRequest) (any, error) {
	return s.withEngine(req.Workspace, func(eng *Engine) (any, error) {
		return eng.ListModules()
	})
}

func (s *MCPService) InitRun(ctx context.Context, req mcpserver.InitRunRequest) (any, error) {
	if strings.TrimSpace(req.Module) == "" {
		return nil, fmt.Errorf("module is required")
	}
	return s.withEngine(req.Workspace, func(eng *Engine) (any, error) {
		return eng.InitRunWithTenant(req.Module, req.RunID, req.TenantID)
	})
}

func (s *MCPService) Focus(ctx context.Context, req mcpserver.FocusRequest) (any, error) {
	if strings.TrimSpace(req.Module) == "" {
		return nil, fmt.Errorf("module is required")
	}
	return s.withEngine(req.Workspace, func(eng *Engine) (any, error) {
		return eng.FocusWithOptions(req.Module, req.RunID, req.Verbose)
	})
}

func (s *MCPService) Sense(ctx context.Context, req mcpserver.SenseRequest) (any, error) {
	if strings.TrimSpace(req.Module) == "" {
		return nil, fmt.Errorf("module is required")
	}
	hops := req.MaxHops
	if hops <= 0 {
		hops = epistemic.DefaultMaxHops
	}
	return s.withEngine(req.Workspace, func(eng *Engine) (any, error) {
		return signal.SenseWithTopology(eng.ws, req.Module, eng.nowFn(), hops)
	})
}

func (s *MCPService) Pending(ctx context.Context, req mcpserver.PendingRequest) (any, error) {
	if strings.TrimSpace(req.Module) == "" {
		return nil, fmt.Errorf("module is required")
	}
	return s.withEngine(req.Workspace, func(eng *Engine) (any, error) {
		return eng.Pending(req.Module)
	})
}

var knownMCPGateParams = map[string]bool{
	"tests_passed": true, "failed_tests": true, "ci_green": true, "head_sha_matched": true,
	"human_signoff": true, "maintenance_approved": true, "traffic_drained": true,
	"backup_verified": true, "snapshot_available": true, "deploy_failed_or_aborted": true,
	"artifacts_valid": true, "attempt": true, "max_attempts": true,
	"requires_human_signoff": true, "verifier_attested": true,
	// data_etl
	"schema_hash_matched": true, "breaking_drift_detected": true,
	"source_schema_version": true, "target_schema_version": true,
	"row_count_diff": true, "amount_diff_cents": true, "reconcile_verified": true,
	"backup_snapshot_ready": true,
	// sec_incident (aligned with internal/engine/adapters.go)
	"evidence_hash": true, "evidence_hash_len": true, "severity_level": true,
	"affected_assets": true, "iocs_verified": true, "blast_scope_mapped": true,
	"false_positive_checked": true, "critical_service_impact_assessed": true,
	"worm_snapshot_locked": true,
	// infra_change (aligned with internal/engine/adapters.go)
	"plan_sha": true, "plan_sha_len": true, "plan_sha_matched": true,
	"drift_check_passed": true, "impacted_nodes": true, "max_allowed_nodes": true,
	"maintenance_window_open": true, "backup_snapshot_verified": true,
}

var mcpGateParamHints = map[string]string{
	"sha_match":           "head_sha_matched",
	"sha_matched":         "head_sha_matched",
	"head_sha":            "head_sha_matched",
	"drained":             "traffic_drained",
	"backup":              "backup_verified",
	"maint":               "maintenance_approved",
	"signoff":             "human_signoff",
	"tests_ok":            "tests_passed",
	"severity":            "severity_level",
	"worm_locked":         "worm_snapshot_locked",
	"blast_radius_scoped": "blast_scope_mapped",
	"plan_sha_valid":      "plan_sha_matched",
	"drift_detected":      "drift_check_passed",
	"rollback_plan_ready": "backup_snapshot_verified",
}

func (s *MCPService) Gate(ctx context.Context, req mcpserver.GateRequest) (any, error) {
	if strings.TrimSpace(req.RunID) == "" || strings.TrimSpace(req.Action) == "" {
		return nil, fmt.Errorf("run_id and action are required")
	}
	for k := range req.Params {
		if !knownMCPGateParams[k] {
			if hint, ok := mcpGateParamHints[k]; ok {
				return nil, fmt.Errorf("unknown gate param %q (did you mean %q?)", k, hint)
			}
			return nil, fmt.Errorf("unknown gate param %q (check phycord_gate schema for exact parameter names)", k)
		}
	}
	requireVow := true
	if req.RequireSignedVow != nil {
		requireVow = *req.RequireSignedVow
	}
	p := GateParams{
		Module:                strings.TrimSpace(req.Module),
		TestsPassed:           module.BoolParam(req.Params, "tests_passed"),
		FailedTests:           module.Int64Param(req.Params, "failed_tests", 0),
		CIGreen:               module.BoolParam(req.Params, "ci_green"),
		HeadSHAMatched:        module.BoolParam(req.Params, "head_sha_matched"),
		HumanSignoff:          module.BoolParam(req.Params, "human_signoff"),
		MaintenanceApproved:   module.BoolParam(req.Params, "maintenance_approved"),
		TrafficDrained:        module.BoolParam(req.Params, "traffic_drained"),
		BackupVerified:        module.BoolParam(req.Params, "backup_verified"),
		SnapshotAvailable:     module.BoolParam(req.Params, "snapshot_available"),
		DeployFailedOrAborted: module.BoolParam(req.Params, "deploy_failed_or_aborted"),
		ArtifactsValid:        module.BoolParam(req.Params, "artifacts_valid"),
		Attempt:               module.Int64Param(req.Params, "attempt", 0),
		MaxAttempts:           module.Int64Param(req.Params, "max_attempts", 0),
		RequiresHumanSignoff:  module.BoolParam(req.Params, "requires_human_signoff"),
		VerifierAttested:      module.BoolParam(req.Params, "verifier_attested"),
		CapabilityTokens:      req.CapabilityTokens,
		RequireSignedVow:      requireVow,
		IdempotencyKey:        req.IdempotencyKey,
		Targets:               req.Targets,
		TenantID:              req.TenantID,
		ParamsJSON:            req.Params,
	}
	return s.withEngine(req.Workspace, func(eng *Engine) (any, error) {
		return eng.Gate(req.RunID, req.Action, p)
	})
}

func (s *MCPService) Mark(ctx context.Context, req mcpserver.MarkRequest) (any, error) {
	if strings.TrimSpace(req.RunID) != "" && strings.TrimSpace(req.Step) != "" && strings.TrimSpace(req.Target) == "" {
		return s.withEngine(req.Workspace, func(eng *Engine) (any, error) {
			return eng.RecordStageStep(req.RunID, req.Step)
		})
	}
	if strings.TrimSpace(req.Module) == "" || strings.TrimSpace(req.Target) == "" || strings.TrimSpace(req.Symbol) == "" {
		return nil, fmt.Errorf("module, target, and symbol are required (or run_id + step for stage sub-step tracking)")
	}
	actor := strings.TrimSpace(req.Actor)
	if actor == "" {
		actor = "agent"
	}
	return s.withEngine(req.Workspace, func(eng *Engine) (any, error) {
		tier := epistemic.EpistemicTier(strings.ToLower(strings.TrimSpace(req.EpistemicTier)))
		isPrivilegedMark := req.HumanVerified || tier == epistemic.TierVerified || tier == epistemic.TierAxiom
		if isPrivilegedMark || req.RequireSignedVow {
			hasTrust, err := vow.HasTrustStore(eng.ws)
			if err != nil {
				return nil, err
			}
			if hasTrust || req.RequireSignedVow {
				if err := eng.verifyActionCapability(
					"mark_verified",
					req.Module,
					strings.TrimSpace(req.Target),
					[]vow.PrincipalRole{vow.RoleHuman, vow.RoleVerifier},
					req.CapabilityTokens,
					true,
				); err != nil {
					return nil, err
				}
			}
		}
		if strings.TrimSpace(req.RunID) != "" && strings.TrimSpace(req.Step) != "" {
			if _, err := eng.RecordStageStep(req.RunID, req.Step); err != nil {
				return nil, err
			}
		}
		return signal.MarkWithOptions(
			eng.ws,
			signal.MarkOptions{
				Module:        req.Module,
				FromTarget:    req.FromTarget,
				Target:        req.Target,
				Channel:       req.Channel,
				Symbol:        req.Symbol,
				Until:         req.Until,
				Note:          req.Note,
				Actor:         actor,
				HumanVerified: req.HumanVerified,
				EvidenceHash:  req.EvidenceHash,
				EpistemicTier: tier,
			},
			eng.nowFn(),
		)
	})
}

func (s *MCPService) ProposeNote(ctx context.Context, req mcpserver.NoteRequest) (any, error) {
	if strings.TrimSpace(req.Content) == "" {
		return nil, fmt.Errorf("content is required")
	}
	if req.RunTodo {
		if strings.TrimSpace(req.RunID) == "" {
			return nil, fmt.Errorf("run_id is required when run_todo=true")
		}
		return s.withEngine(req.Workspace, func(eng *Engine) (any, error) {
			return eng.AddRunTodo(req.RunID, req.Content)
		})
	}
	if strings.TrimSpace(req.Module) == "" {
		return nil, fmt.Errorf("module and content are required")
	}
	return s.withEngine(req.Workspace, func(eng *Engine) (any, error) {
		return eng.ProposeNoteWithMeta(req.Module, req.Content, req.Stage, req.Action)
	})
}

func (s *MCPService) Verify(ctx context.Context, req mcpserver.VerifyRequest) (any, error) {
	if strings.TrimSpace(req.ID) == "" {
		return nil, fmt.Errorf("id is required")
	}
	approve := true
	if req.Approve != nil {
		approve = *req.Approve
	}
	actor := strings.TrimSpace(req.Actor)
	if actor == "" {
		actor = "human"
	}
	return s.withEngine(req.Workspace, func(eng *Engine) (any, error) {
		switch strings.TrimSpace(req.Kind) {
		case "", "signal":
			return eng.VerifySignal(req.ID, approve, actor, req.CapabilityTokens, req.RequireSignedVow)
		case "note":
			if strings.TrimSpace(req.Module) == "" {
				return nil, fmt.Errorf("module is required when kind=note")
			}
			return eng.VerifyNoteWithVow(req.Module, req.ID, approve, actor, req.CapabilityTokens, req.RequireSignedVow)
		default:
			return nil, fmt.Errorf("unknown kind %q (expected signal or note)", req.Kind)
		}
	})
}

func (s *MCPService) Resolve(ctx context.Context, req mcpserver.ResolveRequest) (any, error) {
	if strings.TrimSpace(req.ID) == "" || strings.TrimSpace(req.Reason) == "" {
		return nil, fmt.Errorf("id and reason are required")
	}
	actor := strings.TrimSpace(req.Actor)
	if actor == "" {
		actor = "human"
	}
	return s.withEngine(req.Workspace, func(eng *Engine) (any, error) {
		return eng.ResolveSignal(req.ID, req.Reason, actor, req.HumanVerified, req.CapabilityTokens, req.RequireSignedVow)
	})
}

func (s *MCPService) VowKeygen(ctx context.Context, req mcpserver.VowKeygenRequest) (any, error) {
	return s.withEngine(req.Workspace, func(eng *Engine) (any, error) {
		privHex, key, err := eng.VowKeygen(req.KeyID, vow.PrincipalRole(strings.TrimSpace(req.Role)), req.Actor)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"private_seed_hex": privHex,
			"key":              key,
		}, nil
	})
}

func (s *MCPService) VowSign(ctx context.Context, req mcpserver.VowSignRequest) (any, error) {
	return s.withEngine(req.Workspace, func(eng *Engine) (any, error) {
		return eng.VowSign(
			req.PrivateSeedHex,
			req.KeyID,
			vow.PrincipalRole(strings.TrimSpace(req.Role)),
			req.TenantID,
			req.RunID,
			req.Module,
			req.Action,
			req.Targets,
			req.TTLSeconds,
			req.FencingToken,
		)
	})
}

func (s *MCPService) VowRevoke(ctx context.Context, req mcpserver.VowRevokeRequest) (any, error) {
	return s.withEngine(req.Workspace, func(eng *Engine) (any, error) {
		if err := eng.VowRevoke(req.KeyID, req.TokenID, req.Reason, req.Actor); err != nil {
			return nil, err
		}
		return map[string]any{"ok": true, "key_id": req.KeyID, "token_id": req.TokenID}, nil
	})
}

func (s *MCPService) CASStatus(ctx context.Context, req mcpserver.CASStatusRequest) (any, error) {
	return s.withEngine(req.Workspace, func(eng *Engine) (any, error) {
		return eng.CASStatus(req.StoreDir)
	})
}

func (s *MCPService) Navigate(ctx context.Context, req mcpserver.NavigateRequest) (any, error) {
	return s.withEngine(req.Workspace, func(eng *Engine) (any, error) {
		return eng.Navigate(NavigateRequest{
			Op:                  req.Op,
			Module:              req.Module,
			RunID:               req.RunID,
			Target:              req.Target,
			Targets:             req.Targets,
			IntentAnchor:        req.IntentAnchor,
			BranchID:            req.BranchID,
			StepVector:          req.StepVector,
			OrthogonalDetourPPM: req.OrthogonalDetourPPM,
			ReverseStep:         req.ReverseStep,
			StepNoisePPM:        req.StepNoisePPM,
			AllowDetour:         req.AllowDetour,
			PromoteBranch:       req.PromoteBranch,
			HumanSignoff:        req.HumanSignoff,
			ClearGates:          req.ClearGates,
			CapabilityTokens:    req.CapabilityTokens,
			RequireSignedVow:    req.RequireSignedVow,
			MaxHops:             req.MaxHops,
		})
	})
}
