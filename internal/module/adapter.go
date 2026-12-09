package module

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
)

const (
	RoleAgent    = "agent"
	RoleVerifier = "verifier"
	RoleHuman    = "human"
)

var (
	ErrNilAdapter        = errors.New("module: adapter must not be nil")
	ErrEmptyAdapterName  = errors.New("module: adapter name must not be empty")
	ErrAdapterRegistered = errors.New("module: adapter already registered")
)

// StepInput captures the normalized state, epistemic/vow signals, and
// arbitrary module parameters passed to an Adapter.Step invocation.
type StepInput struct {
	Action               string          `json:"action"`
	State                string          `json:"state"`
	PassedGates          []string        `json:"passed_gates,omitempty"`
	PassedRules          []string        `json:"passed_rules,omitempty"`
	LoopCounts           map[string]int  `json:"loop_counts,omitempty"`
	BlockingRedSignals   int64           `json:"blocking_red_signals"`
	UpstreamRedSignals   int64           `json:"upstream_red_signals"`
	SpecHashMatched      bool            `json:"spec_hash_matched"`
	HumanSignoffVerified bool            `json:"human_signoff_verified"`
	VerifierAttested     bool            `json:"verifier_attested"`
	Params               map[string]any  `json:"params,omitempty"`
	RawParams            json.RawMessage `json:"raw_params,omitempty"`
}

// ParamsMap returns Params if populated, or decodes RawParams into a map.
func (s StepInput) ParamsMap() (map[string]any, error) {
	if len(s.Params) > 0 {
		return s.Params, nil
	}
	if len(s.RawParams) == 0 {
		return map[string]any{}, nil
	}
	var m map[string]any
	if err := json.Unmarshal(s.RawParams, &m); err != nil {
		return nil, fmt.Errorf("module: decode raw_params: %w", err)
	}
	if m == nil {
		m = map[string]any{}
	}
	return m, nil
}

// StepOutput captures the deterministic transition result from an Adapter.
type StepOutput struct {
	Ok           bool           `json:"ok"`
	NextState    string         `json:"next_state,omitempty"`
	PassedGates  []string       `json:"passed_gates,omitempty"`
	PassedRules  []string       `json:"passed_rules,omitempty"`
	LoopCounts   map[string]int `json:"loop_counts,omitempty"`
	Effects      []string       `json:"effects,omitempty"`
	Error        string         `json:"error,omitempty"`
	RuleErrors   []string       `json:"rule_errors,omitempty"`
	Irreversible bool           `json:"irreversible,omitempty"`
}

// Adapter abstracts a dimension module's compiled A-Lang state machine and rules.
type Adapter interface {
	Name() string
	InitialState() string
	IsTerminal(state string) bool
	RequiredRoles(action string) []string
	IsIrreversible(action string) bool
	Step(ctx StepInput) (StepOutput, error)
}

// Registry is a concurrency-safe registry of dimension module Adapters.
type Registry struct {
	mu       sync.RWMutex
	adapters map[string]Adapter
	fallback Adapter
}

// NewRegistry creates an empty Adapter registry.
func NewRegistry() *Registry {
	return &Registry{
		adapters: make(map[string]Adapter),
	}
}

// Register adds an Adapter by its Name(). Returns an error if nil, unnamed, or duplicate.
func (r *Registry) Register(a Adapter) error {
	if a == nil {
		return ErrNilAdapter
	}
	name := strings.TrimSpace(a.Name())
	if name == "" {
		return ErrEmptyAdapterName
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.adapters[name]; exists {
		return fmt.Errorf("%w: %s", ErrAdapterRegistered, name)
	}
	r.adapters[name] = a
	return nil
}

// SetFallback sets a generic fallback adapter used by Resolve when no exact match exists.
func (r *Registry) SetFallback(a Adapter) error {
	if a == nil {
		return ErrNilAdapter
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.fallback = a
	return nil
}

// Get looks up a specifically registered Adapter by module name.
func (r *Registry) Get(name string) (Adapter, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.adapters[name]
	return a, ok
}

// Resolve returns the registered Adapter for name, or the fallback Adapter if configured.
func (r *Registry) Resolve(name string) (Adapter, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if a, ok := r.adapters[name]; ok {
		return a, true
	}
	if r.fallback != nil {
		return r.fallback, true
	}
	return nil, false
}

// Names returns all registered module names in sorted order.
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.adapters))
	for k := range r.adapters {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// BoolParam extracts a boolean parameter from a map, supporting bool and string values.
func BoolParam(m map[string]any, key string) bool {
	if m == nil {
		return false
	}
	v, ok := m[key]
	if !ok || v == nil {
		return false
	}
	switch x := v.(type) {
	case bool:
		return x
	case string:
		b, err := strconv.ParseBool(strings.TrimSpace(x))
		return err == nil && b
	case float64:
		return x != 0
	case int:
		return x != 0
	case int64:
		return x != 0
	default:
		return false
	}
}

// Int64Param extracts an int64 parameter from a map, returning def if absent or unparseable.
func Int64Param(m map[string]any, key string, def int64) int64 {
	if m == nil {
		return def
	}
	v, ok := m[key]
	if !ok || v == nil {
		return def
	}
	switch x := v.(type) {
	case int64:
		return x
	case int:
		return int64(x)
	case float64:
		return int64(x)
	case json.Number:
		if n, err := x.Int64(); err == nil {
			return n
		}
	case string:
		if n, err := strconv.ParseInt(strings.TrimSpace(x), 10, 64); err == nil {
			return n
		}
	}
	return def
}

// StringParam extracts a trimmed string parameter from a map.
func StringParam(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(fmt.Sprint(v))
}

// ClampInt64 clamps v into [lo, hi].
func ClampInt64(v, lo, hi int64) int64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// CloneLoopCounts creates a shallow copy of a loop_counts map.
func CloneLoopCounts(in map[string]int) map[string]int {
	out := make(map[string]int, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
