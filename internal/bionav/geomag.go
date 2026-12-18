package bionav

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math/bits"
	"sort"
	"strings"
)

// 定點數與仿生導航門檻常數（全域採用 PPM = 1_000_000，杜絕浮點跨平台誤差）。
const (
	PPM                     int64 = 1_000_000
	CompassDim              int   = 16
	DefaultSeismicDampPPM   int64 = 750_000 // 圖拉普拉斯每跳震動波場阻尼保留率 0.75
	SeismicAlertPPM         int64 = 800_000 // 金鼴建設性共振隔離門檻
	CO2YellowPPM            int64 = 500_000 // 白蟻通風黃區
	CO2OrangePPM            int64 = 700_000 // 白蟻缺氧限流橘區
	CO2BackpressurePPM      int64 = 850_000 // 白蟻窒息熔斷紅區
	MinSpalaxAlignmentPPM   int64 = 750_000 // 盲鼴鼠地磁方位角最低餘弦對齊度
	MinStraightnessIndexPPM int64 = 200_000 // 歐洲鼴鼠最低直線效率（低於此判定為鬼打牆震盪）
	DefaultMaxNoisePPM      int64 = 450_000 // 本體感覺推算誤差累積上限，超過須由 Verifier 地標歸零
	MaxBranchDepth          int   = 8       // 囊鼠覓食支道最大巢狀深度
	MaxTotalBacktracks      int   = 16      // 單一 Run 允許之囊鼠逆向回退次數硬上限（防止無限重置支道預算）
)

var (
	ErrZeroMagneticAxis       = errors.New("bionav: geomagnetic reference axis cannot be zero vector")
	ErrDimensionMismatch      = errors.New("bionav: vector dimension mismatch")
	ErrBranchDepthExceeded    = errors.New("bionav: foraging branch stack depth exceeded")
	ErrBacktrackLimitExceeded = errors.New("bionav: total gopher-backtrack budget exhausted for this run")
	ErrNoActiveBranch         = errors.New("bionav: cannot gopher-backtrack from trunk highway")
	ErrProprioceptiveDrift  = errors.New("bionav: accumulated dead-reckoning uncertainty exceeds landmark threshold")
	ErrOscillationDetected  = errors.New("bionav: vestibular limit-cycle oscillation detected")
	ErrGeomagneticDeviation = errors.New("bionav: spalax geomagnetic axis deviation requires snapback")
	ErrSeismicResonance     = errors.New("bionav: golden-mole constructive seismic interference detected")
	ErrCO2Suffocation       = errors.New("bionav: termite chamber CO2 congestion requires backpressure")
	ErrBlockingRedPresent   = errors.New("bionav: blocking red shields present")
	ErrInvalidChannel       = errors.New("bionav: invalid pheromone channel")
	ErrInvalidNoiseParam    = errors.New("bionav: step_noise_ppm out of valid range [0, 1000000]")
)

// CompassVector 為 16 維正規化定點地磁／位移向量，每維度單位為 PPM。
type CompassVector [CompassDim]int64

// Slice 將定長向量轉為切片，便於 JSON 序列化與儲存。
func (v CompassVector) Slice() []int64 {
	out := make([]int64, CompassDim)
	copy(out, v[:])
	return out
}

// SliceToCompassVector 將長度為 CompassDim 的切片還原為 CompassVector。
func SliceToCompassVector(s []int64) (CompassVector, error) {
	if len(s) != CompassDim {
		return CompassVector{}, ErrDimensionMismatch
	}
	var out CompassVector
	copy(out[:], s)
	return out, nil
}

// DeriveSemanticCompassVector 從模組名稱、目標集合與意圖錨點確定性雜湊出正規化地磁參考軸（||B||_2 ≈ PPM）。
// 模擬裸鼴鼠／安氏隱鼠建立全域無漂移座標系的能力。
func DeriveSemanticCompassVector(module string, targets []string, intentAnchor string) (CompassVector, error) {
	normTargets := make([]string, 0, len(targets))
	seen := make(map[string]struct{}, len(targets))
	for _, t := range targets {
		s := strings.TrimSpace(t)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		normTargets = append(normTargets, s)
	}
	sort.Strings(normTargets)

	h := sha256.New()
	_, _ = h.Write([]byte("phycord_geomag_v3:"))
	_, _ = h.Write([]byte(strings.TrimSpace(module)))
	_, _ = h.Write([]byte{0})
	for _, t := range normTargets {
		_, _ = h.Write([]byte(t))
		_, _ = h.Write([]byte{0})
	}
	_, _ = h.Write([]byte(strings.TrimSpace(intentAnchor)))
	sum := h.Sum(nil) // 32 bytes == 16 * int16

	var raw CompassVector
	nonZero := false
	for i := 0; i < CompassDim; i++ {
		val := int64(int16(binary.BigEndian.Uint16(sum[i*2 : i*2+2])))
		if val != 0 {
			nonZero = true
		}
		raw[i] = val
	}
	if !nonZero {
		raw[0] = 1
	}
	return NormalizeVectorPPM(raw)
}

// OrthogonalUnitVector 為給定地磁參考軸構造一個確定性正交單位向量（dot(axis, ortho) ≈ 0, ||ortho||_2 ≈ PPM），
// 用於模擬盲鼴鼠遇障礙時的橫向繞道分量。
func OrthogonalUnitVector(axis CompassVector) (CompassVector, error) {
	normAxis, err := NormalizeVectorPPM(axis)
	if err != nil {
		return CompassVector{}, err
	}
	// 選取與 axis 夾角最大的標準基底向量做 Gram-Schmidt 正交化。
	minIdx := 0
	minAbs := absInt64(normAxis[0])
	for i := 1; i < CompassDim; i++ {
		a := absInt64(normAxis[i])
		if a < minAbs {
			minAbs = a
			minIdx = i
		}
	}
	var basis CompassVector
	basis[minIdx] = PPM

	// ortho = basis - (dot(basis, normAxis) / PPM) * normAxis / PPM
	// 因 basis 僅在 minIdx 為 PPM，dot(basis, normAxis) = PPM * normAxis[minIdx]
	projScale := normAxis[minIdx] // 單位 PPM
	var ortho CompassVector
	for i := 0; i < CompassDim; i++ {
		ortho[i] = basis[i] - roundHalfEvenMulSigned(projScale, normAxis[i], PPM)
	}
	return NormalizeVectorPPM(ortho)
}

// DeriveActionStepVector 依據目標磁軸與橫向繞道比例（orthogonalDetourPPM in [0, PPM]）合成步進位移向量。
// 若 reverse 為 true，則沿反方向位移（模擬回滾或逆向震盪）。
func DeriveActionStepVector(axis CompassVector, orthogonalDetourPPM int64, reverse bool) (CompassVector, error) {
	normAxis, err := NormalizeVectorPPM(axis)
	if err != nil {
		return CompassVector{}, err
	}
	detour := clampPPM(orthogonalDetourPPM)
	forward := PPM - detour

	var ortho CompassVector
	if detour > 0 {
		ortho, err = OrthogonalUnitVector(normAxis)
		if err != nil {
			return CompassVector{}, err
		}
	}

	sign := int64(1)
	if reverse {
		sign = -1
	}

	var step CompassVector
	for i := 0; i < CompassDim; i++ {
		fTerm := sign * roundHalfEvenMulSigned(normAxis[i], forward, PPM)
		oTerm := roundHalfEvenMulSigned(ortho[i], detour, PPM)
		step[i] = fTerm + oTerm
	}
	return NormalizeVectorPPM(step)
}

// VectorNormPPM 以純 128-bit 整數精確計算歐幾里得範數 ||v||_2。
func VectorNormPPM(v CompassVector) int64 {
	var sumHi, sumLo uint64
	for i := 0; i < CompassDim; i++ {
		absV := uint64(absInt64(v[i]))
		pHi, pLo := bits.Mul64(absV, absV)
		var carry uint64
		sumLo, carry = bits.Add64(sumLo, pLo, 0)
		sumHi, _ = bits.Add64(sumHi, pHi, carry)
	}
	return int64(isqrt128(sumHi, sumLo))
}

// NormalizeVectorPPM 將任意非零向量正規化至歐氏長度 PPM。
func NormalizeVectorPPM(v CompassVector) (CompassVector, error) {
	norm := VectorNormPPM(v)
	if norm == 0 {
		return CompassVector{}, ErrZeroMagneticAxis
	}
	var out CompassVector
	for i := 0; i < CompassDim; i++ {
		out[i] = roundHalfEvenMulSigned(v[i], PPM, norm)
	}
	return out, nil
}

// CosineAlignmentPPM 計算兩向量的精確定點餘弦相似度 cos(theta) ∈ [-PPM, PPM]。
func CosineAlignmentPPM(a, b CompassVector) (int64, error) {
	normA := VectorNormPPM(a)
	normB := VectorNormPPM(b)
	if normA == 0 || normB == 0 {
		return 0, ErrZeroMagneticAxis
	}

	// 使用 128-bit 正負累加，避免大位移向量內積溢位 int64。
	var posHi, posLo uint64
	var negHi, negLo uint64
	for i := 0; i < CompassDim; i++ {
		ai, bi := a[i], b[i]
		if ai == 0 || bi == 0 {
			continue
		}
		pHi, pLo := bits.Mul64(uint64(absInt64(ai)), uint64(absInt64(bi)))
		if (ai < 0) == (bi < 0) {
			var c uint64
			posLo, c = bits.Add64(posLo, pLo, 0)
			posHi, _ = bits.Add64(posHi, pHi, c)
		} else {
			var c uint64
			negLo, c = bits.Add64(negLo, pLo, 0)
			negHi, _ = bits.Add64(negHi, pHi, c)
		}
	}

	var neg bool
	var dotHi, dotLo uint64
	if posHi > negHi || (posHi == negHi && posLo >= negLo) {
		var borrow uint64
		dotLo, borrow = bits.Sub64(posLo, negLo, 0)
		dotHi, _ = bits.Sub64(posHi, negHi, borrow)
		neg = false
	} else {
		var borrow uint64
		dotLo, borrow = bits.Sub64(negLo, posLo, 0)
		dotHi, _ = bits.Sub64(negHi, posHi, borrow)
		neg = true
	}

	if dotHi == 0 && dotLo == 0 {
		return 0, nil
	}

	// 若 dotHi > 0，將 (dotHi:dotLo) 與 den=(normA*normB) 同步右移以保證乘上 PPM 不溢位 128-bit。
	denHi, denLo := bits.Mul64(uint64(normA), uint64(normB))
	for dotHi >= (uint64(1) << 40) {
		dotLo = (dotLo >> 1) | (dotHi << 63)
		dotHi >>= 1
		denLo = (denLo >> 1) | (denHi << 63)
		denHi >>= 1
	}
	if denHi == 0 && denLo == 0 {
		if neg {
			return -PPM, nil
		}
		return PPM, nil
	}

	// num = (dotHi:dotLo) * PPM
	p0Hi, p0Lo := bits.Mul64(dotLo, uint64(PPM))
	p1Hi, p1Lo := bits.Mul64(dotHi, uint64(PPM))
	numLo := p0Lo
	numHi, overflow := bits.Add64(p0Hi, p1Lo, 0)
	if overflow > 0 || p1Hi > 0 {
		if neg {
			return -PPM, nil
		}
		return PPM, nil
	}

	q := int64(divRoundHalfEven128By128(numHi, numLo, denHi, denLo))
	if q > PPM {
		q = PPM
	}
	if neg {
		return -q, nil
	}
	return q, nil
}

func absInt64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

func clampPPM(v int64) int64 {
	if v < 0 {
		return 0
	}
	if v > PPM {
		return PPM
	}
	return v
}

func clampSignedPPM(v int64) int64 {
	if v < -PPM {
		return -PPM
	}
	if v > PPM {
		return PPM
	}
	return v
}

func roundHalfEvenMulSigned(a, b, den int64) int64 {
	if a == 0 || b == 0 || den <= 0 {
		return 0
	}
	neg := (a < 0) != (b < 0)
	hi, lo := bits.Mul64(uint64(absInt64(a)), uint64(absInt64(b)))
	uDen := uint64(den)
	var q uint64
	if hi < uDen {
		var r uint64
		q, r = bits.Div64(hi, lo, uDen)
		remCmp := uDen - r
		if r > remCmp || (r == remCmp && (q&1) == 1) {
			q++
		}
	} else {
		q = divRoundHalfEven128By128(hi, lo, 0, uDen)
	}
	if neg {
		return -int64(q)
	}
	return int64(q)
}

// isqrt128 計算 floor(sqrt(hi<<64 | lo))，純位元運算無溢位與浮點誤差。
func isqrt128(hi, lo uint64) uint64 {
	if hi == 0 && lo == 0 {
		return 0
	}
	var remHi, remLo uint64
	var root uint64
	for i := 63; i >= 0; i-- {
		top2 := hi >> 62
		hi = (hi << 2) | (lo >> 62)
		lo <<= 2
		remHi = (remHi << 2) | (remLo >> 62)
		remLo = (remLo << 2) | top2

		candLo := (root << 2) | 1
		candHi := root >> 62

		root <<= 1
		if remHi > candHi || (remHi == candHi && remLo >= candLo) {
			var borrow uint64
			remLo, borrow = bits.Sub64(remLo, candLo, 0)
			remHi, _ = bits.Sub64(remHi, candHi, borrow)
			root |= 1
		}
	}
	return root
}

// divRoundHalfEven128By128 計算 roundHalfEven((numHi:numLo) / (denHi:denLo))。
func divRoundHalfEven128By128(numHi, numLo, denHi, denLo uint64) uint64 {
	if denHi == 0 && denLo == 0 {
		return 0
	}
	if denHi == 0 && numHi < denLo {
		q, r := bits.Div64(numHi, numLo, denLo)
		half := denLo - r
		if r > half || (r == half && (q&1) == 1) {
			q++
		}
		return q
	}
	// 針對一般 128-bit / 128-bit 或商數可能超過 64-bit 範圍之安全長除法。
	var q, remHi, remLo uint64
	for i := 127; i >= 0; i-- {
		var bit uint64
		if i >= 64 {
			bit = (numHi >> uint(i-64)) & 1
		} else {
			bit = (numLo >> uint(i)) & 1
		}
		remHi = (remHi << 1) | (remLo >> 63)
		remLo = (remLo << 1) | bit
		q <<= 1
		if remHi > denHi || (remHi == denHi && remLo >= denLo) {
			var borrow uint64
			remLo, borrow = bits.Sub64(remLo, denLo, 0)
			remHi, _ = bits.Sub64(remHi, denHi, borrow)
			q |= 1
		}
	}

	twoR2 := remHi >> 63
	twoRHi := (remHi << 1) | (remLo >> 63)
	twoRLo := remLo << 1
	gt := twoR2 > 0 || twoRHi > denHi || (twoRHi == denHi && twoRLo > denLo)
	eq := twoR2 == 0 && twoRHi == denHi && twoRLo == denLo
	if gt || (eq && (q&1) == 1) {
		q++
	}
	return q
}
