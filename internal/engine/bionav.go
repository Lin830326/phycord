package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/Lin830326/phycord/internal/bionav"
	"github.com/Lin830326/phycord/internal/epistemic"
	"github.com/Lin830326/phycord/internal/signal"
	"github.com/Lin830326/phycord/internal/store"
	"github.com/Lin830326/phycord/internal/vow"
)

var (
	ErrUnknownNavigateOp = errors.New("engine: unknown navigate operation")
	ErrCASUnverified     = errors.New("engine: .alang-cas integrity check failed; epoch rotation denied")
)

// NavigateRequest encapsulates request parameters for subterranean bionic spatial navigation (geomagnetic compass, path integration, gopher backtrack, environmental gradient, and golden-mole seismic scan).
type NavigateRequest struct {
	Op                  string   `json:"op"` // align | advance | fork_branch | gopher_backtrack | landmark_fix | rotate_epoch | seismic_scan
	Module              string   `json:"module,omitempty"`
	RunID               string   `json:"run_id,omitempty"`
	Target              string   `json:"target,omitempty"`
	Targets             []string `json:"targets,omitempty"`
	IntentAnchor        string   `json:"intent_anchor,omitempty"`
	BranchID            string   `json:"branch_id,omitempty"`
	StepVector          []int64  `json:"step_vector,omitempty"`
	OrthogonalDetourPPM int64    `json:"orthogonal_detour_ppm,omitempty"`
	ReverseStep         bool     `json:"reverse_step,omitempty"`
	StepNoisePPM        int64    `json:"step_noise_ppm,omitempty"`
	AllowDetour         bool     `json:"allow_detour,omitempty"`
	PromoteBranch       bool     `json:"promote_branch,omitempty"`
	HumanSignoff        bool     `json:"human_signoff,omitempty"`
	ClearGates          []string `json:"clear_gates,omitempty"`
	CapabilityTokens    []string `json:"capability_tokens,omitempty"`
	RequireSignedVow    bool     `json:"require_signed_vow,omitempty"`
	MaxHops             int      `json:"max_hops,omitempty"`
}

// NavigateResult returns the execution result, biophysical telemetry, termite environmental gradients, and golden-mole seismic report from subterranean bionic navigation.
type NavigateResult struct {
	Ok             bool                           `json:"ok"`
	Op             string                         `json:"op"`
	Module         string                         `json:"module,omitempty"`
	Run            *store.RunState                `json:"run,omitempty"`
	Telemetry      *bionav.NavigationTelemetry    `json:"telemetry,omitempty"`
	Gradient       *bionav.EnvironmentalGradient  `json:"gradient,omitempty"`
	Seismic        *bionav.SeismicNodeReport      `json:"seismic,omitempty"`
	SeismicReports []bionav.SeismicNodeReport     `json:"seismic_reports,omitempty"`
	Gradients      []bionav.EnvironmentalGradient `json:"gradients,omitempty"`
	RestoredBranch string                         `json:"restored_branch,omitempty"`
	Error          string                         `json:"error,omitempty"`
}

func bionavSessionPath(runID string) string {
	return fmt.Sprintf(".phycord/bionav/%s.json", runID)
}

func (e *Engine) loadNavSession(runID string) (*bionav.NavSession, bool, error) {
	if err := store.ValidateID(runID); err != nil {
		return nil, false, err
	}
	p := bionavSessionPath(runID)
	exists, err := e.ws.Exists(p)
	if err != nil || !exists {
		return nil, false, err
	}
	raw, err := e.ws.ReadFile(p)
	if err != nil {
		return nil, false, err
	}
	var sess bionav.NavSession
	if err := json.Unmarshal(raw, &sess); err != nil {
		return nil, false, fmt.Errorf("engine: decode bionav session %s: %w", runID, err)
	}
	return &sess, true, nil
}

func (e *Engine) saveNavSession(sess *bionav.NavSession) error {
	if err := store.ValidateID(sess.RunID); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(sess, "", "  ")
	if err != nil {
		return err
	}
	return e.ws.WriteFileAtomic(bionavSessionPath(sess.RunID), raw)
}

func (e *Engine) countActiveRuns(mod string) int64 {
	runs, err := e.store.ListRuns(mod)
	if err != nil {
		return 0
	}
	var active int64
	for _, r := range runs {
		if !e.isTerminalState(mod, r.State) {
			active++
		}
	}
	return active
}

func (e *Engine) buildEnvAndSeismic(mod, target string, maxHops int) (bionav.EnvironmentalGradient, bionav.SeismicNodeReport, int64, []bionav.EnvironmentalGradient, []bionav.SeismicNodeReport, error) {
	now := e.nowFn()
	edges, err := epistemic.LoadTopology(e.ws)
	if err != nil {
		return bionav.EnvironmentalGradient{}, bionav.SeismicNodeReport{}, 0, nil, nil, err
	}
	bEdges := make([]bionav.WeightedEdge, 0, len(edges))
	for _, ed := range edges {
		bEdges = append(bEdges, bionav.WeightedEdge{From: ed.From, To: ed.To, WeightPPM: ed.WeightPPM})
	}
	depths := bionav.ComputeTopologyDepths(bEdges)

	effHops := maxHops
	if effHops <= 0 {
		effHops = epistemic.DefaultMaxHops
		for _, d := range depths {
			g := bionav.ComputeNodeGradient("", d, 0, 0, 0)
			if g.DynamicMaxHops > effHops {
				effHops = g.DynamicMaxHops
			}
		}
	}

	summaries, err := signal.SenseWithTopology(e.ws, mod, now, effHops)
	if err != nil {
		return bionav.EnvironmentalGradient{}, bionav.SeismicNodeReport{}, 0, nil, nil, err
	}
	activeRuns := e.countActiveRuns(mod)

	sumByTarget := make(map[string]signal.TargetSummary, len(summaries))
	nodeSet := make(map[string]struct{}, len(summaries)+len(depths)+1)
	for _, s := range summaries {
		sumByTarget[s.Target] = s
		nodeSet[s.Target] = struct{}{}
	}
	for n := range depths {
		nodeSet[n] = struct{}{}
	}
	if t := strings.TrimSpace(target); t != "" {
		nodeSet[t] = struct{}{}
	}

	sortedNodes := make([]string, 0, len(nodeSet))
	for n := range nodeSet {
		sortedNodes = append(sortedNodes, n)
	}
	sort.Strings(sortedNodes)

	allGrads := make([]bionav.EnvironmentalGradient, 0, len(sortedNodes))
	allSeismic := make([]bionav.SeismicNodeReport, 0, len(sortedNodes))
	gradMap := make(map[string]bionav.EnvironmentalGradient, len(sortedNodes))
	seismicMap := make(map[string]bionav.SeismicNodeReport, len(sortedNodes))

	for _, n := range sortedNodes {
		s, hasSum := sumByTarget[n]
		var negCount, totalCount int64
		if hasSum {
			if s.ScoreMilli < 0 || s.HasVerifiedRed || s.SeismicFieldPPM > 0 {
				negCount = 1
			}
			totalCount = 1
		}
		g := bionav.ComputeNodeGradient(n, depths[n], activeRuns, negCount, totalCount)
		// If SenseWithTopology computed a higher CO2 or thermal churn from historical negative events, retain the stricter value.
		if hasSum && s.CO2ConcentrationPPM > g.CO2ConcentrationPPM {
			g.CO2ConcentrationPPM = s.CO2ConcentrationPPM
			g.VentilationZone = bionav.ClassifyVentilationZone(g.CO2ConcentrationPPM)
		}
		if hasSum && s.ThermalChurnPPM > g.ThermalChurnPPM {
			g.ThermalChurnPPM = s.ThermalChurnPPM
		}
		sr := bionav.SeismicNodeReport{
			Node:              n,
			LocalTremorPPM:    s.LocalTremorPPM,
			ResonantFieldPPM:  s.SeismicFieldPPM,
			QuarantineAdvised: s.SeismicQuarantineAdvised,
			ContributingPeers: s.SeismicContributors,
		}
		allGrads = append(allGrads, g)
		allSeismic = append(allSeismic, sr)
		gradMap[n] = g
		seismicMap[n] = sr
	}

	t := strings.TrimSpace(target)
	if t == "" && len(sortedNodes) > 0 {
		t = sortedNodes[0]
	}
	env := gradMap[t]
	if env.Node == "" {
		env = bionav.ComputeNodeGradient(t, depths[t], activeRuns, 0, 0)
	}
	seis := seismicMap[t]
	if seis.Node == "" {
		seis = bionav.SeismicNodeReport{Node: t}
	}

	var blockingReds int64
	if s, ok := sumByTarget[t]; ok {
		if s.HasVerifiedRed || s.UpstreamRedBlocked {
			blockingReds = 1
		}
	}
	return env, seis, blockingReds, allGrads, allSeismic, nil
}

// Navigate is the unified entry point for subterranean bionic spatial navigation operations:
// align (geomagnetic anchoring), advance (vestibular path integration step), fork_branch (European-mole foraging branch),
// gopher_backtrack (pocket-gopher lossless reverse backtrack), landmark_fix (verifier landmark reset and branch promotion),
// rotate_epoch (naked mole-rat authorized magnetic pole rotation), and seismic_scan (full-graph termite gradient and golden-mole wavefield scan).
func (e *Engine) Navigate(req NavigateRequest) (NavigateResult, error) {
	op := strings.ToLower(strings.TrimSpace(req.Op))
	now := e.nowFn()

	switch op {
	case "seismic_scan":
		mod := strings.TrimSpace(req.Module)
		if mod == "" {
			return NavigateResult{}, fmt.Errorf("engine: module is required for seismic_scan")
		}
		if _, err := e.computeSpecHash(mod); err != nil {
			return NavigateResult{}, err
		}
		env, seis, _, allGrads, allSeismic, err := e.buildEnvAndSeismic(mod, req.Target, req.MaxHops)
		if err != nil {
			return NavigateResult{}, err
		}
		return NavigateResult{
			Ok:             true,
			Op:             op,
			Module:         mod,
			Gradient:       &env,
			Seismic:        &seis,
			Gradients:      allGrads,
			SeismicReports: allSeismic,
		}, nil

	case "align":
		run, err := e.store.LoadRun(strings.TrimSpace(req.RunID))
		if err != nil {
			return NavigateResult{}, err
		}
		var out NavigateResult
		err = e.ws.WithLock("bionav", func() error {
			targets := append([]string(nil), req.Targets...)
			if len(targets) == 0 && strings.TrimSpace(req.Target) != "" {
				targets = []string{strings.TrimSpace(req.Target)}
			}
			axis, err := bionav.DeriveSemanticCompassVector(run.Module, targets, req.IntentAnchor)
			if err != nil {
				return err
			}
			targetNode := strings.TrimSpace(req.Target)
			if targetNode == "" && len(targets) > 0 {
				targetNode = targets[0]
			}
			env, seis, _, _, _, err := e.buildEnvAndSeismic(run.Module, targetNode, req.MaxHops)
			if err != nil {
				return err
			}
			sess, err := bionav.NewNavSession(run.RunID, run.Module, axis, env.DepthInclinationPPM, run.State, run.SpecSHA256, now)
			if err != nil {
				return err
			}
			if err := e.saveNavSession(sess); err != nil {
				return err
			}
			run.MagneticAxis = axis.Slice()
			run.MagneticEpoch = sess.MagneticEpoch
			run.TargetInclinationPPM = env.DepthInclinationPPM
			run.UpdatedAt = now
			if err := e.store.SaveRunCAS(run.Version, run); err != nil {
				return err
			}
			run.Version++
			tel := sess.Telemetry(env.DepthInclinationPPM)
			out = NavigateResult{
				Ok:        true,
				Op:        op,
				Module:    run.Module,
				Run:       &run,
				Telemetry: &tel,
				Gradient:  &env,
				Seismic:   &seis,
			}
			return nil
		})
		return out, err

	case "advance":
		run, err := e.store.LoadRun(strings.TrimSpace(req.RunID))
		if err != nil {
			return NavigateResult{}, err
		}
		var out NavigateResult
		err = e.ws.WithLock("bionav", func() error {
			sess, exists, err := e.loadNavSession(run.RunID)
			if err != nil {
				return err
			}
			if !exists {
				axis, err := bionav.DeriveSemanticCompassVector(run.Module, req.Targets, req.IntentAnchor)
				if err != nil {
					return err
				}
				sess, err = bionav.NewNavSession(run.RunID, run.Module, axis, run.TargetInclinationPPM, run.State, run.SpecSHA256, now)
				if err != nil {
					return err
				}
			}
			targetNode := strings.TrimSpace(req.Target)
			if targetNode == "" && len(req.Targets) > 0 {
				targetNode = req.Targets[0]
			}
			if targetNode == "" {
				targetNode = run.State
			}
			env, seis, blockingReds, _, _, err := e.buildEnvAndSeismic(run.Module, targetNode, req.MaxHops)
			if err != nil {
				return err
			}

			var stepVec bionav.CompassVector
			if len(req.StepVector) > 0 {
				stepVec, err = bionav.SliceToCompassVector(req.StepVector)
				if err != nil {
					return err
				}
			} else {
				stepVec, err = bionav.DeriveActionStepVector(sess.MagneticAxis, req.OrthogonalDetourPPM, req.ReverseStep)
				if err != nil {
					return err
				}
			}
			noise := req.StepNoisePPM
			if noise <= 0 {
				noise = 50_000
			}

			tel, advErr := sess.Advance(targetNode, stepVec, noise, env, seis, blockingReds, req.AllowDetour, now)
			if advErr != nil {
				out = NavigateResult{
					Ok:        false,
					Op:        op,
					Module:    run.Module,
					Run:       &run,
					Telemetry: &tel,
					Gradient:  &env,
					Seismic:   &seis,
					Error:     advErr.Error(),
				}
				return advErr
			}
			if err := e.saveNavSession(sess); err != nil {
				return err
			}
			out = NavigateResult{
				Ok:        true,
				Op:        op,
				Module:    run.Module,
				Run:       &run,
				Telemetry: &tel,
				Gradient:  &env,
				Seismic:   &seis,
			}
			return nil
		})
		return out, err

	case "fork_branch":
		run, err := e.store.LoadRun(strings.TrimSpace(req.RunID))
		if err != nil {
			return NavigateResult{}, err
		}
		var out NavigateResult
		err = e.ws.WithLock("bionav", func() error {
			sess, exists, err := e.loadNavSession(run.RunID)
			if err != nil {
				return err
			}
			if !exists {
				axis, err := bionav.DeriveSemanticCompassVector(run.Module, req.Targets, req.IntentAnchor)
				if err != nil {
					return err
				}
				sess, err = bionav.NewNavSession(run.RunID, run.Module, axis, run.TargetInclinationPPM, run.State, run.SpecSHA256, now)
				if err != nil {
					return err
				}
			}
			snap := bionav.BranchRunSnapshot{
				State:       run.State,
				PassedGates: run.PassedGates,
				PassedRules: run.PassedRules,
				LoopCounts:  run.LoopCounts,
			}
			if err := sess.ForkForagingBranch(req.BranchID, snap, now); err != nil {
				return err
			}
			if err := e.saveNavSession(sess); err != nil {
				return err
			}
			tel := sess.Telemetry(run.TargetInclinationPPM)
			out = NavigateResult{
				Ok:        true,
				Op:        op,
				Module:    run.Module,
				Run:       &run,
				Telemetry: &tel,
			}
			return nil
		})
		return out, err

	case "gopher_backtrack":
		run, err := e.store.LoadRun(strings.TrimSpace(req.RunID))
		if err != nil {
			return NavigateResult{}, err
		}
		var out NavigateResult
		err = e.ws.WithLock("bionav", func() error {
			sess, exists, err := e.loadNavSession(run.RunID)
			if err != nil {
				return err
			}
			if !exists {
				return bionav.ErrNoActiveBranch
			}
			cp, err := sess.GopherReverseBacktrack(now)
			if err != nil {
				return err
			}
			// Pocket-gopher reverse restoration of main trunk RunState (bounded by NavSession.TotalBacktracks <= MaxTotalBacktracks).
			run.State = cp.JunctionRunState.State
			run.PassedGates = append([]string(nil), cp.JunctionRunState.PassedGates...)
			run.PassedRules = append([]string(nil), cp.JunctionRunState.PassedRules...)
			run.LoopCounts = make(map[string]int, len(cp.JunctionRunState.LoopCounts))
			for k, v := range cp.JunctionRunState.LoopCounts {
				run.LoopCounts[k] = v
			}
			run.UpdatedAt = now
			if err := e.store.SaveRunCAS(run.Version, run); err != nil {
				return err
			}
			run.Version++
			if err := e.saveNavSession(sess); err != nil {
				return err
			}
			tel := sess.Telemetry(run.TargetInclinationPPM)
			out = NavigateResult{
				Ok:             true,
				Op:             op,
				Module:         run.Module,
				Run:            &run,
				Telemetry:      &tel,
				RestoredBranch: cp.BranchID,
			}
			return nil
		})
		return out, err

	case "landmark_fix":
		run, err := e.store.LoadRun(strings.TrimSpace(req.RunID))
		if err != nil {
			return NavigateResult{}, err
		}
		if err := e.verifyActionCapability("landmark_fix", run.Module, run.RunID, []vow.PrincipalRole{vow.RoleVerifier, vow.RoleHuman}, req.CapabilityTokens, req.RequireSignedVow); err != nil {
			return NavigateResult{Ok: false, Op: op, Module: run.Module, Run: &run, Error: err.Error()}, err
		}
		var out NavigateResult
		err = e.ws.WithLock("bionav", func() error {
			sess, exists, err := e.loadNavSession(run.RunID)
			if err != nil {
				return err
			}
			if !exists {
				axis, err := bionav.DeriveSemanticCompassVector(run.Module, req.Targets, req.IntentAnchor)
				if err != nil {
					return err
				}
				sess, err = bionav.NewNavSession(run.RunID, run.Module, axis, run.TargetInclinationPPM, run.State, run.SpecSHA256, now)
				if err != nil {
					return err
				}
			}
			if err := sess.VerifierLandmarkFix(req.PromoteBranch, now); err != nil {
				tel := sess.Telemetry(run.TargetInclinationPPM)
				out = NavigateResult{Ok: false, Op: op, Module: run.Module, Run: &run, Telemetry: &tel, Error: err.Error()}
				return err
			}
			if err := e.saveNavSession(sess); err != nil {
				return err
			}
			tel := sess.Telemetry(run.TargetInclinationPPM)
			out = NavigateResult{
				Ok:        true,
				Op:        op,
				Module:    run.Module,
				Run:       &run,
				Telemetry: &tel,
			}
			return nil
		})
		return out, err

	case "rotate_epoch":
		// Naked mole-rat magnetic field rotation: when policy.alang evolves with authorization, verify .alang-cas integrity and authorization credentials,
		// smoothly rotating the in-flight Run's SpecSHA256 and geomagnetic axis without discarding previously passed stages.
		run, err := e.store.LoadRun(strings.TrimSpace(req.RunID))
		if err != nil {
			return NavigateResult{}, err
		}
		hasTrust, err := vow.HasTrustStore(e.ws)
		if err != nil {
			return NavigateResult{}, err
		}
		if hasTrust || req.RequireSignedVow {
			if err := e.verifyActionCapability("rotate_epoch", run.Module, run.RunID, []vow.PrincipalRole{vow.RoleHuman, vow.RoleVerifier}, req.CapabilityTokens, req.RequireSignedVow); err != nil {
				return NavigateResult{Ok: false, Op: op, Module: run.Module, Run: &run, Error: err.Error()}, err
			}
		} else if !req.HumanSignoff {
			return NavigateResult{
				Ok:     false,
				Op:     op,
				Module: run.Module,
				Run:    &run,
				Error:  "human_signoff_required_for_epoch_rotation",
			}, fmt.Errorf("%w: rotate_epoch requires human_signoff or signed capability token", ErrCapabilityRequired)
		}

		// If .alang-cas exists in the workspace, it must pass RFC-6962 Merkle integrity verification before magnetic epoch rotation is allowed.
		casRes, err := e.CASStatus(".alang-cas")
		if err != nil {
			return NavigateResult{}, err
		}
		if casRes.Exists && !casRes.IntegrityOK {
			return NavigateResult{Ok: false, Op: op, Module: run.Module, Run: &run, Error: ErrCASUnverified.Error()}, ErrCASUnverified
		}

		newHash, err := e.computeSpecHash(run.Module)
		if err != nil {
			return NavigateResult{}, err
		}

		var out NavigateResult
		err = e.ws.WithLock("bionav", func() error {
			targets := append([]string(nil), req.Targets...)
			if len(targets) == 0 && strings.TrimSpace(req.Target) != "" {
				targets = []string{strings.TrimSpace(req.Target)}
			}
			newAxis, err := bionav.DeriveSemanticCompassVector(run.Module, targets, newHash+":"+req.IntentAnchor)
			if err != nil {
				return err
			}
			env, _, _, _, _, err := e.buildEnvAndSeismic(run.Module, req.Target, req.MaxHops)
			if err != nil {
				return err
			}

			sess, exists, err := e.loadNavSession(run.RunID)
			if err != nil {
				return err
			}
			if !exists {
				sess, err = bionav.NewNavSession(run.RunID, run.Module, newAxis, env.DepthInclinationPPM, run.State, newHash, now)
				if err != nil {
					return err
				}
			} else {
				if err := sess.RotateMagneticEpoch(newAxis, env.DepthInclinationPPM, newHash, now); err != nil {
					return err
				}
			}
			if err := e.saveNavSession(sess); err != nil {
				return err
			}

			run.SpecSHA256 = newHash
			run.MagneticAxis = newAxis.Slice()
			run.MagneticEpoch = sess.MagneticEpoch
			run.TargetInclinationPPM = env.DepthInclinationPPM
			if len(req.ClearGates) > 0 {
				clearSet := make(map[string]bool, len(req.ClearGates))
				for _, g := range req.ClearGates {
					clearSet[strings.TrimSpace(g)] = true
				}
				kept := make([]string, 0, len(run.PassedGates))
				for _, g := range run.PassedGates {
					if !clearSet[g] {
						kept = append(kept, g)
					}
				}
				run.PassedGates = kept
			}
			run.UpdatedAt = now
			if err := e.store.SaveRunCAS(run.Version, run); err != nil {
				return err
			}
			run.Version++
			tel := sess.Telemetry(env.DepthInclinationPPM)
			out = NavigateResult{
				Ok:        true,
				Op:        op,
				Module:    run.Module,
				Run:       &run,
				Telemetry: &tel,
				Gradient:  &env,
			}
			return nil
		})
		return out, err

	default:
		return NavigateResult{}, fmt.Errorf("%w: %q", ErrUnknownNavigateOp, req.Op)
	}
}
