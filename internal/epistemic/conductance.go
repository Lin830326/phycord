package epistemic

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/Lin830326/phycord/internal/sandbox"
)

const (
	graphifyTopologyFile = "graphify-out/graph.json"
	phycordTopologyFile  = ".phycord/topology.json"

	ExtractedEdgeWeightPPM int64 = PPM
	InferredEdgeWeightPPM  int64 = 700_000
	AmbiguousEdgeWeightPPM int64 = 400_000
	CooldownConductancePPM int64 = 250_000
	DefaultMaxHops         int   = 3
)

// DirectedEdge represents a dependency edge From -> To (From depends on To).
type DirectedEdge struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Relation  string `json:"relation,omitempty"`
	WeightPPM int64  `json:"weight_ppm"`
}

// LocalTargetState captures the local epistemic and routing state for one target.
type LocalTargetState struct {
	Target        string     `json:"target"`
	HasDirectRed  bool       `json:"has_direct_red"`
	InCooldown    bool       `json:"in_cooldown"`
	DaysSinceLast int64      `json:"days_since_last"`
	ScoreMilli    int64      `json:"score_milli"`
	Opinion       OpinionPPM `json:"opinion"`
}

// PropagatedTarget enriches LocalTargetState with blast-radius conductance and chains.
type PropagatedTarget struct {
	LocalTargetState
	EffectiveConductancePPM int64    `json:"effective_conductance_ppm"`
	UpstreamRedBlocked      bool     `json:"upstream_red_blocked"`
	BlockingChain           []string `json:"blocking_chain,omitempty"`
}

// LoadTopology loads directed dependency edges from graphify-out/graph.json
// and/or .phycord/topology.json inside the sandbox. Missing files are not errors.
func LoadTopology(ws *sandbox.WorkspaceFS) ([]DirectedEdge, error) {
	if ws == nil {
		return nil, errors.New("epistemic: nil workspace")
	}

	var merged []DirectedEdge
	seen := make(map[string]int)
	addEdge := func(e DirectedEdge) {
		e.From = strings.TrimSpace(e.From)
		e.To = strings.TrimSpace(e.To)
		if e.From == "" || e.To == "" || e.From == e.To {
			return
		}
		if e.WeightPPM < 0 {
			e.WeightPPM = 0
		}
		if e.WeightPPM > PPM {
			e.WeightPPM = PPM
		}
		key := e.From + "\x00" + e.To + "\x00" + e.Relation
		if idx, ok := seen[key]; ok {
			merged[idx] = e
			return
		}
		seen[key] = len(merged)
		merged = append(merged, e)
	}

	if ok, err := ws.Exists(graphifyTopologyFile); err != nil {
		return nil, err
	} else if ok {
		data, err := ws.ReadFile(graphifyTopologyFile)
		if err != nil {
			return nil, err
		}
		edges, err := parseGraphifyJSON(data)
		if err != nil {
			return nil, fmt.Errorf("epistemic: parse %s: %w", graphifyTopologyFile, err)
		}
		for _, e := range edges {
			addEdge(e)
		}
	}

	if ok, err := ws.Exists(phycordTopologyFile); err != nil {
		return nil, err
	} else if ok {
		data, err := ws.ReadFile(phycordTopologyFile)
		if err != nil {
			return nil, err
		}
		edges, err := parsePhycordTopologyJSON(data)
		if err != nil {
			return nil, fmt.Errorf("epistemic: parse %s: %w", phycordTopologyFile, err)
		}
		for _, e := range edges {
			addEdge(e)
		}
	}

	return merged, nil
}

type phycordTopologyDoc struct {
	Edges []DirectedEdge `json:"edges"`
}

func parsePhycordTopologyJSON(data []byte) ([]DirectedEdge, error) {
	var doc phycordTopologyDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	out := make([]DirectedEdge, 0, len(doc.Edges))
	for _, e := range doc.Edges {
		if e.WeightPPM == 0 {
			e.WeightPPM = ExtractedEdgeWeightPPM
		}
		out = append(out, e)
	}
	return out, nil
}

type graphifyNode struct {
	ID    json.RawMessage `json:"id"`
	Label string          `json:"label"`
	Name  string          `json:"name"`
}

type graphifyLink struct {
	Source     json.RawMessage `json:"source"`
	Target     json.RawMessage `json:"target"`
	From       json.RawMessage `json:"from"`
	To         json.RawMessage `json:"to"`
	Relation   string          `json:"relation"`
	Label      string          `json:"label"`
	Type       string          `json:"type"`
	EdgeType   string          `json:"edge_type"`
	Confidence string          `json:"confidence"`
	Provenance string          `json:"provenance"`
	Tag        string          `json:"tag"`
	Kind       string          `json:"kind"`
	WeightPPM  *int64          `json:"weight_ppm"`
	Weight     json.RawMessage `json:"weight"`
}

type graphifyDoc struct {
	Nodes []graphifyNode `json:"nodes"`
	Links []graphifyLink `json:"links"`
	Edges []graphifyLink `json:"edges"`
}

func parseGraphifyJSON(data []byte) ([]DirectedEdge, error) {
	var doc graphifyDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}

	nodeIDs := make([]string, len(doc.Nodes))
	for i, n := range doc.Nodes {
		id := decodeNodeRef(n.ID, nil)
		if id == "" {
			id = strings.TrimSpace(n.Label)
		}
		if id == "" {
			id = strings.TrimSpace(n.Name)
		}
		nodeIDs[i] = id
	}

	rawLinks := doc.Links
	if len(doc.Edges) > 0 {
		rawLinks = append(append([]graphifyLink{}, doc.Links...), doc.Edges...)
	}

	out := make([]DirectedEdge, 0, len(rawLinks))
	for _, l := range rawLinks {
		srcRaw := l.Source
		if len(srcRaw) == 0 {
			srcRaw = l.From
		}
		dstRaw := l.Target
		if len(dstRaw) == 0 {
			dstRaw = l.To
		}
		from := decodeNodeRef(srcRaw, nodeIDs)
		to := decodeNodeRef(dstRaw, nodeIDs)
		if from == "" || to == "" {
			continue
		}

		rel := firstNonEmpty(l.Relation, l.Label, l.EdgeType, l.Type)
		weight := resolveGraphifyWeight(l)
		out = append(out, DirectedEdge{
			From:      from,
			To:        to,
			Relation:  rel,
			WeightPPM: weight,
		})
	}
	return out, nil
}

func decodeNodeRef(raw json.RawMessage, nodeIDs []string) string {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return ""
	}
	if strings.HasPrefix(s, `"`) {
		var str string
		if err := json.Unmarshal(raw, &str); err == nil {
			return strings.TrimSpace(str)
		}
	}
	if idx, err := strconv.Atoi(s); err == nil {
		if idx >= 0 && idx < len(nodeIDs) && nodeIDs[idx] != "" {
			return nodeIDs[idx]
		}
		return strconv.Itoa(idx)
	}
	return s
}

func resolveGraphifyWeight(l graphifyLink) int64 {
	if l.WeightPPM != nil {
		w := *l.WeightPPM
		if w < 0 {
			return 0
		}
		if w > PPM {
			return PPM
		}
		return w
	}

	tags := []string{l.Confidence, l.Provenance, l.Tag, l.Kind, l.Relation, l.Label, l.Type, l.EdgeType}
	for _, t := range tags {
		up := strings.ToUpper(strings.TrimSpace(t))
		switch up {
		case "EXTRACTED":
			return ExtractedEdgeWeightPPM
		case "INFERRED":
			return InferredEdgeWeightPPM
		case "AMBIGUOUS":
			return AmbiguousEdgeWeightPPM
		}
	}

	if wRaw := strings.TrimSpace(string(l.Weight)); wRaw != "" && wRaw != "null" {
		if parsed, ok := parseDecimalToPPM(wRaw); ok {
			return parsed
		}
	}

	return ExtractedEdgeWeightPPM
}

// parseDecimalToPPM converts a JSON decimal string (e.g. "0.7" or "1") to PPM
// without using floating-point arithmetic.
func parseDecimalToPPM(raw string) (int64, bool) {
	raw = strings.Trim(raw, `" `)
	if raw == "" {
		return 0, false
	}
	if strings.HasPrefix(raw, "-") {
		return 0, true
	}
	parts := strings.SplitN(raw, ".", 2)
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, false
	}
	var frac int64
	if len(parts) == 2 {
		f := parts[1]
		for len(f) < 6 {
			f += "0"
		}
		if len(f) > 6 {
			f = f[:6]
		}
		v, err := strconv.ParseInt(f, 10, 64)
		if err != nil {
			return 0, false
		}
		frac = v
	}
	ppmVal := whole*PPM + frac
	if ppmVal > PPM {
		ppmVal = PPM
	}
	if ppmVal < 0 {
		ppmVal = 0
	}
	return ppmVal, true
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

// PropagateBlastRadius propagates red-shield blocking and conductance attenuation
// backward along dependency edges (u -> v means u depends on v) up to maxHops.
func PropagateBlastRadius(local map[string]LocalTargetState, edges []DirectedEdge, maxHops int) map[string]PropagatedTarget {
	if maxHops <= 0 {
		maxHops = DefaultMaxHops
	}

	out := make(map[string]PropagatedTarget, len(local))
	localConductance := make(map[string]int64, len(local))
	penalty := make(map[string]int64, len(local))

	for k, st := range local {
		if st.Target == "" {
			st.Target = k
		}
		lc := computeLocalConductancePPM(st)
		localConductance[k] = lc
		penalty[k] = PPM - lc
		out[k] = PropagatedTarget{
			LocalTargetState:        st,
			EffectiveConductancePPM: lc,
		}
	}

	// Build reverse adjacency map: revAdj[v] lists edges u -> v (u depends on v).
	revAdj := make(map[string][]DirectedEdge)
	for _, e := range edges {
		from := strings.TrimSpace(e.From)
		to := strings.TrimSpace(e.To)
		if from == "" || to == "" || from == to || e.WeightPPM <= 0 {
			continue
		}
		w := e.WeightPPM
		if w > PPM {
			w = PPM
		}
		e.From = from
		e.To = to
		e.WeightPPM = w
		revAdj[to] = append(revAdj[to], e)
	}

	// Deterministic ordering for reproducible shortest paths.
	for k := range revAdj {
		sort.Slice(revAdj[k], func(i, j int) bool {
			if revAdj[k][i].From != revAdj[k][j].From {
				return revAdj[k][i].From < revAdj[k][j].From
			}
			return revAdj[k][i].WeightPPM > revAdj[k][j].WeightPPM
		})
	}

	// Step 1: Reverse BFS from all HasDirectRed nodes up to maxHops for shortest BlockingChain.
	type bfsNode struct {
		name string
		hop  int
	}
	chains := make(map[string][]string)
	var queue []bfsNode

	redSeeds := make([]string, 0)
	for k, st := range local {
		if st.HasDirectRed {
			redSeeds = append(redSeeds, k)
		}
	}
	sort.Strings(redSeeds)

	for _, seed := range redSeeds {
		chains[seed] = []string{seed}
		queue = append(queue, bfsNode{name: seed, hop: 0})
	}

	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		if cur.hop >= maxHops {
			continue
		}
		for _, e := range revAdj[cur.name] {
			u := e.From
			if _, visited := chains[u]; visited {
				continue
			}
			chain := make([]string, 0, len(chains[cur.name])+1)
			chain = append(chain, u)
			chain = append(chain, chains[cur.name]...)
			chains[u] = chain
			queue = append(queue, bfsNode{name: u, hop: cur.hop + 1})

			if _, exists := out[u]; !exists {
				st := LocalTargetState{
					Target:  u,
					Opinion: VacuousOpinion(DefaultBaseRatePPM),
				}
				localConductance[u] = PPM
				out[u] = PropagatedTarget{
					LocalTargetState:        st,
					EffectiveConductancePPM: PPM,
				}
			}
			pt := out[u]
			if !pt.HasDirectRed {
				pt.UpstreamRedBlocked = true
				pt.BlockingChain = chain
				out[u] = pt
			}
		}
	}

	// Step 2: Bounded maxHops relaxation of conductance penalty along reverse edges.
	// At round r, upstreamPenalty[u] = max over (u -> v) of roundHalfEvenMul(prevPenalty[v], e.WeightPPM, PPM).
	upstreamPenalty := make(map[string]int64, len(out))
	for hop := 0; hop < maxHops; hop++ {
		nextPenalty := make(map[string]int64, len(out))
		for k, p := range penalty {
			nextPenalty[k] = p
		}
		changed := false

		// Sort nodes for deterministic iteration.
		nodes := make([]string, 0, len(penalty))
		for k, p := range penalty {
			if p > 0 {
				nodes = append(nodes, k)
			}
		}
		sort.Strings(nodes)

		for _, v := range nodes {
			pV := penalty[v]
			for _, e := range revAdj[v] {
				u := e.From
				transmitted := roundHalfEvenMul(pV, e.WeightPPM, PPM)
				if transmitted <= 0 {
					continue
				}
				if transmitted > upstreamPenalty[u] {
					upstreamPenalty[u] = transmitted
				}
				// Ensure impacted node exists in output & localConductance.
				if _, exists := localConductance[u]; !exists {
					localConductance[u] = PPM
					out[u] = PropagatedTarget{
						LocalTargetState: LocalTargetState{
							Target:  u,
							Opinion: VacuousOpinion(DefaultBaseRatePPM),
						},
						EffectiveConductancePPM: PPM,
					}
				}
				// Effective penalty on u after combining local conductance and upstream penalty.
				effCond := roundHalfEvenMul(localConductance[u], PPM-upstreamPenalty[u], PPM)
				totalPen := PPM - effCond
				if totalPen > nextPenalty[u] {
					nextPenalty[u] = totalPen
					changed = true
				}
			}
		}
		penalty = nextPenalty
		if !changed {
			break
		}
	}

	for k, pt := range out {
		lc := localConductance[k]
		upPen := upstreamPenalty[k]
		if upPen > PPM {
			upPen = PPM
		}
		pt.EffectiveConductancePPM = roundHalfEvenMul(lc, PPM-upPen, PPM)
		out[k] = pt
	}

	return out
}

func computeLocalConductancePPM(st LocalTargetState) int64 {
	if st.HasDirectRed {
		return 0
	}
	cond := PPM
	if err := st.Opinion.Validate(); err == nil {
		if st.Opinion.Disbelief > 0 {
			cond = PPM - st.Opinion.Disbelief
		}
	} else if st.ScoreMilli < 0 {
		pen := -st.ScoreMilli * 10
		if pen > PPM {
			pen = PPM
		}
		cond = PPM - pen
	}
	if st.InCooldown && cond > CooldownConductancePPM {
		cond = CooldownConductancePPM
	}
	if cond < 0 {
		cond = 0
	}
	if cond > PPM {
		cond = PPM
	}
	return cond
}
