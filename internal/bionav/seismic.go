package bionav

import (
	"sort"
	"strings"
	"time"
)

// PheromoneChannel 定義切葉蟻／白蟻四類化學功能費洛蒙通道。
type PheromoneChannel string

const (
	ChannelSafety     PheromoneChannel = "safety"     // 安全紅盾與警戒費洛蒙
	ChannelLatency    PheromoneChannel = "latency"    // 延遲、逾時與微震摩擦費洛蒙
	ChannelIntegrity  PheromoneChannel = "integrity"  // Schema 與帳務一致性費洛蒙
	ChannelThroughput PheromoneChannel = "throughput" // 主幹高速公路高電導招募費洛蒙
)

// ValidPheromoneChannel 檢核費洛蒙通道名稱（空字串代表未指定之通用相容訊號）。
func ValidPheromoneChannel(ch string) bool {
	switch PheromoneChannel(strings.ToLower(strings.TrimSpace(ch))) {
	case "", ChannelSafety, ChannelLatency, ChannelIntegrity, ChannelThroughput:
		return true
	default:
		return false
	}
}

// NormalizePheromoneChannel 正規化通道名稱，不合法時回傳 ErrInvalidChannel。
func NormalizePheromoneChannel(ch string) (PheromoneChannel, error) {
	norm := strings.ToLower(strings.TrimSpace(ch))
	if !ValidPheromoneChannel(norm) {
		return "", ErrInvalidChannel
	}
	return PheromoneChannel(norm), nil
}

// DirectedSignalSample 代表單筆具方向性的邊費洛蒙樣本（From -> To）。
type DirectedSignalSample struct {
	From      string           `json:"from"`
	To        string           `json:"to"`
	Channel   PheromoneChannel `json:"channel"`
	DeltaPPM  int64            `json:"delta_ppm"` // 正值為正向吸引，負值為負向警戒
	Timestamp time.Time        `json:"timestamp"`
}

// EdgePheromoneTensor 彙整單一有向邊 (From -> To) 上的四通道化學費洛蒙濃度。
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

// AggregateEdgePheromones 將切葉蟻／白蟻多通道有向費洛蒙樣本收斂為每條有向邊的張量摘要。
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

// SeismicNodeReport 輸出金鼴低頻震動波場在各節點之合成共振振幅與震源追蹤清單。
type SeismicNodeReport struct {
	Node              string   `json:"node"`
	LocalTremorPPM    int64    `json:"local_tremor_ppm"`
	ResonantFieldPPM  int64    `json:"resonant_field_ppm"`
	QuarantineAdvised bool     `json:"quarantine_advised"`
	ContributingPeers []string `json:"contributing_peers,omitempty"`
}

// SolveSeismicWavefield 實作金鼴低頻震動圖拉普拉斯多路徑干涉求解器：
// 將微逾時 (!)、負向摩擦 (-) 與未決提案訊號作為低頻震動源，沿反向依賴圖執行有界 Neumann 級數阻尼疊加。
// 不同於單邊取 max，本演算法對多條平行下游支路進行建設性波場能量疊加，於任一節點出現紅盾前預警系統級共振雪崩。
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

	// 有界 maxHops 階 Neumann 級數波場疊加（環圖安全收斂且具單調上界 PPM）。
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
