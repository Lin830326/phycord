package engine

import (
	dataetlpolicy "github.com/Lin830326/phycord/internal/generated/dataetlpolicy"
	infrachangepolicy "github.com/Lin830326/phycord/internal/generated/infrachangepolicy"
	lifecycle "github.com/Lin830326/phycord/internal/generated/lifecycle"
	releasepolicy "github.com/Lin830326/phycord/internal/generated/releasepolicy"
	secincidentpolicy "github.com/Lin830326/phycord/internal/generated/secincidentpolicy"
	"github.com/Lin830326/phycord/internal/module"
)

// NewDefaultRegistry constructs the module Adapter registry containing all
// compiled A-Lang dimension policies plus the generic SOP lifecycle fallback.
func NewDefaultRegistry() *module.Registry {
	reg := module.NewRegistry()
	_ = reg.Register(&releaseAdapter{})
	_ = reg.Register(&dataETLAdapter{})
	_ = reg.Register(&secIncidentAdapter{})
	_ = reg.Register(&infraChangeAdapter{})
	_ = reg.SetFallback(&genericAdapter{})
	return reg
}

type releaseAdapter struct{}

func (a *releaseAdapter) Name() string         { return "release" }
func (a *releaseAdapter) InitialState() string { return releasepolicy.CreateReleaseLifecycle().State }
func (a *releaseAdapter) IsTerminal(state string) bool {
	return state == "verified" || state == "rolled_back" || state == "aborted"
}
func (a *releaseAdapter) RequiredRoles(action string) []string {
	switch action {
	case "deploy_prod", "rollback_prod":
		return []string{module.RoleHuman}
	default:
		return []string{module.RoleAgent}
	}
}
func (a *releaseAdapter) IsIrreversible(action string) bool {
	return action == "merge_main" || action == "deploy_prod"
}
func (a *releaseAdapter) Step(ctx module.StepInput) (module.StepOutput, error) {
	params, err := ctx.ParamsMap()
	if err != nil {
		return module.StepOutput{}, err
	}
	rlCtx := releasepolicy.ReleaseLifecycleContext{
		State:       ctx.State,
		PassedGates: append([]string(nil), ctx.PassedGates...),
		PassedRules: append([]string(nil), ctx.PassedRules...),
		LoopCounts:  module.CloneLoopCounts(ctx.LoopCounts),
	}
	clampedReds := module.ClampInt64(ctx.BlockingRedSignals+ctx.UpstreamRedSignals, 0, 100)
	clampedFailedTests := module.ClampInt64(module.Int64Param(params, "failed_tests", 0), 0, 10000)

	ruleInputs := map[string]any{
		"test_pass_rule": releasepolicy.TestPassRuleInput{
			TestsPassed: module.BoolParam(params, "tests_passed"),
			FailedTests: clampedFailedTests,
		},
		"pr_ci_rule": releasepolicy.PrCiRuleInput{
			CiGreen:        module.BoolParam(params, "ci_green"),
			HeadShaMatched: module.BoolParam(params, "head_sha_matched"),
		},
		"deploy_vow_rule": releasepolicy.DeployVowRuleInput{
			HumanSignoff:        ctx.HumanSignoffVerified,
			MaintenanceApproved: module.BoolParam(params, "maintenance_approved"),
			TrafficDrained:      module.BoolParam(params, "traffic_drained"),
			BackupVerified:      module.BoolParam(params, "backup_verified"),
			BlockingRedSignals:  clampedReds,
		},
		"rollback_rule": releasepolicy.RollbackRuleInput{
			SnapshotAvailable:     module.BoolParam(params, "snapshot_available"),
			DeployFailedOrAborted: module.BoolParam(params, "deploy_failed_or_aborted"),
		},
	}

	res := releasepolicy.StepReleaseLifecycle(rlCtx, ctx.Action, ruleInputs)
	return module.StepOutput{
		Ok:           res.Ok,
		NextState:    res.Ctx.State,
		PassedGates:  res.Ctx.PassedGates,
		PassedRules:  res.Ctx.PassedRules,
		LoopCounts:   res.Ctx.LoopCounts,
		Effects:      res.Effects,
		Error:        res.Error,
		RuleErrors:   res.RuleErrors,
		Irreversible: a.IsIrreversible(ctx.Action),
	}, nil
}

type dataETLAdapter struct{}

func (a *dataETLAdapter) Name() string         { return "data_etl" }
func (a *dataETLAdapter) InitialState() string { return dataetlpolicy.CreateEtlLifecycle().State }
func (a *dataETLAdapter) IsTerminal(state string) bool {
	return state == "dw_published" || state == "quarantined" || state == "aborted"
}
func (a *dataETLAdapter) RequiredRoles(action string) []string {
	switch action {
	case "validate_reconcile", "load_ods":
		return []string{module.RoleVerifier}
	case "publish_dw":
		return []string{module.RoleHuman, module.RoleVerifier}
	default:
		return []string{module.RoleAgent}
	}
}
func (a *dataETLAdapter) IsIrreversible(action string) bool {
	return action == "load_ods" || action == "publish_dw"
}
func (a *dataETLAdapter) Step(ctx module.StepInput) (module.StepOutput, error) {
	params, err := ctx.ParamsMap()
	if err != nil {
		return module.StepOutput{}, err
	}
	etlCtx := dataetlpolicy.EtlLifecycleContext{
		State:       ctx.State,
		PassedGates: append([]string(nil), ctx.PassedGates...),
		PassedRules: append([]string(nil), ctx.PassedRules...),
		LoopCounts:  module.CloneLoopCounts(ctx.LoopCounts),
	}
	srcVer := module.ClampInt64(module.Int64Param(params, "source_schema_version", 1), 1, 10000)
	tgtVer := module.ClampInt64(module.Int64Param(params, "target_schema_version", srcVer), 1, 10000)
	clampedReds := module.ClampInt64(ctx.BlockingRedSignals+ctx.UpstreamRedSignals, 0, 100)

	ruleInputs := map[string]any{
		"schema_drift_rule": dataetlpolicy.SchemaDriftRuleInput{
			SchemaHashMatched:     module.BoolParam(params, "schema_hash_matched"),
			BreakingDriftDetected: module.BoolParam(params, "breaking_drift_detected"),
			SourceSchemaVersion:   srcVer,
			TargetSchemaVersion:   tgtVer,
		},
		"balance_reconcile_rule": dataetlpolicy.BalanceReconcileRuleInput{
			RowCountDiff:       module.ClampInt64(module.Int64Param(params, "row_count_diff", 0), 0, 100000000),
			AmountDiffCents:    module.ClampInt64(module.Int64Param(params, "amount_diff_cents", 0), 0, 100000000),
			ReconcileVerified:  module.BoolParam(params, "reconcile_verified"),
			BlockingRedSignals: clampedReds,
		},
		"ods_dw_commit_rule": dataetlpolicy.OdsDwCommitRuleInput{
			HumanSignoff:        ctx.HumanSignoffVerified,
			VerifierAttested:    ctx.VerifierAttested,
			BackupSnapshotReady: module.BoolParam(params, "backup_snapshot_ready"),
			BlockingRedSignals:  clampedReds,
		},
	}

	res := dataetlpolicy.StepEtlLifecycle(etlCtx, ctx.Action, ruleInputs)
	return module.StepOutput{
		Ok:           res.Ok,
		NextState:    res.Ctx.State,
		PassedGates:  res.Ctx.PassedGates,
		PassedRules:  res.Ctx.PassedRules,
		LoopCounts:   res.Ctx.LoopCounts,
		Effects:      res.Effects,
		Error:        res.Error,
		RuleErrors:   res.RuleErrors,
		Irreversible: a.IsIrreversible(ctx.Action),
	}, nil
}

type secIncidentAdapter struct{}

func (a *secIncidentAdapter) Name() string { return "sec_incident" }
func (a *secIncidentAdapter) InitialState() string {
	return secincidentpolicy.CreateIncidentLifecycle().State
}
func (a *secIncidentAdapter) IsTerminal(state string) bool {
	return state == "recovered" || state == "escalated" || state == "aborted"
}
func (a *secIncidentAdapter) RequiredRoles(action string) []string {
	switch action {
	case "contain_target":
		return []string{module.RoleHuman, module.RoleVerifier}
	case "lock_forensics":
		return []string{module.RoleVerifier, module.RoleHuman}
	case "recover_service":
		return []string{module.RoleHuman}
	default:
		return []string{module.RoleAgent}
	}
}
func (a *secIncidentAdapter) IsIrreversible(action string) bool {
	return action == "contain_target" || action == "lock_forensics" || action == "recover_service"
}
func (a *secIncidentAdapter) Step(ctx module.StepInput) (module.StepOutput, error) {
	params, err := ctx.ParamsMap()
	if err != nil {
		return module.StepOutput{}, err
	}
	incCtx := secincidentpolicy.IncidentLifecycleContext{
		State:       ctx.State,
		PassedGates: append([]string(nil), ctx.PassedGates...),
		PassedRules: append([]string(nil), ctx.PassedRules...),
		LoopCounts:  module.CloneLoopCounts(ctx.LoopCounts),
	}
	evHashLen := module.Int64Param(params, "evidence_hash_len", int64(len(module.StringParam(params, "evidence_hash"))))
	clampedReds := module.ClampInt64(ctx.BlockingRedSignals+ctx.UpstreamRedSignals, 0, 100)

	ruleInputs := map[string]any{
		"triage_severity_rule": secincidentpolicy.TriageSeverityRuleInput{
			SeverityLevel:    module.ClampInt64(module.Int64Param(params, "severity_level", 0), 0, 5),
			AffectedAssets:   module.ClampInt64(module.Int64Param(params, "affected_assets", 0), 0, 100000),
			IocsVerified:     module.BoolParam(params, "iocs_verified"),
			BlastScopeMapped: module.BoolParam(params, "blast_scope_mapped"),
		},
		"containment_vow_rule": secincidentpolicy.ContainmentVowRuleInput{
			FalsePositiveChecked:          module.BoolParam(params, "false_positive_checked"),
			CriticalServiceImpactAssessed: module.BoolParam(params, "critical_service_impact_assessed"),
			VerifierAttested:              ctx.VerifierAttested,
			HumanSignoff:                  ctx.HumanSignoffVerified,
			BlockingRedSignals:            clampedReds,
		},
		"forensic_lock_rule": secincidentpolicy.ForensicLockRuleInput{
			WormSnapshotLocked: module.BoolParam(params, "worm_snapshot_locked"),
			EvidenceHashLen:    module.ClampInt64(evHashLen, 0, 256),
			VerifierAttested:   ctx.VerifierAttested,
			HumanSignoff:       ctx.HumanSignoffVerified,
		},
	}

	res := secincidentpolicy.StepIncidentLifecycle(incCtx, ctx.Action, ruleInputs)
	return module.StepOutput{
		Ok:           res.Ok,
		NextState:    res.Ctx.State,
		PassedGates:  res.Ctx.PassedGates,
		PassedRules:  res.Ctx.PassedRules,
		LoopCounts:   res.Ctx.LoopCounts,
		Effects:      res.Effects,
		Error:        res.Error,
		RuleErrors:   res.RuleErrors,
		Irreversible: a.IsIrreversible(ctx.Action),
	}, nil
}

type infraChangeAdapter struct{}

func (a *infraChangeAdapter) Name() string { return "infra_change" }
func (a *infraChangeAdapter) InitialState() string {
	return infrachangepolicy.CreateInfraLifecycle().State
}
func (a *infraChangeAdapter) IsTerminal(state string) bool {
	return state == "verified" || state == "rolled_back" || state == "aborted"
}
func (a *infraChangeAdapter) RequiredRoles(action string) []string {
	switch action {
	case "check_blast_radius":
		return []string{module.RoleAgent, module.RoleVerifier}
	case "apply_canary":
		return []string{module.RoleHuman, module.RoleVerifier}
	case "verify_infra":
		return []string{module.RoleVerifier}
	case "rollback_infra":
		return []string{module.RoleHuman}
	default:
		return []string{module.RoleAgent}
	}
}
func (a *infraChangeAdapter) IsIrreversible(action string) bool {
	return action == "apply_canary" || action == "verify_infra"
}
func (a *infraChangeAdapter) Step(ctx module.StepInput) (module.StepOutput, error) {
	params, err := ctx.ParamsMap()
	if err != nil {
		return module.StepOutput{}, err
	}
	infCtx := infrachangepolicy.InfraLifecycleContext{
		State:       ctx.State,
		PassedGates: append([]string(nil), ctx.PassedGates...),
		PassedRules: append([]string(nil), ctx.PassedRules...),
		LoopCounts:  module.CloneLoopCounts(ctx.LoopCounts),
	}
	planShaLen := module.Int64Param(params, "plan_sha_len", int64(len(module.StringParam(params, "plan_sha"))))
	directReds := module.ClampInt64(ctx.BlockingRedSignals, 0, 100)
	upstreamReds := module.ClampInt64(ctx.UpstreamRedSignals, 0, 100)

	ruleInputs := map[string]any{
		"plan_pin_rule": infrachangepolicy.PlanPinRuleInput{
			PlanShaMatched:   module.BoolParam(params, "plan_sha_matched"),
			PlanShaLen:       module.ClampInt64(planShaLen, 0, 256),
			DriftCheckPassed: module.BoolParam(params, "drift_check_passed"),
		},
		"blast_radius_rule": infrachangepolicy.BlastRadiusRuleInput{
			ImpactedNodes:      module.ClampInt64(module.Int64Param(params, "impacted_nodes", 0), 0, 10000),
			MaxAllowedNodes:    module.ClampInt64(module.Int64Param(params, "max_allowed_nodes", 0), 0, 10000),
			BlockingRedSignals: directReds,
			UpstreamRedSignals: upstreamReds,
		},
		"apply_vow_rule": infrachangepolicy.ApplyVowRuleInput{
			MaintenanceWindowOpen:  module.BoolParam(params, "maintenance_window_open"),
			BackupSnapshotVerified: module.BoolParam(params, "backup_snapshot_verified"),
			HumanSignoff:           ctx.HumanSignoffVerified,
			VerifierAttested:       ctx.VerifierAttested,
			BlockingRedSignals:     directReds,
			UpstreamRedSignals:     upstreamReds,
		},
	}

	res := infrachangepolicy.StepInfraLifecycle(infCtx, ctx.Action, ruleInputs)
	return module.StepOutput{
		Ok:           res.Ok,
		NextState:    res.Ctx.State,
		PassedGates:  res.Ctx.PassedGates,
		PassedRules:  res.Ctx.PassedRules,
		LoopCounts:   res.Ctx.LoopCounts,
		Effects:      res.Effects,
		Error:        res.Error,
		RuleErrors:   res.RuleErrors,
		Irreversible: a.IsIrreversible(ctx.Action),
	}, nil
}

type genericAdapter struct{}

func (a *genericAdapter) Name() string         { return "generic" }
func (a *genericAdapter) InitialState() string { return lifecycle.CreateSopLifecycle().State }
func (a *genericAdapter) IsTerminal(state string) bool {
	return state == "completed" || state == "aborted"
}
func (a *genericAdapter) RequiredRoles(action string) []string {
	if action == "approve_and_commit" {
		return []string{module.RoleHuman}
	}
	return []string{module.RoleAgent}
}
func (a *genericAdapter) IsIrreversible(action string) bool {
	return action == "verify_step" || action == "approve_and_commit"
}
func (a *genericAdapter) Step(ctx module.StepInput) (module.StepOutput, error) {
	params, err := ctx.ParamsMap()
	if err != nil {
		return module.StepOutput{}, err
	}
	sopCtx := lifecycle.SopLifecycleContext{
		State:       ctx.State,
		PassedGates: append([]string(nil), ctx.PassedGates...),
		PassedRules: append([]string(nil), ctx.PassedRules...),
		LoopCounts:  module.CloneLoopCounts(ctx.LoopCounts),
	}
	attempt := module.ClampInt64(module.Int64Param(params, "attempt", 1), 1, 10)
	maxAttempts := module.ClampInt64(module.Int64Param(params, "max_attempts", 3), 1, 10)
	clampedReds := module.ClampInt64(ctx.BlockingRedSignals+ctx.UpstreamRedSignals, 0, 100)

	ruleInputs := map[string]any{
		"step_gate_rule": lifecycle.StepGateRuleInput{
			ArtifactsValid:     module.BoolParam(params, "artifacts_valid"),
			BlockingRedSignals: clampedReds,
			Attempt:            attempt,
			MaxAttempts:        maxAttempts,
		},
		"signoff_policy_rule": lifecycle.SignoffPolicyRuleInput{
			RequiresHumanSignoff: module.BoolParam(params, "requires_human_signoff"),
			HumanSignedOff:       ctx.HumanSignoffVerified,
			SpecHashMatched:      ctx.SpecHashMatched,
		},
	}

	res := lifecycle.StepSopLifecycle(sopCtx, ctx.Action, ruleInputs)
	return module.StepOutput{
		Ok:           res.Ok,
		NextState:    res.Ctx.State,
		PassedGates:  res.Ctx.PassedGates,
		PassedRules:  res.Ctx.PassedRules,
		LoopCounts:   res.Ctx.LoopCounts,
		Effects:      res.Effects,
		Error:        res.Error,
		RuleErrors:   res.RuleErrors,
		Irreversible: a.IsIrreversible(ctx.Action),
	}, nil
}
