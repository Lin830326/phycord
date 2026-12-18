package epistemic

import (
	"errors"
	"fmt"
	"math/bits"
	"sort"
	"strings"
	"time"
)

// PPM is one part per million (100% = 1_000_000).
const PPM int64 = 1_000_000

// DefaultBaseRatePPM is the neutral prior base rate (0.50 = 500_000 PPM).
const DefaultBaseRatePPM int64 = 500_000

const (
	defaultPlusHalfLifeSec  int64 = 30 * 86400
	defaultMinusHalfLifeSec int64 = 45 * 86400
	defaultRedHalfLifeSec   int64 = 150 * 86400
	dampWindowSec           int64 = 60
)

var (
	ErrInvalidOpinion       = errors.New("epistemic: invalid opinion mass or base rate")
	ErrInvalidEpistemicTier = errors.New("epistemic: invalid epistemic tier")
	ErrEchoChamber          = errors.New("epistemic: E_EPISTEMIC_ECHO_CHAMBER overlapping ancestry bitmask")
)

// EpistemicTier ranks evidence provenance from untrusted to axiom.
type EpistemicTier string

const (
	TierUntrusted EpistemicTier = "untrusted"
	TierClaim     EpistemicTier = "claim"
	TierGrounded  EpistemicTier = "grounded"
	TierVerified  EpistemicTier = "verified"
	TierAxiom     EpistemicTier = "axiom"
)

// Valid reports whether t is one of the five canonical epistemic tiers.
func (t EpistemicTier) Valid() bool {
	return t.Rank() > 0
}

// Rank returns the ordinal rank of the tier:
// untrusted(1) < claim(2) < grounded(3) < verified(4) < axiom(5).
func (t EpistemicTier) Rank() int {
	switch t {
	case TierUntrusted:
		return 1
	case TierClaim:
		return 2
	case TierGrounded:
		return 3
	case TierVerified:
		return 4
	case TierAxiom:
		return 5
	default:
		return 0
	}
}

// WeightPPM returns the default evidence mass in PPM for this tier.
func (t EpistemicTier) WeightPPM() int64 {
	switch t {
	case TierUntrusted:
		return 200_000
	case TierClaim:
		return 500_000
	case TierGrounded:
		return 700_000
	case TierVerified:
		return 900_000
	case TierAxiom:
		return 990_000
	default:
		return 500_000
	}
}

// ParseEpistemicTier validates and normalizes a tier string.
func ParseEpistemicTier(s string) (EpistemicTier, error) {
	norm := EpistemicTier(strings.ToLower(strings.TrimSpace(s)))
	if !norm.Valid() {
		return "", fmt.Errorf("%w: %q", ErrInvalidEpistemicTier, s)
	}
	return norm, nil
}

// OpinionPPM represents a Subjective Logic binomial opinion in fixed-point PPM.
// Invariant: Belief >= 0, Disbelief >= 0, Uncertainty >= 0,
// Belief + Disbelief + Uncertainty == PPM, and 0 <= BaseRate <= PPM.
type OpinionPPM struct {
	Belief      int64  `json:"belief"`
	Disbelief   int64  `json:"disbelief"`
	Uncertainty int64  `json:"uncertainty"`
	BaseRate    int64  `json:"base_rate"`
	Ancestry    uint64 `json:"ancestry,omitempty"`
}

// VacuousOpinion returns the completely uncertain opinion (u = PPM).
func VacuousOpinion(baseRatePPM int64) OpinionPPM {
	if baseRatePPM < 0 || baseRatePPM > PPM {
		baseRatePPM = DefaultBaseRatePPM
	}
	return OpinionPPM{
		Belief:      0,
		Disbelief:   0,
		Uncertainty: PPM,
		BaseRate:    baseRatePPM,
	}
}

// Validate checks that the opinion masses are non-negative and sum to PPM.
func (o OpinionPPM) Validate() error {
	if o.Belief < 0 || o.Disbelief < 0 || o.Uncertainty < 0 {
		return fmt.Errorf("%w: negative component (%d,%d,%d)", ErrInvalidOpinion, o.Belief, o.Disbelief, o.Uncertainty)
	}
	if o.BaseRate < 0 || o.BaseRate > PPM {
		return fmt.Errorf("%w: base_rate out of range: %d", ErrInvalidOpinion, o.BaseRate)
	}
	if o.Belief+o.Disbelief+o.Uncertainty != PPM {
		return fmt.Errorf("%w: b+d+u=%d != %d", ErrInvalidOpinion, o.Belief+o.Disbelief+o.Uncertainty, PPM)
	}
	return nil
}

// ExpectedProbPPM computes E(x) = Belief + roundHalfEven(BaseRate*Uncertainty, PPM).
func (o OpinionPPM) ExpectedProbPPM() int64 {
	return o.Belief + roundHalfEvenMul(o.BaseRate, o.Uncertainty, PPM)
}

// ScorePPM returns the signed opinion balance (Belief - Disbelief) in [-PPM, PPM].
func (o OpinionPPM) ScorePPM() int64 {
	return o.Belief - o.Disbelief
}

// ScoreMilli maps (Belief - Disbelief) to [-100000, 100000] aligned with signalpolicy.
func (o OpinionPPM) ScoreMilli() int64 {
	s := roundHalfEvenSigned(o.Belief-o.Disbelief, 10)
	if s < -100000 {
		return -100000
	}
	if s > 100000 {
		return 100000
	}
	return s
}

// 65-point Q0.32 lookup table for 2^(-i/64), i = 0..64, rounded half-to-even.
var pow2Neg64Q32 = [65]uint64{
	0x100000000, 0x0fd3e0c0d, 0x0fa83b2db, 0x0f7d0df73,
	0x0f5257d15, 0x0f281773c, 0x0efe4b99c, 0x0ed4f301f,
	0x0eac0c6e8, 0x0e8396a50, 0x0e5b906e7, 0x0e33f8973,
	0x0e0ccdeec, 0x0de60f482, 0x0dbfbb798, 0x0d99d15c2,
	0x0d744fccb, 0x0d4f35aac, 0x0d2a81d92, 0x0d06333db,
	0x0ce248c15, 0x0cbec14ff, 0x0c9b9bd86, 0x0c78d74c9,
	0x0c5672a11, 0x0c346ccda, 0x0c12c4cca, 0x0bf1799b6,
	0x0bd08a39f, 0x0baff5ab2, 0x0b8fbaf47, 0x0b6fd91e3,
	0x0b504f334, 0x0b311c413, 0x0b123f582, 0x0af3b78ad,
	0x0ad583eea, 0x0ab7a39b6, 0x0a9a15ab5, 0x0a7cd93b5,
	0x0a5fed6aa, 0x0a43515ae, 0x0a2704303, 0x0a0b05110,
	0x09ef53261, 0x09d3ed9a7, 0x09b8d39ba, 0x099e04593,
	0x09837f052, 0x096942d37, 0x094f4efa9, 0x0935a2b2f,
	0x091c3d374, 0x09031dc43, 0x08ea4398b, 0x08d1adf5b,
	0x08b95c1e4, 0x08a14d575, 0x088980e81, 0x0871f6197,
	0x085aac368, 0x0843a28c4, 0x082cd8699, 0x08164d1f4,
	0x080000000,
}

// DecayOpinion decays Belief and Disbelief by 2^(-elapsedSec/halfLifeSec) using
// deterministic pure-integer and 128-bit arithmetic (Q0.32 65-point table +
// linear interpolation + bit-shift for integer half-lives), transferring the
// decayed mass into Uncertainty.
func DecayOpinion(op OpinionPPM, elapsedSec, halfLifeSec int64) OpinionPPM {
	if op.BaseRate < 0 || op.BaseRate > PPM {
		op.BaseRate = DefaultBaseRatePPM
	}
	if op.Belief < 0 {
		op.Belief = 0
	}
	if op.Disbelief < 0 {
		op.Disbelief = 0
	}
	if elapsedSec <= 0 {
		op.Uncertainty = PPM - op.Belief - op.Disbelief
		if op.Uncertainty < 0 {
			op.Uncertainty = 0
		}
		return op
	}
	if halfLifeSec <= 0 {
		return VacuousOpinion(op.BaseRate)
	}

	k := uint64(elapsedSec / halfLifeSec)
	if k >= 64 {
		return VacuousOpinion(op.BaseRate)
	}

	rem := uint64(elapsedSec % halfLifeSec)
	hl := uint64(halfLifeSec)

	// Map rem/hl onto [0, 64] using 128-bit arithmetic so rem*64 cannot overflow.
	mHi, mLo := bits.Mul64(rem, 64)
	idx, fracRem := bits.Div64(mHi, mLo, hl)

	y0 := pow2Neg64Q32[idx]
	y1 := pow2Neg64Q32[idx+1]
	diff := y0 - y1
	dHi, dLo := bits.Mul64(diff, fracRem)
	delta := roundHalfEvenDiv128(dHi, dLo, hl)
	factorQ32 := y0 - delta

	shift := uint(32 + k)
	newB := decayMass(op.Belief, factorQ32, shift)
	newD := decayMass(op.Disbelief, factorQ32, shift)
	if newB+newD > PPM {
		// Defensive clamp against malformed inputs where b+d > PPM.
		excess := newB + newD - PPM
		if newB >= excess {
			newB -= excess
		} else {
			newD -= excess - newB
			newB = 0
		}
	}
	return OpinionPPM{
		Belief:      newB,
		Disbelief:   newD,
		Uncertainty: PPM - newB - newD,
		BaseRate:    op.BaseRate,
		Ancestry:    op.Ancestry,
	}
}

func decayMass(mass int64, factorQ32 uint64, shift uint) int64 {
	if mass <= 0 {
		return 0
	}
	pHi, pLo := bits.Mul64(uint64(mass), factorQ32)
	res := roundHalfEvenShift128(pHi, pLo, shift)
	if res > uint64(PPM) {
		return PPM
	}
	return int64(res)
}

// roundHalfEvenShift128 computes roundHalfEven((hi<<64 | lo) / 2^shift).
func roundHalfEvenShift128(hi, lo uint64, shift uint) uint64 {
	if shift == 0 {
		return lo
	}
	if shift < 64 {
		q := (hi << (64 - shift)) | (lo >> shift)
		remMask := (uint64(1) << shift) - 1
		rem := lo & remMask
		half := uint64(1) << (shift - 1)
		if rem > half || (rem == half && (q&1) == 1) {
			q++
		}
		return q
	}
	if shift == 64 {
		q := hi
		half := uint64(1) << 63
		if lo > half || (lo == half && (q&1) == 1) {
			q++
		}
		return q
	}
	if shift < 128 {
		s := shift - 64
		q := hi >> s
		remHiMask := (uint64(1) << s) - 1
		remHi := hi & remHiMask
		halfHi := uint64(1) << (s - 1)
		gt := remHi > halfHi || (remHi == halfHi && lo > 0)
		eq := remHi == halfHi && lo == 0
		if gt || (eq && (q&1) == 1) {
			q++
		}
		return q
	}
	if shift == 128 {
		// q == 0 (even), so exact 0.5 rounds to 0; strictly > 0.5 rounds to 1.
		halfHi := uint64(1) << 63
		if hi > halfHi || (hi == halfHi && lo > 0) {
			return 1
		}
	}
	return 0
}

// roundHalfEvenDiv128 computes roundHalfEven((hi<<64 | lo) / den) assuming hi < den.
func roundHalfEvenDiv128(hi, lo, den uint64) uint64 {
	if den == 0 {
		return 0
	}
	q, r := bits.Div64(hi, lo, den)
	halfFloor := den - r
	if r > halfFloor || (r == halfFloor && (q&1) == 1) {
		q++
	}
	return q
}

func roundHalfEvenMul(a, b, den int64) int64 {
	if a == 0 || b == 0 || den <= 0 {
		return 0
	}
	neg := false
	ua := uint64(a)
	if a < 0 {
		neg = !neg
		ua = uint64(-a)
	}
	ub := uint64(b)
	if b < 0 {
		neg = !neg
		ub = uint64(-b)
	}
	hi, lo := bits.Mul64(ua, ub)
	q := int64(roundHalfEvenDiv128(hi, lo, uint64(den)))
	if neg {
		return -q
	}
	return q
}

func roundHalfEvenSigned(num, den int64) int64 {
	if num == 0 || den <= 0 {
		return 0
	}
	if num < 0 {
		return -int64(roundHalfEvenDiv128(0, uint64(-num), uint64(den)))
	}
	return int64(roundHalfEvenDiv128(0, uint64(num), uint64(den)))
}

// isqrt64 computes floor(sqrt(n)) using exact bit-by-bit integer arithmetic.
func isqrt64(n uint64) uint64 {
	if n < 2 {
		return n
	}
	var res uint64
	bit := uint64(1) << 62
	for bit > n {
		bit >>= 2
	}
	for bit != 0 {
		if n >= res+bit {
			n -= res + bit
			res = (res >> 1) + bit
		} else {
			res >>= 1
		}
		bit >>= 2
	}
	return res
}

// CumulativeFuse combines two opinions using Josang's Cumulative Belief Fusion
// operator in pure 128-bit integer arithmetic, preserving b + d + u == PPM.
func CumulativeFuse(a, b OpinionPPM) (OpinionPPM, error) {
	if err := a.Validate(); err != nil {
		return OpinionPPM{}, err
	}
	if err := b.Validate(); err != nil {
		return OpinionPPM{}, err
	}
	// Anti-Sybil echo-chamber guard aligned with A-Lang P3-2 AncestryMask:
	// two non-zero overlapping ancestry bitmasks share a common upstream evidence source.
	if (a.Ancestry & b.Ancestry) != 0 {
		return OpinionPPM{}, fmt.Errorf("%w: mask_a=0x%x mask_b=0x%x", ErrEchoChamber, a.Ancestry, b.Ancestry)
	}
	unionAncestry := a.Ancestry | b.Ancestry

	// Fast paths for vacuous opinions (identity element).
	if a.Uncertainty == PPM {
		b.Ancestry = unionAncestry
		return b, nil
	}
	if b.Uncertainty == PPM {
		a.Ancestry = unionAncestry
		return a, nil
	}

	// Dogmatic limit: uA == 0 && uB == 0 -> average with gamma = 0.5.
	if a.Uncertainty == 0 && b.Uncertainty == 0 {
		newB := roundHalfEvenSigned(a.Belief+b.Belief, 2)
		newD := roundHalfEvenSigned(a.Disbelief+b.Disbelief, 2)
		if newB+newD > PPM {
			newD = PPM - newB
		}
		newA := roundHalfEvenSigned(a.BaseRate+b.BaseRate, 2)
		return OpinionPPM{
			Belief:      newB,
			Disbelief:   newD,
			Uncertainty: PPM - newB - newD,
			BaseRate:    newA,
			Ancestry:    unionAncestry,
		}, nil
	}

	uA := uint64(a.Uncertainty)
	uB := uint64(b.Uncertainty)
	ppm := uint64(PPM)

	// denom = uA*PPM + uB*PPM - uA*uB (all <= 2*10^12, fits cleanly in uint64).
	denom := uA*ppm + uB*ppm - uA*uB

	// Numerators before *PPM factor fit in uint64 (<= 2*10^12).
	bNumCore := uint64(a.Belief)*uB + uint64(b.Belief)*uA
	dNumCore := uint64(a.Disbelief)*uB + uint64(b.Disbelief)*uA
	uNumCore := uA * uB

	bHi, bLo := bits.Mul64(bNumCore, ppm)
	dHi, dLo := bits.Mul64(dNumCore, ppm)
	uHi, uLo := bits.Mul64(uNumCore, ppm)

	newB := int64(roundHalfEvenDiv128(bHi, bLo, denom))
	newD := int64(roundHalfEvenDiv128(dHi, dLo, denom))
	newU := int64(roundHalfEvenDiv128(uHi, uLo, denom))

	// Reconcile any +/- 1 PPM rounding residual on Uncertainty.
	sum := newB + newD + newU
	if sum != PPM {
		diff := PPM - sum
		if newU+diff >= 0 {
			newU += diff
		} else {
			newU = 0
			if newB+newD > PPM {
				if newB >= newD {
					newB = PPM - newD
				} else {
					newD = PPM - newB
				}
			}
		}
	}

	// Base rate fusion:
	// aNew = (aA*uB + aB*uA - (aA+aB)*uA*uB/PPM) / (uA + uB - 2*uA*uB/PPM)
	// Multiply numerator and denominator by PPM:
	// numA = (aA*uB + aB*uA)*PPM - (aA+aB)*uA*uB
	// denA = uA*PPM + uB*PPM - 2*uA*uB
	newA := a.BaseRate
	if a.BaseRate != b.BaseRate {
		if uA == ppm && uB == ppm {
			newA = roundHalfEvenSigned(a.BaseRate+b.BaseRate, 2)
		} else {
			twoUAUB := 2 * uA * uB
			if uA*ppm+uB*ppm > twoUAUB {
				denA := uA*ppm + uB*ppm - twoUAUB
				posTermHi, posTermLo := bits.Mul64(uint64(a.BaseRate)*uB+uint64(b.BaseRate)*uA, ppm)
				subTermHi, subTermLo := bits.Mul64(uint64(a.BaseRate+b.BaseRate), uA*uB)
				// posTerm >= subTerm because uA, uB <= PPM.
				nLo, borrow := bits.Sub64(posTermLo, subTermLo, 0)
				nHi, _ := bits.Sub64(posTermHi, subTermHi, borrow)
				newA = int64(roundHalfEvenDiv128(nHi, nLo, denA))
				if newA < 0 {
					newA = 0
				} else if newA > PPM {
					newA = PPM
				}
			} else {
				newA = roundHalfEvenSigned(a.BaseRate+b.BaseRate, 2)
			}
		}
	}

	return OpinionPPM{
		Belief:      newB,
		Disbelief:   newD,
		Uncertainty: newU,
		BaseRate:    newA,
		Ancestry:    unionAncestry,
	}, nil
}

// EvidenceEvent represents one timestamped evidence item for subjective fusion.
type EvidenceEvent struct {
	ID           string        `json:"id,omitempty"`
	Polarity     int64         `json:"polarity"` // >0 positive, <0 negative, 0 neutral
	WeightPPM    int64         `json:"weight_ppm,omitempty"`
	HalfLifeSec  int64         `json:"half_life_sec,omitempty"`
	Tier         EpistemicTier `json:"tier,omitempty"`
	EvidenceHash string        `json:"evidence_hash,omitempty"`
	Ancestry     uint64        `json:"ancestry,omitempty"`
	Actor        string        `json:"actor,omitempty"`
	Timestamp    time.Time     `json:"timestamp"`
	IsRed        bool          `json:"is_red,omitempty"`
}

// FusionResult summarizes the anti-Sybil, decayed, cumulatively fused opinion.
type FusionResult struct {
	Opinion             OpinionPPM `json:"opinion"`
	ScoreMilli          int64      `json:"score_milli"`
	ScorePPM            int64      `json:"score_ppm"`
	ExpectedProbPPM     int64      `json:"expected_prob_ppm"`
	EchoSuppressedCount int        `json:"echo_suppressed_count"`
	EffectiveEventCount int        `json:"effective_event_count"`
}

// FuseEvents deduplicates same-lineage EvidenceHash events (anti-echo-chamber),
// applies 60s sublinear isqrt damping symmetrically to positive and negative bursts,
// decays each event by 2^(-elapsed/halfLife), and fuses via Cumulative Belief Fusion.
func FuseEvents(events []EvidenceEvent, now time.Time) FusionResult {
	return FuseEventsWithBaseRate(events, now, DefaultBaseRatePPM)
}

// FuseEventsWithBaseRate executes subjective logic fusion with a caller-supplied
// prior base rate (e.g. Termite depth-adjusted conservative prior) and symmetric
// positive/negative anti-flooding damping.
func FuseEventsWithBaseRate(events []EvidenceEvent, now time.Time, baseRatePPM int64) FusionResult {
	if baseRatePPM < 0 || baseRatePPM > PPM {
		baseRatePPM = DefaultBaseRatePPM
	}
	if len(events) == 0 {
		op := VacuousOpinion(baseRatePPM)
		return FusionResult{
			Opinion:         op,
			ScoreMilli:      0,
			ScorePPM:        0,
			ExpectedProbPPM: op.ExpectedProbPPM(),
		}
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}

	// Step 1: EvidenceHash deduplication (keep highest EpistemicTier, then latest Timestamp).
	deduped := make([]EvidenceEvent, 0, len(events))
	bestByHash := make(map[string]int) // hash -> index in deduped
	suppressed := 0

	for _, ev := range events {
		h := strings.TrimSpace(ev.EvidenceHash)
		if h == "" {
			deduped = append(deduped, ev)
			continue
		}
		if existingIdx, seen := bestByHash[h]; seen {
			suppressed++
			if preferEvidence(ev, deduped[existingIdx]) {
				deduped[existingIdx] = ev
			}
			continue
		}
		bestByHash[h] = len(deduped)
		deduped = append(deduped, ev)
	}

	// Step 2: Partition into positive, negative non-red, and negative red for symmetric 60s window damping.
	type indexedEvent struct {
		ev      EvidenceEvent
		origIdx int
		dampPPM int64
	}
	items := make([]indexedEvent, 0, len(deduped))
	var posNormalIdxs []int
	var negNormalIdxs []int
	var negRedIdxs []int

	for i, ev := range deduped {
		if ev.Polarity == 0 {
			continue
		}
		itemIdx := len(items)
		items = append(items, indexedEvent{
			ev:      ev,
			origIdx: i,
			dampPPM: PPM,
		})
		if ev.Polarity > 0 {
			posNormalIdxs = append(posNormalIdxs, itemIdx)
		} else {
			if ev.IsRed {
				negRedIdxs = append(negRedIdxs, itemIdx)
			} else {
				negNormalIdxs = append(negNormalIdxs, itemIdx)
			}
		}
	}

	applyWindowDamping := func(idxs []int) {
		if len(idxs) <= 1 {
			return
		}
		sort.Slice(idxs, func(a, b int) bool {
			ta, tb := items[idxs[a]].ev.Timestamp, items[idxs[b]].ev.Timestamp
			if !ta.Equal(tb) {
				return ta.Before(tb)
			}
			return items[idxs[a]].origIdx < items[idxs[b]].origIdx
		})
		start := 0
		for start < len(idxs) {
			winStart := items[idxs[start]].ev.Timestamp
			end := start + 1
			for end < len(idxs) {
				deltaSec := int64(items[idxs[end]].ev.Timestamp.Sub(winStart) / time.Second)
				if deltaSec < 0 || deltaSec >= dampWindowSec {
					break
				}
				end++
			}
			n := uint64(end - start)
			if n > 1 {
				// Total damped multiplicity = floor(sqrt(n) * PPM) via exact isqrt(n * PPM^2).
				sqrtN_PPM := isqrt64(n * uint64(PPM) * uint64(PPM))
				perEventDamp := int64(sqrtN_PPM / n)
				if perEventDamp > PPM {
					perEventDamp = PPM
				}
				for k := start; k < end; k++ {
					items[idxs[k]].dampPPM = perEventDamp
				}
			}
			start = end
		}
	}

	applyWindowDamping(posNormalIdxs)
	applyWindowDamping(negNormalIdxs)
	applyWindowDamping(negRedIdxs)

	// Restore deterministic order before cumulative fusion.
	sort.Slice(items, func(i, j int) bool {
		if !items[i].ev.Timestamp.Equal(items[j].ev.Timestamp) {
			return items[i].ev.Timestamp.Before(items[j].ev.Timestamp)
		}
		return items[i].origIdx < items[j].origIdx
	})

	// Step 3: Decay each event and fuse with Josang Cumulative Belief Fusion.
	fused := VacuousOpinion(baseRatePPM)
	for _, it := range items {
		ev := it.ev
		mass := ev.WeightPPM
		if mass <= 0 {
			mass = ev.Tier.WeightPPM()
		}
		if mass > PPM {
			mass = PPM
		}

		halfLife := ev.HalfLifeSec
		if halfLife <= 0 {
			if ev.Polarity > 0 {
				halfLife = defaultPlusHalfLifeSec
			} else if ev.IsRed {
				halfLife = defaultRedHalfLifeSec
			} else {
				halfLife = defaultMinusHalfLifeSec
			}
		}

		var evOp OpinionPPM
		if ev.Polarity > 0 {
			// Anti-Ant-Mill: cap unverified untrusted positive claims without EvidenceHash.
			if strings.TrimSpace(ev.EvidenceHash) == "" && ev.Tier == TierUntrusted && mass > 150_000 {
				mass = 150_000
			}
			dampedMass := mass
			if it.dampPPM < PPM {
				dampedMass = roundHalfEvenMul(mass, it.dampPPM, PPM)
			}
			evOp = OpinionPPM{
				Belief:      dampedMass,
				Disbelief:   0,
				Uncertainty: PPM - dampedMass,
				BaseRate:    baseRatePPM,
				Ancestry:    ev.Ancestry,
			}
		} else {
			dampedMass := mass
			if it.dampPPM < PPM {
				dampedMass = roundHalfEvenMul(mass, it.dampPPM, PPM)
			}
			evOp = OpinionPPM{
				Belief:      0,
				Disbelief:   dampedMass,
				Uncertainty: PPM - dampedMass,
				BaseRate:    baseRatePPM,
				Ancestry:    ev.Ancestry,
			}
		}

		elapsedSec := int64(now.Sub(ev.Timestamp) / time.Second)
		if elapsedSec < 0 {
			elapsedSec = 0
		}
		decayed := DecayOpinion(evOp, elapsedSec, halfLife)
		next, err := CumulativeFuse(fused, decayed)
		if err == nil {
			fused = next
		} else if errors.Is(err, ErrEchoChamber) {
			suppressed++
		}
	}

	return FusionResult{
		Opinion:             fused,
		ScoreMilli:          fused.ScoreMilli(),
		ScorePPM:            fused.ScorePPM(),
		ExpectedProbPPM:     fused.ExpectedProbPPM(),
		EchoSuppressedCount: suppressed,
		EffectiveEventCount: len(items),
	}
}

func preferEvidence(candidate, current EvidenceEvent) bool {
	cr, curR := candidate.Tier.Rank(), current.Tier.Rank()
	if cr != curR {
		return cr > curR
	}
	if !candidate.Timestamp.Equal(current.Timestamp) {
		return candidate.Timestamp.After(current.Timestamp)
	}
	return candidate.ID < current.ID
}
