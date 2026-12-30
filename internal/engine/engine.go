package engine

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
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
	physpecs "github.com/Lin830326/phycord/specs"
)

const MaxVerifiedNotes = 12

var (
	ErrModuleNotFound      = errors.New("engine: module spec not found")
	ErrModuleMismatch      = errors.New("engine: run module does not match requested module")
	ErrSpecDrift           = errors.New("engine: spec SHA-256 drifted since run initialization")
	ErrNoteNotFound        = errors.New("engine: note id not found")
	ErrCapabilityRequired  = errors.New("engine: valid signed capability token required")
	ErrAdapterNotFound     = errors.New("engine: module adapter not found")
	ErrTenantMismatch      = errors.New("engine: tenant_id mismatch")
	ErrIdempotencyConflict = errors.New("engine: idempotency key reused with conflicting request targets")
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
	var raw []byte
	if exists {
		raw, err = e.ws.ReadFile(p)
		if err != nil {
			return "", err
		}
	} else {
		// Fall back to embedded official specs when the workspace has no custom specs/.
		raw, err = fs.ReadFile(physpecs.BuiltinFS, fmt.Sprintf("modules/%s/policy.alang", mod))
		if err != nil {
			return "", fmt.Errorf("%w: %s", ErrModuleNotFound, mod)
		}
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

// ListModules scans specs/modules/ and specs/certs/ (plus embedded built-in defaults)
// to return available modules and metadata.
func (e *Engine) ListModules() ([]ModuleInfo, error) {
	var out []ModuleInfo
	seen := make(map[string]bool)

	exists, err := e.ws.Exists("specs/modules")
	if err != nil {
		return nil, err
	}
	if exists {
		entries, err := e.ws.ListDir("specs/modules")
		if err != nil {
			return nil, err
		}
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
				if _, berr := fs.Stat(physpecs.BuiltinFS, fmt.Sprintf("modules/%s/RUNBOOK.md", name)); berr == nil {
					rbPath = "builtin:specs/modules/" + name + "/RUNBOOK.md"
				} else {
					rbPath = ""
				}
			}
			cPath := moduleCertPath(name)
			hasCert, _ := e.ws.Exists(cPath)
			if !hasCert {
				if _, berr := fs.Stat(physpecs.BuiltinFS, fmt.Sprintf("certs/%s.cert.json", name)); berr == nil {
					hasCert = true
					cPath = "builtin:specs/certs/" + name + ".cert.json"
				} else {
					cPath = ""
				}
			}
			_, hasAdapter := e.registry.Get(name)
			seen[name] = true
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
	}

	// Merge embedded official dimension modules not overridden by the workspace so new projects work without copying specs/.
	if builtinEntries, berr := fs.ReadDir(physpecs.BuiltinFS, "modules"); berr == nil {
		for _, entry := range builtinEntries {
			if !entry.IsDir() {
				continue
			}
			name := entry.Name()
			if seen[name] || store.ValidateID(name) != nil {
				continue
			}
			hash, err := e.computeSpecHash(name)
			if err != nil {
				continue
			}
			rbPath := ""
			if _, err := fs.Stat(physpecs.BuiltinFS, fmt.Sprintf("modules/%s/RUNBOOK.md", name)); err == nil {
				rbPath = "builtin:specs/modules/" + name + "/RUNBOOK.md"
			}
			cPath := ""
			hasCert := false
			if _, err := fs.Stat(physpecs.BuiltinFS, fmt.Sprintf("certs/%s.cert.json", name)); err == nil {
				hasCert = true
				cPath = "builtin:specs/certs/" + name + ".cert.json"
			}
			_, hasAdapter := e.registry.Get(name)
			seen[name] = true
			out = append(out, ModuleInfo{
				Name:         name,
				InitialState: e.initialStateForModule(name),
				PolicyPath:   "builtin:specs/modules/" + name + "/policy.alang",
				RunbookPath:  rbPath,
				SpecSHA256:   hash,
				CertPath:     cPath,
				HasCert:      hasCert,
				HasAdapter:   hasAdapter,
			})
		}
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
	Module              string                 `json:"module"`
	RunID               string                 `json:"run_id,omitempty"`
	CurrentStage        string                 `json:"current_stage"`
	ActionableChecklist []string               `json:"actionable_checklist,omitempty"`
	CompletedStageSteps []string               `json:"completed_stage_steps,omitempty"`
	StageGuidance       string                 `json:"stage_guidance"`
	SpecSHA256          string                 `json:"spec_sha256"`
	SpecDrifted         bool                   `json:"spec_drifted"`
	VerifiedNotes       []store.Note           `json:"verified_notes,omitempty"`
	ProposedNotes       []store.Note           `json:"proposed_notes,omitempty"`
	Signals             []signal.TargetSummary `json:"signals,omitempty"`
	Run                 *store.RunState        `json:"run,omitempty"`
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

// Focus returns the minimal, sparse-activated context for the current stage (history omitted by default to save tokens).
func (e *Engine) Focus(mod, runID string) (FocusResult, error) {
	return e.FocusWithOptions(mod, runID, false)
}

// FocusWithOptions returns sparse-activated stage context; set verbose=true to include full Run.History.
func (e *Engine) FocusWithOptions(mod, runID string, verbose bool) (FocusResult, error) {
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
	resolvedRunID := ""
	var completedSteps []string
	var checklist []string

	if activeRun != nil {
		resolvedRunID = activeRun.RunID
		stage = activeRun.State
		specDrifted = activeRun.SpecSHA256 != currentHash
		if activeRun.StageSteps != nil && len(activeRun.StageSteps[stage]) > 0 {
			completedSteps = append([]string(nil), activeRun.StageSteps[stage]...)
		}
		for _, td := range activeRun.RunTodos {
			checklist = append(checklist, "[RUN_TODO] "+td)
		}
	}

	guidance := ""
	rbPath := moduleRunbookPath(mod)
	if ok, _ := e.ws.Exists(rbPath); ok {
		rbBytes, err := e.ws.ReadFile(rbPath)
		if err == nil {
			guidance = extractStageSection(string(rbBytes), stage)
		}
	} else if rbBytes, berr := fs.ReadFile(physpecs.BuiltinFS, fmt.Sprintf("modules/%s/RUNBOOK.md", mod)); berr == nil {
		guidance = extractStageSection(string(rbBytes), stage)
	}

	allNotes, err := e.store.LoadNotes(mod)
	if err != nil {
		return FocusResult{}, err
	}
	var verifiedNotes []store.Note
	var proposedNotes []store.Note
	for _, n := range allNotes {
		stageMatches := n.Stage == "" || n.Stage == stage
		switch n.Status {
		case store.NoteVerified:
			verifiedNotes = append(verifiedNotes, n)
			if stageMatches {
				checklist = append(checklist, "[VERIFIED] "+n.Content)
			}
		case store.NoteProposed:
			proposedNotes = append(proposedNotes, n)
			if stageMatches {
				checklist = append(checklist, "[UNVERIFIED] "+n.Content)
			}
		}
	}

	sigs, err := signal.SenseWithTopology(e.ws, mod, e.nowFn(), epistemic.DefaultMaxHops)
	if err != nil {
		return FocusResult{}, err
	}

	var runOut *store.RunState
	if activeRun != nil {
		cp := *activeRun
		if !verbose {
			cp.History = nil
		}
		runOut = &cp
	}

	return FocusResult{
		Module:              mod,
		RunID:               resolvedRunID,
		CurrentStage:        stage,
		ActionableChecklist: checklist,
		CompletedStageSteps: completedSteps,
		StageGuidance:       guidance,
		SpecSHA256:          currentHash,
		SpecDrifted:         specDrifted,
		VerifiedNotes:       verifiedNotes,
		ProposedNotes:       proposedNotes,
		Signals:             sigs,
		Run:                 runOut,
	}, nil
}

// RecordStageStep records a completed sub-step inside the run's current stage so subsequent sessions never re-run drain/backup.
func (e *Engine) RecordStageStep(runID, stepName string) (store.RunState, error) {
	stepName = strings.TrimSpace(stepName)
	if stepName == "" {
		return store.RunState{}, fmt.Errorf("engine: step name must not be empty")
	}
	run, err := e.store.LoadRun(strings.TrimSpace(runID))
	if err != nil {
		return store.RunState{}, err
	}
	if run.StageSteps == nil {
		run.StageSteps = map[string][]string{}
	}
	already := false
	for _, existing := range run.StageSteps[run.State] {
		if existing == stepName {
			already = true
			break
		}
	}
	if !already {
		run.StageSteps[run.State] = append(run.StageSteps[run.State], stepName)
	}
	run.UpdatedAt = e.nowFn()
	if err := e.store.SaveRunCAS(run.Version, run); err != nil {
		return store.RunState{}, err
	}
	run.Version++
	return run, nil
}

// AddRunTodo records an immediate run-scoped policy or checklist item (no human review delay; scoped strictly to this run).
func (e *Engine) AddRunTodo(runID, todo string) (store.RunState, error) {
	todo = strings.TrimSpace(todo)
	if len([]rune(todo)) < 3 {
		return store.RunState{}, fmt.Errorf("engine: run todo must be at least 3 characters")
	}
	run, err := e.store.LoadRun(strings.TrimSpace(runID))
	if err != nil {
		return store.RunState{}, err
	}
	for _, existing := range run.RunTodos {
		if existing == todo {
			return run, nil
		}
	}
	run.RunTodos = append(run.RunTodos, todo)
	run.UpdatedAt = e.nowFn()
	if err := e.store.SaveRunCAS(run.Version, run); err != nil {
		return store.RunState{}, err
	}
	run.Version++
	return run, nil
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
	Module           string         `json:"module,omitempty"`
	VerifierAttested bool           `json:"verifier_attested,omitempty"`
	CapabilityTokens []string       `json:"capability_tokens,omitempty"`
	RequireSignedVow bool           `json:"require_signed_vow,omitempty"`
	IdempotencyKey   string         `json:"idempotency_key,omitempty"`
	Targets          []string       `json:"targets,omitempty"`
	TenantID         string         `json:"tenant_id,omitempty"`
	ParamsJSON       map[string]any `json:"params_json,omitempty"`
}

type GateResult struct {
	Ok                  bool           `json:"ok"`
	Error               string         `json:"error,omitempty"`
	RuleErrors          []string       `json:"rule_errors,omitempty"`
	MissingFlags        []string       `json:"missing_flags,omitempty"`
	Effects             []string       `json:"effects,omitempty"`
	BlockingRedSignals  int64          `json:"blocking_red_signals"`
	UpstreamRedSignals  int64          `json:"upstream_red_signals,omitempty"`
	BlockingChains      [][]string     `json:"blocking_chains,omitempty"`
	SeismicFieldPPM     int64          `json:"seismic_field_ppm,omitempty"`
	SeismicContributors []string       `json:"seismic_contributors,omitempty"`
	CO2ConcentrationPPM int64          `json:"co2_concentration_ppm,omitempty"`
	Replayed            bool           `json:"replayed,omitempty"`
	Run                 store.RunState `json:"run"`
}

func (e *Engine) resolveCapabilityTokenString(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.HasPrefix(trimmed, "phcap_v1_") {
		return trimmed, nil
	}
	candPath := strings.TrimPrefix(trimmed, "@")
	if b, err := e.ws.ReadFile(candPath); err == nil {
		return strings.TrimSpace(string(b)), nil
	}
	// Only allow reading real paths inside the workspace root (e.ws.RootDir()), blocking HTTP / MCP traversal to external files.
	if filepath.IsAbs(candPath) {
		rootAbs, errR := filepath.Abs(e.ws.RootDir())
		candAbs, errC := filepath.Abs(candPath)
		if errR == nil && errC == nil {
			if rel, errRel := filepath.Rel(rootAbs, candAbs); errRel == nil && rel != "." && !strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel) {
				if b, err := e.ws.ReadFile(filepath.ToSlash(rel)); err == nil {
					return strings.TrimSpace(string(b)), nil
				}
			}
		}
	}
	return trimmed, nil
}

func inferMissingGateFlags(action string, merged map[string]any) []string {
	reqMap := map[string][]string{
		"pass_tests":  {"tests_passed"},
		"pass_ci":     {"ci_green", "head_sha_matched"},
		"deploy_prod": {"human_signoff", "maintenance_approved", "traffic_drained", "backup_verified"},
		"rollback_prod": {"snapshot_available", "deploy_failed_or_aborted"},
		"apply_infra": {"human_signoff", "verifier_attested", "maintenance_approved", "backup_verified"},
		"publish_dw":  {"human_signoff", "verifier_attested", "backup_snapshot_ready"},
	}
	keys, ok := reqMap[action]
	if !ok {
		return nil
	}
	var missing []string
	for _, k := range keys {
		if !module.BoolParam(merged, k) {
			missing = append(missing, "--"+strings.ReplaceAll(k, "_", "-"))
		}
	}
	return missing
}

type gateIdempotentEnvelope struct {
	TargetDigest string     `json:"target_digest,omitempty"`
	Result       GateResult `json:"result"`
}

func scopedGateIdempotencyKey(tenantID, moduleName, runID, action, rawKey string) string {
	return fmt.Sprintf("gate_v3:%s:%s:%s:%s:%s",
		strings.TrimSpace(tenantID),
		strings.TrimSpace(moduleName),
		strings.TrimSpace(runID),
		strings.TrimSpace(action),
		strings.TrimSpace(rawKey),
	)
}

func mergeGateParams(p GateParams) map[string]any {
	m := make(map[string]any, len(p.ParamsJSON)+16)
	for k, v := range p.ParamsJSON {
		m[k] = v
	}
	setIfAbsent := func(k string, v any) {
		if _, exists := m[k]; !exists {
			m[k] = v
		}
	}
	setExplicitBool := func(k string, v bool) {
		if v {
			m[k] = true
		} else {
			setIfAbsent(k, false)
		}
	}
	setExplicitBool("tests_passed", p.TestsPassed)
	if p.FailedTests != 0 {
		m["failed_tests"] = p.FailedTests
	} else {
		setIfAbsent("failed_tests", int64(0))
	}
	setExplicitBool("ci_green", p.CIGreen)
	setExplicitBool("head_sha_matched", p.HeadSHAMatched)
	setExplicitBool("human_signoff", p.HumanSignoff)
	setExplicitBool("maintenance_approved", p.MaintenanceApproved)
	setExplicitBool("traffic_drained", p.TrafficDrained)
	setExplicitBool("backup_verified", p.BackupVerified)
	setExplicitBool("snapshot_available", p.SnapshotAvailable)
	setExplicitBool("deploy_failed_or_aborted", p.DeployFailedOrAborted)
	setExplicitBool("artifacts_valid", p.ArtifactsValid)
	if p.Attempt != 0 {
		m["attempt"] = p.Attempt
	}
	if p.MaxAttempts != 0 {
		m["max_attempts"] = p.MaxAttempts
	}
	setExplicitBool("requires_human_signoff", p.RequiresHumanSignoff)
	setExplicitBool("verifier_attested", p.VerifierAttested)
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

// Gate evaluates the deterministic A-Lang state machine, target-scoped red-shield
// & Golden-Mole seismic blast radius, Termite CO2 backpressure, zero-trust Ed25519
// capability tokens, scoped idempotency, and atomic CAS+Fencing commit.
func (e *Engine) Gate(runID, action string, params GateParams) (GateResult, error) {
	// 1. Load the Run first and verify Module and TenantID to prevent cross-tenant / cross-Run idempotency key collision leaks.
	run, err := e.store.LoadRun(runID)
	if err != nil {
		return GateResult{}, err
	}
	if reqMod := strings.TrimSpace(params.Module); reqMod != "" && reqMod != run.Module {
		return GateResult{
			Ok:         false,
			Error:      "module_mismatch",
			RuleErrors: []string{fmt.Sprintf("run %q belongs to module %q, not %q", run.RunID, run.Module, reqMod)},
			Run:        run,
		}, fmt.Errorf("%w: run %q belongs to module %q, not %q", ErrModuleMismatch, run.RunID, run.Module, reqMod)
	}
	if reqTenant := strings.TrimSpace(params.TenantID); reqTenant != "" && run.TenantID != "" && reqTenant != run.TenantID {
		return GateResult{
			Ok:    false,
			Run:   run,
			Error: "tenant_mismatch",
		}, fmt.Errorf("%w: run tenant=%q request=%q", ErrTenantMismatch, run.TenantID, reqTenant)
	}

	idemKey := strings.TrimSpace(params.IdempotencyKey)
	scopedIdemKey := ""
	if idemKey != "" {
		scopedIdemKey = scopedGateIdempotencyKey(run.TenantID, run.Module, run.RunID, action, idemKey)
		raw, found, err := e.store.LoadIdempotent(scopedIdemKey)
		if err != nil {
			return GateResult{}, err
		}
		if found {
			var env gateIdempotentEnvelope
			if err := json.Unmarshal(raw, &env); err == nil && env.Result.Run.RunID != "" {
				if len(params.Targets) > 0 && env.TargetDigest != "" && vow.DigestTargets(params.Targets) != env.TargetDigest {
					return GateResult{
						Ok:    false,
						Run:   run,
						Error: "idempotency_parameter_mismatch",
					}, ErrIdempotencyConflict
				}
				env.Result.Replayed = true
				return env.Result, nil
			}
			var cached GateResult
			if err := json.Unmarshal(raw, &cached); err != nil {
				return GateResult{}, fmt.Errorf("engine: decode idempotent gate result: %w", err)
			}
			cached.Replayed = true
			return cached, nil
		}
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
	// Target subgraph pruning + termite depth-adaptive radius + golden-mole seismic wavefield scan.
	blockRep, err := signal.CountBlockingForTargets(e.ws, run.Module, params.Targets, now, 0)
	if err != nil {
		return GateResult{}, err
	}
	directReds := blockRep.DirectReds
	upstreamReds := blockRep.UpstreamReds
	filteredChains := filterChainsForTargets(blockRep.BlockingChains, params.Targets)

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
		if !hasTrust {
			msg := fmt.Sprintf("workspace has no .phycord/trust/keys.json; action %q requires signed capability token for %v — ask a human operator to run phycord keygen first", action, reqRoles)
			return GateResult{
				Ok:                 false,
				Error:              "trust_store_required",
				RuleErrors:         []string{msg},
				BlockingRedSignals: directReds,
				UpstreamRedSignals: upstreamReds,
				BlockingChains:     filteredChains,
				Run:                run,
			}, fmt.Errorf("%w: %s", ErrCapabilityRequired, msg)
		}
		if err := vow.CheckRevocationFreshness(e.ws, now, vow.DefaultRevocationMaxLag); err != nil {
			return GateResult{
				Ok:                 false,
				Error:              "revocation_stream_stale",
				RuleErrors:         []string{err.Error()},
				BlockingRedSignals: directReds,
				UpstreamRedSignals: upstreamReds,
				BlockingChains:     filteredChains,
				Run:                run,
			}, err
		}
		if len(params.CapabilityTokens) == 0 {
			return GateResult{
				Ok:                 false,
				Error:              "capability_token_required",
				RuleErrors:         []string{fmt.Sprintf("missing capability token for required role %v (sign with: phycord sign-vow --module %s --run-id %s --action %s)", reqRoles, run.Module, run.RunID, action)},
				BlockingRedSignals: directReds,
				UpstreamRedSignals: upstreamReds,
				BlockingChains:     filteredChains,
				Run:                run,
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
			resolvedTok, _ := e.resolveCapabilityTokenString(rawTok)
			tok, err := vow.ParseCapability(resolvedTok)
			if err != nil {
				return GateResult{
					Ok:                 false,
					Error:              "invalid_capability_token",
					RuleErrors:         []string{err.Error() + " (hint: pass phcap_v1_... string or a readable token file path)"},
					BlockingRedSignals: directReds,
					UpstreamRedSignals: upstreamReds,
					BlockingChains:     filteredChains,
					Run:                run,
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
			Error:              stepOut.Error,
			RuleErrors:         stepOut.RuleErrors,
			MissingFlags:       inferMissingGateFlags(action, mergedParams),
			BlockingRedSignals: directReds,
			UpstreamRedSignals: upstreamReds,
			BlockingChains:     filteredChains,
			Run:                run,
		}, nil
	}

	if stepOut.Irreversible && (directReds > 0 || upstreamReds > 0) {
		errCode := "blocking_red_signals_present"
		if directReds == 0 && upstreamReds > 0 {
			errCode = "upstream_red_signals_present"
		}
		return GateResult{
			Ok:                  false,
			Run:                 run,
			Error:               errCode,
			RuleErrors:          []string{errCode},
			BlockingRedSignals:  directReds,
			UpstreamRedSignals:  upstreamReds,
			BlockingChains:      filteredChains,
			SeismicFieldPPM:     blockRep.MaxSeismicFieldPPM,
			SeismicContributors: blockRep.SeismicContributors,
			CO2ConcentrationPPM: blockRep.MaxCO2PPM,
		}, nil
	}

	// Golden-mole low-frequency seismic constructive resonance hard block (isolates irreversible operations when multipath downstream micro-seismics reach 800,000 PPM).
	if stepOut.Irreversible && blockRep.SeismicQuarantined {
		return GateResult{
			Ok:                  false,
			Run:                 run,
			Error:               "seismic_resonance_quarantine",
			RuleErrors:          []string{"golden_mole_seismic_resonance_guard"},
			BlockingRedSignals:  directReds,
			UpstreamRedSignals:  upstreamReds,
			BlockingChains:      filteredChains,
			SeismicFieldPPM:     blockRep.MaxSeismicFieldPPM,
			SeismicContributors: blockRep.SeismicContributors,
			CO2ConcentrationPPM: blockRep.MaxCO2PPM,
		}, nil
	}

	// Termite CO2 chamber asphyxiation backpressure block (>= 850,000 PPM).
	if stepOut.Irreversible && blockRep.CO2Suffocated {
		return GateResult{
			Ok:                  false,
			Run:                 run,
			Error:               "termite_co2_backpressure",
			RuleErrors:          []string{"termite_co2_suffocation_guard"},
			BlockingRedSignals:  directReds,
			UpstreamRedSignals:  upstreamReds,
			BlockingChains:      filteredChains,
			SeismicFieldPPM:     blockRep.MaxSeismicFieldPPM,
			SeismicContributors: blockRep.SeismicContributors,
			CO2ConcentrationPPM: blockRep.MaxCO2PPM,
		}, nil
	}

	// Atomic commit phase: serialize with cross-process lock and execute SaveRunCAS first, then CommitFence and SaveIdempotent only on success,
	// eliminating the bug where a CAS conflict prematurely advances fencing.json and permanently burns human-signed credentials.
	prevState := run.State
	candidateRun := run
	if needsVow && maxFence > 0 {
		candidateRun.LastCommittedFence = maxFence
	}
	candidateRun.State = stepOut.NextState
	candidateRun.PassedGates = stepOut.PassedGates
	candidateRun.PassedRules = stepOut.PassedRules
	candidateRun.LoopCounts = stepOut.LoopCounts
	// When rework transitions back to an earlier stage, clear completed substeps for the target stage to avoid stale records.
	if run.StageSteps != nil {
		clonedSteps := make(map[string][]string, len(run.StageSteps))
		for k, v := range run.StageSteps {
			clonedSteps[k] = append([]string(nil), v...)
		}
		revisited := false
		for _, h := range run.History {
			if h.From == stepOut.NextState || h.To == stepOut.NextState {
				revisited = true
				break
			}
		}
		if revisited {
			delete(clonedSteps, stepOut.NextState)
		}
		candidateRun.StageSteps = clonedSteps
	}
	candidateRun.History = append(append([]store.HistoryItem(nil), run.History...), store.HistoryItem{
		From:      prevState,
		To:        stepOut.NextState,
		Action:    action,
		Effects:   stepOut.Effects,
		Timestamp: now,
	})
	candidateRun.UpdatedAt = now

	var committedRes GateResult
	commitErr := e.ws.WithLock("gate_commit", func() error {
		if needsVow && maxFence > 0 {
			curFence, err := vow.LastCommittedFence(e.ws, fenceScope)
			if err != nil {
				return err
			}
			if maxFence <= curFence {
				return fmt.Errorf("%w: scope=%q token=%d last_committed=%d", vow.ErrFencingRegression, fenceScope, maxFence, curFence)
			}
		}

		// Execute MVCC CAS first; return immediately on ErrCASConflict without burning the fencing watermark.
		if err := e.store.SaveRunCAS(run.Version, candidateRun); err != nil {
			return err
		}
		candidateRun.Version = run.Version + 1

		if needsVow && maxFence > 0 {
			if err := vow.CommitFence(e.ws, fenceScope, maxFence); err != nil {
				return err
			}
		}

		committedRes = GateResult{
			Ok:                  true,
			Run:                 candidateRun,
			Effects:             stepOut.Effects,
			BlockingRedSignals:  directReds,
			UpstreamRedSignals:  upstreamReds,
			BlockingChains:      filteredChains,
			SeismicFieldPPM:     blockRep.MaxSeismicFieldPPM,
			SeismicContributors: blockRep.SeismicContributors,
			CO2ConcentrationPPM: blockRep.MaxCO2PPM,
		}
		if scopedIdemKey != "" {
			env := gateIdempotentEnvelope{
				TargetDigest: vow.DigestTargets(params.Targets),
				Result:       committedRes,
			}
			raw, merr := json.Marshal(env)
			if merr != nil {
				return merr
			}
			if err := e.store.SaveIdempotent(scopedIdemKey, raw); err != nil {
				return err
			}
		}
		return nil
	})
	if commitErr != nil {
		if errors.Is(commitErr, vow.ErrFencingRegression) {
			return GateResult{
				Ok:                  false,
				Run:                 run,
				Error:               "fencing_regression",
				RuleErrors:          []string{commitErr.Error()},
				BlockingRedSignals:  directReds,
				UpstreamRedSignals:  upstreamReds,
				BlockingChains:      filteredChains,
				SeismicFieldPPM:     blockRep.MaxSeismicFieldPPM,
				SeismicContributors: blockRep.SeismicContributors,
				CO2ConcentrationPPM: blockRep.MaxCO2PPM,
			}, commitErr
		}
		return GateResult{}, commitErr
	}
	return committedRes, nil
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
	return e.ProposeNoteWithMeta(mod, content, "", "")
}

// ProposeNoteWithMeta records a proposed procedural note optionally bound to a specific stage or gate action.
func (e *Engine) ProposeNoteWithMeta(mod, content, stage, action string) (store.Note, error) {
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
		Stage:     strings.TrimSpace(stage),
		Action:    strings.TrimSpace(action),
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
	if !hasTrust && requireSignedVow {
		return fmt.Errorf("%w: workspace has no .phycord/trust/keys.json; initialize trust keys via phycord keygen first (required for action=%q run-id=%q)", ErrCapabilityRequired, action, refID)
	}
	now := e.nowFn()
	if err := vow.CheckRevocationFreshness(e.ws, now, vow.DefaultRevocationMaxLag); err != nil {
		return err
	}
	if len(capTokens) == 0 {
		return fmt.Errorf("%w: %s requires capability token (sign with: phycord sign-vow --module %s --run-id %s --action %s)", ErrCapabilityRequired, action, mod, refID, action)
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
		resolvedTok, _ := e.resolveCapabilityTokenString(rawTok)
		tok, err := vow.ParseCapability(resolvedTok)
		if err != nil {
			return fmt.Errorf("%w (hint: pass phcap_v1_... string or readable token file path)", err)
		}
		if tok.TenantID != "" {
			return fmt.Errorf("%w: token tenant_id %q unexpected for non-tenant action", vow.ErrScopeMismatch, tok.TenantID)
		}
		if refID != "" && tok.RunID == "" {
			return fmt.Errorf("%w: capability token missing run_id binding (want %q)", vow.ErrScopeMismatch, refID)
		}
		if specHash != "" && tok.SpecSHA256 == "" {
			return fmt.Errorf("%w: capability token missing spec_sha256 binding", vow.ErrScopeMismatch)
		}
		scope := vow.VerifyScope{
			AllowedRoles: allowedRoles,
			RunID:        refID,
			Module:       mod,
			SpecSHA256:   specHash,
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
	MerkleRoot  string          `json:"merkle_root,omitempty"`
	Memories    []CASMemoryRef  `json:"memories,omitempty"`
	Entries     []CASAuditEntry `json:"entries,omitempty"`
}

func isValidSHA256Hex(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
		if !isHex {
			return false
		}
	}
	return true
}

// computeRFC6962Root computes the binary Merkle Tree root hash for verifiable logs according to RFC-6962.
func computeRFC6962Root(leaves [][]byte) string {
	if len(leaves) == 0 {
		empty := sha256.Sum256(nil)
		return hex.EncodeToString(empty[:])
	}
	hashes := make([][32]byte, len(leaves))
	for i, leaf := range leaves {
		buf := make([]byte, 1+len(leaf))
		buf[0] = 0x00
		copy(buf[1:], leaf)
		hashes[i] = sha256.Sum256(buf)
	}
	var split func(list [][32]byte) [32]byte
	split = func(list [][32]byte) [32]byte {
		if len(list) == 1 {
			return list[0]
		}
		k := 1
		for (k << 1) < len(list) {
			k <<= 1
		}
		left := split(list[:k])
		right := split(list[k:])
		var buf [65]byte
		buf[0] = 0x01
		copy(buf[1:33], left[:])
		copy(buf[33:65], right[:])
		return sha256.Sum256(buf[:])
	}
	root := split(hashes)
	return hex.EncodeToString(root[:])
}

func verifyALBCBlob(raw []byte, expectedObjectHashHex string) bool {
	const albcHeaderSize = 44
	if len(raw) < albcHeaderSize || string(raw[0:4]) != "ALBC" {
		return false
	}
	ver := binary.LittleEndian.Uint16(raw[4:6])
	if ver != 2 {
		return false
	}
	payloadLen := binary.LittleEndian.Uint32(raw[8:12])
	if uint64(albcHeaderSize)+uint64(payloadLen) != uint64(len(raw)) {
		return false
	}
	bodySum := sha256.Sum256(raw[albcHeaderSize:])
	if !bytes.Equal(bodySum[:], raw[12:44]) {
		return false
	}
	return strings.EqualFold(hex.EncodeToString(bodySum[:]), expectedObjectHashHex)
}

// CASStatus reads and cryptographically verifies the .alang-cas Merkle-DAG store
// inside WorkspaceFS (index monotonicity, ALBC v2 SHA-256 object integrity, parseable certs, memory ref linkage, and RFC-6962 root).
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
	seenObjectHashes := make(map[string]bool)

	logPath := path.Join(dir, "audit", "log.jsonl")
	if ok, err := e.ws.Exists(logPath); err == nil && ok {
		raw, err := e.ws.ReadFile(logPath)
		if err != nil {
			return CASStatusResult{}, err
		}
		var rawLeaves [][]byte
		expectedIdx := 0
		scanner := bufio.NewScanner(bytes.NewReader(raw))
		scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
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
			if ent.Index != expectedIdx || !isValidSHA256Hex(ent.ObjectHash) {
				res.IntegrityOK = false
			}
			expectedIdx++
			seenObjectHashes[strings.ToLower(ent.ObjectHash)] = true
			rawLeaves = append(rawLeaves, append([]byte(nil), line...))
			res.Entries = append(res.Entries, ent)
			res.HeadHash = ent.ObjectHash

			albcBytes, albcErr := e.ws.ReadFile(path.Join(dir, "objects", ent.ObjectHash+".albc"))
			certBytes, certErr := e.ws.ReadFile(path.Join(dir, "certs", ent.ObjectHash+".json"))
			if albcErr != nil || !verifyALBCBlob(albcBytes, ent.ObjectHash) || certErr != nil || len(certBytes) == 0 || !json.Valid(certBytes) {
				res.IntegrityOK = false
			}
		}
		if err := scanner.Err(); err != nil {
			return CASStatusResult{}, err
		}
		res.TreeSize = len(res.Entries)
		if len(rawLeaves) > 0 {
			res.MerkleRoot = computeRFC6962Root(rawLeaves)
		}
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
			if !isValidSHA256Hex(ref.HeadHash) || (len(seenObjectHashes) > 0 && !seenObjectHashes[strings.ToLower(ref.HeadHash)]) {
				res.IntegrityOK = false
			} else if albcBytes, albcErr := e.ws.ReadFile(path.Join(dir, "objects", ref.HeadHash+".albc")); albcErr != nil || !verifyALBCBlob(albcBytes, ref.HeadHash) {
				res.IntegrityOK = false
			}
			res.Memories = append(res.Memories, ref)
		}
	}
	return res, nil
}
