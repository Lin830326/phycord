package signal

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/Lin830326/phycord/internal/bionav"
	"github.com/Lin830326/phycord/internal/epistemic"
	signalpolicy "github.com/Lin830326/phycord/internal/generated/signalpolicy"
	"github.com/Lin830326/phycord/internal/sandbox"
)

const signalsFile = ".phycord/signals.jsonl"

var (
	ErrUnknownSymbol         = errors.New("signal: unknown symbol (allowed: +, -, x, ~, !)")
	ErrInvalidIdentifier     = errors.New("signal: invalid identifier")
	ErrInvalidUntil          = errors.New("signal: cooldown requires until date in YYYY-MM-DD format")
	ErrSignalNotFound        = errors.New("signal: id not found")
	ErrCannotResolveRejected   = errors.New("signal: cannot resolve a rejected signal")
	ErrSignalAlreadyResolved   = errors.New("signal: cannot verify an already resolved signal")
	ErrTierPrivilegeEscalation = errors.New("signal: verified/axiom epistemic_tier requires human_verified=true")
)

type Status string

const (
	StatusProposed Status = "proposed"
	StatusVerified Status = "verified"
	StatusRejected Status = "rejected"
	StatusResolved Status = "resolved"
)

// RecordType identifies immutable WAL event records in .phycord/signals.jsonl.
type RecordType string

const (
	RecordMark    RecordType = "mark"
	RecordVerify  RecordType = "verify"
	RecordResolve RecordType = "resolve"
)

// Entry represents one append-only stigmergy signal record (or folded state).
type Entry struct {
	ID             string                  `json:"id"`
	RecordType     RecordType              `json:"record_type,omitempty"`
	RefID          string                  `json:"ref_id,omitempty"`
	EventID        string                  `json:"event_id,omitempty"`
	EventAt        *time.Time              `json:"event_at,omitempty"`
	Module         string                  `json:"module"`
	FromTarget     string                  `json:"from_target,omitempty"`
	Target         string                  `json:"target"`
	Channel        string                  `json:"channel,omitempty"` // "", "safety", "latency", "integrity", "throughput"
	Symbol         string                  `json:"symbol"`            // "+", "-", "x", "~", "!"
	AlangSymbol    string                  `json:"alang_symbol"`      // "plus", "minus", "red", "cooldown", "timeout"
	Status         Status                  `json:"status"`            // "proposed", "verified", "rejected", "resolved"
	Until          string                  `json:"until,omitempty"`
	Note           string                  `json:"note,omitempty"`
	Actor          string                  `json:"actor,omitempty"`
	EvidenceHash   string                  `json:"evidence_hash,omitempty"`
	EpistemicTier  epistemic.EpistemicTier `json:"epistemic_tier,omitempty"`
	CreatedAt      time.Time               `json:"created_at"`
	VerifiedBy     string                  `json:"verified_by,omitempty"`
	VerifiedAt     string                  `json:"verified_at,omitempty"`
	ResolvedBy     string                  `json:"resolved_by,omitempty"`
	ResolvedAt     string                  `json:"resolved_at,omitempty"`
	ResolutionNote string                  `json:"resolution_note,omitempty"`
}

// TargetSummary is the decayed epistemic, environmental gradient, seismic wavefield,
// and topology-aware routing state for one target.
type TargetSummary struct {
	Target                   string                       `json:"target"`
	RouteStatus              string                       `json:"route_status"`
	ScoreMilli               int64                        `json:"score_milli"`
	ScorePPM                 int64                        `json:"score_ppm"`
	ExpectedProbPPM          int64                        `json:"expected_prob_ppm"`
	Opinion                  epistemic.OpinionPPM         `json:"opinion"`
	EchoSuppressedCount      int                          `json:"echo_suppressed_count"`
	EffectiveConductancePPM  int64                        `json:"effective_conductance_ppm"`
	UpstreamRedBlocked       bool                         `json:"upstream_red_blocked"`
	BlockingChain            []string                     `json:"blocking_chain,omitempty"`
	HasVerifiedRed           bool                         `json:"has_verified_red"`
	ActiveRedIDs             []string                     `json:"active_red_ids,omitempty"`
	PendingRedCount          int                          `json:"pending_red_count"`
	PendingRedIDs            []string                     `json:"pending_red_ids,omitempty"`
	InCooldown               bool                         `json:"in_cooldown"`
	CooldownUntil            string                       `json:"cooldown_until,omitempty"`
	DaysSinceLast            int64                        `json:"days_since_last"`
	LastNote                 string                       `json:"last_note,omitempty"`
	DepthInclinationPPM      int64                        `json:"depth_inclination_ppm,omitempty"`
	CO2ConcentrationPPM      int64                        `json:"co2_concentration_ppm,omitempty"`
	ThermalChurnPPM          int64                        `json:"thermal_churn_ppm,omitempty"`
	DynamicMaxHops           int                          `json:"dynamic_max_hops,omitempty"`
	VentilationZone          bionav.VentilationZone       `json:"ventilation_zone,omitempty"`
	LocalTremorPPM           int64                        `json:"local_tremor_ppm,omitempty"`
	SeismicFieldPPM          int64                        `json:"seismic_field_ppm,omitempty"`
	SeismicQuarantineAdvised bool                         `json:"seismic_quarantine_advised,omitempty"`
	SeismicContributors      []string                     `json:"seismic_contributors,omitempty"`
	DirectedPheromones       []bionav.EdgePheromoneTensor `json:"directed_pheromones,omitempty"`
}

// MarkOptions encapsulates extended multi-channel directed pheromone marking parameters.
type MarkOptions struct {
	Module        string
	FromTarget    string
	Target        string
	Channel       string
	Symbol        string
	Until         string
	Note          string
	Actor         string
	HumanVerified bool
	EvidenceHash  string
	EpistemicTier epistemic.EpistemicTier
}

func validateModuleID(id string) error {
	if id == "" {
		return ErrInvalidIdentifier
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		isAlpha := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		if !isAlpha && !isDigit && c != '_' && c != '-' {
			return fmt.Errorf("%w: %q", ErrInvalidIdentifier, id)
		}
	}
	return nil
}

func mapSymbol(sym string) (string, error) {
	switch sym {
	case "+":
		return "plus", nil
	case "-":
		return "minus", nil
	case "x", "X":
		return "red", nil
	case "~":
		return "cooldown", nil
	case "!":
		return "timeout", nil
	default:
		return "", ErrUnknownSymbol
	}
}

func newID(prefix string) (string, error) {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s_%d_%s", prefix, time.Now().UTC().UnixNano(), hex.EncodeToString(b[:])), nil
}

// Mark appends a new stigmergy signal. Unverified "x" red shields are forced
// into "proposed" status by the A-Lang ClassifyWriteMode transform.
func Mark(ws *sandbox.WorkspaceFS, module, target, symbol, until, note, actor string, humanVerified bool, now time.Time) (Entry, error) {
	return MarkWithEvidence(ws, module, target, symbol, until, note, actor, humanVerified, "", "", now)
}

// MarkWithEvidence appends a new stigmergy signal with optional EvidenceHash lineage
// and EpistemicTier provenance for anti-echo-chamber deduplication and fusion.
func MarkWithEvidence(
	ws *sandbox.WorkspaceFS,
	module, target, symbol, until, note, actor string,
	humanVerified bool,
	evidenceHash string,
	epistemicTier epistemic.EpistemicTier,
	now time.Time,
) (Entry, error) {
	return MarkWithOptions(ws, MarkOptions{
		Module:        module,
		Target:        target,
		Symbol:        symbol,
		Until:         until,
		Note:          note,
		Actor:         actor,
		HumanVerified: humanVerified,
		EvidenceHash:  evidenceHash,
		EpistemicTier: epistemicTier,
	}, now)
}

// MarkWithOptions writes a marking event supporting leafcutter-ant directed edges (FromTarget -> Target) and four-channel chemical pheromones,
// protecting WAL writes and trailing torn-line auto-healing with an OS kernel-level file lock.
func MarkWithOptions(ws *sandbox.WorkspaceFS, opts MarkOptions, now time.Time) (Entry, error) {
	if err := validateModuleID(opts.Module); err != nil {
		return Entry{}, err
	}
	target := strings.TrimSpace(opts.Target)
	if target == "" {
		return Entry{}, fmt.Errorf("%w: empty target", ErrInvalidIdentifier)
	}
	fromTarget := strings.TrimSpace(opts.FromTarget)
	ch, err := bionav.NormalizePheromoneChannel(opts.Channel)
	if err != nil {
		return Entry{}, err
	}
	alangSym, err := mapSymbol(strings.TrimSpace(opts.Symbol))
	if err != nil {
		return Entry{}, err
	}
	if alangSym == "cooldown" {
		if _, err := time.Parse("2006-01-02", strings.TrimSpace(opts.Until)); err != nil {
			return Entry{}, ErrInvalidUntil
		}
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}

	var tier epistemic.EpistemicTier
	if strings.TrimSpace(string(opts.EpistemicTier)) != "" {
		parsedTier, err := epistemic.ParseEpistemicTier(string(opts.EpistemicTier))
		if err != nil {
			return Entry{}, err
		}
		if alangSym == "red" && !opts.HumanVerified && (parsedTier == epistemic.TierVerified || parsedTier == epistemic.TierAxiom) {
			return Entry{}, fmt.Errorf("%w (got tier=%s)", ErrTierPrivilegeEscalation, parsedTier)
		}
		tier = parsedTier
	} else if opts.HumanVerified {
		tier = epistemic.TierVerified
	} else {
		tier = epistemic.TierClaim
	}

	res := signalpolicy.TransformClassifyWriteMode(signalpolicy.ClassifyWriteModeInput{
		Symbol:        alangSym,
		HumanVerified: opts.HumanVerified,
	})
	if !res.Ok {
		return Entry{}, fmt.Errorf("signal: alang classify_write_mode failed: %v", res.Errors)
	}

	status := StatusVerified
	if res.Value.Mode == "proposed_only" {
		status = StatusProposed
	}

	id, err := newID("sig")
	if err != nil {
		return Entry{}, err
	}

	entry := Entry{
		ID:            id,
		RecordType:    RecordMark,
		Module:        opts.Module,
		FromTarget:    fromTarget,
		Target:        target,
		Channel:       string(ch),
		Symbol:        opts.Symbol,
		AlangSymbol:   alangSym,
		Status:        status,
		Until:         strings.TrimSpace(opts.Until),
		Note:          strings.TrimSpace(opts.Note),
		Actor:         opts.Actor,
		EvidenceHash:  strings.TrimSpace(opts.EvidenceHash),
		EpistemicTier: tier,
		CreatedAt:     now.UTC(),
	}
	if status == StatusVerified && alangSym == "red" {
		entry.VerifiedBy = opts.Actor
		entry.VerifiedAt = now.UTC().Format(time.RFC3339)
	}

	raw, err := json.Marshal(entry)
	if err != nil {
		return Entry{}, err
	}
	if err := ws.WithLock("signals", func() error {
		if err := healTrailingTornLineUnlocked(ws); err != nil {
			return err
		}
		return ws.AppendLine(signalsFile, string(raw))
	}); err != nil {
		return Entry{}, err
	}
	return entry, nil
}

// healTrailingTornLineUnlocked checks for an unterminated trailing fragment (Torn Write) before appending;
// if an unterminated, unparseable JSON tail is detected, it atomically truncates the file back to the last valid record.
func healTrailingTornLineUnlocked(ws *sandbox.WorkspaceFS) error {
	exists, err := ws.Exists(signalsFile)
	if err != nil || !exists {
		return err
	}
	data, err := ws.ReadFile(signalsFile)
	if err != nil || len(data) == 0 || data[len(data)-1] == '\n' {
		return err
	}
	lastNL := bytes.LastIndexByte(data, '\n')
	tail := bytes.TrimSpace(data[lastNL+1:])
	if len(tail) == 0 {
		return nil
	}
	var probe Entry
	if json.Unmarshal(tail, &probe) == nil {
		// Last line is valid JSON but missing a trailing newline: append newline so the next record does not concatenate.
		return ws.WriteFileAtomic(signalsFile, append(data, '\n'))
	}
	// Last line is a half-written crash fragment: safely truncate back to the last complete newline-terminated record.
	if lastNL < 0 {
		return ws.WriteFileAtomic(signalsFile, []byte{})
	}
	return ws.WriteFileAtomic(signalsFile, data[:lastNL+1])
}

// LoadAll reads .phycord/signals.jsonl under cross-process lock and chronologically
// folds immutable WAL events into each signal's latest state, automatically healing
// uncommitted torn trailing fragments from abrupt crashes.
func LoadAll(ws *sandbox.WorkspaceFS) ([]Entry, error) {
	var out []Entry
	err := ws.WithLock("signals", func() error {
		var lerr error
		out, lerr = loadAllUnlocked(ws)
		return lerr
	})
	return out, err
}

func loadAllUnlocked(ws *sandbox.WorkspaceFS) ([]Entry, error) {
	exists, err := ws.Exists(signalsFile)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, nil
	}
	data, err := ws.ReadFile(signalsFile)
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, nil
	}

	endsWithNewline := len(data) > 0 && data[len(data)-1] == '\n'
	rawLines := strings.Split(string(data), "\n")
	type rawRecord struct {
		entry   Entry
		lineIdx int
	}

	byID := make(map[string]Entry, len(rawLines))
	order := make([]string, 0, len(rawLines))
	mutations := make([]rawRecord, 0)

	for idx, line := range rawLines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		var e Entry
		if err := json.Unmarshal([]byte(trimmed), &e); err != nil {
			// If this is the final line and lacks a trailing '\n', treat it as a crash/SIGKILL torn tail and auto-heal by ignoring it.
			if idx == len(rawLines)-1 && !endsWithNewline {
				continue
			}
			return nil, fmt.Errorf("signal: parse line: %w", err)
		}
		switch e.RecordType {
		case "", RecordMark:
			if _, seen := byID[e.ID]; !seen {
				order = append(order, e.ID)
			}
			byID[e.ID] = e
		case RecordVerify, RecordResolve:
			mutations = append(mutations, rawRecord{entry: e, lineIdx: idx})
		default:
			return nil, fmt.Errorf("signal: unknown record_type %q", e.RecordType)
		}
	}

	eventTime := func(e Entry) time.Time {
		if e.EventAt != nil && !e.EventAt.IsZero() {
			return e.EventAt.UTC()
		}
		return e.CreatedAt.UTC()
	}

	sort.Slice(mutations, func(i, j int) bool {
		ti := eventTime(mutations[i].entry)
		tj := eventTime(mutations[j].entry)
		if !ti.Equal(tj) {
			return ti.Before(tj)
		}
		return mutations[i].lineIdx < mutations[j].lineIdx
	})

	for _, m := range mutations {
		ev := m.entry
		refID := ev.RefID
		if refID == "" {
			refID = ev.ID
		}
		cur, ok := byID[refID]
		if !ok {
			continue
		}
		switch ev.RecordType {
		case RecordVerify:
			if cur.Status == StatusResolved {
				continue
			}
			cur.Status = ev.Status
			cur.VerifiedBy = ev.VerifiedBy
			cur.VerifiedAt = ev.VerifiedAt
			byID[refID] = cur
		case RecordResolve:
			if cur.Status == StatusRejected {
				continue
			}
			cur.Status = StatusResolved
			cur.ResolvedBy = ev.ResolvedBy
			cur.ResolvedAt = ev.ResolvedAt
			cur.ResolutionNote = ev.ResolutionNote
			byID[refID] = cur
		}
	}

	out := make([]Entry, 0, len(order))
	for _, id := range order {
		out = append(out, byID[id])
	}
	return out, nil
}

// Verify appends an immutable verify event record to .phycord/signals.jsonl,
// transitioning a proposed signal to verified or rejected without overwriting.
func Verify(ws *sandbox.WorkspaceFS, id string, approve bool, actor string, now time.Time) (Entry, error) {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	var updated Entry
	err := ws.WithLock("signals", func() error {
		entries, err := loadAllUnlocked(ws)
		if err != nil {
			return err
		}

		idx := -1
		for i := range entries {
			if entries[i].ID == id {
				idx = i
				break
			}
		}
		if idx < 0 {
			return ErrSignalNotFound
		}
		if entries[idx].Status == StatusResolved {
			return ErrSignalAlreadyResolved
		}

		newStatus := StatusRejected
		if approve {
			res := signalpolicy.CheckSignalWriteRule(signalpolicy.SignalWriteRuleInput{
				Symbol:        entries[idx].AlangSymbol,
				HumanVerified: true,
			})
			if !res.Ok {
				return fmt.Errorf("signal: alang verify failed: %v", res.Errors)
			}
			newStatus = StatusVerified
		}

		ts := now.UTC()
		evID, err := newID("evt")
		if err != nil {
			return err
		}
		evt := Entry{
			ID:         evID,
			RecordType: RecordVerify,
			RefID:      id,
			EventID:    evID,
			EventAt:    &ts,
			Module:     entries[idx].Module,
			Target:     entries[idx].Target,
			Status:     newStatus,
			Actor:      actor,
			VerifiedBy: actor,
			VerifiedAt: ts.Format(time.RFC3339),
			CreatedAt:  ts,
		}

		raw, err := json.Marshal(evt)
		if err != nil {
			return err
		}
		if err := healTrailingTornLineUnlocked(ws); err != nil {
			return err
		}
		if err := ws.AppendLine(signalsFile, string(raw)); err != nil {
			return err
		}

		entries[idx].Status = newStatus
		entries[idx].VerifiedBy = evt.VerifiedBy
		entries[idx].VerifiedAt = evt.VerifiedAt
		updated = entries[idx]
		return nil
	})
	return updated, err
}

// Resolve appends an immutable resolve event record to .phycord/signals.jsonl,
// clearing an active or proposed red-shield signal enforced by signal_resolve_rule.
func Resolve(ws *sandbox.WorkspaceFS, id, reason, actor string, humanVerified bool, now time.Time) (Entry, error) {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	var updated Entry
	err := ws.WithLock("signals", func() error {
		entries, err := loadAllUnlocked(ws)
		if err != nil {
			return err
		}

		idx := -1
		for i := range entries {
			if entries[i].ID == id {
				idx = i
				break
			}
		}
		if idx < 0 {
			return ErrSignalNotFound
		}
		if entries[idx].Status == StatusResolved {
			return ErrSignalAlreadyResolved
		}
		if entries[idx].Status == StatusRejected {
			return ErrCannotResolveRejected
		}

		trimmedReason := strings.TrimSpace(reason)
		reasonLen := int64(len([]rune(trimmedReason)))
		if reasonLen > 2000 {
			reasonLen = 2000
		}

		res := signalpolicy.CheckSignalResolveRule(signalpolicy.SignalResolveRuleInput{
			Symbol:        entries[idx].AlangSymbol,
			HumanVerified: humanVerified,
			ReasonLen:     reasonLen,
		})
		if !res.Ok {
			return fmt.Errorf("signal: signal_resolve_rule rejected: %s", strings.Join(res.Errors, ", "))
		}

		ts := now.UTC()
		evID, err := newID("evt")
		if err != nil {
			return err
		}
		evt := Entry{
			ID:             evID,
			RecordType:     RecordResolve,
			RefID:          id,
			EventID:        evID,
			EventAt:        &ts,
			Module:         entries[idx].Module,
			Target:         entries[idx].Target,
			Status:         StatusResolved,
			Actor:          actor,
			ResolvedBy:     actor,
			ResolvedAt:     ts.Format(time.RFC3339),
			ResolutionNote: trimmedReason,
			CreatedAt:      ts,
		}

		raw, err := json.Marshal(evt)
		if err != nil {
			return err
		}
		if err := healTrailingTornLineUnlocked(ws); err != nil {
			return err
		}
		if err := ws.AppendLine(signalsFile, string(raw)); err != nil {
			return err
		}

		entries[idx].Status = StatusResolved
		entries[idx].ResolvedBy = evt.ResolvedBy
		entries[idx].ResolvedAt = evt.ResolvedAt
		entries[idx].ResolutionNote = trimmedReason
		updated = entries[idx]
		return nil
	})
	return updated, err
}

// ListByModule returns signal entries for a module, optionally filtered by status.
func ListByModule(ws *sandbox.WorkspaceFS, module string, status Status) ([]Entry, error) {
	if err := validateModuleID(module); err != nil {
		return nil, err
	}
	entries, err := LoadAll(ws)
	if err != nil {
		return nil, err
	}
	var out []Entry
	for _, e := range entries {
		if e.Module != module {
			continue
		}
		if status != "" && e.Status != status {
			continue
		}
		out = append(out, e)
	}
	return out, nil
}

// CountBlockingRed returns the number of verified red-shield targets in a module.
func CountBlockingRed(ws *sandbox.WorkspaceFS, module string, now time.Time) (int64, error) {
	summaries, err := Sense(ws, module, now)
	if err != nil {
		return 0, err
	}
	var count int64
	for _, s := range summaries {
		if s.HasVerifiedRed {
			count++
		}
	}
	return count, nil
}

// CountBlockingAll returns direct verified red-shield targets, upstream topology-blocked
// targets, and their shortest blocking chains within maxHops.
func CountBlockingAll(ws *sandbox.WorkspaceFS, module string, now time.Time, maxHops int) (directReds int64, upstreamReds int64, chains [][]string, err error) {
	summaries, err := SenseWithTopology(ws, module, now, maxHops)
	if err != nil {
		return 0, 0, nil, err
	}
	for _, s := range summaries {
		if s.HasVerifiedRed {
			directReds++
		} else if s.UpstreamRedBlocked {
			upstreamReds++
			if len(s.BlockingChain) > 0 {
				cp := make([]string, len(s.BlockingChain))
				copy(cp, s.BlockingChain)
				chains = append(chains, cp)
			}
		}
	}
	return directReds, upstreamReds, chains, nil
}

// TargetBlockingReport aggregates red-shield, golden-mole seismic resonance, and termite CO2 blocking analysis for the target subgraph (or full module).
type TargetBlockingReport struct {
	DirectReds          int64      `json:"direct_reds"`
	UpstreamReds        int64      `json:"upstream_reds"`
	BlockingChains      [][]string `json:"blocking_chains,omitempty"`
	MaxSeismicFieldPPM  int64      `json:"max_seismic_field_ppm,omitempty"`
	SeismicQuarantined  bool       `json:"seismic_quarantined,omitempty"`
	SeismicContributors []string   `json:"seismic_contributors,omitempty"`
	MaxCO2PPM           int64      `json:"max_co2_ppm,omitempty"`
	CO2Suffocated       bool       `json:"co2_suffocated,omitempty"`
	EffectiveMaxHops    int        `json:"effective_max_hops"`
}

// CountBlockingForTargets performs termite depth-adaptive radius pruning for the specified target list (falling back to full-module compatibility if empty),
// counting only direct red shields, upstream red shields, golden-mole seismic wavefield resonance, and termite CO2 asphyxiation reachable from the targets,
// preventing unrelated peripheral node red shields from causing false-positive blocks.
func CountBlockingForTargets(
	ws *sandbox.WorkspaceFS,
	module string,
	targets []string,
	now time.Time,
	maxHops int,
) (TargetBlockingReport, error) {
	if err := validateModuleID(module); err != nil {
		return TargetBlockingReport{}, err
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}

	// When no fixed maxHops (<= 0) is specified, automatically expand blast radius to the deep core's DynamicMaxHops (3..8) based on termite topological depth.
	effHops := maxHops
	if effHops <= 0 {
		effHops = epistemic.DefaultMaxHops
		edges, err := epistemic.LoadTopology(ws)
		if err != nil {
			return TargetBlockingReport{}, err
		}
		if len(edges) > 0 {
			depths := bionav.ComputeTopologyDepths(toWeightedEdges(edges))
			for _, d := range depths {
				g := bionav.ComputeNodeGradient("", d, 0, 0, 0)
				if g.DynamicMaxHops > effHops {
					effHops = g.DynamicMaxHops
				}
			}
		}
	}

	summaries, err := SenseWithTopology(ws, module, now, effHops)
	if err != nil {
		return TargetBlockingReport{}, err
	}

	report := TargetBlockingReport{EffectiveMaxHops: effHops}
	wanted := make(map[string]bool, len(targets))
	for _, t := range targets {
		t = strings.TrimSpace(t)
		if t != "" {
			wanted[t] = true
		}
	}

	contribSet := make(map[string]struct{})
	for _, s := range summaries {
		if len(wanted) > 0 && !wanted[s.Target] {
			continue
		}
		if s.HasVerifiedRed {
			report.DirectReds++
		} else if s.UpstreamRedBlocked {
			report.UpstreamReds++
			if len(s.BlockingChain) > 0 {
				cp := make([]string, len(s.BlockingChain))
				copy(cp, s.BlockingChain)
				report.BlockingChains = append(report.BlockingChains, cp)
			}
		}
		if s.SeismicFieldPPM > report.MaxSeismicFieldPPM {
			report.MaxSeismicFieldPPM = s.SeismicFieldPPM
		}
		if s.SeismicQuarantineAdvised {
			report.SeismicQuarantined = true
			for _, p := range s.SeismicContributors {
				contribSet[p] = struct{}{}
			}
		}
		if s.CO2ConcentrationPPM > report.MaxCO2PPM {
			report.MaxCO2PPM = s.CO2ConcentrationPPM
		}
		if s.CO2ConcentrationPPM >= bionav.CO2BackpressurePPM {
			report.CO2Suffocated = true
		}
	}
	if len(contribSet) > 0 {
		report.SeismicContributors = make([]string, 0, len(contribSet))
		for p := range contribSet {
			report.SeismicContributors = append(report.SeismicContributors, p)
		}
		sort.Strings(report.SeismicContributors)
	}
	return report, nil
}

func toWeightedEdges(edges []epistemic.DirectedEdge) []bionav.WeightedEdge {
	out := make([]bionav.WeightedEdge, 0, len(edges))
	for _, e := range edges {
		out = append(out, bionav.WeightedEdge{
			From:      e.From,
			To:        e.To,
			WeightPPM: e.WeightPPM,
		})
	}
	return out
}

// Sense computes fixed-point subjective logic fusion and topology-aware blast radius
// (using default maxHops=3 when topology files exist in the workspace).
func Sense(ws *sandbox.WorkspaceFS, module string, now time.Time) ([]TargetSummary, error) {
	return SenseWithTopology(ws, module, now, epistemic.DefaultMaxHops)
}

// SenseWithTopology computes fixed-point subjective logic fusion, anti-echo-chamber
// deduplication, Termite environmental gradients, directed multi-compound pheromones,
// Golden-Mole seismic wavefield interference, and graphify blast-radius propagation.
func SenseWithTopology(ws *sandbox.WorkspaceFS, module string, now time.Time, maxHops int) ([]TargetSummary, error) {
	if err := validateModuleID(module); err != nil {
		return nil, err
	}
	entries, err := LoadAll(ws)
	if err != nil {
		return nil, err
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}

	edges, err := epistemic.LoadTopology(ws)
	if err != nil {
		return nil, err
	}
	bEdges := toWeightedEdges(edges)
	depths := bionav.ComputeTopologyDepths(bEdges)

	type acc struct {
		events         []epistemic.EvidenceEvent
		timeoutEvents  []epistemic.EvidenceEvent
		proposedHashes map[string]struct{}
		hasRed         bool
		activeRedIDs   []string
		pendingRed     int
		pendingRedIDs  []string
		inCooldown     bool
		cooldownUntil  string
		latestAt       time.Time
		lastNote       string
		recentNegCount int64
		recentAllCount int64
		directed       []bionav.DirectedSignalSample
	}
	byTarget := map[string]*acc{}

	for _, e := range entries {
		if e.Module != module || e.Status == StatusRejected {
			continue
		}
		a, ok := byTarget[e.Target]
		if !ok {
			a = &acc{proposedHashes: make(map[string]struct{})}
			byTarget[e.Target] = a
		}
		if e.CreatedAt.After(a.latestAt) {
			a.latestAt = e.CreatedAt
			if e.Note != "" {
				a.lastNote = e.Note
			}
		}

		elapsed := now.Sub(e.CreatedAt)
		if elapsed < 0 {
			elapsed = 0
		}
		if elapsed <= 7*24*time.Hour {
			a.recentAllCount++
		}

		if e.Status == StatusResolved {
			continue
		}
		if e.AlangSymbol == "red" && e.Status == StatusProposed {
			a.pendingRed++
			a.pendingRedIDs = append(a.pendingRedIDs, e.ID)
			if elapsed <= 24*time.Hour {
				hKey := strings.TrimSpace(e.EvidenceHash)
				if hKey == "" {
					hKey = "anon:" + e.Target
				}
				a.proposedHashes[hKey] = struct{}{}
			}
			continue
		}

		tier := e.EpistemicTier
		if !tier.Valid() {
			if e.Status == StatusVerified && e.AlangSymbol == "red" {
				tier = epistemic.TierVerified
			} else {
				tier = epistemic.TierClaim
			}
		}

		// Collect leafcutter-ant directed multi-channel pheromone samples (when FromTarget is specified).
		if strings.TrimSpace(e.FromTarget) != "" {
			ch := bionav.PheromoneChannel(strings.TrimSpace(e.Channel))
			if ch == "" {
				switch e.AlangSymbol {
				case "red":
					ch = bionav.ChannelSafety
				case "timeout", "minus":
					ch = bionav.ChannelLatency
				default:
					ch = bionav.ChannelThroughput
				}
			}
			delta := tier.WeightPPM()
			if e.AlangSymbol == "minus" || e.AlangSymbol == "red" || e.AlangSymbol == "timeout" {
				delta = -delta
			}
			a.directed = append(a.directed, bionav.DirectedSignalSample{
				From:      e.FromTarget,
				To:        e.Target,
				Channel:   ch,
				DeltaPPM:  delta,
				Timestamp: e.CreatedAt,
			})
		}

		switch e.AlangSymbol {
		case "plus":
			a.events = append(a.events, epistemic.EvidenceEvent{
				ID:           e.ID,
				Polarity:     1,
				WeightPPM:    (tier.WeightPPM()*2 + 1) / 3,
				HalfLifeSec:  30 * 86400,
				Tier:         tier,
				EvidenceHash: e.EvidenceHash,
				Actor:        e.Actor,
				Timestamp:    e.CreatedAt,
			})
		case "minus":
			if elapsed <= 7*24*time.Hour {
				a.recentNegCount++
			}
			a.events = append(a.events, epistemic.EvidenceEvent{
				ID:           e.ID,
				Polarity:     -1,
				WeightPPM:    tier.WeightPPM(),
				HalfLifeSec:  45 * 86400,
				Tier:         tier,
				EvidenceHash: e.EvidenceHash,
				Actor:        e.Actor,
				Timestamp:    e.CreatedAt,
			})
		case "red":
			// Only verified, unresolved red reaches here; active for 150 days.
			if elapsed <= 150*24*time.Hour {
				a.hasRed = true
				a.activeRedIDs = append(a.activeRedIDs, e.ID)
				if elapsed <= 7*24*time.Hour {
					a.recentNegCount += 2
				}
				w := tier.WeightPPM()
				if w < 900_000 {
					w = 900_000
				}
				a.events = append(a.events, epistemic.EvidenceEvent{
					ID:           e.ID,
					Polarity:     -1,
					WeightPPM:    w,
					HalfLifeSec:  150 * 86400,
					Tier:         tier,
					EvidenceHash: e.EvidenceHash,
					Actor:        e.Actor,
					Timestamp:    e.CreatedAt,
					IsRed:        true,
				})
			}
		case "cooldown":
			if untilDate, err := time.Parse("2006-01-02", e.Until); err == nil {
				endOfUntil := untilDate.Add(24 * time.Hour)
				if now.Before(endOfUntil) {
					a.inCooldown = true
					if e.Until > a.cooldownUntil {
						a.cooldownUntil = e.Until
					}
				}
			}
		case "timeout":
			// Golden-mole low-frequency seismic pulse: does not pollute Subjective Logic RouteStatus, but injects a 6-hour half-life low-frequency micro-seismic source into the wavefield.
			if elapsed <= 24*time.Hour {
				a.recentNegCount++
				a.timeoutEvents = append(a.timeoutEvents, epistemic.EvidenceEvent{
					ID:           e.ID,
					Polarity:     -1,
					WeightPPM:    (tier.WeightPPM() * 4) / 10, // Single micro-seismic base amplitude
					HalfLifeSec:  6 * 3600,
					Tier:         tier,
					EvidenceHash: e.EvidenceHash,
					Actor:        e.Actor,
					Timestamp:    e.CreatedAt,
				})
			}
		}
	}

	localStates := make(map[string]epistemic.LocalTargetState, len(byTarget))
	fusions := make(map[string]epistemic.FusionResult, len(byTarget))
	gradients := make(map[string]bionav.EnvironmentalGradient, len(byTarget))
	localTremors := make(map[string]int64, len(byTarget))

	for target, a := range byTarget {
		daysSince := int64(now.Sub(a.latestAt) / (24 * time.Hour))
		if daysSince < 0 {
			daysSince = 0
		}
		if daysSince > 3650 {
			daysSince = 3650
		}

		grad := bionav.ComputeNodeGradient(target, depths[target], 0, a.recentNegCount, a.recentAllCount)
		gradients[target] = grad

		// Apply termite depth conservative prior BaseRate (if node has no topological depth, ConservativePriorPPM == 500_000, matching default).
		fusion := epistemic.FuseEventsWithBaseRate(a.events, now, grad.ConservativePriorPPM)
		fusions[target] = fusion
		localStates[target] = epistemic.LocalTargetState{
			Target:        target,
			HasDirectRed:  a.hasRed,
			InCooldown:    a.inCooldown,
			DaysSinceLast: daysSince,
			ScoreMilli:    fusion.ScoreMilli,
			Opinion:       fusion.Opinion,
		}

		// Compute golden-mole local low-frequency seismic source amplitude (anti-Sybil per-node cap: a single unverified node can never reach 800_000 PPM alone).
		var tremor int64
		if len(a.timeoutEvents) > 0 {
			tFusion := epistemic.FuseEvents(a.timeoutEvents, now)
			tAmp := tFusion.Opinion.Disbelief
			if tAmp > 300_000 {
				tAmp = 300_000
			}
			tremor += tAmp
		}
		if !a.hasRed && fusion.Opinion.Disbelief > 0 {
			fAmp := (fusion.Opinion.Disbelief * 6) / 10
			if fAmp > 350_000 {
				fAmp = 350_000
			}
			tremor += fAmp
		}
		if len(a.proposedHashes) > 0 {
			// Cap unverified proposed red-shield single-node micro-seismic amplitude at 150_000 PPM (prevents a single rogue subagent from triggering DoS).
			pAmp := int64(len(a.proposedHashes)) * 75_000
			if pAmp > 150_000 {
				pAmp = 150_000
			}
			tremor += pAmp
		}
		if a.hasRed {
			tremor = bionav.PPM
		}
		if tremor > bionav.PPM {
			tremor = bionav.PPM
		}
		if tremor > 0 {
			localTremors[target] = tremor
		}
	}

	propagated := epistemic.PropagateBlastRadius(localStates, edges, maxHops)
	seismicReports := bionav.SolveSeismicWavefield(localTremors, bEdges, maxHops, bionav.DefaultSeismicDampPPM)

	// Ensure upstream topological nodes affected by the golden-mole seismic wavefield also appear in the output summary.
	allOutTargets := make(map[string]struct{}, len(propagated)+len(seismicReports))
	for t := range propagated {
		allOutTargets[t] = struct{}{}
	}
	for t, sr := range seismicReports {
		if sr.ResonantFieldPPM > 0 {
			allOutTargets[t] = struct{}{}
		}
	}

	out := make([]TargetSummary, 0, len(allOutTargets))
	for target := range allOutTargets {
		pt, hasProp := propagated[target]
		if !hasProp {
			grad := bionav.ComputeNodeGradient(target, depths[target], 0, 0, 0)
			pt = epistemic.PropagatedTarget{
				LocalTargetState: epistemic.LocalTargetState{
					Target:  target,
					Opinion: epistemic.VacuousOpinion(grad.ConservativePriorPPM),
				},
				EffectiveConductancePPM: epistemic.PPM,
			}
		}

		a := byTarget[target]
		grad, hasGrad := gradients[target]
		if !hasGrad {
			grad = bionav.ComputeNodeGradient(target, depths[target], 0, 0, 0)
		}
		sr := seismicReports[target]

		var (
			activeRedIDs       []string
			pendingRedCount    int
			pendingRedIDs      []string
			cooldownUntil      string
			lastNote           string
			fusion             epistemic.FusionResult
			directedPheromones []bionav.EdgePheromoneTensor
		)
		if a != nil {
			activeRedIDs = a.activeRedIDs
			pendingRedCount = a.pendingRed
			pendingRedIDs = a.pendingRedIDs
			cooldownUntil = a.cooldownUntil
			lastNote = a.lastNote
			fusion = fusions[target]
			directedPheromones = bionav.AggregateEdgePheromones(a.directed)
		} else {
			fusion = epistemic.FusionResult{
				Opinion:         pt.Opinion,
				ScoreMilli:      pt.ScoreMilli,
				ScorePPM:        pt.Opinion.ScorePPM(),
				ExpectedProbPPM: pt.Opinion.ExpectedProbPPM(),
			}
		}

		res := signalpolicy.TransformClassifyRouteStatus(signalpolicy.ClassifyRouteStatusInput{
			HasVerifiedRed: pt.HasDirectRed,
			InCooldown:     pt.InCooldown,
			DaysSinceLast:  pt.DaysSinceLast,
			ScoreMilli:     pt.ScoreMilli,
		})
		routeStatus := "healthy"
		if res.Ok {
			routeStatus = res.Value.Status
		}

		out = append(out, TargetSummary{
			Target:                   target,
			RouteStatus:              routeStatus,
			ScoreMilli:               pt.ScoreMilli,
			ScorePPM:                 fusion.ScorePPM,
			ExpectedProbPPM:          fusion.ExpectedProbPPM,
			Opinion:                  pt.Opinion,
			EchoSuppressedCount:      fusion.EchoSuppressedCount,
			EffectiveConductancePPM:  pt.EffectiveConductancePPM,
			UpstreamRedBlocked:       pt.UpstreamRedBlocked,
			BlockingChain:            pt.BlockingChain,
			HasVerifiedRed:           pt.HasDirectRed,
			ActiveRedIDs:             activeRedIDs,
			PendingRedCount:          pendingRedCount,
			PendingRedIDs:            pendingRedIDs,
			InCooldown:               pt.InCooldown,
			CooldownUntil:            cooldownUntil,
			DaysSinceLast:            pt.DaysSinceLast,
			LastNote:                 lastNote,
			DepthInclinationPPM:      grad.DepthInclinationPPM,
			CO2ConcentrationPPM:      grad.CO2ConcentrationPPM,
			ThermalChurnPPM:          grad.ThermalChurnPPM,
			DynamicMaxHops:           grad.DynamicMaxHops,
			VentilationZone:          grad.VentilationZone,
			LocalTremorPPM:           sr.LocalTremorPPM,
			SeismicFieldPPM:          sr.ResonantFieldPPM,
			SeismicQuarantineAdvised: sr.QuarantineAdvised,
			SeismicContributors:      sr.ContributingPeers,
			DirectedPheromones:       directedPheromones,
		})
	}

	priority := map[string]int{
		"red_blocked":     0,
		"cooldown_active": 2,
		"friction":        3,
		"overgrown":       4,
		"healthy":         5,
	}
	sortRank := func(s TargetSummary) int {
		if s.RouteStatus == "red_blocked" {
			return 0
		}
		if s.UpstreamRedBlocked {
			return 1
		}
		if p, ok := priority[s.RouteStatus]; ok {
			return p
		}
		return 5
	}
	sort.Slice(out, func(i, j int) bool {
		pi, pj := sortRank(out[i]), sortRank(out[j])
		if pi != pj {
			return pi < pj
		}
		return out[i].Target < out[j].Target
	})
	return out, nil
}
