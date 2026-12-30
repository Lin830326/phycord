package bionav

import (
	"fmt"
	"strings"
	"sync"
	"time"

	subterraneanbio "github.com/Lin830326/phycord/internal/generated/subterraneanbio"
)

// BranchRunSnapshot preserves a key RunState snapshot at a pocket-gopher fork point for zero-pollution restoration on reverse backtrack.
type BranchRunSnapshot struct {
	State       string         `json:"state"`
	PassedGates []string       `json:"passed_gates,omitempty"`
	PassedRules []string       `json:"passed_rules,omitempty"`
	LoopCounts  map[string]int `json:"loop_counts,omitempty"`
}

// Clone deep-copies BranchRunSnapshot to prevent slices and maps from sharing underlying memory.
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

// KinematicFrame stores the vestibular path-integration state at a single tunneling position (displacement vector, path length, dead-reckoning noise, and detour flags).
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

// BranchCheckpoint encapsulates a complete COW checkpoint for a pocket-gopher speculative foraging branch (pre-fork RunState and branch vestibular state).
type BranchCheckpoint struct {
	BranchID         string            `json:"branch_id"`
	JunctionRunState BranchRunSnapshot `json:"junction_run_state"`
	Frame            KinematicFrame    `json:"frame"`
	CreatedAt        time.Time         `json:"created_at"`
}

// NavigationTelemetry returns the full biophysical positioning and safety invariant metrics for the current navigation slice.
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

// NavSession encapsulates the serializable subterranean bionic navigator state for a single Run (geomagnetic axis + vestibular integration + pocket-gopher branch stack).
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

// NewNavSession initializes a subterranean navigation session anchored to a global geomagnetic axis and target magnetic inclination.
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

// Advance performs one step of 128-bit vestibular vector integration and invokes the A-Lang Z3 generated CheckSubterraneanSafetyInvariants
// to simultaneously check termite CO2 asphyxiation, golden-mole seismic resonance, proprioceptive drift, European-mole oscillation, and blind-mole-rat geomagnetic deviation.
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

	// On the main trunk without detour allowance, delegate all five safety conditions directly to the Z3 crystallized invariants;
	// during a detour (allowDetour) or foraging branch, still enforce oscillation, CO2, seismic, and red-shield checks, relaxing azimuth temporarily and flagging snapback required.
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

// ForkForagingBranch models a European mole forking a speculative foraging branch off the main highway, saving a COW checkpoint for lossless pocket-gopher backtracking.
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

// GopherReverseBacktrack models pocket-gopher inverse-kinematics reverse retreat to the fork point,
// popping the branch checkpoint and returning the pre-fork RunState snapshot for zero state and budget pollution on the main trunk.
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

// VerifierLandmarkFix resets accumulated proprioceptive error via an independent verifier landmark signature,
// and optionally promotes and merges a well-aligned (>= 750_000 PPM) foraging branch back into the parent trunk.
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

// RotateMagneticEpoch models naked mole-rat magnetic field rotation: when a spec evolves with authorization, smoothly updates the geomagnetic axis, inclination, and SpecSHA256
// so in-flight Runs keep their lossless progress instead of being invalidated by a static hash mismatch.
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
	// After magnetic axis rotation, re-project the trunk displacement onto the new axis origin, preserving step history while clearing old-axis azimuth lock.
	n.Trunk.SnapbackRequired = false
	n.Trunk.DeadReckoningNoisePPM = 0
	n.UpdatedAt = now.UTC()
	return nil
}

// Telemetry returns a thread-safe snapshot of the current navigation telemetry metrics.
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
