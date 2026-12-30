package bionav

import (
	"sort"
	"strings"
	"time"
)

// PheromoneChannel defines the four chemical pheromone functional channels inspired by leafcutter ants and termites.
type PheromoneChannel string

const (
	ChannelSafety     PheromoneChannel = "safety"     // Safety red-shield and alarm pheromone
	ChannelLatency    PheromoneChannel = "latency"    // Latency, timeout, and micro-seismic friction pheromone
	ChannelIntegrity  PheromoneChannel = "integrity"  // Schema and accounting integrity pheromone
	ChannelThroughput PheromoneChannel = "throughput" // Main highway high-conductance recruitment pheromone
)

// ValidPheromoneChannel validates a pheromone channel name (empty string denotes an unspecified legacy-compatible signal).
func ValidPheromoneChannel(ch string) bool {
	switch PheromoneChannel(strings.ToLower(strings.TrimSpace(ch))) {
	case "", ChannelSafety, ChannelLatency, ChannelIntegrity, ChannelThroughput:
		return true
	default:
		return false
	}
}

// NormalizePheromoneChannel normalizes a channel name, returning ErrInvalidChannel if invalid.
func NormalizePheromoneChannel(ch string) (PheromoneChannel, error) {
	norm := strings.ToLower(strings.TrimSpace(ch))
	if !ValidPheromoneChannel(norm) {
		return "", ErrInvalidChannel
	}
	return PheromoneChannel(norm), nil
}

// DirectedSignalSample represents a single directed edge pheromone sample (From -> To).
type DirectedSignalSample struct {
	From      string           `json:"from"`
	To        string           `json:"to"`
	Channel   PheromoneChannel `json:"channel"`
	DeltaPPM  int64            `json:"delta_ppm"` // Positive for attraction, negative for alarm/repulsion
	Timestamp time.Time        `json:"timestamp"`
}

// EdgePheromoneTensor aggregates four-channel chemical pheromone concentrations on a single directed edge (From -> To).
type EdgePheromoneTensor struct {
	From          string    `json:"from"`
	To            string    `json:"to"`
	SafetyPPM     int64     `json:"safety_ppm"`
	LatencyPPM    int64     `json:"latency_ppm"`
	IntegrityPPM  int64     `json:"integrity_ppm"`
	ThroughputPPM int64     `json:"throughput_ppm"`
	SampleCount   int       `json:"sample_count"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// AggregateEdgePheromones converges multi-channel directed pheromone samples into a per-edge tensor summary.
func AggregateEdgePheromones(samples []DirectedSignalSample) []EdgePheromoneTensor {
	if len(samples) == 0 {
		return nil
	}
	byEdge := make(map[string]*EdgePheromoneTensor)
	for _, s := range samples {
		from := strings.TrimSpace(s.From)
		to := strings.TrimSpace(s.To)
		if from == "" || to == "" || from == to {
			continue
		}
		key := from + "\x00" + to
		t, ok := byEdge[key]
		if !ok {
			t = &EdgePheromoneTensor{From: from, To: to}
			byEdge[key] = t
		}
		t.SampleCount++
		if s.Timestamp.After(t.UpdatedAt) {
			t.UpdatedAt = s.Timestamp
		}
		switch s.Channel {
		case ChannelSafety:
			t.SafetyPPM = clampSignedPPM(t.SafetyPPM + s.DeltaPPM)
		case ChannelLatency:
			t.LatencyPPM = clampSignedPPM(t.LatencyPPM + s.DeltaPPM)
		case ChannelIntegrity:
			t.IntegrityPPM = clampSignedPPM(t.IntegrityPPM + s.DeltaPPM)
		case ChannelThroughput:
			t.ThroughputPPM = clampSignedPPM(t.ThroughputPPM + s.DeltaPPM)
		default:
			t.ThroughputPPM = clampSignedPPM(t.ThroughputPPM + s.DeltaPPM)
		}
	}
	out := make([]EdgePheromoneTensor, 0, len(byEdge))
	for _, v := range byEdge {
		out = append(out, *v)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].From != out[j].From {
			return out[i].From < out[j].From
		}
		return out[i].To < out[j].To
	})
	return out
}

// SeismicNodeReport outputs the golden-mole low-frequency seismic wavefield constructive resonance amplitude and source list per node.
type SeismicNodeReport struct {
	Node              string   `json:"node"`
	LocalTremorPPM    int64    `json:"local_tremor_ppm"`
	ResonantFieldPPM  int64    `json:"resonant_field_ppm"`
	QuarantineAdvised bool     `json:"quarantine_advised"`
	ContributingPeers []string `json:"contributing_peers,omitempty"`
}

// SolveSeismicWavefield implements the golden-mole low-frequency seismic Graph Laplacian multipath interference solver:
// it treats micro-timeouts (!), negative friction (-), and pending proposal signals as low-frequency seismic sources, performing bounded damped Neumann-series superposition along the reverse dependency graph.
// Unlike single-edge max, this algorithm constructively superposes parallel downstream branches to warn of system-wide resonant cascades before any node hits a red shield.
func SolveSeismicWavefield(
	localTremorsPPM map[string]int64,
	edges []WeightedEdge,
	maxHops int,
	dampingPPM int64,
) map[string]SeismicNodeReport {
	if maxHops <= 0 {
		maxHops = 4
	}
	damp := clampPPM(dampingPPM)
	if damp == 0 {
		damp = DefaultSeismicDampPPM
	}

	revAdj := make(map[string][]WeightedEdge)
	allNodes := make(map[string]struct{}, len(localTremorsPPM))
	for n := range localTremorsPPM {
		if s := strings.TrimSpace(n); s != "" {
			allNodes[s] = struct{}{}
		}
	}
	for _, e := range edges {
		u := strings.TrimSpace(e.From)
		v := strings.TrimSpace(e.To)
		w := clampPPM(e.WeightPPM)
		if u == "" || v == "" || u == v || w <= 0 {
			continue
		}
		allNodes[u] = struct{}{}
		allNodes[v] = struct{}{}
		revAdj[v] = append(revAdj[v], WeightedEdge{From: u, To: v, WeightPPM: w})
	}

	sortedNodes := make([]string, 0, len(allNodes))
	for n := range allNodes {
		sortedNodes = append(sortedNodes, n)
	}
	sort.Strings(sortedNodes)

	for k := range revAdj {
		sort.Slice(revAdj[k], func(i, j int) bool {
			return revAdj[k][i].From < revAdj[k][j].From
		})
	}

	base := make(map[string]int64, len(sortedNodes))
	field := make(map[string]int64, len(sortedNodes))
	contributors := make(map[string]map[string]struct{}, len(sortedNodes))

	for _, n := range sortedNodes {
		b := clampPPM(localTremorsPPM[n])
		base[n] = b
		field[n] = b
	}

	// Bounded maxHops-order Neumann-series wavefield superposition (converges safely on cyclic graphs with monotonic upper bound PPM).
	for hop := 0; hop < maxHops; hop++ {
		incoming := make(map[string]int64, len(sortedNodes))
		for _, v := range sortedNodes {
			ampV := field[v]
			if ampV <= 0 {
				continue
			}
			for _, edge := range revAdj[v] {
				u := edge.From
				atten := roundHalfEvenMulSigned(ampV, damp, PPM)
				transmitted := roundHalfEvenMulSigned(atten, edge.WeightPPM, PPM)
				if transmitted <= 0 {
					continue
				}
				incoming[u] += transmitted
				if contributors[u] == nil {
					contributors[u] = make(map[string]struct{})
				}
				contributors[u][v] = struct{}{}
			}
		}

		changed := false
		for _, u := range sortedNodes {
			nextAmp := clampPPM(base[u] + incoming[u])
			if nextAmp != field[u] {
				field[u] = nextAmp
				changed = true
			}
		}
		if !changed {
			break
		}
	}

	reports := make(map[string]SeismicNodeReport, len(sortedNodes))
	for _, n := range sortedNodes {
		var peers []string
		if cm := contributors[n]; len(cm) > 0 {
			peers = make([]string, 0, len(cm))
			for p := range cm {
				peers = append(peers, p)
			}
			sort.Strings(peers)
		}
		amp := field[n]
		reports[n] = SeismicNodeReport{
			Node:              n,
			LocalTremorPPM:    base[n],
			ResonantFieldPPM:  amp,
			QuarantineAdvised: amp >= SeismicAlertPPM,
			ContributingPeers: peers,
		}
	}
	return reports
}
