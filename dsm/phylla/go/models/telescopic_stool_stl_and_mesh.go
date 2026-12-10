package models

import (
	"math"
	"sort"
	"strings"
)

// EffectiveHorizontalRingsHeight returns the active vertical height of the horizontal strengthening /
// seat-support bands on the bottom and top rings. For TelescopicStool, when RelativeHorizontalRingsHeight
// is 0 (auto), it defaults to the ring's vertical thickness (clamped safely below collapsed step dy(0)).
func EffectiveHorizontalRingsHeight(plant *PlantAbstract) float64 {
	if plant == nil || !plant.PlantType.UsesTubeVaseAbstract() || plant.TubeVaseAbstract == nil {
		return 0.0
	}
	vase := plant.TubeVaseAbstract
	sideLen := plant.RhombusSideLength
	if vase.RelativeHorizontalRingsHeight > 0 {
		return vase.RelativeHorizontalRingsHeight * sideLen
	}
	if plant.PlantType == TelescopicStool {
		h := vase.RelativeVerticalThickness * sideLen
		if h <= 0 {
			h = 0.16 * sideLen
		}
		_, dy0, _ := ComputePartiallyGrowthCurveDYForRatio(plant, 0.0)
		if dy0 > 0 && h > 0.92*dy0 {
			h = 0.92 * dy0
		}
		return h
	}
	return 0.0
}

// TelescopicRingFacetKind classifies emitted triangles for 3D Three.js material/mesh grouping.
type TelescopicRingFacetKind int

const (
	TelescopicFacetOuter TelescopicRingFacetKind = iota
	TelescopicFacetInner
	TelescopicFacetTop
	TelescopicFacetBottom
	TelescopicFacetSocket
)

// TelescopicRingTriSink receives each outward-oriented triangle (v1, v2, v3) of a TelescopicStool ring.
type TelescopicRingTriSink func(kind TelescopicRingFacetKind, v1, v2, v3 [3]float64)

type ringSocketSpec struct {
	thetaCenter float64
	yCenter     float64
	isUpperJ1   bool // false = J0 (rod swings upward +Y), true = J1 (rod swings downward -Y)
	dThetaAtt   float64
	thetaL      float64
	thetaR      float64
	startIdx    int
	endIdx      int
}

func normalizeAnglePositive(theta, origin float64) float64 {
	d := math.Mod(theta-origin, 2.0*math.Pi)
	if d < 0 {
		d += 2.0 * math.Pi
	}
	return origin + d
}

// EmitTelescopicStoolRingFacets emits a strict 2-manifold watertight triangulation of a single
// TelescopicStool ring at angular shift thetaOffset and vertical shift dy, including:
//   - hasBottomHoriz: horizontal floor-contact strengthening band [minY, minY + hHoriz]
//   - hasTopHoriz:    horizontal seat-support band [maxY - hHoriz, maxY]
//   - hasJ0Sockets:   exterior slotted spherical C-cup sockets for lower strut balls J0
//   - hasJ1Sockets:   exterior slotted spherical C-cup sockets for upper strut balls J1
func EmitTelescopicStoolRingFacets(
	plant *PlantAbstract,
	thetaOffset, dy float64,
	hasBottomHoriz, hasTopHoriz bool,
	hasJ0Sockets, hasJ1Sockets bool,
	degreeStep float64,
	emit TelescopicRingTriSink,
) bool {
	if plant == nil || plant.TubeVaseAbstract == nil || emit == nil {
		return false
	}
	kin := ComputeTelescopicStoolStrutKinematics(plant)
	if kin == nil || !kin.Valid || kin.GlobalR <= 0 || kin.CircLen <= 0 {
		return false
	}

	rIn := kin.GlobalR
	rOut := kin.OuterR
	if rOut <= rIn {
		rOut = rIn + 2.0
	}
	radialReps := max(kin.RadialReps, 1)
	if degreeStep <= 0 {
		degreeStep = 1.0
	}

	evalLocalBotTop := func(theta float64) (yBot, yTop float64) {
		x := (theta - thetaOffset) * rIn
		yb, yt, _, ok := EvalRingBottomTopCenterY(plant, x)
		if !ok {
			return dy, dy + kin.VertThickness
		}
		return yb + dy, yt + dy
	}

	pedHalfWidth := 0.5 * kin.EyeletRootTangentialWidth
	if pedHalfWidth < 1.2 {
		pedHalfWidth = 1.2
	}
	baseDThetaAtt := math.Asin(math.Min(0.80, pedHalfWidth/rOut))
	if baseDThetaAtt < 0.008 {
		baseDThetaAtt = 0.008
	}

	// Collect active exterior 45°-teardrop pad-eye eyelets in [0, 2*pi).
	var rawSockets []ringSocketSpec
	addSocketSet := func(localX, localY float64, isUpperJ1 bool) {
		for rep := range radialReps {
			baseTheta := float64(rep) * 2.0 * math.Pi / float64(radialReps)
			th := localX/rIn + thetaOffset + baseTheta
			thMod := math.Mod(th, 2.0*math.Pi)
			if thMod < 0 {
				thMod += 2.0 * math.Pi
			}
			rawSockets = append(rawSockets, ringSocketSpec{
				thetaCenter: thMod,
				yCenter:     localY + dy,
				isUpperJ1:   isUpperJ1,
				dThetaAtt:   baseDThetaAtt,
			})
		}
	}
	if hasJ0Sockets {
		addSocketSet(kin.BottomLocalX, kin.BottomLocalY, false)
	}
	if hasJ1Sockets {
		addSocketSet(kin.TopLocalX, kin.TopLocalY, true)
	}

	// Sort and filter sockets that are too close in angle (e.g. if user manually set u0 == u1).
	sort.Slice(rawSockets, func(i, j int) bool {
		return rawSockets[i].thetaCenter < rawSockets[j].thetaCenter
	})
	var sockets []ringSocketSpec
	for _, cand := range rawSockets {
		tooClose := false
		for _, kept := range sockets {
			dth := math.Abs(cand.thetaCenter - kept.thetaCenter)
			if dth > math.Pi {
				dth = 2.0*math.Pi - dth
			}
			minEyeSep := math.Max(2.05*kin.EyeletRootTangentialWidth, 1.45*kin.EyeletOuterRadius)
			if dth*rOut < minEyeSep {
				tooClose = true
				break
			}
		}
		if !tooClose {
			sockets = append(sockets, cand)
		}
	}

	// Choose periodic seam origin at the midpoint of the widest angular gap between sockets
	// so no socket patch ever crosses the periodic seam.
	thetaOrigin := 0.0
	if len(sockets) > 0 {
		sort.Slice(sockets, func(i, j int) bool {
			return sockets[i].thetaCenter < sockets[j].thetaCenter
		})
		bestGap := -1.0
		for i := range sockets {
			a := sockets[i].thetaCenter
			b := sockets[(i+1)%len(sockets)].thetaCenter
			if i == len(sockets)-1 {
				b += 2.0 * math.Pi
			}
			if b-a > bestGap {
				bestGap = b - a
				thetaOrigin = math.Mod(0.5*(a+b), 2.0*math.Pi)
			}
		}
	}

	const socketUAttach = 4
	const socketUTotal = 12
	const socketVHalf = 4
	const patchGridSubdivs = 2 * socketUAttach // 8 segments along top & bottom of pedestal patch

	for i := range sockets {
		sockets[i].thetaCenter = normalizeAnglePositive(sockets[i].thetaCenter, thetaOrigin)
		halfWin := sockets[i].dThetaAtt * 1.45
		sockets[i].thetaL = sockets[i].thetaCenter - halfWin
		sockets[i].thetaR = sockets[i].thetaCenter + halfWin
	}
	sort.Slice(sockets, func(i, j int) bool {
		return sockets[i].thetaCenter < sockets[j].thetaCenter
	})
	for i := 0; i+1 < len(sockets); i++ {
		if sockets[i].thetaR >= sockets[i+1].thetaL-1e-4 {
			mid := 0.5 * (sockets[i].thetaR + sockets[i+1].thetaL)
			sockets[i].thetaR = mid - 2e-4
			sockets[i+1].thetaL = mid + 2e-4
		}
	}

	// Build angular grid outside socket patches plus exact socket patch subdivisions.
	// Keep at least 0.35 * baseStepRad clearance outside [thetaL, thetaR] so no tiny sliver slice
	// (< 0.01 mm) forms adjacent to a socket boundary.
	nbBaseSteps := max(int(math.Round(360.0/degreeStep)), 72)
	baseStepRad := 2.0 * math.Pi / float64(nbBaseSteps)
	winPad := 0.35 * baseStepRad
	var baseThetas []float64
	baseThetas = append(baseThetas, thetaOrigin, thetaOrigin+2.0*math.Pi)
	for i := 1; i < nbBaseSteps; i++ {
		th := thetaOrigin + float64(i)*baseStepRad
		inWin := false
		for _, s := range sockets {
			if th > s.thetaL-winPad && th < s.thetaR+winPad {
				inWin = true
				break
			}
		}
		if !inWin {
			baseThetas = append(baseThetas, th)
		}
	}
	for _, s := range sockets {
		for m := 0; m <= patchGridSubdivs; m++ {
			th := s.thetaL + float64(m)*(s.thetaR-s.thetaL)/float64(patchGridSubdivs)
			baseThetas = append(baseThetas, th)
		}
	}
	sort.Float64s(baseThetas)
	thetas := dedupSortedAngles(baseThetas, 5e-4)

	minYBot := math.MaxFloat64
	maxYTop := -math.MaxFloat64
	for i := 0; i < len(thetas)-1; i++ {
		yb, yt := evalLocalBotTop(thetas[i])
		if yb < minYBot {
			minYBot = yb
		}
		if yt > maxYTop {
			maxYTop = yt
		}
	}

	fillHorizVoid := plant.TubeVaseAbstract.IsTopBottomRingsVoidFilled
	if maxYTop <= minYBot+1e-4 {
		hasBottomHoriz = false
		hasTopHoriz = false
	}

	hHoriz := EffectiveHorizontalRingsHeight(plant)
	if !fillHorizVoid {
		if hHoriz <= 1e-4 {
			hasBottomHoriz = false
			hasTopHoriz = false
		}
		if hasBottomHoriz && hasTopHoriz && minYBot+hHoriz >= maxYTop-hHoriz {
			hasTopHoriz = false
		}
	}

	yHB := minYBot + hHoriz
	yHT := maxYTop - hHoriz

	inAnySocketInterior := func(th float64) (bool, ringSocketSpec) {
		for _, s := range sockets {
			if th >= s.thetaL-1e-6 && th <= s.thetaR+1e-6 {
				return true, s
			}
		}
		return false, ringSocketSpec{}
	}

	effYHB := func(th float64) float64 {
		if inS, s := inAnySocketInterior(th); inS {
			ybC, _ := evalLocalBotTop(s.thetaCenter)
			if ybC <= yHB+0.35 {
				ybL, _ := evalLocalBotTop(s.thetaL)
				ybR, _ := evalLocalBotTop(s.thetaR)
				ybHere, _ := evalLocalBotTop(th)
				return math.Max(yHB, math.Max(ybHere, math.Max(ybL, ybR))+1e-3)
			}
		}
		return yHB
	}
	effYHT := func(th float64) float64 {
		if inS, s := inAnySocketInterior(th); inS {
			_, ytC := evalLocalBotTop(s.thetaCenter)
			if ytC >= yHT-0.35 {
				_, ytL := evalLocalBotTop(s.thetaL)
				_, ytR := evalLocalBotTop(s.thetaR)
				_, ytHere := evalLocalBotTop(th)
				return math.Min(yHT, math.Min(ytHere, math.Min(ytL, ytR))-1e-3)
			}
		}
		return yHT
	}

	// Insert exact root crossings where yBot(theta) == effYHB(theta) or yTop(theta) == effYHT(theta)
	// outside socket windows when voids are open (!fillHorizVoid) so every slice is purely merged or purely split.
	const splitEps = 0.05
	if !fillHorizVoid && (hasBottomHoriz || hasTopHoriz) {
		var extraRoots []float64
		for i := 0; i < len(thetas)-1; i++ {
			t0, t1 := thetas[i], thetas[i+1]
			mid := 0.5 * (t0 + t1)
			if inS, _ := inAnySocketInterior(mid); inS {
				continue
			}
			yb0, yt0 := evalLocalBotTop(t0)
			yb1, yt1 := evalLocalBotTop(t1)
			if hasBottomHoriz {
				g0 := yb0 - (effYHB(t0) + splitEps)
				g1 := yb1 - (effYHB(t1) + splitEps)
				if (g0 < -1e-6 && g1 > 1e-6) || (g0 > 1e-6 && g1 < -1e-6) {
					lo, hi := t0, t1
					gLo := g0
					for range 22 {
						m := 0.5 * (lo + hi)
						ybm, _ := evalLocalBotTop(m)
						gm := ybm - (effYHB(m) + splitEps)
						if (gLo <= 0 && gm >= 0) || (gLo >= 0 && gm <= 0) {
							hi = m
						} else {
							lo = m
							gLo = gm
						}
					}
					extraRoots = append(extraRoots, 0.5*(lo+hi))
				}
			}
			if hasTopHoriz {
				g0 := (effYHT(t0) - splitEps) - yt0
				g1 := (effYHT(t1) - splitEps) - yt1
				if (g0 < -1e-6 && g1 > 1e-6) || (g0 > 1e-6 && g1 < -1e-6) {
					lo, hi := t0, t1
					gLo := g0
					for range 22 {
						m := 0.5 * (lo + hi)
						_, ytm := evalLocalBotTop(m)
						gm := (effYHT(m) - splitEps) - ytm
						if (gLo <= 0 && gm >= 0) || (gLo >= 0 && gm <= 0) {
							hi = m
						} else {
							lo = m
							gLo = gm
						}
					}
					extraRoots = append(extraRoots, 0.5*(lo+hi))
				}
			}
		}
		if len(extraRoots) > 0 {
			// Replace any non-socket grid point that sits within 1e-3 rad of an exact bifurcation root
			// so we keep the exact root without creating sub-0.05 mm sliver columns.
			isSocketBoundary := func(th float64) bool {
				for _, s := range sockets {
					if th >= s.thetaL-1e-5 && th <= s.thetaR+1e-5 {
						return true
					}
				}
				return math.Abs(th-thetaOrigin) < 1e-5 || math.Abs(th-(thetaOrigin+2.0*math.Pi)) < 1e-5
			}
			var filtered []float64
			for _, th := range thetas {
				if isSocketBoundary(th) {
					filtered = append(filtered, th)
					continue
				}
				nearRoot := false
				for _, rt := range extraRoots {
					if math.Abs(th-rt) < 1e-3 {
						nearRoot = true
						break
					}
				}
				if !nearRoot {
					filtered = append(filtered, th)
				}
			}
			filtered = append(filtered, extraRoots...)
			sort.Float64s(filtered)
			thetas = dedupSortedAngles(filtered, 5e-4)
		}
	}

	N := len(thetas) - 1
	if N < 6 {
		return false
	}

	socketStartMap := make(map[int]ringSocketSpec)
	inSocketSlice := make([]bool, N)
	for si := range sockets {
		sIdx := nearestAngleIdx(thetas[:N], sockets[si].thetaL)
		eIdx := nearestAngleIdx(thetas, sockets[si].thetaR)
		if eIdx-sIdx == patchGridSubdivs && eIdx <= N {
			sockets[si].startIdx = sIdx
			sockets[si].endIdx = eIdx
			socketStartMap[sIdx] = sockets[si]
			for k := sIdx; k < eIdx; k++ {
				inSocketSlice[k] = true
			}
		}
	}

	cosArr := make([]float64, N+1)
	sinArr := make([]float64, N+1)
	yBotArr := make([]float64, N+1)
	yTopArr := make([]float64, N+1)
	yHBArr := make([]float64, N+1)
	yHTArr := make([]float64, N+1)
	for i := 0; i < N; i++ {
		cosArr[i] = math.Cos(thetas[i])
		sinArr[i] = math.Sin(thetas[i])
		yb, yt := evalLocalBotTop(thetas[i])
		yBotArr[i] = yb
		yTopArr[i] = yt
		yHBArr[i] = effYHB(thetas[i]) + splitEps
		yHTArr[i] = effYHT(thetas[i]) - splitEps
	}
	cosArr[N] = cosArr[0]
	sinArr[N] = sinArr[0]
	yBotArr[N] = yBotArr[0]
	yTopArr[N] = yTopArr[0]
	yHBArr[N] = yHBArr[0]
	yHTArr[N] = yHTArr[0]

	ptAt := func(r float64, idx int, y float64) [3]float64 {
		return [3]float64{r * cosArr[idx], y, r * sinArr[idx]}
	}

	botSplitSlice := make([]bool, N)
	topSplitSlice := make([]bool, N)
	isBotBifurc := make([]bool, N+1)
	isTopBifurc := make([]bool, N+1)
	if !fillHorizVoid {
		for _, sock := range sockets {
			if sock.endIdx <= sock.startIdx {
				continue
			}
			if hasBottomHoriz {
				allAbove := true
				for k := sock.startIdx; k <= sock.endIdx; k++ {
					if yBotArr[k] <= yHBArr[k]+1e-4 {
						allAbove = false
						break
					}
				}
				if allAbove {
					for k := sock.startIdx; k < sock.endIdx; k++ {
						botSplitSlice[k] = true
					}
				} else {
					for k := sock.startIdx; k <= sock.endIdx; k++ {
						if yHBArr[k] < yBotArr[k] {
							yHBArr[k] = yBotArr[k]
						}
					}
				}
			}
			if hasTopHoriz {
				allBelow := true
				for k := sock.startIdx; k <= sock.endIdx; k++ {
					if yTopArr[k] >= yHTArr[k]-1e-4 {
						allBelow = false
						break
					}
				}
				if allBelow {
					for k := sock.startIdx; k < sock.endIdx; k++ {
						topSplitSlice[k] = true
					}
				} else {
					for k := sock.startIdx; k <= sock.endIdx; k++ {
						if yHTArr[k] > yTopArr[k] {
							yHTArr[k] = yTopArr[k]
						}
					}
				}
			}
		}
		yHBArr[N] = yHBArr[0]
		yHTArr[N] = yHTArr[0]

		for i := range N {
			if inSocketSlice[i] {
				continue
			}
			gB0 := yBotArr[i] - yHBArr[i]
			gB1 := yBotArr[i+1] - yHBArr[i+1]
			if hasBottomHoriz && gB0 >= -1e-5 && gB1 >= -1e-5 && (gB0 > 1e-5 || gB1 > 1e-5) {
				botSplitSlice[i] = true
			}
			gT0 := yHTArr[i] - yTopArr[i]
			gT1 := yHTArr[i+1] - yTopArr[i+1]
			if hasTopHoriz && gT0 >= -1e-5 && gT1 >= -1e-5 && (gT0 > 1e-5 || gT1 > 1e-5) {
				topSplitSlice[i] = true
			}
		}

		for i := range N {
			prev := (i - 1 + N) % N
			if botSplitSlice[prev] != botSplitSlice[i] {
				isBotBifurc[i] = true
				ySnap := 0.5 * (yBotArr[i] + yHBArr[i])
				yBotArr[i] = ySnap
				yHBArr[i] = ySnap
			}
			if topSplitSlice[prev] != topSplitSlice[i] {
				isTopBifurc[i] = true
				ySnap := 0.5 * (yTopArr[i] + yHTArr[i])
				yTopArr[i] = ySnap
				yHTArr[i] = ySnap
			}
		}
		isBotBifurc[N] = isBotBifurc[0]
		isTopBifurc[N] = isTopBifurc[0]
		yBotArr[N] = yBotArr[0]
		yTopArr[N] = yTopArr[0]
		yHBArr[N] = yHBArr[0]
		yHTArr[N] = yHTArr[0]
	}

	useManualHorizHeight := plant.TubeVaseAbstract.RelativeHorizontalRingsHeight > 0

	mainBotY := func(idx int, splitB, splitT bool) float64 {
		if fillHorizVoid {
			if hasBottomHoriz {
				return minYBot
			}
			if hasTopHoriz && useManualHorizHeight {
				return math.Min(yBotArr[idx], yHT)
			}
			return yBotArr[idx]
		}
		if hasBottomHoriz && !splitB {
			return minYBot
		}
		if hasTopHoriz && !splitT {
			return math.Min(yBotArr[idx], yHTArr[idx])
		}
		return yBotArr[idx]
	}
	mainTopY := func(idx int, splitB, splitT bool) float64 {
		if fillHorizVoid {
			if hasTopHoriz {
				return maxYTop
			}
			if hasBottomHoriz && useManualHorizHeight {
				return math.Max(yTopArr[idx], yHB)
			}
			return yTopArr[idx]
		}
		if hasTopHoriz && !splitT {
			return maxYTop
		}
		if hasBottomHoriz && !splitB {
			return math.Max(yTopArr[idx], yHBArr[idx])
		}
		return yTopArr[idx]
	}

	emitNonDegen := func(kind TelescopicRingFacetKind, a, b, c [3]float64) {
		if sameVec3(a, b) || sameVec3(b, c) || sameVec3(c, a) {
			return
		}
		emit(kind, a, b, c)
	}

	emitWallTriPair := func(inA, inB, inC, outA, outB, outC [3]float64) {
		emitNonDegen(TelescopicFacetInner, inA, inB, inC)
		emitNonDegen(TelescopicFacetOuter, outA, outC, outB)
	}

	emitBottomCapSlice := func(idx0, idx1 int, y0, y1 float64) {
		in0, out0 := ptAt(rIn, idx0, y0), ptAt(rOut, idx0, y0)
		in1, out1 := ptAt(rIn, idx1, y1), ptAt(rOut, idx1, y1)
		emitNonDegen(TelescopicFacetBottom, in0, out0, in1)
		emitNonDegen(TelescopicFacetBottom, out0, out1, in1)
	}

	emitTopCapSlice := func(idx0, idx1 int, y0, y1 float64) {
		in0, out0 := ptAt(rIn, idx0, y0), ptAt(rOut, idx0, y0)
		in1, out1 := ptAt(rIn, idx1, y1), ptAt(rOut, idx1, y1)
		emitNonDegen(TelescopicFacetTop, in0, in1, out0)
		emitNonDegen(TelescopicFacetTop, out0, in1, out1)
	}

	emitSimpleBandSlice := func(idx0, idx1 int, yb0, yt0, yb1, yt1 float64) {
		inB0, outB0 := ptAt(rIn, idx0, yb0), ptAt(rOut, idx0, yb0)
		inT0, outT0 := ptAt(rIn, idx0, yt0), ptAt(rOut, idx0, yt0)
		inB1, outB1 := ptAt(rIn, idx1, yb1), ptAt(rOut, idx1, yb1)
		inT1, outT1 := ptAt(rIn, idx1, yt1), ptAt(rOut, idx1, yt1)
		emitWallTriPair(inB0, inB1, inT0, outB0, outB1, outT0)
		emitWallTriPair(inT0, inB1, inT1, outT0, outB1, outT1)
		emitBottomCapSlice(idx0, idx1, yb0, yb1)
		emitTopCapSlice(idx0, idx1, yt0, yt1)
	}

	for i := range N {
		if botSplitSlice[i] {
			emitSimpleBandSlice(i, i+1, minYBot, yHBArr[i], minYBot, yHBArr[i+1])
		}
		if topSplitSlice[i] {
			emitSimpleBandSlice(i, i+1, yHTArr[i], maxYTop, yHTArr[i+1], maxYTop)
		}
	}

	// Emit Main Band around 0 .. N-1, stitching solid inner wall + exterior slotted C-cup sockets at socketStartMap[i].
	i := 0
	for i < N {
		if sock, isSockStart := socketStartMap[i]; isSockStart {
			splitB := botSplitSlice[i]
			splitT := topSplitSlice[i]
			M := sock.endIdx - sock.startIdx // M == 8 == 2 * socketUAttach

			inB := make([][3]float64, M+1)
			outB := make([][3]float64, M+1)
			inT := make([][3]float64, M+1)
			outT := make([][3]float64, M+1)
			minPatchBotY := math.MaxFloat64
			maxPatchTopY := -math.MaxFloat64
			for m := 0; m <= M; m++ {
				idx := sock.startIdx + m
				yb := mainBotY(idx, splitB, splitT)
				yt := mainTopY(idx, splitB, splitT)
				if yb > minPatchBotY || m == 0 {
					// Keep conservative interior margin inside the whole patch [thetaL, thetaR]:
					// highest bottom curve point and lowest top curve point across the patch.
					if m == 0 || yb > minPatchBotY {
						minPatchBotY = yb
					}
				}
				if m == 0 || yt < maxPatchTopY {
					maxPatchTopY = yt
				}
				inB[m] = ptAt(rIn, idx, yb)
				outB[m] = ptAt(rOut, idx, yb)
				inT[m] = ptAt(rIn, idx, yt)
				outT[m] = ptAt(rOut, idx, yt)
				if m > 0 {
					idxPrev := sock.startIdx + m - 1
					ybPrev := mainBotY(idxPrev, splitB, splitT)
					ytPrev := mainTopY(idxPrev, splitB, splitT)
					emitBottomCapSlice(idxPrev, idx, ybPrev, yb)
					emitTopCapSlice(idxPrev, idx, ytPrev, yt)

					// Solid smooth inner cylinder wall, preserving any open-void bifurcation vertex on patch boundaries:
					colYsAt := func(cIdx int, cBot, cTop float64) []float64 {
						ys := []float64{cBot}
						if !splitB && isBotBifurc[cIdx] && yHBArr[cIdx] > cBot+1e-5 && yHBArr[cIdx] < cTop-1e-5 {
							ys = append(ys, yHBArr[cIdx])
						}
						if !splitT && isTopBifurc[cIdx] && yHTArr[cIdx] > ys[len(ys)-1]+1e-5 && yHTArr[cIdx] < cTop-1e-5 {
							ys = append(ys, yHTArr[cIdx])
						}
						ys = append(ys, cTop)
						return ys
					}
					lYs := colYsAt(idxPrev, ybPrev, ytPrev)
					rYs := colYsAt(idx, yb, yt)
					li, ri := 0, 0
					for (li < len(lYs)-1) || (ri < len(rYs)-1) {
						inL := ptAt(rIn, idxPrev, lYs[li])
						inR := ptAt(rIn, idx, rYs[ri])
						advL := false
						if li == len(lYs)-1 {
							advL = false
						} else if ri == len(rYs)-1 {
							advL = true
						} else {
							uL := (lYs[li+1] - ybPrev) / math.Max(1e-6, ytPrev-ybPrev)
							uR := (rYs[ri+1] - yb) / math.Max(1e-6, yt-yb)
							advL = uL <= uR
						}
						if advL {
							emitNonDegen(TelescopicFacetInner, inL, inR, ptAt(rIn, idxPrev, lYs[li+1]))
							li++
						} else {
							emitNonDegen(TelescopicFacetInner, inL, inR, ptAt(rIn, idx, rYs[ri+1]))
							ri++
						}
					}
				}
			}

			// Build the Closed 45°-Teardrop Exterior Pad-Eye Lug (Pontet):
			//   - Root footprint grid rootGrid[0..M][0..2*V] on r = rOut stitches 1-to-1 onto oOut.
			//   - Star-shaped 24-ray annulus in (r, y) around hole center (rC, yC) with C1-tangent 45° roof
			//     and lower printing corbel so every ring + closed eyelets prints flat with zero supports.
			const V = socketVHalf // 4 -> 2*V = 8 vertical root segments

			marginY := math.Min(0.35, 0.08*(maxPatchTopY-minPatchBotY))
			safeBotLimit := minPatchBotY + marginY
			safeTopLimit := maxPatchTopY - marginY
			if safeTopLimit <= safeBotLimit+0.4 {
				midY := 0.5 * (minPatchBotY + maxPatchTopY)
				safeBotLimit = midY - 0.2
				safeTopLimit = midY + 0.2
			}

			rC := kin.JointR
			if rC < rOut+1.6 {
				rC = rOut + 1.6
			}
			radialStandoff := rC - rOut

			halfRootTarget := math.Min(0.5*(safeTopLimit-safeBotLimit), kin.EyeletOuterRadius+0.45*radialStandoff)
			if halfRootTarget < 0.35 {
				halfRootTarget = 0.35
			}
			yFootBot := math.Max(safeBotLimit, sock.yCenter-halfRootTarget)
			yFootTop := math.Min(safeTopLimit, sock.yCenter+halfRootTarget)
			if yFootTop <= yFootBot+0.40 {
				yFootBot = safeBotLimit
				yFootTop = safeTopLimit
			}

			rootGrid := make([][2*V + 1][3]float64, M+1)
			for m := 0; m <= M; m++ {
				su := 2.0*float64(m)/float64(M) - 1.0 // -1 (Left) .. +1 (Right)
				thFoot := sock.thetaCenter + su*sock.dThetaAtt
				cf, sf := math.Cos(thFoot), math.Sin(thFoot)
				for iv := 0; iv <= 2*V; iv++ {
					fv := float64(iv) / float64(2*V)
					yf := yFootBot + fv*(yFootTop-yFootBot)
					rootGrid[m][iv] = [3]float64{rOut * cf, yf, rOut * sf}
				}
			}

			// Extract 32-point CCW footprint loop oOut on r = rOut:
			//   0..7:   Right edge going UP    (m = M, iv = 0..7)
			//   8..15:  Top edge going LEFT    (m = M..1, iv = 8)
			//   16..23: Left edge going DOWN   (m = 0, iv = 8..1)
			//   24..31: Bottom edge going RIGHT(m = 0..7, iv = 0)
			const sideHalfSegs = V // 4 -> 2*sideHalfSegs = 8
			totalFootPts := 2*M + 4*sideHalfSegs
			oOut := make([][3]float64, 0, totalFootPts)
			for iv := 0; iv < 2*V; iv++ {
				oOut = append(oOut, rootGrid[M][iv])
			}
			for k := 0; k < M; k++ {
				oOut = append(oOut, rootGrid[M-k][2*V])
			}
			for s := 0; s < 2*V; s++ {
				oOut = append(oOut, rootGrid[0][2*V-s])
			}
			for m := 0; m < M; m++ {
				oOut = append(oOut, rootGrid[m][0])
			}

			idxRightStart := 0
			idxTopRight := 2 * sideHalfSegs
			idxTopLeft := idxTopRight + M
			idxBotLeft := idxTopLeft + 2*sideHalfSegs
			cIdx := func(p int) int {
				return ((p % totalFootPts) + totalFootPts) % totalFootPts
			}
			emitOuterPatchTri := func(a, b, c [3]float64) {
				// Input (a, b, c) is CCW in (theta, y), so (a, c, b) has outward +r normal!
				emitNonDegen(TelescopicFacetOuter, a, c, b)
			}

			// Stitch ring outer cylinder patch [thetaL, thetaR] x [b0, b1] to footprint oOut:
			for m := range M {
				c0 := cIdx(idxTopLeft - m)
				c1 := cIdx(idxTopLeft - (m + 1))
				emitOuterPatchTri(oOut[c0], oOut[c1], outT[m])
				emitOuterPatchTri(outT[m], oOut[c1], outT[m+1])
			}
			for m := range M {
				c0 := cIdx(idxBotLeft + m)
				c1 := cIdx(idxBotLeft + m + 1)
				emitOuterPatchTri(outB[m], outB[m+1], oOut[c0])
				emitOuterPatchTri(oOut[c0], outB[m+1], oOut[c1])
			}
			outerBoundaryCol := func(cIdx int, pBot, pTop [3]float64) [][3]float64 {
				col := [][3]float64{pBot}
				cBot, cTop := pBot[1], pTop[1]
				if !splitB && isBotBifurc[cIdx] && yHBArr[cIdx] > cBot+1e-5 && yHBArr[cIdx] < cTop-1e-5 {
					col = append(col, ptAt(rOut, cIdx, yHBArr[cIdx]))
				}
				if !splitT && isTopBifurc[cIdx] && yHTArr[cIdx] > col[len(col)-1][1]+1e-5 && yHTArr[cIdx] < cTop-1e-5 {
					col = append(col, ptAt(rOut, cIdx, yHTArr[cIdx]))
				}
				col = append(col, pTop)
				return col
			}

			idxRightMid := idxRightStart + sideHalfSegs
			rightCol := outerBoundaryCol(sock.endIdx, outB[M], outT[M])
			for k := 0; k < len(rightCol)-1; k++ {
				emitOuterPatchTri(rightCol[k], rightCol[k+1], oOut[idxRightMid])
			}
			for s := range sideHalfSegs {
				c0 := cIdx(idxRightStart + s)
				c1 := cIdx(idxRightStart + s + 1)
				emitOuterPatchTri(outB[M], oOut[c1], oOut[c0])
			}
			for s := sideHalfSegs; s < 2*sideHalfSegs; s++ {
				c0 := cIdx(idxRightStart + s)
				c1 := cIdx(idxRightStart + s + 1)
				emitOuterPatchTri(outT[M], oOut[c1], oOut[c0])
			}
			idxLeftMid := idxTopLeft + sideHalfSegs
			leftCol := outerBoundaryCol(sock.startIdx, outB[0], outT[0])
			for k := len(leftCol) - 1; k > 0; k-- {
				emitOuterPatchTri(leftCol[k], leftCol[k-1], oOut[idxLeftMid])
			}
			for s := range sideHalfSegs {
				c0 := cIdx(idxTopLeft + s)
				c1 := cIdx(idxTopLeft + s + 1)
				emitOuterPatchTri(outT[0], oOut[c1], oOut[c0])
			}
			for s := sideHalfSegs; s < 2*sideHalfSegs; s++ {
				c0 := cIdx(idxTopLeft + s)
				c1 := cIdx(idxTopLeft + s + 1)
				emitOuterPatchTri(outB[0], oOut[c1], oOut[c0])
			}

			// Resolve teardrop hole & outer lug semi-axes in (r, y) around (rC, yC):
			aR := math.Min(kin.EyeletHoleRadius, 0.76*radialStandoff)
			if aR < 0.55 {
				aR = 0.55
			}
			maxTotalLugH := math.Max(1.90*kin.VertThickness, 8.2)
			minWireBY := math.Max(0.75, 0.52*kin.WireDiam+0.22)
			bY := math.Min(aR, math.Max(minWireBY, 0.30*maxTotalLugH))
			tArchR := math.Max(1.25, kin.EyeletArchThickness)
			tArchY := math.Min(tArchR, math.Max(1.30, 0.22*maxTotalLugH))

			outSemiR := aR + tArchR
			outSemiY := bY + tArchY
			outRoofH := math.Hypot(outSemiR, outSemiY)

			yC := sock.yCenter
			corbelRise := math.Min(0.55*radialStandoff, 0.28*(yFootTop-yFootBot))
			if yC-outSemiY < yFootBot+corbelRise {
				yC = yFootBot + corbelRise + outSemiY
			}
			if hasTopHoriz && yC+outRoofH > maxYTop-0.20 {
				yC = maxYTop - 0.20 - outRoofH
			}
			if hasBottomHoriz && yC-outSemiY < minYBot+0.20 {
				yC = minYBot + 0.20 + outSemiY
			}
			if yC-outSemiY < yFootBot+0.05 {
				// Shrink vertical semi-axes gracefully if clamped tightly under top seat plane
				availAboveBot := math.Max(1.2, (maxYTop-0.20)-(yFootBot+0.05))
				if hasTopHoriz && outSemiY+outRoofH > availAboveBot {
					scaleY := availAboveBot / (outSemiY + outRoofH)
					bY = math.Max(0.45, bY*scaleY)
					tArchY = math.Max(0.65, tArchY*scaleY)
					outSemiY = bY + tArchY
					outRoofH = math.Hypot(outSemiR, outSemiY)
				}
				yC = yFootBot + 0.05 + outSemiY
				if hasTopHoriz && yC+outRoofH > maxYTop-0.15 {
					yC = maxYTop - 0.15 - outRoofH
				}
			}

			evalTeardropRho := func(alpha, semiR, semiY float64) float64 {
				ca, sa := math.Cos(alpha), math.Sin(alpha)
				if sa > 0 && sa*semiR*semiR > math.Abs(ca)*semiY*semiY {
					return math.Hypot(semiR, semiY) / (math.Abs(ca) + sa)
				}
				return 1.0 / math.Hypot(ca/semiR, sa/semiY)
			}

			// Build K = 2*V + P_out = 24 strictly monotonic CCW rays around (rC, yC):
			//   k = 0 .. 2*V:         root line on r = rOut going DOWN from iv = 2*V (Top-Root) to iv = 0 (Bottom-Root)
			//   k = 2*V+1 .. K-1:     outer lug corbel, rounded nose, and exact 45° top gable peak (alpha = 2.5*pi)
			const pOut = 16
			const pApex = 11 // hits exact 45° roof peak alpha = 2.5 * pi
			const K = 2*V + pOut

			var rayAlpha [K]float64
			var outerR2D [K]float64
			var outerY2D [K]float64
			var holeR2D [K]float64
			var holeY2D [K]float64

			for k := 0; k <= 2*V; k++ {
				iv := 2*V - k
				yf := yFootBot + (float64(iv)/float64(2*V))*(yFootTop-yFootBot)
				ang := math.Atan2(yf-yC, rOut-rC)
				if ang < 0 {
					ang += 2.0 * math.Pi
				}
				rayAlpha[k] = ang
				outerR2D[k] = rOut
				outerY2D[k] = yf
				rhoH := evalTeardropRho(ang, aR, bY)
				holeR2D[k] = rC + rhoH*math.Cos(ang)
				holeY2D[k] = yC + rhoH*math.Sin(ang)
			}

			alphaTop := rayAlpha[0]
			alphaBot := rayAlpha[2*V]
			alphaApex := 2.5 * math.Pi
			alphaEnd := alphaTop + 2.0*math.Pi

			for p := 1; p < pOut; p++ {
				k := 2*V + p
				var ang float64
				switch {
				case p < pApex:
					f := float64(p) / float64(pApex)
					ang = alphaBot + f*(alphaApex-alphaBot)
				case p == pApex:
					ang = alphaApex
				default:
					f := float64(p-pApex) / float64(pOut-pApex)
					ang = alphaApex + f*(alphaEnd-alphaApex)
				}
				rayAlpha[k] = ang

				rhoH := evalTeardropRho(ang, aR, bY)
				rhoO := evalTeardropRho(ang, outSemiR, outSemiY)
				ca, sa := math.Cos(ang), math.Sin(ang)
				if ca < -1e-6 && rC+rhoO*ca < rOut+0.32 {
					rhoClamped := (rC - (rOut + 0.32)) / (-ca)
					if rhoClamped > rhoH+0.45 {
						rhoO = rhoClamped
					} else {
						rhoO = rhoH + 0.45
					}
				}
				outerR2D[k] = rC + rhoO*ca
				outerY2D[k] = yC + rhoO*sa
				holeR2D[k] = rC + rhoH*ca
				holeY2D[k] = yC + rhoH*sa
			}

			// Map 2D (r, y) lug profiles across lateral stations m = 0 .. M with smooth root gusset taper:
			rootHalfW := rOut * sock.dThetaAtt
			finHalfW := math.Max(0.9, 0.5*kin.EyeletTangentialWidth)
			taperSpanR := math.Max(0.6, radialStandoff-aR)

			lugPt3D := func(m int, rPt, yPt float64) [3]float64 {
				su := 2.0*float64(m)/float64(M) - 1.0
				blend := math.Max(0.0, math.Min(1.0, (rPt-rOut)/taperSpanR))
				halfW := (1.0-blend)*rootHalfW + blend*finHalfW
				dth := math.Asin(math.Min(0.82, halfW/math.Max(rPt, 1.0)))
				th := sock.thetaCenter + su*dth
				return [3]float64{rPt * math.Cos(th), yPt, rPt * math.Sin(th)}
			}

			outer3D := make([][K][3]float64, M+1)
			hole3D := make([][K][3]float64, M+1)
			for m := 0; m <= M; m++ {
				for k := 0; k <= 2*V; k++ {
					outer3D[m][k] = rootGrid[m][2*V-k]
				}
				for k := 2*V + 1; k < K; k++ {
					outer3D[m][k] = lugPt3D(m, outerR2D[k], outerY2D[k])
				}
				for k := 0; k < K; k++ {
					hole3D[m][k] = lugPt3D(m, holeR2D[k], holeY2D[k])
				}
			}

			// 1. Outer Rim Ribbon (k = 2*V .. K-1 across m = 0 .. M-1; skips open root footprint k = 0 .. 2*V-1)
			for k := 2 * V; k < K; k++ {
				kNext := (k + 1) % K
				for m := 0; m < M; m++ {
					a := outer3D[m][k]
					b := outer3D[m+1][k]
					c := outer3D[m+1][kNext]
					d := outer3D[m][kNext]
					emitNonDegen(TelescopicFacetSocket, b, a, d)
					emitNonDegen(TelescopicFacetSocket, b, d, c)
				}
			}
			// 2. Inner 45°-Teardrop Hole Tunnel (k = 0 .. K-1 across m = 0 .. M-1; normals point into bore)
			for k := 0; k < K; k++ {
				kNext := (k + 1) % K
				for m := 0; m < M; m++ {
					a := hole3D[m][k]
					b := hole3D[m+1][k]
					c := hole3D[m+1][kNext]
					d := hole3D[m][kNext]
					emitNonDegen(TelescopicFacetSocket, a, b, d)
					emitNonDegen(TelescopicFacetSocket, b, c, d)
				}
			}
			// 3. Left Side Annulus (m = 0, outward normal -e_theta)
			for k := 0; k < K; k++ {
				kNext := (k + 1) % K
				o0, o1 := outer3D[0][k], outer3D[0][kNext]
				h0, h1 := hole3D[0][k], hole3D[0][kNext]
				emitNonDegen(TelescopicFacetSocket, o1, o0, h0)
				emitNonDegen(TelescopicFacetSocket, o1, h0, h1)
			}
			// 4. Right Side Annulus (m = M, outward normal +e_theta)
			for k := 0; k < K; k++ {
				kNext := (k + 1) % K
				o0, o1 := outer3D[M][k], outer3D[M][kNext]
				h0, h1 := hole3D[M][k], hole3D[M][kNext]
				emitNonDegen(TelescopicFacetSocket, o0, o1, h0)
				emitNonDegen(TelescopicFacetSocket, o1, h1, h0)
			}

			i = sock.endIdx
			continue
		}

		// Standard non-socket slice [i, i+1] on Main Band, with optional bifurcation midpoint vertices at i or i+1.
		splitB := botSplitSlice[i]
		splitT := topSplitSlice[i]
		yb0 := mainBotY(i, splitB, splitT)
		yt0 := mainTopY(i, splitB, splitT)
		yb1 := mainBotY(i+1, splitB, splitT)
		yt1 := mainTopY(i+1, splitB, splitT)

		emitBottomCapSlice(i, i+1, yb0, yb1)
		emitTopCapSlice(i, i+1, yt0, yt1)

		var leftYs []float64
		leftYs = append(leftYs, yb0)
		if !splitB && isBotBifurc[i] && yHBArr[i] > yb0+1e-5 && yHBArr[i] < yt0-1e-5 {
			leftYs = append(leftYs, yHBArr[i])
		}
		if !splitT && isTopBifurc[i] && yHTArr[i] > leftYs[len(leftYs)-1]+1e-5 && yHTArr[i] < yt0-1e-5 {
			leftYs = append(leftYs, yHTArr[i])
		}
		leftYs = append(leftYs, yt0)

		var rightYs []float64
		rightYs = append(rightYs, yb1)
		if !splitB && isBotBifurc[i+1] && yHBArr[i+1] > yb1+1e-5 && yHBArr[i+1] < yt1-1e-5 {
			rightYs = append(rightYs, yHBArr[i+1])
		}
		if !splitT && isTopBifurc[i+1] && yHTArr[i+1] > rightYs[len(rightYs)-1]+1e-5 && yHTArr[i+1] < yt1-1e-5 {
			rightYs = append(rightYs, yHTArr[i+1])
		}
		rightYs = append(rightYs, yt1)

		li, ri := 0, 0
		for (li < len(leftYs)-1) || (ri < len(rightYs)-1) {
			inL, outL := ptAt(rIn, i, leftYs[li]), ptAt(rOut, i, leftYs[li])
			inR, outR := ptAt(rIn, i+1, rightYs[ri]), ptAt(rOut, i+1, rightYs[ri])
			advanceLeft := false
			if li == len(leftYs)-1 {
				advanceLeft = false
			} else if ri == len(rightYs)-1 {
				advanceLeft = true
			} else {
				uL := (leftYs[li+1] - yb0) / math.Max(1e-6, yt0-yb0)
				uR := (rightYs[ri+1] - yb1) / math.Max(1e-6, yt1-yb1)
				advanceLeft = uL <= uR
			}
			if advanceLeft {
				inLNext, outLNext := ptAt(rIn, i, leftYs[li+1]), ptAt(rOut, i, leftYs[li+1])
				emitWallTriPair(inL, inR, inLNext, outL, outR, outLNext)
				li++
			} else {
				inRNext, outRNext := ptAt(rIn, i+1, rightYs[ri+1]), ptAt(rOut, i+1, rightYs[ri+1])
				emitWallTriPair(inL, inR, inRNext, outL, outR, outRNext)
				ri++
			}
		}

		i++
	}

	return true
}

func dedupSortedAngles(vals []float64, eps float64) []float64 {
	if len(vals) == 0 {
		return nil
	}
	res := []float64{vals[0]}
	for _, v := range vals[1:] {
		if v-res[len(res)-1] > eps {
			res = append(res, v)
		}
	}
	return res
}

func nearestAngleIdx(thetas []float64, target float64) int {
	bestIdx := 0
	bestDiff := math.MaxFloat64
	for i, th := range thetas {
		d := math.Abs(th - target)
		if d < bestDiff {
			bestDiff = d
			bestIdx = i
		}
	}
	return bestIdx
}

func sameVec3(a, b [3]float64) bool {
	return math.Abs(a[0]-b[0]) < 1e-8 && math.Abs(a[1]-b[1]) < 1e-8 && math.Abs(a[2]-b[2]) < 1e-8
}

func writeTelescopicStoolRingSTL(
	sb *strings.Builder,
	plant *PlantAbstract,
	thetaOffset, dy float64,
	hasBottomHoriz, hasTopHoriz bool,
	hasJ0Sockets, hasJ1Sockets bool,
) {
	EmitTelescopicStoolRingFacets(
		plant,
		thetaOffset, dy,
		hasBottomHoriz, hasTopHoriz,
		hasJ0Sockets, hasJ1Sockets,
		0.75,
		func(_ TelescopicRingFacetKind, v1, v2, v3 [3]float64) {
			writeFacet(sb,
				vector3{X: v1[0], Y: v1[1], Z: v1[2]},
				vector3{X: v2[0], Y: v2[1], Z: v2[2]},
				vector3{X: v3[0], Y: v3[1], Z: v3[2]},
			)
		},
	)
}
