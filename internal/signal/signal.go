package signal

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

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
	ErrCannotResolveRejected = errors.New("signal: cannot resolve a rejected signal")
	ErrSignalAlreadyResolved = errors.New("signal: cannot verify an already resolved signal")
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
	Target         string                  `json:"target"`
	Symbol         string                  `json:"symbol"`       // "+", "-", "x", "~", "!"
	AlangSymbol    string                  `json:"alang_symbol"` // "plus", "minus", "red", "cooldown", "timeout"
	Status         Status                  `json:"status"`       // "proposed", "verified", "rejected", "resolved"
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

// TargetSummary is the decayed epistemic and topology-aware routing state for one target.
type TargetSummary struct {
	Target                  string               `json:"target"`
	RouteStatus             string               `json:"route_status"`
	ScoreMilli              int64                `json:"score_milli"`
	ScorePPM                int64                `json:"score_ppm"`
	ExpectedProbPPM         int64                `json:"expected_prob_ppm"`
	Opinion                 epistemic.OpinionPPM `json:"opinion"`
	EchoSuppressedCount     int                  `json:"echo_suppressed_count"`
	EffectiveConductancePPM int64                `json:"effective_conductance_ppm"`
	UpstreamRedBlocked      bool                 `json:"upstream_red_blocked"`
	BlockingChain           []string             `json:"blocking_chain,omitempty"`
	HasVerifiedRed          bool                 `json:"has_verified_red"`
	ActiveRedIDs            []string             `json:"active_red_ids,omitempty"`
	PendingRedCount         int                  `json:"pending_red_count"`
	PendingRedIDs           []string             `json:"pending_red_ids,omitempty"`
	InCooldown              bool                 `json:"in_cooldown"`
	CooldownUntil           string               `json:"cooldown_until,omitempty"`
	DaysSinceLast           int64                `json:"days_since_last"`
	LastNote                string               `json:"last_note,omitempty"`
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
	if err := validateModuleID(module); err != nil {
		return Entry{}, err
	}
	target = strings.TrimSpace(target)
	if target == "" {
		return Entry{}, fmt.Errorf("%w: empty target", ErrInvalidIdentifier)
	}
	alangSym, err := mapSymbol(strings.TrimSpace(symbol))
	if err != nil {
		return Entry{}, err
	}
	if alangSym == "cooldown" {
		if _, err := time.Parse("2006-01-02", strings.TrimSpace(until)); err != nil {
			return Entry{}, ErrInvalidUntil
		}
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}

	var tier epistemic.EpistemicTier
	if strings.TrimSpace(string(epistemicTier)) != "" {
		parsedTier, err := epistemic.ParseEpistemicTier(string(epistemicTier))
		if err != nil {
			return Entry{}, err
		}
		tier = parsedTier
	} else if humanVerified {
		tier = epistemic.TierVerified
	} else {
		tier = epistemic.TierClaim
	}

	res := signalpolicy.TransformClassifyWriteMode(signalpolicy.ClassifyWriteModeInput{
		Symbol:        alangSym,
		HumanVerified: humanVerified,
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
		Module:        module,
		Target:        target,
		Symbol:        symbol,
		AlangSymbol:   alangSym,
		Status:        status,
		Until:         strings.TrimSpace(until),
		Note:          strings.TrimSpace(note),
		Actor:         actor,
		EvidenceHash:  strings.TrimSpace(evidenceHash),
		EpistemicTier: tier,
		CreatedAt:     now.UTC(),
	}
	if status == StatusVerified && alangSym == "red" {
		entry.VerifiedBy = actor
		entry.VerifiedAt = now.UTC().Format(time.RFC3339)
	}

	raw, err := json.Marshal(entry)
	if err != nil {
		return Entry{}, err
	}
	if err := ws.AppendLine(signalsFile, string(raw)); err != nil {
		return Entry{}, err
	}
	return entry, nil
}

// LoadAll reads .phycord/signals.jsonl and chronologically folds immutable WAL
// events (mark/verify/resolve, as well as legacy single-line JSON records) into
// each signal's latest state.
func LoadAll(ws *sandbox.WorkspaceFS) ([]Entry, error) {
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

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	type rawRecord struct {
		entry   Entry
		lineIdx int
	}

	byID := make(map[string]Entry, len(lines))
	order := make([]string, 0, len(lines))
	mutations := make([]rawRecord, 0)

	for idx, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var e Entry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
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
	entries, err := LoadAll(ws)
	if err != nil {
		return Entry{}, err
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}

	idx := -1
	for i := range entries {
		if entries[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return Entry{}, ErrSignalNotFound
	}
	if entries[idx].Status == StatusResolved {
		return Entry{}, ErrSignalAlreadyResolved
	}

	newStatus := StatusRejected
	if approve {
		res := signalpolicy.CheckSignalWriteRule(signalpolicy.SignalWriteRuleInput{
			Symbol:        entries[idx].AlangSymbol,
			HumanVerified: true,
		})
		if !res.Ok {
			return Entry{}, fmt.Errorf("signal: alang verify failed: %v", res.Errors)
		}
		newStatus = StatusVerified
	}

	ts := now.UTC()
	evID, err := newID("evt")
	if err != nil {
		return Entry{}, err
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
		return Entry{}, err
	}
	if err := ws.AppendLine(signalsFile, string(raw)); err != nil {
		return Entry{}, err
	}

	entries[idx].Status = newStatus
	entries[idx].VerifiedBy = evt.VerifiedBy
	entries[idx].VerifiedAt = evt.VerifiedAt
	return entries[idx], nil
}

// Resolve appends an immutable resolve event record to .phycord/signals.jsonl,
// clearing an active or proposed red-shield signal enforced by signal_resolve_rule.
func Resolve(ws *sandbox.WorkspaceFS, id, reason, actor string, humanVerified bool, now time.Time) (Entry, error) {
	entries, err := LoadAll(ws)
	if err != nil {
		return Entry{}, err
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}

	idx := -1
	for i := range entries {
		if entries[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return Entry{}, ErrSignalNotFound
	}
	if entries[idx].Status == StatusResolved {
		return Entry{}, ErrSignalAlreadyResolved
	}
	if entries[idx].Status == StatusRejected {
		return Entry{}, ErrCannotResolveRejected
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
		return Entry{}, fmt.Errorf("signal: signal_resolve_rule rejected: %s", strings.Join(res.Errors, ", "))
	}

	ts := now.UTC()
	evID, err := newID("evt")
	if err != nil {
		return Entry{}, err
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
		return Entry{}, err
	}
	if err := ws.AppendLine(signalsFile, string(raw)); err != nil {
		return Entry{}, err
	}

	entries[idx].Status = StatusResolved
	entries[idx].ResolvedBy = evt.ResolvedBy
	entries[idx].ResolvedAt = evt.ResolvedAt
	entries[idx].ResolutionNote = trimmedReason
	return entries[idx], nil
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

// Sense computes fixed-point subjective logic fusion and topology-aware blast radius
// (using default maxHops=3 when topology files exist in the workspace).
func Sense(ws *sandbox.WorkspaceFS, module string, now time.Time) ([]TargetSummary, error) {
	return SenseWithTopology(ws, module, now, epistemic.DefaultMaxHops)
}

// SenseWithTopology computes fixed-point subjective logic fusion, anti-echo-chamber
// deduplication, and graphify/topology blast-radius conductance propagation up to maxHops.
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

	type acc struct {
		events        []epistemic.EvidenceEvent
		hasRed        bool
		activeRedIDs  []string
		pendingRed    int
		pendingRedIDs []string
		inCooldown    bool
		cooldownUntil string
		latestAt      time.Time
		lastNote      string
	}
	byTarget := map[string]*acc{}

	for _, e := range entries {
		if e.Module != module || e.Status == StatusRejected {
			continue
		}
		a, ok := byTarget[e.Target]
		if !ok {
			a = &acc{}
			byTarget[e.Target] = a
		}
		if e.CreatedAt.After(a.latestAt) {
			a.latestAt = e.CreatedAt
			if e.Note != "" {
				a.lastNote = e.Note
			}
		}

		if e.Status == StatusResolved {
			continue
		}
		if e.AlangSymbol == "red" && e.Status == StatusProposed {
			a.pendingRed++
			a.pendingRedIDs = append(a.pendingRedIDs, e.ID)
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

		elapsed := now.Sub(e.CreatedAt)
		if elapsed < 0 {
			elapsed = 0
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
			// Episodic timeout: no penalty.
		}
	}

	localStates := make(map[string]epistemic.LocalTargetState, len(byTarget))
	fusions := make(map[string]epistemic.FusionResult, len(byTarget))
	for target, a := range byTarget {
		daysSince := int64(now.Sub(a.latestAt) / (24 * time.Hour))
		if daysSince < 0 {
			daysSince = 0
		}
		if daysSince > 3650 {
			daysSince = 3650
		}

		fusion := epistemic.FuseEvents(a.events, now)
		fusions[target] = fusion
		localStates[target] = epistemic.LocalTargetState{
			Target:        target,
			HasDirectRed:  a.hasRed,
			InCooldown:    a.inCooldown,
			DaysSinceLast: daysSince,
			ScoreMilli:    fusion.ScoreMilli,
			Opinion:       fusion.Opinion,
		}
	}

	edges, err := epistemic.LoadTopology(ws)
	if err != nil {
		return nil, err
	}
	propagated := epistemic.PropagateBlastRadius(localStates, edges, maxHops)

	out := make([]TargetSummary, 0, len(propagated))
	for target, pt := range propagated {
		a := byTarget[target]
		var (
			activeRedIDs        []string
			pendingRedCount     int
			pendingRedIDs       []string
			cooldownUntil       string
			lastNote            string
			fusion              epistemic.FusionResult
		)
		if a != nil {
			activeRedIDs = a.activeRedIDs
			pendingRedCount = a.pendingRed
			pendingRedIDs = a.pendingRedIDs
			cooldownUntil = a.cooldownUntil
			lastNote = a.lastNote
			fusion = fusions[target]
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
			Target:                  target,
			RouteStatus:             routeStatus,
			ScoreMilli:              pt.ScoreMilli,
			ScorePPM:                fusion.ScorePPM,
			ExpectedProbPPM:         fusion.ExpectedProbPPM,
			Opinion:                 pt.Opinion,
			EchoSuppressedCount:     fusion.EchoSuppressedCount,
			EffectiveConductancePPM: pt.EffectiveConductancePPM,
			UpstreamRedBlocked:      pt.UpstreamRedBlocked,
			BlockingChain:           pt.BlockingChain,
			HasVerifiedRed:          pt.HasDirectRed,
			ActiveRedIDs:            activeRedIDs,
			PendingRedCount:         pendingRedCount,
			PendingRedIDs:           pendingRedIDs,
			InCooldown:              pt.InCooldown,
			CooldownUntil:           cooldownUntil,
			DaysSinceLast:           pt.DaysSinceLast,
			LastNote:                lastNote,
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
