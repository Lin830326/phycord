package bionav

import (
	"fmt"
	"strings"
	"sync"
	"time"

	subterraneanbio "github.com/Lin830326/phycord/internal/generated/subterraneanbio"
)

// BranchRunSnapshot 保存囊鼠分岔當下的 RunState 關鍵快照，以便逆向倒車回退時零污染還原主幹道。
type BranchRunSnapshot struct {
	State       string         `json:"state"`
	PassedGates []string       `json:"passed_gates,omitempty"`
	PassedRules []string       `json:"passed_rules,omitempty"`
	LoopCounts  map[string]int `json:"loop_counts,omitempty"`
}

// Clone 深拷貝 BranchRunSnapshot 防止切片與 Map 共享底層記憶體。
func (b BranchRunSnapshot) Clone() BranchRunSnapshot {
	cp := BranchRunSnapshot{
		State:       b.State,
		PassedGates: append([]string(nil), b.PassedGates...),
		PassedRules: append([]string(nil), b.PassedRules...),
		LoopCounts:  make(map[string]int, len(b.LoopCounts)),
	}
	for k, v := range b.LoopCounts {
		cp.LoopCounts[k] = v
	}
	return cp
}

// KinematicFrame 保存單一掘進位置的前庭路徑整合狀態（位移向量、總路程、推算噪聲與繞障標記）。
type KinematicFrame struct {
	BranchID              string        `json:"branch_id"`
	Node                  string        `json:"node"`
	NetDisplacement       CompassVector `json:"net_displacement"`
	TotalPathLengthPPM    int64         `json:"total_path_length_ppm"`
	DeadReckoningNoisePPM int64         `json:"dead_reckoning_noise_ppm"`
	StepCount             int           `json:"step_count"`
	InDetour              bool          `json:"in_detour"`
	SnapbackRequired      bool          `json:"snapback_required"`
	EnteredAt             time.Time     `json:"entered_at"`
}

// BranchCheckpoint 封裝一個囊鼠投機覓食支道的完整 COW 檢查點（含分岔前的 RunState 與支道前庭狀態）。
type BranchCheckpoint struct {
	BranchID         string            `json:"branch_id"`
	JunctionRunState BranchRunSnapshot `json:"junction_run_state"`
	Frame            KinematicFrame    `json:"frame"`
	CreatedAt        time.Time         `json:"created_at"`
}

// NavigationTelemetry 回傳當前導航切面的完整生物物理定位與安全不變量指標。
type NavigationTelemetry struct {
	RunID                 string   `json:"run_id"`
	Module                string   `json:"module"`
	MagneticEpoch         int      `json:"magnetic_epoch"`
	SpecSHA256            string   `json:"spec_sha256,omitempty"`
	ActiveBranchID        string   `json:"active_branch_id"`
	IsForagingBranch      bool     `json:"is_foraging_branch"`
	BranchDepth           int      `json:"branch_depth"`
	CurrentNode           string   `json:"current_node"`
	StepCount             int      `json:"step_count"`
	AzimuthAlignmentPPM   int64    `json:"azimuth_alignment_ppm"`
	NetDisplacementPPM    int64    `json:"net_displacement_ppm"`
	TotalPathLengthPPM    int64    `json:"total_path_length_ppm"`
	StraightnessIndexPPM  int64    `json:"straightness_index_ppm"`
	DeadReckoningNoisePPM int64    `json:"dead_reckoning_noise_ppm"`
	InclinationErrorPPM   int64    `json:"inclination_error_ppm"`
	InDetour              bool     `json:"in_detour"`
	SnapbackRequired      bool     `json:"snapback_required"`
	InvariantErrors       []string `json:"invariant_errors,omitempty"`
}

// NavSession 封裝單一 Run 的可序列化地下仿生導航器狀態（地磁軸＋前庭積分＋囊鼠分支堆疊）。
type NavSession struct {
	mu                  sync.RWMutex
	RunID               string             `json:"run_id"`
	Module              string             `json:"module"`
	MagneticEpoch       int                `json:"magnetic_epoch"`
	SpecSHA256          string             `json:"spec_sha256,omitempty"`
	MagneticAxis        CompassVector      `json:"magnetic_axis"`
	TargetInclination   int64              `json:"target_inclination_ppm"`
	MaxAllowedNoisePPM  int64              `json:"max_allowed_noise_ppm"`
	Trunk               KinematicFrame     `json:"trunk"`
	ForagingBranchStack []BranchCheckpoint `json:"foraging_branch_stack,omitempty"`
	TotalBacktracks     int                `json:"total_backtracks,omitempty"`
	UpdatedAt           time.Time          `json:"updated_at"`
}

// NewNavSession 初始化錨定於全域地磁軸與目標磁傾角的地下導航會話。
func NewNavSession(
	runID, module string,
	axis CompassVector,
	targetInclinationPPM int64,
	originNode, specSHA256 string,
	now time.Time,
) (*NavSession, error) {
	normAxis, err := NormalizeVectorPPM(axis)
	if err != nil {
		return nil, err
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	return &NavSession{
		RunID:              strings.TrimSpace(runID),
		Module:             strings.TrimSpace(module),
		MagneticEpoch:      1,
		SpecSHA256:         strings.TrimSpace(specSHA256),
		MagneticAxis:       normAxis,
		TargetInclination:  clampPPM(targetInclinationPPM),
		MaxAllowedNoisePPM: DefaultMaxNoisePPM,
		Trunk: KinematicFrame{
			BranchID:  "trunk_highway",
			Node:      strings.TrimSpace(originNode),
			EnteredAt: now.UTC(),
		},
		UpdatedAt: now.UTC(),
	}, nil
}

// Advance 執行一步 128-bit 前庭向量積分，並透過 A-Lang Z3 生成的 CheckSubterraneanSafetyInvariants
// 同步檢核白蟻 CO2 窒息、金鼴震動共振、本體感覺漂移、歐洲鼴鼠鬼打牆震盪與盲鼴鼠地磁偏離。
func (n *NavSession) Advance(
	nextNode string,
	stepDelta CompassVector,
	stepNoisePPM int64,
	env EnvironmentalGradient,
	seismic SeismicNodeReport,
	blockingReds int64,
	allowDetour bool,
	now time.Time,
) (NavigationTelemetry, error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	if now.IsZero() {
		now = time.Now().UTC()
	}
	if n.MaxAllowedNoisePPM <= 0 {
		n.MaxAllowedNoisePPM = DefaultMaxNoisePPM
	}

	if blockingReds > 0 {
		tel := n.telemetryLocked(env.DepthInclinationPPM)
		tel.InvariantErrors = []string{"zero_blocking_red_shields"}
		return tel, fmt.Errorf("%w: count=%d", ErrBlockingRedPresent, blockingReds)
	}
	if env.CO2ConcentrationPPM >= CO2BackpressurePPM {
		tel := n.telemetryLocked(env.DepthInclinationPPM)
		tel.InvariantErrors = []string{"termite_co2_suffocation_guard"}
		return tel, fmt.Errorf("%w: node=%s co2=%d PPM", ErrCO2Suffocation, nextNode, env.CO2ConcentrationPPM)
	}
	if seismic.QuarantineAdvised || seismic.ResonantFieldPPM >= SeismicAlertPPM {
		tel := n.telemetryLocked(env.DepthInclinationPPM)
		tel.InvariantErrors = []string{"golden_mole_seismic_resonance_guard"}
		return tel, fmt.Errorf("%w: node=%s field=%d PPM peers=%v", ErrSeismicResonance, nextNode, seismic.ResonantFieldPPM, seismic.ContributingPeers)
	}

	cur := n.activeFramePtrLocked()
	stepLen := VectorNormPPM(stepDelta)
	if stepLen == 0 {
		return n.telemetryLocked(env.DepthInclinationPPM), ErrZeroMagneticAxis
	}

	if stepNoisePPM < 0 || stepNoisePPM > PPM {
		return n.telemetryLocked(env.DepthInclinationPPM), fmt.Errorf("%w: got=%d", ErrInvalidNoiseParam, stepNoisePPM)
	}
	var nextDisp CompassVector
	for i := 0; i < CompassDim; i++ {
		nextDisp[i] = cur.NetDisplacement[i] + stepDelta[i]
	}
	nextTotalLen := cur.TotalPathLengthPPM + stepLen
	nextNoise := cur.DeadReckoningNoisePPM + stepNoisePPM
	nextSteps := cur.StepCount + 1

	if nextNoise > n.MaxAllowedNoisePPM {
		return n.telemetryLocked(env.DepthInclinationPPM), fmt.Errorf("%w: noise=%d > max=%d", ErrProprioceptiveDrift, nextNoise, n.MaxAllowedNoisePPM)
	}

	netNorm := VectorNormPPM(nextDisp)
	straightness := PPM
	if nextTotalLen > 0 {
		straightness = roundHalfEvenMulSigned(netNorm, PPM, nextTotalLen)
	}
	alignment := PPM
	if netNorm > 0 {
		var err error
		alignment, err = CosineAlignmentPPM(nextDisp, n.MagneticAxis)
		if err != nil {
			return n.telemetryLocked(env.DepthInclinationPPM), err
		}
	}

	// 若處於主幹道且非容許繞障狀態，直接交由 Z3 結晶不變量檢核全五項安全條件；
	// 若處於繞障（allowDetour）或覓食支道，仍強制執行震盪、CO2、震動與紅盾檢查，僅暫時放寬方位角並標記須切回（Snapback）。
	isBranch := len(n.ForagingBranchStack) > 0
	evalAlign := alignment
	if isBranch || allowDetour {
		evalAlign = MinSpalaxAlignmentPPM
	}

	clampedSteps := int64(nextSteps)
	if clampedSteps > 10000 {
		clampedSteps = 10000
	}
	clampedReds := blockingReds
	if clampedReds < 0 {
		clampedReds = 0
	}
	if clampedReds > 1000 {
		clampedReds = 1000
	}

	invRes := subterraneanbio.CheckSubterraneanSafetyInvariants(subterraneanbio.SubterraneanSafetyInvariantsInput{
		AzimuthAlignmentPpm:       clampSignedPPM(evalAlign),
		TortuosityStraightnessPpm: clampPPM(straightness),
		StepCount:                 clampedSteps,
		Co2ConcentrationPpm:       clampPPM(env.CO2ConcentrationPPM),
		SeismicAmplitudePpm:       clampPPM(seismic.ResonantFieldPPM),
		BlockingRedSignals:        clampedReds,
	})
	if !invRes.Ok {
		tel := n.telemetryLocked(env.DepthInclinationPPM)
		tel.InvariantErrors = invRes.Errors
		for _, code := range invRes.Errors {
			switch code {
			case "vestibular_anti_oscillation_guard":
				return tel, fmt.Errorf("%w: straightness=%d PPM after %d steps", ErrOscillationDetected, straightness, nextSteps)
			case "spalax_geomagnetic_axis_guard":
				return tel, fmt.Errorf("%w: alignment=%d PPM < %d PPM", ErrGeomagneticDeviation, alignment, MinSpalaxAlignmentPPM)
			case "golden_mole_seismic_resonance_guard":
				return tel, fmt.Errorf("%w: field=%d PPM", ErrSeismicResonance, seismic.ResonantFieldPPM)
			case "termite_co2_suffocation_guard":
				return tel, fmt.Errorf("%w: co2=%d PPM", ErrCO2Suffocation, env.CO2ConcentrationPPM)
			case "zero_blocking_red_shields":
				return tel, fmt.Errorf("%w: count=%d", ErrBlockingRedPresent, blockingReds)
			}
		}
		return tel, fmt.Errorf("bionav: safety invariants rejected: %s", strings.Join(invRes.Errors, ", "))
	}

	cur.Node = strings.TrimSpace(nextNode)
	cur.NetDisplacement = nextDisp
	cur.TotalPathLengthPPM = nextTotalLen
	cur.DeadReckoningNoisePPM = nextNoise
	cur.StepCount = nextSteps
	cur.InDetour = allowDetour
	if !isBranch {
		if alignment < MinSpalaxAlignmentPPM {
			cur.SnapbackRequired = true
		} else {
			cur.SnapbackRequired = false
		}
	}
	n.UpdatedAt = now.UTC()

	return n.telemetryLocked(env.DepthInclinationPPM), nil
}

// ForkForagingBranch 模擬歐洲鼴鼠由主幹高速公路分岔投機覓食支道，保存 COW 檢查點以便囊鼠無損回退。
func (n *NavSession) ForkForagingBranch(branchID string, runSnap BranchRunSnapshot, now time.Time) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	if len(n.ForagingBranchStack) >= MaxBranchDepth {
		return ErrBranchDepthExceeded
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	cur := *n.activeFramePtrLocked()
	id := strings.TrimSpace(branchID)
	if id == "" {
		id = fmt.Sprintf("forage_%d", len(n.ForagingBranchStack)+1)
	}
	cur.BranchID = id
	cur.EnteredAt = now.UTC()

	n.ForagingBranchStack = append(n.ForagingBranchStack, BranchCheckpoint{
		BranchID:         id,
		JunctionRunState: runSnap.Clone(),
		Frame:            cur,
		CreatedAt:        now.UTC(),
	})
	n.UpdatedAt = now.UTC()
	return nil
}

// GopherReverseBacktrack 模擬囊鼠（Pocket Gopher）逆向運動學倒車退回分岔口，
// 彈出支道檢查點並回傳分岔前的 RunState 快照，達成主幹道零狀態與零預算污染。
func (n *NavSession) GopherReverseBacktrack(now time.Time) (BranchCheckpoint, error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	depth := len(n.ForagingBranchStack)
	if depth == 0 {
		return BranchCheckpoint{}, ErrNoActiveBranch
	}
	if n.TotalBacktracks >= MaxTotalBacktracks {
		return BranchCheckpoint{}, fmt.Errorf("%w (max=%d)", ErrBacktrackLimitExceeded, MaxTotalBacktracks)
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	popped := n.ForagingBranchStack[depth-1]
	n.ForagingBranchStack = n.ForagingBranchStack[:depth-1]
	n.TotalBacktracks++
	n.UpdatedAt = now.UTC()
	return popped, nil
}

// VerifierLandmarkFix 由獨立驗證者地標簽章歸零累積的本體感覺誤差，
// 並可選將對齊度達標（>= 750_000 PPM）的成功覓食支道晉升合併回上層主幹道。
func (n *NavSession) VerifierLandmarkFix(promoteActiveBranch bool, now time.Time) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	if now.IsZero() {
		now = time.Now().UTC()
	}
	cur := n.activeFramePtrLocked()
	cur.DeadReckoningNoisePPM = 0

	if promoteActiveBranch && len(n.ForagingBranchStack) > 0 {
		promoted := *cur
		netNorm := VectorNormPPM(promoted.NetDisplacement)
		if netNorm > 0 {
			alignment, err := CosineAlignmentPPM(promoted.NetDisplacement, n.MagneticAxis)
			if err == nil && alignment < MinSpalaxAlignmentPPM {
				return fmt.Errorf("%w: cannot promote branch with alignment=%d PPM < %d PPM", ErrGeomagneticDeviation, alignment, MinSpalaxAlignmentPPM)
			}
		}
		depth := len(n.ForagingBranchStack)
		n.ForagingBranchStack = n.ForagingBranchStack[:depth-1]
		target := n.activeFramePtrLocked()
		promoted.BranchID = target.BranchID
		promoted.SnapbackRequired = false
		promoted.InDetour = false
		*target = promoted
	}
	n.UpdatedAt = now.UTC()
	return nil
}

// RotateMagneticEpoch 模擬裸鼴鼠磁場旋轉實驗：當規格經授權演進時，平滑更新地磁軸、磁傾角與 SpecSHA256，
// 讓在途 Run 延續既有無損進度而不被靜態雜湊報廢。
func (n *NavSession) RotateMagneticEpoch(newAxis CompassVector, newInclinationPPM int64, newSpecSHA256 string, now time.Time) error {
	normAxis, err := NormalizeVectorPPM(newAxis)
	if err != nil {
		return err
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if now.IsZero() {
		now = time.Now().UTC()
	}
	n.MagneticAxis = normAxis
	n.TargetInclination = clampPPM(newInclinationPPM)
	if strings.TrimSpace(newSpecSHA256) != "" {
		n.SpecSHA256 = strings.TrimSpace(newSpecSHA256)
	}
	n.MagneticEpoch++
	// 磁軸旋轉後將主幹道位移重新投影錨定於新磁軸起點，保留步數歷史但解除舊軸偏角鎖死。
	n.Trunk.SnapbackRequired = false
	n.Trunk.DeadReckoningNoisePPM = 0
	n.UpdatedAt = now.UTC()
	return nil
}

// Telemetry 讀取當前執行緒安全的導航遙測指標。
func (n *NavSession) Telemetry(actualInclinationPPM int64) NavigationTelemetry {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.telemetryLocked(actualInclinationPPM)
}

func (n *NavSession) activeFramePtrLocked() *KinematicFrame {
	if len(n.ForagingBranchStack) > 0 {
		return &n.ForagingBranchStack[len(n.ForagingBranchStack)-1].Frame
	}
	return &n.Trunk
}

func (n *NavSession) telemetryLocked(actualInclinationPPM int64) NavigationTelemetry {
	cur := n.activeFramePtrLocked()
	netNorm := VectorNormPPM(cur.NetDisplacement)
	straightness := PPM
	if cur.TotalPathLengthPPM > 0 {
		straightness = roundHalfEvenMulSigned(netNorm, PPM, cur.TotalPathLengthPPM)
	}
	align := PPM
	if netNorm > 0 {
		if c, err := CosineAlignmentPPM(cur.NetDisplacement, n.MagneticAxis); err == nil {
			align = c
		}
	}
	return NavigationTelemetry{
		RunID:                 n.RunID,
		Module:                n.Module,
		MagneticEpoch:         n.MagneticEpoch,
		SpecSHA256:            n.SpecSHA256,
		ActiveBranchID:        cur.BranchID,
		IsForagingBranch:      len(n.ForagingBranchStack) > 0,
		BranchDepth:           len(n.ForagingBranchStack),
		CurrentNode:           cur.Node,
		StepCount:             cur.StepCount,
		AzimuthAlignmentPPM:   align,
		NetDisplacementPPM:    netNorm,
		TotalPathLengthPPM:    cur.TotalPathLengthPPM,
		StraightnessIndexPPM:  straightness,
		DeadReckoningNoisePPM: cur.DeadReckoningNoisePPM,
		InclinationErrorPPM:   absInt64(clampPPM(actualInclinationPPM) - n.TargetInclination),
		InDetour:              cur.InDetour,
		SnapbackRequired:      cur.SnapbackRequired,
	}
}
