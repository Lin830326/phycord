package mcpserver

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
)

const (
	MCPProtocolVersion = "2024-11-05"
	maxFrameBytes      = 16 * 1024 * 1024
)

// Service defines the domain operations exposed over both stdio MCP and HTTP.
// Phase 2 injects the real Engine-backed implementation.
type Service interface {
	ListModules(ctx context.Context, req ModulesRequest) (any, error)
	InitRun(ctx context.Context, req InitRunRequest) (any, error)
	Focus(ctx context.Context, req FocusRequest) (any, error)
	Sense(ctx context.Context, req SenseRequest) (any, error)
	Pending(ctx context.Context, req PendingRequest) (any, error)
	Gate(ctx context.Context, req GateRequest) (any, error)
	Mark(ctx context.Context, req MarkRequest) (any, error)
	ProposeNote(ctx context.Context, req NoteRequest) (any, error)
	Verify(ctx context.Context, req VerifyRequest) (any, error)
	Resolve(ctx context.Context, req ResolveRequest) (any, error)
	VowKeygen(ctx context.Context, req VowKeygenRequest) (any, error)
	VowSign(ctx context.Context, req VowSignRequest) (any, error)
	VowRevoke(ctx context.Context, req VowRevokeRequest) (any, error)
	CASStatus(ctx context.Context, req CASStatusRequest) (any, error)
	Navigate(ctx context.Context, req NavigateRequest) (any, error)
}

type ModulesRequest struct {
	Workspace string `json:"workspace,omitempty"`
}

type InitRunRequest struct {
	Workspace string `json:"workspace,omitempty"`
	Module    string `json:"module"`
	RunID     string `json:"run_id,omitempty"`
	TenantID  string `json:"tenant_id,omitempty"`
}

type FocusRequest struct {
	Workspace string `json:"workspace,omitempty"`
	Module    string `json:"module"`
	RunID     string `json:"run_id,omitempty"`
	Verbose   bool   `json:"verbose,omitempty"`
}

type SenseRequest struct {
	Workspace string `json:"workspace,omitempty"`
	Module    string `json:"module"`
	MaxHops   int    `json:"max_hops,omitempty"`
}

type PendingRequest struct {
	Workspace string `json:"workspace,omitempty"`
	Module    string `json:"module"`
}

type GateRequest struct {
	Workspace        string         `json:"workspace,omitempty"`
	Module           string         `json:"module,omitempty"`
	RunID            string         `json:"run_id"`
	Action           string         `json:"action"`
	IdempotencyKey   string         `json:"idempotency_key,omitempty"`
	TenantID         string         `json:"tenant_id,omitempty"`
	CapabilityTokens []string       `json:"capability_tokens,omitempty"`
	RequireSignedVow *bool          `json:"require_signed_vow,omitempty"`
	Targets          []string       `json:"targets,omitempty"`
	Params           map[string]any `json:"params,omitempty"`
}

// UnmarshalJSON decodes GateRequest while merging any extra top-level fields into Params.
func (g *GateRequest) UnmarshalJSON(data []byte) error {
	type alias GateRequest
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	known := map[string]bool{
		"workspace": true, "module": true,
		"run_id": true, "action": true, "idempotency_key": true,
		"tenant_id": true, "capability_tokens": true, "require_signed_vow": true,
		"targets": true, "params": true,
	}
	merged := make(map[string]any)
	for k, v := range raw {
		if !known[k] {
			merged[k] = v
		}
	}
	for k, v := range a.Params {
		merged[k] = v
	}
	*g = GateRequest(a)
	if len(merged) > 0 {
		g.Params = merged
	}
	return nil
}

type MarkRequest struct {
	Workspace        string   `json:"workspace,omitempty"`
	Module           string   `json:"module"`
	RunID            string   `json:"run_id,omitempty"`
	Step             string   `json:"step,omitempty"`
	FromTarget       string   `json:"from_target,omitempty"`
	Target           string   `json:"target"`
	Channel          string   `json:"channel,omitempty"`
	Symbol           string   `json:"symbol"`
	Until            string   `json:"until,omitempty"`
	Note             string   `json:"note,omitempty"`
	Actor            string   `json:"actor,omitempty"`
	HumanVerified    bool     `json:"human_verified,omitempty"`
	EvidenceHash     string   `json:"evidence_hash,omitempty"`
	EpistemicTier    string   `json:"epistemic_tier,omitempty"`
	CapabilityTokens []string `json:"capability_tokens,omitempty"`
	RequireSignedVow bool     `json:"require_signed_vow,omitempty"`
}

type NoteRequest struct {
	Workspace string `json:"workspace,omitempty"`
	Module    string `json:"module"`
	Content   string `json:"content"`
	Stage     string `json:"stage,omitempty"`
	Action    string `json:"action,omitempty"`
	RunID     string `json:"run_id,omitempty"`
	RunTodo   bool   `json:"run_todo,omitempty"`
}

type VerifyRequest struct {
	Workspace        string   `json:"workspace,omitempty"`
	Kind             string   `json:"kind"`
	ID               string   `json:"id"`
	Module           string   `json:"module,omitempty"`
	Approve          *bool    `json:"approve,omitempty"`
	Actor            string   `json:"actor,omitempty"`
	CapabilityTokens []string `json:"capability_tokens,omitempty"`
	RequireSignedVow bool     `json:"require_signed_vow,omitempty"`
}

type ResolveRequest struct {
	Workspace        string   `json:"workspace,omitempty"`
	ID               string   `json:"id"`
	Reason           string   `json:"reason"`
	Actor            string   `json:"actor,omitempty"`
	HumanVerified    bool     `json:"human_verified,omitempty"`
	CapabilityTokens []string `json:"capability_tokens,omitempty"`
	RequireSignedVow bool     `json:"require_signed_vow,omitempty"`
}

type VowKeygenRequest struct {
	Workspace string `json:"workspace,omitempty"`
	KeyID     string `json:"key_id"`
	Role      string `json:"role"`
	Actor     string `json:"actor,omitempty"`
}

type VowSignRequest struct {
	Workspace      string   `json:"workspace,omitempty"`
	PrivateSeedHex string   `json:"private_seed_hex"`
	KeyID          string   `json:"key_id"`
	Role           string   `json:"role"`
	TenantID       string   `json:"tenant_id,omitempty"`
	RunID          string   `json:"run_id"`
	Module         string   `json:"module"`
	Action         string   `json:"action"`
	Targets        []string `json:"targets,omitempty"`
	TTLSeconds     int64    `json:"ttl_seconds,omitempty"`
	FencingToken   uint64   `json:"fencing_token,omitempty"`
}

type VowRevokeRequest struct {
	Workspace string `json:"workspace,omitempty"`
	KeyID     string `json:"key_id,omitempty"`
	TokenID   uint64 `json:"token_id,omitempty"`
	Reason    string `json:"reason"`
	Actor     string `json:"actor,omitempty"`
}

type CASStatusRequest struct {
	Workspace string `json:"workspace,omitempty"`
	StoreDir  string `json:"store_dir,omitempty"`
}

// NavigateRequest encapsulates the input parameters for the 15th MCP tool, phycord_navigate.
type NavigateRequest struct {
	Workspace           string   `json:"workspace,omitempty"`
	Op                  string   `json:"op"`
	Module              string   `json:"module,omitempty"`
	RunID               string   `json:"run_id,omitempty"`
	Target              string   `json:"target,omitempty"`
	Targets             []string `json:"targets,omitempty"`
	IntentAnchor        string   `json:"intent_anchor,omitempty"`
	BranchID            string   `json:"branch_id,omitempty"`
	StepVector          []int64  `json:"step_vector,omitempty"`
	OrthogonalDetourPPM int64    `json:"orthogonal_detour_ppm,omitempty"`
	ReverseStep         bool     `json:"reverse_step,omitempty"`
	StepNoisePPM        int64    `json:"step_noise_ppm,omitempty"`
	AllowDetour         bool     `json:"allow_detour,omitempty"`
	PromoteBranch       bool     `json:"promote_branch,omitempty"`
	HumanSignoff        bool     `json:"human_signoff,omitempty"`
	ClearGates          []string `json:"clear_gates,omitempty"`
	CapabilityTokens    []string `json:"capability_tokens,omitempty"`
	RequireSignedVow    bool     `json:"require_signed_vow,omitempty"`
	MaxHops             int      `json:"max_hops,omitempty"`
}

// ToolAnnotations provides MCP behavioral hints for clients and LLM tool selectors.
type ToolAnnotations struct {
	Title           string `json:"title,omitempty"`
	ReadOnlyHint    *bool  `json:"readOnlyHint,omitempty"`
	DestructiveHint *bool  `json:"destructiveHint,omitempty"`
	IdempotentHint  *bool  `json:"idempotentHint,omitempty"`
	OpenWorldHint   *bool  `json:"openWorldHint,omitempty"`
}

// ToolDefinition describes one MCP tool exposed in tools/list.
type ToolDefinition struct {
	Name        string           `json:"name"`
	Title       string           `json:"title,omitempty"`
	Description string           `json:"description"`
	InputSchema map[string]any   `json:"inputSchema"`
	Annotations *ToolAnnotations `json:"annotations,omitempty"`
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolCallParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type toolContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type toolCallResult struct {
	Content []toolContent `json:"content"`
	IsError bool          `json:"isError,omitempty"`
}

// Server serves JSON-RPC 2.0 MCP requests over stdio streams.
type Server struct {
	svc     Service
	version string
	writeMu sync.Mutex
}

// NewServer constructs an MCP stdio server backed by svc.
func NewServer(svc Service) *Server {
	return &Server{
		svc:     svc,
		version: "3.2.0",
	}
}

// Tools returns the 15 Phycord MCP tool definitions.
func Tools() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "phycord_modules",
			Title:       "List Workflow Modules",
			Description: "List all registered workflow modules in the local workspace (e.g. release, data_etl, sec_incident, infra_change) with their policy spec paths and formal proof certificate status. Use first to discover valid module names before calling phycord_init_run or phycord_focus; do not use to inspect an active run's stage (use phycord_focus instead). Read-only; returns module metadata without modifying workspace files.",
			InputSchema: objSchema(nil, nil),
			Annotations: toolAnnotations("List Workflow Modules", true, false, true, false),
		},
		{
			Name:        "phycord_init_run",
			Title:       "Start Workflow Run",
			Description: "Create and persist a new workflow run for a module, locking it to the current policy file SHA-256 so later policy edits trigger spec-drift detection. Use once at the start of a multi-step release, ETL, security incident, or infrastructure change; do not use to resume an existing run (use phycord_focus instead). Writes a new run state record under .phycord/runs/ and returns the created run_id, initial state, and spec_sha256.",
			InputSchema: objSchema(map[string]any{
				"module":    strProp("Workflow module name (e.g. release, data_etl, sec_incident, infra_change)."),
				"run_id":    strProp("Optional unique run identifier (auto-generated if omitted)."),
				"tenant_id": strProp("Optional tenant scope identifier bound to capability tokens and fencing."),
			}, []string{"module"}),
			Annotations: toolAnnotations("Start Workflow Run", false, false, false, false),
		},
		{
			Name:        "phycord_focus",
			Title:       "Get Active Run Stage Checklist",
			Description: "Load the current stage guidance, top-level actionable checklist (run todos plus notes), completed sub-steps, active target signals, and spec_drifted flag for an active run. Use as the primary entry point when starting or resuming a session for a specific run; do not use to inspect the module-wide human approval queue (use phycord_pending) or to compute dependency blast-radius scores (use phycord_sense). Read-only; omits full run.history unless verbose=true.",
			InputSchema: objSchema(map[string]any{
				"module":  strProp("Workflow module name (e.g. release, data_etl, sec_incident, infra_change)."),
				"run_id":  strProp("Optional run ID; defaults to the latest non-terminal run in the module."),
				"verbose": boolProp("If true, includes the full run.history transition array (default false to keep context small)."),
			}, []string{"module"}),
			Annotations: toolAnnotations("Get Active Run Stage Checklist", true, false, true, false),
		},
		{
			Name:        "phycord_sense",
			Title:       "Check Target Risk & Blast Radius",
			Description: "Compute per-target health scores, dependency blast-radius chains, and blocking red shields across a module from workspace topology and recorded signals. Use before modifying or deploying to a service to check whether upstream or downstream nodes are degraded or blocked; do not use for current run checklists (use phycord_focus) or to record a new signal (use phycord_mark). Read-only; returns deterministic fixed-point routing and risk summaries.",
			InputSchema: objSchema(map[string]any{
				"module":   strProp("Workflow module name to evaluate."),
				"max_hops": intProp("Maximum dependency graph hops for blast-radius propagation (default 3)."),
			}, []string{"module"}),
			Annotations: toolAnnotations("Check Target Risk & Blast Radius", true, false, true, false),
		},
		{
			Name:        "phycord_pending",
			Title:       "List Items Awaiting Human Review",
			Description: "List the module-wide review queue: unreviewed proposed signals, unreviewed proposed lesson notes, and active blocking red-shield signals that still require human action. Use when auditing what needs approval via phycord_verify or incident clearance via phycord_resolve; do not use to fetch an active run's stage checklist or runbook slice (use phycord_focus instead). Read-only; returns pending queue arrays with item IDs.",
			InputSchema: objSchema(map[string]any{
				"module": strProp("Workflow module name whose review queue to list."),
			}, []string{"module"}),
			Annotations: toolAnnotations("List Items Awaiting Human Review", true, false, true, false),
		},
		{
			Name:        "phycord_gate",
			Title:       "Validate & Advance Workflow Stage",
			Description: "Evaluate formal A-Lang policy rules, active blocking red shields, fencing watermarks, and Ed25519 capability tokens before advancing a run to its next stage. Use whenever transitioning a run (e.g. pass_tests, pass_ci, merge_main, deploy_prod); do not use to inspect status without advancing (use phycord_focus) or to record a sub-step inside the current stage (use phycord_mark with run_id+step). Mutates local run state on success and enforces signed capability tokens by default for human/verifier actions; exact release params: tests_passed, failed_tests, ci_green, head_sha_matched, human_signoff, maintenance_approved, traffic_drained, backup_verified, snapshot_available, deploy_failed_or_aborted.",
			InputSchema: objSchema(map[string]any{
				"module":             strProp("Optional workflow module name (cross-checked against run.module if provided)."),
				"run_id":             strProp("Active run ID to advance."),
				"action":             strProp("Lifecycle transition action name defined in the module policy (e.g. pass_tests, deploy_prod)."),
				"idempotency_key":    strProp("Optional unique key so retried gate calls replay safely without consuming retry budget."),
				"tenant_id":          strProp("Optional tenant ID verified against the run and capability token."),
				"capability_tokens":  strArrayProp("Signed Ed25519 capability tokens (phcap_v1_...) or workspace-relative token file paths."),
				"require_signed_vow": boolProp("Enforce cryptographic capability verification for human/verifier actions (default true)."),
				"targets":            strArrayProp("Target service/node IDs checked against direct and upstream blocking red shields."),
				"params": map[string]any{
					"type":        "object",
					"description": "Module-specific boolean/numeric/string rule inputs (unknown keys are rejected with an explicit error).",
				},
			}, []string{"run_id", "action"}),
			Annotations: toolAnnotations("Validate & Advance Workflow Stage", false, false, false, false),
		},
		{
			Name:        "phycord_mark",
			Title:       "Record Target Signal or Completed Sub-Step",
			Description: "Record an operational health signal on a service/node (+ healthy, - friction, x blocking red shield, ~ cooldown, ! warning) OR mark a sub-step completed inside the current stage (when run_id and step are provided). Use for real-time system health incidents, blockers, or checking off stage sub-steps; do not use for reusable team lessons or run-scoped verbal reminders (use phycord_note instead). Appends to .phycord/signals.jsonl or run.stage_steps; non-human blocking signals remain proposed until approved via phycord_verify.",
			InputSchema: objSchema(map[string]any{
				"module":         strProp("Workflow module name."),
				"run_id":         strProp("Run ID required when marking a completed sub-step inside the current stage."),
				"step":           strProp("Completed sub-step name (e.g. drain, backup, pool_drain) persisted to run.stage_steps."),
				"from_target":    strProp("Optional upstream source node ID for a directed edge signal (from_target -> target)."),
				"target":         strProp("Target service or node ID (required when recording a signal; optional when only recording run_id+step)."),
				"channel":        enumProp("Optional signal metric channel.", "safety", "latency", "integrity", "throughput"),
				"symbol":         enumProp("Operational signal symbol: + (healthy), - (friction), x (blocking red shield), ~ (cooldown), ! (warning). Required unless only recording run_id+step.", "+", "-", "x", "~", "!"),
				"until":          strProp("Cooldown expiration date in YYYY-MM-DD format (required when symbol is '~')."),
				"note":           strProp("Short factual explanation for the signal."),
				"actor":          strProp("Identity of the agent or human recording the signal."),
				"human_verified":     boolProp("Set true only when explicitly confirmed by a human reviewer (requires signed capability token when trust store is active)."),
				"evidence_hash":      strProp("Optional SHA-256 hash of underlying evidence used to deduplicate repeated reports."),
				"epistemic_tier":     enumProp("Confidence tier of the observation.", "untrusted", "claim", "grounded", "verified", "axiom"),
				"capability_tokens":  strArrayProp("Optional signed Ed25519 capability tokens required for human_verified=true or verified/axiom tier when trust store is enabled."),
				"require_signed_vow": boolProp("Force Ed25519 capability verification for privileged marks."),
			}, []string{"module"}),
			Annotations: toolAnnotations("Record Target Signal or Completed Sub-Step", false, false, false, false),
		},
		{
			Name:        "phycord_note",
			Title:       "Save Procedural Lesson or Run Reminder",
			Description: "Propose a reusable procedural lesson for future runs (format: 'BEFORE <stage>: DO <action>') OR attach an immediate run-scoped checklist reminder/oral policy to an active run (set run_todo=true with run_id). Use for human rules, pitfalls, and checklist reminders; do not use for target service health signals, blocking red shields, or marking sub-steps done (use phycord_mark instead). Writes to local workspace storage; proposed lessons require phycord_verify unless run_todo=true.",
			InputSchema: objSchema(map[string]any{
				"module":   strProp("Workflow module name."),
				"content":  strProp("Actionable lesson or temporary policy text (e.g. 'BEFORE deploy_prod: run pool_drain')."),
				"stage":    strProp("Optional lifecycle stage name this note applies to (e.g. merged_main)."),
				"action":   strProp("Optional gate action name this note applies to (e.g. deploy_prod)."),
				"run_id":   strProp("Active run ID (required when run_todo=true to attach an immediate run-scoped reminder)."),
				"run_todo": boolProp("If true, appends content immediately to run.run_todos in phycord_focus without waiting for review."),
			}, []string{"module", "content"}),
			Annotations: toolAnnotations("Save Procedural Lesson or Run Reminder", false, false, false, false),
		},
		{
			Name:        "phycord_verify",
			Title:       "Approve or Reject Proposed Signal/Note",
			Description: "Approve (promote to active) or reject (archive) an unreviewed proposed signal or lesson note returned by phycord_pending. Use only for items still in proposed review status; do not use to clear an already-active blocking red-shield incident after it is fixed (use phycord_resolve instead). Mutates local workspace signal/note status and enforces Ed25519 capability verification when the workspace trust store is enabled.",
			InputSchema: objSchema(map[string]any{
				"kind":               enumProp("Type of proposed entry to review.", "signal", "note"),
				"id":                 strProp("Unique ID of the proposed signal or note from phycord_pending."),
				"module":             strProp("Workflow module name (required when kind='note')."),
				"approve":            boolProp("True to approve/activate, false to reject/archive (default true)."),
				"actor":              strProp("Identity of the reviewer performing verification."),
				"capability_tokens":  strArrayProp("Optional signed Ed25519 capability tokens when workspace trust store is enabled."),
				"require_signed_vow": boolProp("If true, requires a valid signed capability token regardless of workspace default."),
			}, []string{"kind", "id"}),
			Annotations: toolAnnotations("Approve or Reject Proposed Signal/Note", false, false, false, false),
		},
		{
			Name:        "phycord_resolve",
			Title:       "Clear Active Blocking Red-Shield Signal",
			Description: "Clear an already-active blocking red-shield ('x') signal after the underlying outage or blocker is fixed so gated transitions can proceed. Use only for active blocking signals (find IDs via phycord_pending or phycord_sense); do not use to approve or reject unreviewed proposed signals or notes (use phycord_verify instead). Appends a resolution audit record requiring a reason (>= 5 chars), human confirmation, and capability tokens when trust keys are configured.",
			InputSchema: objSchema(map[string]any{
				"id":                 strProp("Active red-shield signal ID to clear."),
				"reason":             strProp("Audit explanation of how the blocker was fixed (minimum 5 characters)."),
				"actor":              strProp("Identity of the person or verifier clearing the red shield."),
				"human_verified":     boolProp("Explicit human confirmation that the incident is resolved."),
				"capability_tokens":  strArrayProp("Optional signed Ed25519 capability tokens when workspace trust store is enabled."),
				"require_signed_vow": boolProp("If true, requires a valid signed capability token."),
			}, []string{"id", "reason"}),
			Annotations: toolAnnotations("Clear Active Blocking Red-Shield Signal", false, false, false, false),
		},
		{
			Name:        "phycord_vow_keygen",
			Title:       "Create Ed25519 Approval Keypair",
			Description: "Generate a new Ed25519 keypair for an agent, verifier, or human principal and register only its public key in .phycord/trust/keys.json. Use during workspace trust setup or key rotation before signing approval tokens with phycord_vow_sign; do not use to sign a single gate action (use phycord_vow_sign) or disable a key (use phycord_vow_revoke). Writes the public key locally and returns the 64-hex private seed once.",
			InputSchema: objSchema(map[string]any{
				"key_id": strProp("Unique key identifier to register in .phycord/trust/keys.json."),
				"role":   enumProp("Principal authority role bound to this key.", "agent", "verifier", "human"),
				"actor":  strProp("Human or service owner name associated with the key."),
			}, []string{"key_id", "role"}),
			Annotations: toolAnnotations("Create Ed25519 Approval Keypair", false, false, false, false),
		},
		{
			Name:        "phycord_vow_sign",
			Title:       "Sign Scoped Capability Token",
			Description: "Sign a short-lived, action- and target-scoped Ed25519 capability token (phcap_v1_...) for passing zero-trust gates or privileged operations. Use after registering a key via phycord_vow_keygen to authorize one specific run action; do not use to advance the run itself (pass the returned token into phycord_gate). Returns the signed token string bound to run_id, module, action, targets, TTL, and monotonic fencing_token.",
			InputSchema: objSchema(map[string]any{
				"private_seed_hex": strProp("64-character hex Ed25519 private seed returned by phycord_vow_keygen."),
				"key_id":           strProp("Registered key ID in .phycord/trust/keys.json."),
				"role":             enumProp("Principal role matching the registered key.", "agent", "verifier", "human"),
				"tenant_id":        strProp("Optional tenant ID bound to the token scope."),
				"run_id":           strProp("Exact run ID authorized by this token."),
				"module":           strProp("Workflow module name authorized by this token."),
				"action":           strProp("Exact gate action authorized by this token (e.g. deploy_prod)."),
				"targets":          strArrayProp("Target service/node IDs bound into the token digest."),
				"ttl_seconds":      intProp("Token expiration lifetime in seconds (default 300)."),
				"fencing_token":    intProp("Optional monotonic fencing number; 0 auto-issues the next fencing token."),
			}, []string{"private_seed_hex", "key_id", "role", "run_id", "module", "action"}),
			Annotations: toolAnnotations("Sign Scoped Capability Token", false, false, false, false),
		},
		{
			Name:        "phycord_vow_revoke",
			Title:       "Revoke Trust Key or Token",
			Description: "Permanently revoke a registered Ed25519 key_id or a specific capability token_id in the workspace revocation ledger and refresh the fail-closed revocation heartbeat. Use immediately when a key is compromised, rotated, or an issued approval must be canceled; do not use to clear an operational service blocker (use phycord_resolve instead). Mutates .phycord/trust/ revocation state permanently and cannot be undone for the revoked ID.",
			InputSchema: objSchema(map[string]any{
				"key_id":   strProp("Registered key ID to permanently revoke (optional if token_id is provided)."),
				"token_id": intProp("Specific capability token ID to permanently revoke (optional if key_id is provided)."),
				"reason":   strProp("Audit reason for revocation."),
				"actor":    strProp("Identity of the operator performing revocation."),
			}, []string{"reason"}),
			Annotations: toolAnnotations("Revoke Trust Key or Token", false, true, true, false),
		},
		{
			Name:        "phycord_cas_status",
			Title:       "Verify Crystallized Memory Ledger",
			Description: "Verify the RFC-6962 Merkle tree root and inspect active crystallized policy invariants stored in the workspace .alang-cas ledger. Use at session wake-up or audit time to confirm policy ledger integrity before trusting cached invariants; do not use for active-run stage checklists (use phycord_focus) or module listings (use phycord_modules). Read-only; returns integrity status, leaf count, and active memory refs.",
			InputSchema: objSchema(map[string]any{
				"store_dir": strProp("Workspace-relative path to the CAS ledger directory (default '.alang-cas')."),
			}, nil),
			Annotations: toolAnnotations("Verify Crystallized Memory Ledger", true, false, true, false),
		},
		{
			Name:        "phycord_navigate",
			Title:       "Manage Run Drift, Branches & Seismic Risk",
			Description: "Manage run trajectory guardrails: anchor run intent (align), detect repetitive ping-pong loops (advance), create or roll back isolated speculative branches (fork_branch, gopher_backtrack), promote verified branch progress (landmark_fix), migrate an in-flight run after authorized policy updates (rotate_epoch), or scan multi-path sub-threshold warning resonance (seismic_scan). Use when preventing agent drift/loops or isolating risky experiments; use phycord_sense for standard target routing scores and phycord_gate to transition lifecycle stages. seismic_scan is read-only; all other ops update local run navigation state.",
			InputSchema: objSchema(map[string]any{
				"op":                    enumProp("Navigation operation to execute.", "align", "advance", "fork_branch", "gopher_backtrack", "landmark_fix", "rotate_epoch", "seismic_scan"),
				"module":                strProp("Workflow module name (required when op='seismic_scan')."),
				"run_id":                strProp("Active run ID (required for all ops except 'seismic_scan')."),
				"target":                strProp("Primary target service/node ID for the step or scan."),
				"targets":               strArrayProp("Target node list used to anchor the run's intent vector (align/rotate_epoch)."),
				"intent_anchor":         strProp("Optional short goal description anchored for drift checking (e.g. 'prod-rollout')."),
				"branch_id":             strProp("Identifier for the speculative copy-on-write branch (for op='fork_branch')."),
				"orthogonal_detour_ppm": intProp("Optional off-axis detour fraction in parts-per-million [0..1000000]."),
				"reverse_step":          boolProp("If true during advance, records a backtracking step to detect ping-pong oscillation."),
				"step_noise_ppm":        intProp("Optional trajectory noise increment in parts-per-million [0..1000000]."),
				"allow_detour":          boolProp("If true, permits a temporary bounded detour before snapping back to the main goal."),
				"promote_branch":        boolProp("If true during landmark_fix, promotes the active speculative branch back onto the main run."),
				"human_signoff":         boolProp("Human confirmation flag for rotate_epoch when no Ed25519 trust store is configured."),
				"clear_gates":           strArrayProp("Optional gate names to clear when migrating an in-flight run via rotate_epoch."),
				"capability_tokens":     strArrayProp("Optional signed Ed25519 capability tokens (phcap_v1_...) for privileged ops like rotate_epoch."),
				"require_signed_vow":    boolProp("If true, enforces cryptographic capability verification."),
				"max_hops":              intProp("Optional dependency hop limit override for gradient/seismic_scan."),
			}, []string{"op"}),
			Annotations: toolAnnotations("Manage Run Drift, Branches & Seismic Risk", false, false, false, false),
		},
	}
}

func toolAnnotations(title string, readOnly, destructive, idempotent, openWorld bool) *ToolAnnotations {
	return &ToolAnnotations{
		Title:           title,
		ReadOnlyHint:    &readOnly,
		DestructiveHint: &destructive,
		IdempotentHint:  &idempotent,
		OpenWorldHint:   &openWorld,
	}
}

func enumProp(desc string, values ...string) map[string]any {
	return map[string]any{
		"type":        "string",
		"enum":        values,
		"description": desc,
	}
}

func objSchema(props map[string]any, required []string) map[string]any {
	if props == nil {
		props = map[string]any{}
	}
	if _, ok := props["workspace"]; !ok {
		props["workspace"] = strProp("Optional target workspace root directory path (recommended when invoking a globally installed MCP server across projects).")
	}
	schema := map[string]any{
		"type":       "object",
		"properties": props,
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func strProp(desc string) map[string]any  { return map[string]any{"type": "string", "description": desc} }
func intProp(desc string) map[string]any  { return map[string]any{"type": "integer", "description": desc} }
func boolProp(desc string) map[string]any { return map[string]any{"type": "boolean", "description": desc} }
func strArrayProp(desc string) map[string]any {
	return map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": desc}
}

// ServeStdio reads JSON-RPC 2.0 requests (single-line JSON or LSP Content-Length framed)
// from r and writes single-line JSON-RPC 2.0 responses to w until EOF or ctx cancellation.
func (s *Server) ServeStdio(ctx context.Context, r io.Reader, w io.Writer) error {
	br := bufio.NewReader(r)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		frame, err := readFrame(br)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		resp := s.HandleJSONRPC(ctx, frame)
		if resp == nil {
			continue
		}
		line, err := json.Marshal(resp)
		if err != nil {
			return err
		}
		s.writeMu.Lock()
		_, werr := w.Write(append(line, '\n'))
		s.writeMu.Unlock()
		if werr != nil {
			return werr
		}
	}
}

func readFrame(r *bufio.Reader) ([]byte, error) {
	for {
		line, err := r.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			if errors.Is(err, io.EOF) {
				return nil, io.EOF
			}
			continue
		}
		// Single-line JSON-RPC payload.
		if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
			return []byte(trimmed), nil
		}
		// LSP-style Content-Length header framing.
		contentLen := -1
		cur := trimmed
		for {
			if idx := strings.IndexByte(cur, ':'); idx > 0 {
				k := strings.ToLower(strings.TrimSpace(cur[:idx]))
				v := strings.TrimSpace(cur[idx+1:])
				if k == "content-length" {
					n, perr := strconv.Atoi(v)
					if perr != nil || n <= 0 || n > maxFrameBytes {
						return nil, fmt.Errorf("mcp: invalid Content-Length %q", v)
					}
					contentLen = n
				}
			}
			if errors.Is(err, io.EOF) {
				break
			}
			nextLine, nerr := r.ReadString('\n')
			if nerr != nil && !errors.Is(nerr, io.EOF) {
				return nil, nerr
			}
			cur = strings.TrimSpace(nextLine)
			err = nerr
			if cur == "" {
				break
			}
		}
		if contentLen <= 0 {
			return nil, fmt.Errorf("mcp: missing Content-Length header")
		}
		buf := make([]byte, contentLen)
		if _, rerr := io.ReadFull(r, buf); rerr != nil {
			return nil, rerr
		}
		return bytes.TrimSpace(buf), nil
	}
}

// HandleJSONRPC processes a single JSON-RPC 2.0 request and returns nil for notifications.
func (s *Server) HandleJSONRPC(ctx context.Context, raw []byte) *rpcResponse {
	var req rpcRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      json.RawMessage("null"),
			Error:   &rpcError{Code: -32700, Message: fmt.Sprintf("parse error: %v", err)},
		}
	}
	isNotification := len(bytes.TrimSpace(req.ID)) == 0 || bytes.Equal(bytes.TrimSpace(req.ID), []byte("null"))
	if strings.HasPrefix(req.Method, "notifications/") && isNotification {
		return nil
	}

	id := req.ID
	if len(bytes.TrimSpace(id)) == 0 {
		id = json.RawMessage("null")
	}

	switch req.Method {
	case "initialize":
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      id,
			Result: map[string]any{
				"protocolVersion": MCPProtocolVersion,
				"capabilities": map[string]any{
					"tools": map[string]any{"listChanged": false},
				},
				"serverInfo": map[string]any{
					"name":    "phycord",
					"version": s.version,
				},
			},
		}
	case "notifications/initialized":
		if isNotification {
			return nil
		}
		return &rpcResponse{JSONRPC: "2.0", ID: id, Result: map[string]any{}}
	case "ping":
		return &rpcResponse{JSONRPC: "2.0", ID: id, Result: map[string]any{}}
	case "tools/list":
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      id,
			Result:  map[string]any{"tools": Tools()},
		}
	case "tools/call":
		var params toolCallParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return &rpcResponse{
				JSONRPC: "2.0",
				ID:      id,
				Error:   &rpcError{Code: -32602, Message: fmt.Sprintf("invalid params: %v", err)},
			}
		}
		if strings.TrimSpace(params.Name) == "" {
			return &rpcResponse{
				JSONRPC: "2.0",
				ID:      id,
				Error:   &rpcError{Code: -32602, Message: "tool name is required"},
			}
		}
		res, known, err := s.dispatchTool(ctx, params.Name, params.Arguments)
		if !known {
			return &rpcResponse{
				JSONRPC: "2.0",
				ID:      id,
				Error:   &rpcError{Code: -32602, Message: fmt.Sprintf("unknown tool: %s", params.Name)},
			}
		}
		if err != nil {
			return &rpcResponse{
				JSONRPC: "2.0",
				ID:      id,
				Result: toolCallResult{
					Content: []toolContent{{Type: "text", Text: err.Error()}},
					IsError: true,
				},
			}
		}
		encoded, merr := json.Marshal(res)
		if merr != nil {
			return &rpcResponse{
				JSONRPC: "2.0",
				ID:      id,
				Error:   &rpcError{Code: -32603, Message: merr.Error()},
			}
		}
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      id,
			Result: toolCallResult{
				Content: []toolContent{{Type: "text", Text: string(encoded)}},
				IsError: false,
			},
		}
	default:
		if isNotification {
			return nil
		}
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      id,
			Error:   &rpcError{Code: -32601, Message: fmt.Sprintf("method not found: %s", req.Method)},
		}
	}
}

func decodeArgs[T any](raw json.RawMessage) (T, error) {
	var v T
	if len(bytes.TrimSpace(raw)) == 0 {
		return v, nil
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		return v, fmt.Errorf("invalid arguments: %w", err)
	}
	return v, nil
}

func (s *Server) dispatchTool(ctx context.Context, name string, rawArgs json.RawMessage) (any, bool, error) {
	if s.svc == nil {
		return nil, true, errors.New("mcp: service not configured")
	}
	switch name {
	case "phycord_modules":
		req, err := decodeArgs[ModulesRequest](rawArgs)
		if err != nil {
			return nil, true, err
		}
		res, err := s.svc.ListModules(ctx, req)
		return res, true, err
	case "phycord_init_run":
		req, err := decodeArgs[InitRunRequest](rawArgs)
		if err != nil {
			return nil, true, err
		}
		res, err := s.svc.InitRun(ctx, req)
		return res, true, err
	case "phycord_focus":
		req, err := decodeArgs[FocusRequest](rawArgs)
		if err != nil {
			return nil, true, err
		}
		res, err := s.svc.Focus(ctx, req)
		return res, true, err
	case "phycord_sense":
		req, err := decodeArgs[SenseRequest](rawArgs)
		if err != nil {
			return nil, true, err
		}
		res, err := s.svc.Sense(ctx, req)
		return res, true, err
	case "phycord_pending":
		req, err := decodeArgs[PendingRequest](rawArgs)
		if err != nil {
			return nil, true, err
		}
		res, err := s.svc.Pending(ctx, req)
		return res, true, err
	case "phycord_gate":
		req, err := decodeArgs[GateRequest](rawArgs)
		if err != nil {
			return nil, true, err
		}
		res, err := s.svc.Gate(ctx, req)
		return res, true, err
	case "phycord_mark":
		req, err := decodeArgs[MarkRequest](rawArgs)
		if err != nil {
			return nil, true, err
		}
		res, err := s.svc.Mark(ctx, req)
		return res, true, err
	case "phycord_note":
		req, err := decodeArgs[NoteRequest](rawArgs)
		if err != nil {
			return nil, true, err
		}
		res, err := s.svc.ProposeNote(ctx, req)
		return res, true, err
	case "phycord_verify":
		req, err := decodeArgs[VerifyRequest](rawArgs)
		if err != nil {
			return nil, true, err
		}
		res, err := s.svc.Verify(ctx, req)
		return res, true, err
	case "phycord_resolve":
		req, err := decodeArgs[ResolveRequest](rawArgs)
		if err != nil {
			return nil, true, err
		}
		res, err := s.svc.Resolve(ctx, req)
		return res, true, err
	case "phycord_vow_keygen":
		req, err := decodeArgs[VowKeygenRequest](rawArgs)
		if err != nil {
			return nil, true, err
		}
		res, err := s.svc.VowKeygen(ctx, req)
		return res, true, err
	case "phycord_vow_sign":
		req, err := decodeArgs[VowSignRequest](rawArgs)
		if err != nil {
			return nil, true, err
		}
		res, err := s.svc.VowSign(ctx, req)
		return res, true, err
	case "phycord_vow_revoke":
		req, err := decodeArgs[VowRevokeRequest](rawArgs)
		if err != nil {
			return nil, true, err
		}
		res, err := s.svc.VowRevoke(ctx, req)
		return res, true, err
	case "phycord_cas_status":
		req, err := decodeArgs[CASStatusRequest](rawArgs)
		if err != nil {
			return nil, true, err
		}
		res, err := s.svc.CASStatus(ctx, req)
		return res, true, err
	case "phycord_navigate":
		req, err := decodeArgs[NavigateRequest](rawArgs)
		if err != nil {
			return nil, true, err
		}
		res, err := s.svc.Navigate(ctx, req)
		return res, true, err
	default:
		return nil, false, nil
	}
}
