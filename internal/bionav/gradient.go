package bionav

import (
	"sort"
	"strings"

	subterraneanbio "github.com/Lin830326/phycord/internal/generated/subterraneanbio"
)

// WeightedEdge represents a directed topological dependency edge (From depends on To, with WeightPPM in [0, PPM]).
type WeightedEdge struct {
	From      string `json:"from"`
	To        string `json:"to"`
	WeightPPM int64  `json:"weight_ppm"`
}

// VentilationZone represents the four-tier termite mound CO2 homeostatic ventilation backpressure state.
type VentilationZone string

const (
	VentilationGreen  VentilationZone = "ventilation_green"
	VentilationYellow VentilationZone = "ventilation_yellow"
	VentilationOrange VentilationZone = "hypoxia_orange"
	VentilationRed    VentilationZone = "suffocation_red"
)

// EnvironmentalGradient describes the termite-sensed 3D environmental gradient of a single topological node (depth, CO2 metabolism, thermal churn).
type EnvironmentalGradient struct {
	Node                      string          `json:"node"`
	DepthInclinationPPM       int64           `json:"depth_inclination_ppm"`        // Structural depth magnetic inclination [0, PPM]
	CO2ConcentrationPPM       int64           `json:"co2_concentration_ppm"`        // Concurrency contention and retry metabolic concentration [0, PPM]
	ThermalChurnPPM           int64           `json:"thermal_churn_ppm"`            // Recent event thermal churn rate [0, PPM]
	DynamicMaxHops            int             `json:"dynamic_max_hops"`             // Depth-adaptive blast radius [3, 8]
	ConservativePriorPPM      int64           `json:"conservative_prior_ppm"`       // A-Lang Z3 transform prior BaseRate [200_000, 500_000]
	MinRequiredConductancePPM int64           `json:"min_required_conductance_ppm"` // A-Lang Z3 transform minimum conductance requirement [600_000, 900_000]
	VentilationZone           VentilationZone `json:"ventilation_zone"`             // Four-tier ventilation backpressure state
}

// ComputeTopologyDepths computes reverse dependency depth via deterministic fixed-point iteration (Katz/PageRank variant):
// Deep core nodes depended on directly or transitively by many upstream services (e.g. db-core) approach PPM;
// surface nodes with no upstream dependents (UI / Edge) have depth 0. Converges safely on cyclic graphs in bounded rounds.
func ComputeTopologyDepths(edges []WeightedEdge) map[string]int64 {
	revAdj := make(map[string][]WeightedEdge)
	nodesSet := make(map[string]struct{})
	for _, e := range edges {
		u := strings.TrimSpace(e.From)
		v := strings.TrimSpace(e.To)
		w := clampPPM(e.WeightPPM)
		if u == "" || v == "" || u == v || w <= 0 {
			continue
		}
		nodesSet[u] = struct{}{}
		nodesSet[v] = struct{}{}
		revAdj[v] = append(revAdj[v], WeightedEdge{From: u, To: v, WeightPPM: w})
	}
	if len(nodesSet) == 0 {
		return map[string]int64{}
	}

	nodes := make([]string, 0, len(nodesSet))
	for n := range nodesSet {
		nodes = append(nodes, n)
	}
	sort.Strings(nodes)

	// Compute each node's "depended-on mass" (Reverse Katz Centrality, attenuation factor alpha = 0.65).
	// Each direct dependent contributes 250_000 PPM + 0.65 * its own depth, converging over 8 bounded iterations.
	const (
		directDepBonusPPM int64 = 250_000
		katzAlphaPPM      int64 = 650_000
		maxIters          int   = 8
	)

	depth := make(map[string]int64, len(nodes))
	for iter := 0; iter < maxIters; iter++ {
		next := make(map[string]int64, len(nodes))
		changed := false
		for _, v := range nodes {
			var acc int64
			for _, e := range revAdj[v] {
				// Each dependency edge u -> v contributes base depth + upstream transitive depth weighted by edge weight.
				inherited := roundHalfEvenMulSigned(depth[e.From], katzAlphaPPM, PPM)
				contrib := roundHalfEvenMulSigned(directDepBonusPPM+inherited, e.WeightPPM, PPM)
				acc += contrib
			}
			val := clampPPM(acc)
			next[v] = val
			if val != depth[v] {
				changed = true
			}
		}
		depth = next
		if !changed {
			break
		}
	}
	return depth
}

// ComputeNodeGradient computes the 3D termite environmental gradient from node topological depth, active concurrent runs,
// recent negative friction, and total events, then derives conservative prior and minimum conductance via Z3-verified TransformComputeGradientPolicy.
func ComputeNodeGradient(
	node string,
	depthPPM int64,
	activeRunsCount int64,
	recentNegativeCount int64,
	recentTotalEvents int64,
) EnvironmentalGradient {
	d := clampPPM(depthPPM)

	// CO2 metabolic concentration: combines concurrent active runs (+180_000 PPM each) and negative friction (+120_000 PPM each).
	if activeRunsCount < 0 {
		activeRunsCount = 0
	}
	if recentNegativeCount < 0 {
		recentNegativeCount = 0
	}
	if recentTotalEvents < 0 {
		recentTotalEvents = 0
	}
	co2 := clampPPM(activeRunsCount*180_000 + recentNegativeCount*120_000)

	// Thermal churn: total density of recent signals and changes (+80_000 PPM per event, capped at PPM).
	thermal := clampPPM(recentTotalEvents * 80_000)

	// Invoke the A-Lang Z3 compiled compute_gradient_policy transform.
	prior := int64(500_000)
	minCond := int64(600_000)
	res := subterraneanbio.TransformComputeGradientPolicy(subterraneanbio.ComputeGradientPolicyInput{
		DepthPpm:        d,
		Co2Ppm:          co2,
		ThermalChurnPpm: thermal,
	})
	if res.Ok {
		prior = res.Value.EffectivePriorPpm
		minCond = res.Value.MinRequiredConductancePpm
	}

	// Depth-adaptive dynamic blast radius: 3 hops at the surface, scaling linearly to 8 hops at the deep core.
	dynamicHops := 3 + int((5*d)/PPM)
	if dynamicHops < 3 {
		dynamicHops = 3
	}
	if dynamicHops > 8 {
		dynamicHops = 8
	}

	zone := ClassifyVentilationZone(co2)
	return EnvironmentalGradient{
		Node:                      strings.TrimSpace(node),
		DepthInclinationPPM:       d,
		CO2ConcentrationPPM:       co2,
		ThermalChurnPPM:           thermal,
		DynamicMaxHops:            dynamicHops,
		ConservativePriorPPM:      prior,
		MinRequiredConductancePPM: minCond,
		VentilationZone:           zone,
	}
}

// ClassifyVentilationZone maps a CO2 concentration to one of the four termite ventilation backpressure zones.
func ClassifyVentilationZone(co2PPM int64) VentilationZone {
	c := clampPPM(co2PPM)
	switch {
	case c >= CO2BackpressurePPM:
		return VentilationRed
	case c >= CO2OrangePPM:
		return VentilationOrange
	case c >= CO2YellowPPM:
		return VentilationYellow
	default:
		return VentilationGreen
	}
}

// ModulatePositiveHalfLifeSec shortens the positive trust half-life according to the termite soil thermal churn gradient:
// high-churn hot zones (thermal -> PPM) halve the positive half-life, forcing nodes to rely on fresh evidence to maintain conductance.
func ModulatePositiveHalfLifeSec(baseHalfLifeSec, thermalChurnPPM int64) int64 {
	if baseHalfLifeSec <= 0 {
		return 0
	}
	t := clampPPM(thermalChurnPPM)
	// factor = PPM - t/2 ∈ [500_000, 1_000_000]
	factor := PPM - t/2
	eff := roundHalfEvenMulSigned(baseHalfLifeSec, factor, PPM)
	if eff < 1 {
		return 1
	}
	return eff
}
