package engine

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/Lin830326/phycord/internal/epistemic"
	noteguard "github.com/Lin830326/phycord/internal/generated/noteguard"
	"github.com/Lin830326/phycord/internal/module"
	"github.com/Lin830326/phycord/internal/sandbox"
	"github.com/Lin830326/phycord/internal/signal"
	"github.com/Lin830326/phycord/internal/store"
	"github.com/Lin830326/phycord/internal/vow"
)

const MaxVerifiedNotes = 12

var (
	ErrModuleNotFound     = errors.New("engine: module spec not found")
	ErrModuleMismatch     = errors.New("engine: run module does not match requested module")
	ErrSpecDrift          = errors.New("engine: spec SHA-256 drifted since run initialization")
	ErrNoteNotFound       = errors.New("engine: note id not found")
	ErrCapabilityRequired = errors.New("engine: valid signed capability token required")
	ErrAdapterNotFound    = errors.New("engine: module adapter not found")
	ErrTenantMismatch     = errors.New("engine: tenant_id mismatch")
)

type Engine struct {
	ws       *sandbox.WorkspaceFS
	store    store.Store
	registry *module.Registry
	nowFn    func() time.Time
}

func New(ws *sandbox.WorkspaceFS, st store.Store) *Engine {
	return &Engine{
		ws:       ws,
		store:    st,
		registry: NewDefaultRegistry(),
		nowFn:    func() time.Time { return time.Now().UTC() },
	}
}

// Registry returns the engine's module Adapter registry.
func (e *Engine) Registry() *module.Registry {
	return e.registry
}

// FenceScope returns the canonical fencing scope key for a tenant and run ID.
func FenceScope(tenantID, runID string) string {
	t := strings.TrimSpace(tenantID)
	if t == "" {
		t = "default"
	}
	return t + ":" + strings.TrimSpace(runID)
}

func modulePolicyPath(mod string) string {
	return fmt.Sprintf("specs/modules/%s/policy.alang", mod)
}

func moduleRunbookPath(mod string) string {
	return fmt.Sprintf("specs/modules/%s/RUNBOOK.md", mod)
}

func moduleCertPath(mod string) string {
	return fmt.Sprintf("specs/certs/%s.cert.json", mod)
}

func (e *Engine) computeSpecHash(mod string) (string, error) {
	if err := store.ValidateID(mod); err != nil {
		return "", err
	}
	p := modulePolicyPath(mod)
	exists, err := e.ws.Exists(p)
	if err != nil {
		return "", err
	}
	if !exists {
		return "", fmt.Errorf("%w: %s", ErrModuleNotFound, mod)
	}
	raw, err := e.ws.ReadFile(p)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func (e *Engine) resolveAdapter(mod string) (module.Adapter, error) {
	if e.registry == nil {
		return nil, ErrAdapterNotFound
	}
	a, ok := e.registry.Resolve(mod)
	if !ok || a == nil {
		return nil, fmt.Errorf("%w: %s", ErrAdapterNotFound, mod)
	}
	return a, nil
}

func (e *Engine) initialStateForModule(mod string) string {
	if a, err := e.resolveAdapter(mod); err == nil {
		return a.InitialState()
	}
	return "idle"
}

func (e *Engine) isTerminalState(mod, state string) bool {
	if a, err := e.resolveAdapter(mod); err == nil {
		return a.IsTerminal(state)
	}
	return state == "completed" || state == "aborted"
}

func newID(prefix string) (string, error) {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s_%d_%s", prefix, time.Now().UTC().UnixNano(), hex.EncodeToString(b[:])), nil
}

// ModuleInfo describes a discovered dimension module under specs/modules/ and specs/certs/.
type ModuleInfo struct {
	Name         string `json:"name"`
	InitialState string `json:"initial_state"`
	PolicyPath   string `json:"policy_path"`
	RunbookPath  string `json:"runbook_path,omitempty"`
	SpecSHA256   string `json:"spec_sha256"`
	CertPath     string `json:"cert_path,omitempty"`
	HasCert      bool   `json:"has_cert"`
	HasAdapter   bool   `json:"has_adapter"`
}

// ListModules scans specs/modules/ and specs/certs/ to return available modules and metadata.
func (e *Engine) ListModules() ([]ModuleInfo, error) {
	exists, err := e.ws.Exists("specs/modules")
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, nil
	}
	entries, err := e.ws.ListDir("specs/modules")
	if err != nil {
		return nil, err
	}
	var out []ModuleInfo
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if err := store.ValidateID(name); err != nil {
			continue
		}
		hash, err := e.computeSpecHash(name)
		if err != nil {
			continue
		}
		rbPath := moduleRunbookPath(name)
		if ok, _ := e.ws.Exists(rbPath); !ok {
			rbPath = ""
		}
		cPath := moduleCertPath(name)
		hasCert, _ := e.ws.Exists(cPath)
		if !hasCert {
			cPath = ""
		}
		_, hasAdapter := e.registry.Get(name)
		out = append(out, ModuleInfo{
			Name:         name,
			InitialState: e.initialStateForModule(name),
			PolicyPath:   modulePolicyPath(name),
			RunbookPath:  rbPath,
			SpecSHA256:   hash,
			CertPath:     cPath,
			HasCert:      hasCert,
			HasAdapter:   hasAdapter,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// InitRun creates a new run locked to the current module policy SHA-256.
func (e *Engine) InitRun(mod, runID string) (store.RunState, error) {
	return e.InitRunWithTenant(mod, runID, "")
}

// InitRunWithTenant creates a new tenant-scoped run locked to the current module policy SHA-256.
func (e *Engine) InitRunWithTenant(mod, runID, tenantID string) (store.RunState, error) {
	if err := store.ValidateID(mod); err != nil {
		return store.RunState{}, err
	}
	runID = strings.TrimSpace(runID)
	if runID == "" {
		var err error
		runID, err = newID("run")
		if err != nil {
			return store.RunState{}, err
		}
	} else if err := store.ValidateID(runID); err != nil {
		return store.RunState{}, err
	}
	if _, err := e.store.LoadRun(runID); err == nil {
		return store.RunState{}, fmt.Errorf("%w: %s", store.ErrRunExists, runID)
	}

	hash, err := e.computeSpecHash(mod)
	if err != nil {
		return store.RunState{}, err
	}
	now := e.nowFn()
	run := store.RunState{
		RunID:      runID,
		Module:     mod,
		TenantID:   strings.TrimSpace(tenantID),
		SpecSHA256: hash,
		State:      e.initialStateForModule(mod),
		LoopCounts: map[string]int{},
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := e.store.SaveRunCAS(0, run); err != nil {
		return store.RunState{}, err
	}
	run.Version = 1
	return run, nil
}

type FocusResult struct {
	Module        string                 `json:"module"`
	Run           *store.RunState        `json:"run,omitempty"`
	CurrentStage  string                 `json:"current_stage"`
	SpecSHA256    string                 `json:"spec_sha256"`
	SpecDrifted   bool                   `json:"spec_drifted"`
	StageGuidance string                 `json:"stage_guidance"`
	VerifiedNotes []store.Note           `json:"verified_notes,omitempty"`
	Signals       []signal.TargetSummary `json:"signals,omitempty"`
}

// extractStageSection extracts only <!-- stage:<stage> --> ... <!-- /stage:<stage> -->.
func extractStageSection(markdown, stage string) string {
	startTag := fmt.Sprintf("<!-- stage:%s -->", stage)
	endTag := fmt.Sprintf("<!-- /stage:%s -->", stage)
	re := regexp.MustCompile(`(?s)` + regexp.QuoteMeta(startTag) + `(.*?)` + regexp.QuoteMeta(endTag))
	m := re.FindStringSubmatch(markdown)
	if len(m) < 2 {
		return ""
	}
	return strings.TrimSpace(m[1])
}

// Focus returns the minimal, sparse-activated context for the current stage.
func (e *Engine) Focus(mod, runID string) (FocusResult, error) {
	currentHash, err := e.computeSpecHash(mod)
	if err != nil {
		return FocusResult{}, err
	}

	var activeRun *store.RunState
	if strings.TrimSpace(runID) != "" {
		r, err := e.store.LoadRun(strings.TrimSpace(runID))
		if err != nil {
			return FocusResult{}, err
		}
		if r.Module != mod {
			return FocusResult{}, fmt.Errorf("%w: run %q belongs to module %q, not %q", ErrModuleMismatch, r.RunID, r.Module, mod)
		}
		activeRun = &r
	} else {
		runs, err := e.store.ListRuns(mod)
		if err != nil {
			return FocusResult{}, err
		}
		for i := range runs {
			if !e.isTerminalState(mod, runs[i].State) {
				activeRun = &runs[i]
				break
			}
		}
	}

	stage := e.initialStateForModule(mod)
	specDrifted := false
	if activeRun != nil {
		stage = activeRun.State
		specDrifted = activeRun.SpecSHA256 != currentHash
	}

	guidance := ""
	rbPath := moduleRunbookPath(mod)
	if ok, _ := e.ws.Exists(rbPath); ok {
		rbBytes, err := e.ws.ReadFile(rbPath)
		if err == nil {
			guidance = extractStageSection(string(rbBytes), stage)
		}
	}

	allNotes, err := e.store.LoadNotes(mod)
	if err != nil {
		return FocusResult{}, err
	}
	var verifiedNotes []store.Note
	for _, n := range allNotes {
		if n.Status == store.NoteVerified {
			verifiedNotes = append(verifiedNotes, n)
		}
	}

	sigs, err := signal.SenseWithTopology(e.ws, mod, e.nowFn(), epistemic.DefaultMaxHops)
	if err != nil {
		return FocusResult{}, err
	}

	return FocusResult{
		Module:        mod,
		Run:           activeRun,
		CurrentStage:  stage,
		SpecSHA256:    currentHash,
		SpecDrifted:   specDrifted,
		StageGuidance: guidance,
		VerifiedNotes: verifiedNotes,
		Signals:       sigs,
	}, nil
}

type GateParams struct {
	// Release module inputs
	TestsPassed           bool  `json:"tests_passed"`
	FailedTests           int64 `json:"failed_tests"`
	CIGreen               bool  `json:"ci_green"`
	HeadSHAMatched        bool  `json:"head_sha_matched"`
	HumanSignoff          bool  `json:"human_signoff"`
	MaintenanceApproved   bool  `json:"maintenance_approved"`
	TrafficDrained        bool  `json:"traffic_drained"`
	BackupVerified        bool  `json:"backup_verified"`
	SnapshotAvailable     bool  `json:"snapshot_available"`
	DeployFailedOrAborted bool  `json:"deploy_failed_or_aborted"`

	// Generic lifecycle inputs
	ArtifactsValid       bool  `json:"artifacts_valid"`
	Attempt              int64 `json:"attempt"`
	MaxAttempts          int64 `json:"max_attempts"`
	RequiresHumanSignoff bool  `json:"requires_human_signoff"`

	// v2.0 Zero-trust, idempotency, topology, and multi-dimension extensions
	VerifierAttested bool           `json:"verifier_attested,omitempty"`
	CapabilityTokens []string       `json:"capability_tokens,omitempty"`
	RequireSignedVow bool           `json:"require_signed_vow,omitempty"`
	IdempotencyKey   string         `json:"idempotency_key,omitempty"`
	Targets          []string       `json:"targets,omitempty"`
	TenantID         string         `json:"tenant_id,omitempty"`
	ParamsJSON       map[string]any `json:"params_json,omitempty"`
}

type GateResult struct {
	Ok                 bool           `json:"ok"`
	Run                store.RunState `json:"run"`
	Effects            []string       `json:"effects,omitempty"`
	Error              string         `json:"error,omitempty"`
	RuleErrors         []string       `json:"rule_errors,omitempty"`
	BlockingRedSignals int64          `json:"blocking_red_signals"`
	UpstreamRedSignals int64          `json:"upstream_red_signals,omitempty"`
	BlockingChains     [][]string     `json:"blocking_chains,omitempty"`
	Replayed           bool           `json:"replayed,omitempty"`
}

func mergeGateParams(p GateParams) map[string]any {
	m := make(map[string]any, len(p.ParamsJSON)+16)
	setIfAbsent := func(k string, v any) {
		if _, exists := m[k]; !exists {
			m[k] = v
		}
	}
	for k, v := range p.ParamsJSON {
		m[k] = v
	}
	setIfAbsent("tests_passed", p.TestsPassed)
	setIfAbsent("failed_tests", p.FailedTests)
	setIfAbsent("ci_green", p.CIGreen)
	setIfAbsent("head_sha_matched", p.HeadSHAMatched)
	setIfAbsent("human_signoff", p.HumanSignoff)
	setIfAbsent("maintenance_approved", p.MaintenanceApproved)
	setIfAbsent("traffic_drained", p.TrafficDrained)
	setIfAbsent("backup_verified", p.BackupVerified)
	setIfAbsent("snapshot_available", p.SnapshotAvailable)
	setIfAbsent("deploy_failed_or_aborted", p.DeployFailedOrAborted)
	setIfAbsent("artifacts_valid", p.ArtifactsValid)
	if p.Attempt != 0 {
		setIfAbsent("attempt", p.Attempt)
	}
	if p.MaxAttempts != 0 {
		setIfAbsent("max_attempts", p.MaxAttempts)
	}
	setIfAbsent("requires_human_signoff", p.RequiresHumanSignoff)
	setIfAbsent("verifier_attested", p.VerifierAttested)
	return m
}

func hasElevatedRole(roles []string) bool {
	for _, r := range roles {
		if r == module.RoleHuman || r == module.RoleVerifier {
			return true
		}
	}
	return false
}

// Gate evaluates the deterministic A-Lang state machine, red-shield blast radius,
// zero-trust Ed25519 capability tokens, fencing monotonicity, and MVCC CAS before
// allowing any state transition or irreversible side effect.
func (e *Engine) Gate(runID, action string, params GateParams) (GateResult, error) {
	if idemKey := strings.TrimSpace(params.IdempotencyKey); idemKey != "" {
		raw, found, err := e.store.LoadIdempotent(idemKey)
		if err != nil {
			return GateResult{}, err
		}
		if found {
			var cached GateResult
			if err := json.Unmarshal(raw, &cached); err != nil {
				return GateResult{}, fmt.Errorf("engine: decode idempotent gate result: %w", err)
			}
			cached.Replayed = true
			return cached, nil
		}
	}

	run, err := e.store.LoadRun(runID)
	if err != nil {
		return GateResult{}, err
	}
	if reqTenant := strings.TrimSpace(params.TenantID); reqTenant != "" && run.TenantID != "" && reqTenant != run.TenantID {
		return GateResult{
			Ok:    false,
			Run:   run,
			Error: "tenant_mismatch",
		}, fmt.Errorf("%w: run tenant=%q request=%q", ErrTenantMismatch, run.TenantID, reqTenant)
	}

	currentHash, err := e.computeSpecHash(run.Module)
	if err != nil {
		return GateResult{}, err
	}
	if run.SpecSHA256 != currentHash {
		return GateResult{
			Ok:    false,
			Run:   run,
			Error: "spec_hash_mismatch",
		}, fmt.Errorf("%w: run=%s current=%s", ErrSpecDrift, run.SpecSHA256, currentHash)
	}

	adapter, err := e.resolveAdapter(run.Module)
	if err != nil {
		return GateResult{}, err
	}

	now := e.nowFn()
	directReds, upstreamReds, chains, err := signal.CountBlockingAll(e.ws, run.Module, now, epistemic.DefaultMaxHops)
	if err != nil {
		return GateResult{}, err
	}
	filteredChains := filterChainsForTargets(chains, params.Targets)

	mergedParams := mergeGateParams(params)
	hasTrust, err := vow.HasTrustStore(e.ws)
	if err != nil {
		return GateResult{}, err
	}
	reqRoles := adapter.RequiredRoles(action)
	needsVow := (hasTrust || params.RequireSignedVow) && hasElevatedRole(reqRoles)

	var (
		humanVerified    bool
		verifierAttested bool
		maxFence         uint64
		fenceScope       = FenceScope(run.TenantID, run.RunID)
	)

	if needsVow {
		if err := vow.CheckRevocationFreshness(e.ws, now, vow.DefaultRevocationMaxLag); err != nil {
			return GateResult{
				Ok:                 false,
				Run:                run,
				Error:              "revocation_stream_stale",
				RuleErrors:         []string{err.Error()},
				BlockingRedSignals: directReds,
				UpstreamRedSignals: upstreamReds,
				BlockingChains:     filteredChains,
			}, err
		}
		if len(params.CapabilityTokens) == 0 {
			return GateResult{
				Ok:                 false,
				Run:                run,
				Error:              "capability_token_required",
				RuleErrors:         []string{"missing capability token for required role"},
				BlockingRedSignals: directReds,
				UpstreamRedSignals: upstreamReds,
				BlockingChains:     filteredChains,
			}, fmt.Errorf("%w: action %q requires %v", ErrCapabilityRequired, action, reqRoles)
		}

		lastFence, err := vow.LastCommittedFence(e.ws, fenceScope)
		if err != nil {
			return GateResult{}, err
		}
		if run.LastCommittedFence > lastFence {
			lastFence = run.LastCommittedFence
		}

		expectedTargetDigest := vow.DigestTargets(params.Targets)
		verifiedRoles := make(map[string]bool, len(params.CapabilityTokens))

		for _, rawTok := range params.CapabilityTokens {
			tok, err := vow.ParseCapability(rawTok)
			if err != nil {
				return GateResult{
					Ok:                 false,
					Run:                run,
					Error:              "invalid_capability_token",
					RuleErrors:         []string{err.Error()},
					BlockingRedSignals: directReds,
					UpstreamRedSignals: upstreamReds,
					BlockingChains:     filteredChains,
				}, err
			}
			if run.TenantID == "" && tok.TenantID != "" {
				err := fmt.Errorf("%w: token tenant_id %q unexpected for default tenant run", vow.ErrScopeMismatch, tok.TenantID)
				return GateResult{
					Ok:                 false,
					Run:                run,
					Error:              "capability_scope_mismatch",
					RuleErrors:         []string{err.Error()},
					BlockingRedSignals: directReds,
					UpstreamRedSignals: upstreamReds,
					BlockingChains:     filteredChains,
				}, err
			}
			scope := vow.VerifyScope{
				TenantID:     run.TenantID,
				RunID:        run.RunID,
				Module:       run.Module,
				SpecSHA256:   currentHash,
				Action:       action,
				TargetDigest: expectedTargetDigest,
				MinFencing:   lastFence + 1,
			}
			if err := vow.VerifyCapability(e.ws, tok, scope, now); err != nil {
				errCode := "capability_verification_failed"
				if errors.Is(err, vow.ErrFencingRegression) {
					errCode = "fencing_regression"
				} else if errors.Is(err, vow.ErrTokenRevoked) {
					errCode = "capability_revoked"
				} else if errors.Is(err, vow.ErrScopeMismatch) {
					errCode = "capability_scope_mismatch"
				} else if errors.Is(err, vow.ErrTokenExpired) || errors.Is(err, vow.ErrTokenNotYetValid) {
					errCode = "capability_expired"
				}
				return GateResult{
					Ok:                 false,
					Run:                run,
					Error:              errCode,
					RuleErrors:         []string{err.Error()},
					BlockingRedSignals: directReds,
					UpstreamRedSignals: upstreamReds,
					BlockingChains:     filteredChains,
				}, err
			}
			verifiedRoles[string(tok.Role)] = true
			if tok.FencingToken > maxFence {
				maxFence = tok.FencingToken
			}
		}

		for _, r := range reqRoles {
			if !verifiedRoles[r] {
				msg := fmt.Sprintf("missing capability token for required role %q", r)
				return GateResult{
					Ok:                 false,
					Run:                run,
					Error:              "required_role_not_attested",
					RuleErrors:         []string{msg},
					BlockingRedSignals: directReds,
					UpstreamRedSignals: upstreamReds,
					BlockingChains:     filteredChains,
				}, fmt.Errorf("%w: %s", ErrCapabilityRequired, msg)
			}
		}
		humanVerified = verifiedRoles[module.RoleHuman]
		verifierAttested = verifiedRoles[module.RoleVerifier]
	} else {
		humanVerified = module.BoolParam(mergedParams, "human_signoff")
		verifierAttested = module.BoolParam(mergedParams, "verifier_attested")
	}

	stepOut, err := adapter.Step(module.StepInput{
		Action:               action,
		State:                run.State,
		PassedGates:          run.PassedGates,
		PassedRules:          run.PassedRules,
		LoopCounts:           run.LoopCounts,
		BlockingRedSignals:   directReds,
		UpstreamRedSignals:   upstreamReds,
		SpecHashMatched:      true,
		HumanSignoffVerified: humanVerified,
		VerifierAttested:     verifierAttested,
		Params:               mergedParams,
	})
	if err != nil {
		return GateResult{}, err
	}
	if !stepOut.Ok {
		return GateResult{
			Ok:                 false,
			Run:                run,
			Error:              stepOut.Error,
			RuleErrors:         stepOut.RuleErrors,
			BlockingRedSignals: directReds,
			UpstreamRedSignals: upstreamReds,
			BlockingChains:     filteredChains,
		}, nil
	}

	if stepOut.Irreversible && (directReds > 0 || upstreamReds > 0) {
		errCode := "blocking_red_signals_present"
		if directReds == 0 && upstreamReds > 0 {
			errCode = "upstream_red_signals_present"
		}
		return GateResult{
			Ok:                 false,
			Run:                run,
			Error:              errCode,
			RuleErrors:         []string{errCode},
			BlockingRedSignals: directReds,
			UpstreamRedSignals: upstreamReds,
			BlockingChains:     filteredChains,
		}, nil
	}

	if needsVow && maxFence > 0 {
		if err := vow.CommitFence(e.ws, fenceScope, maxFence); err != nil {
			return GateResult{
				Ok:                 false,
				Run:                run,
				Error:              "fencing_regression",
				RuleErrors:         []string{err.Error()},
				BlockingRedSignals: directReds,
				UpstreamRedSignals: upstreamReds,
				BlockingChains:     filteredChains,
			}, err
		}
		run.LastCommittedFence = maxFence
	}

	prevState := run.State
	run.State = stepOut.NextState
	run.PassedGates = stepOut.PassedGates
	run.PassedRules = stepOut.PassedRules
	run.LoopCounts = stepOut.LoopCounts
	run.History = append(run.History, store.HistoryItem{
		From:      prevState,
		To:        stepOut.NextState,
		Action:    action,
		Effects:   stepOut.Effects,
		Timestamp: now,
	})
	run.UpdatedAt = now
	if err := e.store.SaveRunCAS(run.Version, run); err != nil {
		return GateResult{}, err
	}
	run.Version++

	res := GateResult{
		Ok:                 true,
		Run:                run,
		Effects:            stepOut.Effects,
		BlockingRedSignals: directReds,
		UpstreamRedSignals: upstreamReds,
		BlockingChains:     filteredChains,
	}
	if idemKey := strings.TrimSpace(params.IdempotencyKey); idemKey != "" {
		raw, merr := json.Marshal(res)
		if merr != nil {
			return GateResult{}, merr
		}
		if err := e.store.SaveIdempotent(idemKey, raw); err != nil {
			return GateResult{}, err
		}
	}
	return res, nil
}

func filterChainsForTargets(chains [][]string, targets []string) [][]string {
	if len(chains) == 0 {
		return nil
	}
	if len(targets) == 0 {
		return chains
	}
	wanted := make(map[string]bool, len(targets))
	for _, t := range targets {
		t = strings.TrimSpace(t)
		if t != "" {
			wanted[t] = true
		}
	}
	var filtered [][]string
	for _, c := range chains {
		if len(c) > 0 && wanted[c[0]] {
			filtered = append(filtered, c)
		}
	}
	if len(filtered) == 0 {
		return chains
	}
	return filtered
}

// PendingResult lists items requiring human verification or active red-shield resolution.
type PendingResult struct {
	Module           string         `json:"module"`
	ProposedSignals  []signal.Entry `json:"proposed_signals,omitempty"`
	ActiveRedSignals []signal.Entry `json:"active_red_signals,omitempty"`
	ProposedNotes    []store.Note   `json:"proposed_notes,omitempty"`
}

// Pending queries all proposed signals, active blocking red signals (<= 150 days),
// and proposed notes for a module so human reviewers can inspect IDs without
// polluting the sparse Focus output given to AI agents.
func (e *Engine) Pending(mod string) (PendingResult, error) {
	if _, err := e.computeSpecHash(mod); err != nil {
		return PendingResult{}, err
	}
	now := e.nowFn()
	allSigs, err := signal.ListByModule(e.ws, mod, "")
	if err != nil {
		return PendingResult{}, err
	}
	var proposedSigs []signal.Entry
	var activeReds []signal.Entry
	for _, s := range allSigs {
		if s.Status == signal.StatusProposed {
			proposedSigs = append(proposedSigs, s)
			continue
		}
		if s.AlangSymbol == "red" && s.Status == signal.StatusVerified {
			days := now.Sub(s.CreatedAt).Hours() / 24.0
			if days <= 150.0 {
				activeReds = append(activeReds, s)
			}
		}
	}

	notes, err := e.store.LoadNotes(mod)
	if err != nil {
		return PendingResult{}, err
	}
	var proposedNotes []store.Note
	for _, n := range notes {
		if n.Status == store.NoteProposed {
			proposedNotes = append(proposedNotes, n)
		}
	}

	return PendingResult{
		Module:           mod,
		ProposedSignals:  proposedSigs,
		ActiveRedSignals: activeReds,
		ProposedNotes:    proposedNotes,
	}, nil
}

// ProposeNote records a field note in "proposed" state (anti-hallucination guard).
func (e *Engine) ProposeNote(mod, content string) (store.Note, error) {
	if _, err := e.computeSpecHash(mod); err != nil {
		return store.Note{}, err
	}
	trimmed := strings.TrimSpace(content)
	contentLen := module.ClampInt64(int64(len([]rune(trimmed))), 0, 2000)
	lenCheck := noteguard.CheckVerifyNoteRule(noteguard.VerifyNoteRuleInput{
		CurrentVerifiedCount: 0,
		MaxVerifiedCount:     MaxVerifiedNotes,
		HumanVerified:        true,
		ContentLen:           contentLen,
	})
	if !lenCheck.Ok {
		return store.Note{}, fmt.Errorf("engine: propose note rejected: %s", strings.Join(lenCheck.Errors, ", "))
	}

	notes, err := e.store.LoadNotes(mod)
	if err != nil {
		return store.Note{}, err
	}
	id, err := newID("note")
	if err != nil {
		return store.Note{}, err
	}
	n := store.Note{
		ID:        id,
		Module:    mod,
		Content:   trimmed,
		Status:    store.NoteProposed,
		CreatedAt: e.nowFn(),
	}
	notes = append(notes, n)
	if err := e.store.SaveNotes(mod, notes); err != nil {
		return store.Note{}, err
	}
	return n, nil
}

// VerifyNote promotes a proposed note to verified (enforcing A-Lang's max 12 cap
// and length bounds) or archives it on rejection.
func (e *Engine) VerifyNote(mod, id string, approve bool, actor string) (store.Note, error) {
	notes, err := e.store.LoadNotes(mod)
	if err != nil {
		return store.Note{}, err
	}
	idx := -1
	verifiedCount := int64(0)
	for i := range notes {
		if notes[i].ID == id {
			idx = i
			continue
		}
		if notes[i].Status == store.NoteVerified {
			verifiedCount++
		}
	}
	if idx < 0 {
		return store.Note{}, ErrNoteNotFound
	}

	if approve {
		res := noteguard.CheckVerifyNoteRule(noteguard.VerifyNoteRuleInput{
			CurrentVerifiedCount: module.ClampInt64(verifiedCount, 0, 100),
			MaxVerifiedCount:     MaxVerifiedNotes,
			HumanVerified:        true,
			ContentLen:           module.ClampInt64(int64(len([]rune(notes[idx].Content))), 0, 2000),
		})
		if !res.Ok {
			return store.Note{}, fmt.Errorf("engine: verify_note_rule rejected: %s", strings.Join(res.Errors, ", "))
		}
		notes[idx].Status = store.NoteVerified
	} else {
		notes[idx].Status = store.NoteArchived
	}
	notes[idx].VerifiedBy = actor
	notes[idx].VerifiedAt = e.nowFn().Format(time.RFC3339)

	if err := e.store.SaveNotes(mod, notes); err != nil {
		return store.Note{}, err
	}
	return notes[idx], nil
}

// VowKeygen generates an Ed25519 keypair and registers its public key in the trust store.
func (e *Engine) VowKeygen(keyID string, role vow.PrincipalRole, actor string) (privSeedHex string, key vow.TrustKey, err error) {
	return vow.GenerateAndRegisterKey(e.ws, keyID, role, actor, e.nowFn())
}

type VowSignResult struct {
	Token        string `json:"token"`
	TokenID      uint64 `json:"token_id"`
	KeyID        string `json:"key_id"`
	Role         string `json:"role"`
	TenantID     string `json:"tenant_id,omitempty"`
	RunID        string `json:"run_id"`
	Module       string `json:"module"`
	SpecSHA256   string `json:"spec_sha256,omitempty"`
	Action       string `json:"action"`
	TargetDigest string `json:"target_digest"`
	FencingToken uint64 `json:"fencing_token"`
	ExpiresAt    string `json:"expires_at"`
}

// VowSign signs a scoped Ed25519 capability token, automatically resolving role,
// module spec SHA-256, target digest, and monotonic fencing token if omitted.
func (e *Engine) VowSign(
	privSeedHex, keyID string,
	role vow.PrincipalRole,
	tenantID, runID, mod, action string,
	targets []string,
	ttlSeconds int64,
	explicitFence uint64,
) (VowSignResult, error) {
	if role == "" {
		k, err := vow.LookupKey(e.ws, keyID)
		if err != nil {
			return VowSignResult{}, err
		}
		role = k.Role
	}
	if ttlSeconds <= 0 {
		ttlSeconds = 300
	}
	specHash := ""
	if strings.TrimSpace(mod) != "" {
		var err error
		specHash, err = e.computeSpecHash(strings.TrimSpace(mod))
		if err != nil {
			return VowSignResult{}, err
		}
	}
	fence := explicitFence
	if fence == 0 && strings.TrimSpace(runID) != "" {
		var err error
		fence, err = vow.IssueNextFence(e.ws, FenceScope(tenantID, runID))
		if err != nil {
			return VowSignResult{}, err
		}
	}
	now := e.nowFn()
	exp := now.Add(time.Duration(ttlSeconds) * time.Second)
	targetDigest := vow.DigestTargets(targets)

	tok := vow.CapabilityToken{
		KeyID:        strings.TrimSpace(keyID),
		Role:         role,
		TenantID:     strings.TrimSpace(tenantID),
		RunID:        strings.TrimSpace(runID),
		Module:       strings.TrimSpace(mod),
		SpecSHA256:   specHash,
		Action:       strings.TrimSpace(action),
		TargetDigest: targetDigest,
		FencingToken: fence,
		IssuedAtNs:   now.UnixNano(),
		ExpiresAtNs:  exp.UnixNano(),
	}
	encoded, signed, err := vow.SignCapability(privSeedHex, tok)
	if err != nil {
		return VowSignResult{}, err
	}
	return VowSignResult{
		Token:        encoded,
		TokenID:      signed.TokenID,
		KeyID:        signed.KeyID,
		Role:         string(signed.Role),
		TenantID:     signed.TenantID,
		RunID:        signed.RunID,
		Module:       signed.Module,
		SpecSHA256:   signed.SpecSHA256,
		Action:       signed.Action,
		TargetDigest: signed.TargetDigest,
		FencingToken: signed.FencingToken,
		ExpiresAt:    exp.Format(time.RFC3339),
	}, nil
}

// VowRevoke appends a key and/or token revocation record.
func (e *Engine) VowRevoke(keyID string, tokenID uint64, reason, actor string) error {
	now := e.nowFn()
	if strings.TrimSpace(keyID) == "" && tokenID == 0 {
		return fmt.Errorf("engine: key_id or token_id is required for revocation")
	}
	if strings.TrimSpace(keyID) != "" {
		if err := vow.RevokeKey(e.ws, keyID, reason, actor, now); err != nil {
			return err
		}
	}
	if tokenID != 0 {
		if err := vow.RevokeToken(e.ws, tokenID, reason, actor, now); err != nil {
			return err
		}
	}
	return nil
}

func (e *Engine) verifyActionCapability(action, mod, refID string, allowedRoles []vow.PrincipalRole, capTokens []string, requireSignedVow bool) error {
	hasTrust, err := vow.HasTrustStore(e.ws)
	if err != nil {
		return err
	}
	if !hasTrust && !requireSignedVow {
		return nil
	}
	now := e.nowFn()
	if err := vow.CheckRevocationFreshness(e.ws, now, vow.DefaultRevocationMaxLag); err != nil {
		return err
	}
	if len(capTokens) == 0 {
		return fmt.Errorf("%w: %s requires capability token", ErrCapabilityRequired, action)
	}
	fenceScope := FenceScope("", "vow-op-"+refID)
	lastFence, err := vow.LastCommittedFence(e.ws, fenceScope)
	if err != nil {
		return err
	}
	specHash := ""
	if strings.TrimSpace(mod) != "" {
		specHash, err = e.computeSpecHash(mod)
		if err != nil {
			return err
		}
	}
	var maxFence uint64
	for _, rawTok := range capTokens {
		tok, err := vow.ParseCapability(rawTok)
		if err != nil {
			return err
		}
		expectedRun := ""
		if tok.RunID != "" {
			expectedRun = refID
		}
		expectedSpec := ""
		if tok.SpecSHA256 != "" && specHash != "" {
			expectedSpec = specHash
		}
		scope := vow.VerifyScope{
			AllowedRoles: allowedRoles,
			RunID:        expectedRun,
			Module:       mod,
			SpecSHA256:   expectedSpec,
			Action:       action,
			MinFencing:   lastFence + 1,
		}
		if err := vow.VerifyCapability(e.ws, tok, scope, now); err != nil {
			return err
		}
		if tok.FencingToken > maxFence {
			maxFence = tok.FencingToken
		}
	}
	if maxFence > 0 {
		return vow.CommitFence(e.ws, fenceScope, maxFence)
	}
	return nil
}

// VerifySignal verifies or rejects a proposed signal, enforcing capability tokens when trust store is enabled.
func (e *Engine) VerifySignal(id string, approve bool, actor string, capTokens []string, requireSignedVow bool) (signal.Entry, error) {
	all, err := signal.LoadAll(e.ws)
	if err != nil {
		return signal.Entry{}, err
	}
	mod := ""
	for _, s := range all {
		if s.ID == id {
			mod = s.Module
			break
		}
	}
	if err := e.verifyActionCapability("verify", mod, id, []vow.PrincipalRole{vow.RoleHuman, vow.RoleVerifier}, capTokens, requireSignedVow); err != nil {
		return signal.Entry{}, err
	}
	return signal.Verify(e.ws, id, approve, actor, e.nowFn())
}

// VerifyNoteWithVow verifies or archives a proposed note, enforcing capability tokens when trust store is enabled.
func (e *Engine) VerifyNoteWithVow(mod, id string, approve bool, actor string, capTokens []string, requireSignedVow bool) (store.Note, error) {
	if err := e.verifyActionCapability("verify", mod, id, []vow.PrincipalRole{vow.RoleHuman, vow.RoleVerifier}, capTokens, requireSignedVow); err != nil {
		return store.Note{}, err
	}
	return e.VerifyNote(mod, id, approve, actor)
}

// ResolveSignal resolves an active red signal, enforcing capability tokens when trust store is enabled.
func (e *Engine) ResolveSignal(id, reason, actor string, humanVerified bool, capTokens []string, requireSignedVow bool) (signal.Entry, error) {
	all, err := signal.LoadAll(e.ws)
	if err != nil {
		return signal.Entry{}, err
	}
	mod := ""
	for _, s := range all {
		if s.ID == id {
			mod = s.Module
			break
		}
	}
	hasTrust, err := vow.HasTrustStore(e.ws)
	if err != nil {
		return signal.Entry{}, err
	}
	if hasTrust || requireSignedVow {
		if err := e.verifyActionCapability("resolve", mod, id, []vow.PrincipalRole{vow.RoleHuman}, capTokens, requireSignedVow); err != nil {
			return signal.Entry{}, err
		}
		humanVerified = true
	}
	return signal.Resolve(e.ws, id, reason, actor, humanVerified, e.nowFn())
}

// CASMemoryRef describes a crystallized memory ref in .alang-cas/refs/memories/.
type CASMemoryRef struct {
	Unit               string `json:"unit"`
	Module             string `json:"module"`
	Epoch              int64  `json:"epoch"`
	HeadHash           string `json:"head_hash"`
	ParentHash         string `json:"parent_hash"`
	UpdatedAtUnixMicro int64  `json:"updated_at_unix_micro"`
}

// CASAuditEntry represents one entry in .alang-cas/audit/log.jsonl.
type CASAuditEntry struct {
	Index              int    `json:"index"`
	TimestampUnixMicro int64  `json:"timestamp_unix_micro"`
	Kind               string `json:"kind"`
	Module             string `json:"module"`
	Unit               string `json:"unit"`
	ObjectHash         string `json:"object_hash"`
	Author             string `json:"author"`
}

// CASStatusResult summarizes the crystallized .alang-cas Merkle-DAG ledger.
type CASStatusResult struct {
	StoreDir    string          `json:"store_dir"`
	Exists      bool            `json:"exists"`
	IntegrityOK bool            `json:"integrity_ok"`
	TreeSize    int             `json:"tree_size"`
	HeadHash    string          `json:"head_hash,omitempty"`
	Memories    []CASMemoryRef  `json:"memories,omitempty"`
	Entries     []CASAuditEntry `json:"entries,omitempty"`
}

// CASStatus reads and verifies the .alang-cas Merkle-DAG store inside WorkspaceFS.
func (e *Engine) CASStatus(storeDir string) (CASStatusResult, error) {
	dir := strings.TrimSpace(storeDir)
	if dir == "" {
		dir = ".alang-cas"
	}
	exists, err := e.ws.Exists(dir)
	if err != nil {
		return CASStatusResult{}, err
	}
	if !exists {
		return CASStatusResult{StoreDir: dir, Exists: false, IntegrityOK: false}, nil
	}

	res := CASStatusResult{
		StoreDir:    dir,
		Exists:      true,
		IntegrityOK: true,
	}

	logPath := path.Join(dir, "audit", "log.jsonl")
	if ok, err := e.ws.Exists(logPath); err == nil && ok {
		raw, err := e.ws.ReadFile(logPath)
		if err != nil {
			return CASStatusResult{}, err
		}
		scanner := bufio.NewScanner(bytes.NewReader(raw))
		for scanner.Scan() {
			line := bytes.TrimSpace(scanner.Bytes())
			if len(line) == 0 {
				continue
			}
			var ent CASAuditEntry
			if err := json.Unmarshal(line, &ent); err != nil {
				res.IntegrityOK = false
				continue
			}
			res.Entries = append(res.Entries, ent)
			res.HeadHash = ent.ObjectHash
			albcOk, _ := e.ws.Exists(path.Join(dir, "objects", ent.ObjectHash+".albc"))
			certOk, _ := e.ws.Exists(path.Join(dir, "certs", ent.ObjectHash+".json"))
			if !albcOk || !certOk {
				res.IntegrityOK = false
			}
		}
		if err := scanner.Err(); err != nil {
			return CASStatusResult{}, err
		}
		res.TreeSize = len(res.Entries)
	}

	memDir := path.Join(dir, "refs", "memories")
	if ok, err := e.ws.Exists(memDir); err == nil && ok {
		files, err := e.ws.ListDir(memDir)
		if err != nil {
			return CASStatusResult{}, err
		}
		for _, f := range files {
			if f.IsDir() || !strings.HasSuffix(f.Name(), ".json") {
				continue
			}
			raw, err := e.ws.ReadFile(path.Join(memDir, f.Name()))
			if err != nil {
				return CASStatusResult{}, err
			}
			var ref CASMemoryRef
			if err := json.Unmarshal(raw, &ref); err != nil {
				res.IntegrityOK = false
				continue
			}
			res.Memories = append(res.Memories, ref)
		}
	}
	return res, nil
}
