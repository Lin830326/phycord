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
	Workspace     string `json:"workspace,omitempty"`
	Module        string `json:"module"`
	RunID         string `json:"run_id,omitempty"`
	Step          string `json:"step,omitempty"`
	FromTarget    string `json:"from_target,omitempty"`
	Target        string `json:"target"`
	Channel       string `json:"channel,omitempty"`
	Symbol        string `json:"symbol"`
	Until         string `json:"until,omitempty"`
	Note          string `json:"note,omitempty"`
	Actor         string `json:"actor,omitempty"`
	HumanVerified bool   `json:"human_verified,omitempty"`
	EvidenceHash  string `json:"evidence_hash,omitempty"`
	EpistemicTier string `json:"epistemic_tier,omitempty"`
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

// NavigateRequest 封裝第 15 支 MCP 工具 phycord_navigate 之輸入參數。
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

// ToolDefinition describes one MCP tool exposed in tools/list.
type ToolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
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
		version: "3.0.0",
	}
}

// Tools returns the 15 Phycord MCP tool definitions.
func Tools() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "phycord_modules",
			Description: "List registered Phycord dimension modules, specs, and Farkas certificate status.",
			InputSchema: objSchema(nil, nil),
		},
		{
			Name:        "phycord_init_run",
			Description: "Initialize a new dimension run locked to the current A-Lang policy SHA-256.",
			InputSchema: objSchema(map[string]any{
				"module":    strProp("Dimension module name (e.g. release, data_etl, sec_incident, infra_change)."),
				"run_id":    strProp("Optional unique run identifier."),
				"tenant_id": strProp("Optional tenant scope identifier."),
			}, []string{"module"}),
		},
		{
			Name:        "phycord_focus",
			Description: "Fetch sparse-activated RUNBOOK stage guidance, top-level actionable checklist (run todos + verified/proposed notes), completed sub-steps, and target signals (omits run.history unless verbose=true).",
			InputSchema: objSchema(map[string]any{
				"module":  strProp("Dimension module name."),
				"run_id":  strProp("Optional run ID; defaults to latest non-terminal run."),
				"verbose": boolProp("Include full run history array (default false to save tokens)."),
			}, []string{"module"}),
		},
		{
			Name:        "phycord_sense",
			Description: "Compute 128-bit fixed-point subjective logic routing scores and blast-radius conductance.",
			InputSchema: objSchema(map[string]any{
				"module":   strProp("Dimension module name."),
				"max_hops": intProp("Maximum dependency blast-radius hops (default 3)."),
			}, []string{"module"}),
		},
		{
			Name:        "phycord_pending",
			Description: "List proposed signals, active blocking red shields, and proposed notes awaiting human review.",
			InputSchema: objSchema(map[string]any{
				"module": strProp("Dimension module name."),
			}, []string{"module"}),
		},
		{
			Name:        "phycord_gate",
			Description: "Evaluate deterministic A-Lang rules, zero-trust capability tokens (required by default for human/verifier actions), fencing, and red shields before advancing state. Exact release param keys: tests_passed, failed_tests, ci_green, head_sha_matched, human_signoff, maintenance_approved, traffic_drained, backup_verified, snapshot_available, deploy_failed_or_aborted.",
			InputSchema: objSchema(map[string]any{
				"module":             strProp("Optional dimension module name (verified against run.module if provided)."),
				"run_id":             strProp("Run ID to advance."),
				"action":             strProp("Lifecycle transition action."),
				"idempotency_key":    strProp("Optional idempotency key to prevent duplicate execution or budget consumption."),
				"tenant_id":          strProp("Optional tenant identifier."),
				"capability_tokens":  strArrayProp("Optional phcap_v1_... Ed25519 capability tokens or readable token file paths."),
				"require_signed_vow": boolProp("Enforce cryptographic capability verification for human/verifier actions (default true)."),
				"targets":            strArrayProp("Target identifiers checked against direct and upstream blast-radius red shields."),
				"params": map[string]any{
					"type":        "object",
					"description": "Module-specific rule input parameters (unknown keys return an explicit error).",
				},
			}, []string{"run_id", "action"}),
		},
		{
			Name:        "phycord_mark",
			Description: "Record a stigmergy signal (+, -, x, ~, !) or record a completed sub-step inside the current run stage (when run_id + step are given).",
			InputSchema: objSchema(map[string]any{
				"module":         strProp("Dimension module name."),
				"run_id":         strProp("Optional run ID when recording a completed stage sub-step."),
				"step":           strProp("Optional completed sub-step name (e.g. drain, backup, pool_drain) persisted to run.stage_steps."),
				"from_target":    strProp("Optional source node for directed edge pheromone (from_target -> target)."),
				"target":         strProp("Target system or node identifier (optional when only recording run_id+step)."),
				"channel":        strProp("Optional pheromone channel: safety, latency, integrity, or throughput."),
				"symbol":         strProp("Signal symbol: +, -, x, ~, or ! (optional when only recording run_id+step)."),
				"until":          strProp("Cooldown end date (YYYY-MM-DD), required for ~."),
				"note":           strProp("Short explanation for the signal."),
				"actor":          strProp("Actor recording the signal."),
				"human_verified": boolProp("Explicit human verification flag."),
				"evidence_hash":  strProp("Optional lineage/evidence SHA-256 for echo-chamber deduplication."),
				"epistemic_tier": strProp("Optional epistemic tier: untrusted, claim, grounded, verified, axiom."),
			}, []string{"module"}),
		},
		{
			Name:        "phycord_note",
			Description: "Propose a procedural lesson note (write as 'BEFORE <stage>: DO <action>') or add an immediate run-scoped todo/oral policy (set run_todo=true + run_id).",
			InputSchema: objSchema(map[string]any{
				"module":   strProp("Dimension module name."),
				"content":  strProp("Actionable lesson or oral policy (e.g. 'BEFORE deploy_prod: run pool_drain')."),
				"stage":    strProp("Optional stage name this note applies to (e.g. merged_main)."),
				"action":   strProp("Optional gate action this note applies to (e.g. deploy_prod)."),
				"run_id":   strProp("Required when run_todo=true to attach an immediate run-scoped policy."),
				"run_todo": boolProp("If true, attaches content immediately to run.run_todos without waiting for human review."),
			}, []string{"module", "content"}),
		},
		{
			Name:        "phycord_verify",
			Description: "Approve or reject a proposed signal or note.",
			InputSchema: objSchema(map[string]any{
				"kind":               strProp("Entry kind: signal or note."),
				"id":                 strProp("Signal or note ID."),
				"module":             strProp("Module name (required when kind=note)."),
				"approve":            boolProp("True to verify/approve, false to reject/archive (default true)."),
				"actor":              strProp("Verifier identity."),
				"capability_tokens":  strArrayProp("Optional capability tokens when trust store is enabled."),
				"require_signed_vow": boolProp("Force capability token verification."),
			}, []string{"kind", "id"}),
		},
		{
			Name:        "phycord_resolve",
			Description: "Resolve an active red-shield signal with audit reason and human confirmation.",
			InputSchema: objSchema(map[string]any{
				"id":                 strProp("Signal ID to resolve."),
				"reason":             strProp("Resolution explanation (>= 5 chars)."),
				"actor":              strProp("Resolver identity."),
				"human_verified":     boolProp("Explicit human verification confirmation."),
				"capability_tokens":  strArrayProp("Optional capability tokens when trust store is enabled."),
				"require_signed_vow": boolProp("Force capability token verification."),
			}, []string{"id", "reason"}),
		},
		{
			Name:        "phycord_vow_keygen",
			Description: "Generate an Ed25519 keypair and register the public key in the workspace trust store.",
			InputSchema: objSchema(map[string]any{
				"key_id": strProp("Unique key identifier."),
				"role":   strProp("Principal role: agent, verifier, or human."),
				"actor":  strProp("Owner/actor identity."),
			}, []string{"key_id", "role"}),
		},
		{
			Name:        "phycord_vow_sign",
			Description: "Sign a scoped, time-bounded Ed25519 capability token (phcap_v1_...).",
			InputSchema: objSchema(map[string]any{
				"private_seed_hex": strProp("64-hex Ed25519 private seed returned by keygen."),
				"key_id":           strProp("Registered key ID."),
				"role":             strProp("Principal role: agent, verifier, or human."),
				"tenant_id":        strProp("Optional tenant identifier."),
				"run_id":           strProp("Run ID bound to the capability."),
				"module":           strProp("Dimension module bound to the capability."),
				"action":           strProp("Action bound to the capability."),
				"targets":          strArrayProp("Targets bound to the capability digest."),
				"ttl_seconds":      intProp("Token lifetime in seconds (default 300)."),
				"fencing_token":    intProp("Optional explicit fencing token; 0 auto-issues next monotonic token."),
			}, []string{"private_seed_hex", "key_id", "role", "run_id", "module", "action"}),
		},
		{
			Name:        "phycord_vow_revoke",
			Description: "Revoke a trust key or capability token ID and refresh revocation heartbeat.",
			InputSchema: objSchema(map[string]any{
				"key_id":   strProp("Key ID to revoke (optional if token_id set)."),
				"token_id": intProp("Token ID to revoke (optional if key_id set)."),
				"reason":   strProp("Revocation reason."),
				"actor":    strProp("Actor performing revocation."),
			}, []string{"reason"}),
		},
		{
			Name:        "phycord_cas_status",
			Description: "Inspect the .alang-cas Merkle-DAG crystallized memory ledger status.",
			InputSchema: objSchema(map[string]any{
				"store_dir": strProp("CAS store relative path (default .alang-cas)."),
			}, nil),
		},
		{
			Name:        "phycord_navigate",
			Description: "Execute subterranean biomimetic navigation: geomagnetic alignment/rotation, 128-bit vestibular path integration, Pocket-Gopher branch fork/backtrack, verifier landmark fix, and Termite/Golden-Mole gradient & seismic scan.",
			InputSchema: objSchema(map[string]any{
				"op":                    strProp("Operation: align, advance, fork_branch, gopher_backtrack, landmark_fix, rotate_epoch, or seismic_scan."),
				"module":                strProp("Dimension module name (required for seismic_scan)."),
				"run_id":                strProp("Run identifier (required for all ops except seismic_scan)."),
				"target":                strProp("Primary target node."),
				"targets":               strArrayProp("Target set for geomagnetic axis derivation."),
				"intent_anchor":         strProp("Optional intent anchor text for deterministic geomagnetic axis."),
				"branch_id":             strProp("Optional foraging branch ID for fork_branch."),
				"orthogonal_detour_ppm": intProp("Optional orthogonal detour fraction in [0, 1000000] PPM."),
				"reverse_step":          boolProp("Reverse step along geomagnetic axis."),
				"step_noise_ppm":        intProp("Optional dead-reckoning noise increment in PPM."),
				"allow_detour":          boolProp("Allow Spalax obstacle detour before snapback."),
				"promote_branch":        boolProp("Promote active foraging branch back to trunk highway during landmark_fix."),
				"human_signoff":         boolProp("Human confirmation for rotate_epoch when no trust store is active."),
				"clear_gates":           strArrayProp("Optional gates to clear when rotating magnetic epoch."),
				"capability_tokens":     strArrayProp("Optional signed phcap_v1_... capability tokens."),
				"require_signed_vow":    boolProp("Force cryptographic capability verification."),
				"max_hops":              intProp("Optional max hops override for gradient/seismic scan."),
			}, []string{"op"}),
		},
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
