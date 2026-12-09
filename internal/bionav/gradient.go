package bionav

import (
	"sort"
	"strings"

	subterraneanbio "github.com/Lin830326/phycord/internal/generated/subterraneanbio"
)

// WeightedEdge 表示拓撲依賴有向邊（From 依賴 To，邊權 WeightPPM ∈ [0, PPM]）。
type WeightedEdge struct {
	From      string `json:"from"`
	To        string `json:"to"`
	WeightPPM int64  `json:"weight_ppm"`
}

// VentilationZone 代表白蟻巢穴四級 CO2 恆定式通風背壓狀態。
type VentilationZone string

const (
	VentilationGreen  VentilationZone = "ventilation_green"
	VentilationYellow VentilationZone = "ventilation_yellow"
	VentilationOrange VentilationZone = "hypoxia_orange"
	VentilationRed    VentilationZone = "suffocation_red"
)

// EnvironmentalGradient 描述白蟻感知的單一拓撲節點三維環境梯度狀態（深度、CO2 代謝、熱擾動）。
type EnvironmentalGradient struct {
	Node                      string          `json:"node"`
	DepthInclinationPPM       int64           `json:"depth_inclination_ppm"`        // 結構深度磁傾角 [0, PPM]
	CO2ConcentrationPPM       int64           `json:"co2_concentration_ppm"`        // 併發爭用與重試代謝濃度 [0, PPM]
	ThermalChurnPPM           int64           `json:"thermal_churn_ppm"`            // 近期事件熱擾動率 [0, PPM]
	DynamicMaxHops            int             `json:"dynamic_max_hops"`             // 深度自適應爆炸半徑 [3, 8]
	ConservativePriorPPM      int64           `json:"conservative_prior_ppm"`       // A-Lang Z3 轉換先驗 BaseRate [200_000, 500_000]
	MinRequiredConductancePPM int64           `json:"min_required_conductance_ppm"` // A-Lang Z3 轉換最低電導需求 [600_000, 900_000]
	VentilationZone           VentilationZone `json:"ventilation_zone"`             // 四級通風背壓狀態
}

// ComputeTopologyDepths 以確定性純定點迭代計算反向依賴深度（Katz/PageRank 變體）：
// 被越多上游服務直接或傳遞依賴的底層核心節點（如 db-core）深度趨近 PPM；
// 無任何上游依賴者（表層 UI / Edge）深度為 0。對有環圖於固定輪次安全收斂。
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

	// 計算每個節點的「被依賴質量」（Reverse Katz Centrality，衰減因子 alpha = 0.65）。
	// 每位直接依賴者貢獻 250_000 PPM + 0.65 * 依賴者自身被依賴深度，以 8 輪有界疊代收斂。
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
				// 每個依賴邊 u -> v 依邊權重貢獻基礎深度 + 上游傳遞深度。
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

// ComputeNodeGradient 依節點拓撲深度、併發活躍 Run 數、近期負向摩擦與事件總數計算白蟻三維環境梯度，
// 並交由 A-Lang Z3 驗證之 TransformComputeGradientPolicy 推導保守先驗與最低電導門檻。
func ComputeNodeGradient(
	node string,
	depthPPM int64,
	activeRunsCount int64,
	recentNegativeCount int64,
	recentTotalEvents int64,
) EnvironmentalGradient {
	d := clampPPM(depthPPM)

	// CO2 代謝濃度：併發活躍 Run 數（每條活躍流程 +180_000 PPM）與負向摩擦（每筆 +120_000 PPM）合成。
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

	// 熱擾動度：近期訊號與變更總密度（每筆事件 +80_000 PPM，封頂 PPM）。
	thermal := clampPPM(recentTotalEvents * 80_000)

	// 呼叫 A-Lang Z3 編譯生成之 compute_gradient_policy 轉換。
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

	// 深度自適應動態爆炸半徑：表層 3 Hops，隨深度線性擴展至深層核心 8 Hops。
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

// ClassifyVentilationZone 將 CO2 濃度對映至白蟻四級通風背壓分區。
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

// ModulatePositiveHalfLifeSec 依白蟻土壤溫度擾動梯度縮短正向信任半衰期：
// 高變動熱區（thermal -> PPM）使正向半衰期減半，迫使節點依靠新鮮證據維持電導率。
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
