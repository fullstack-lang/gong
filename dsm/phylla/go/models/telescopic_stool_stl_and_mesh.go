package models

import (
	"fmt"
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
	TelescopicFacetHoleBore
)

// TelescopicRingTriSink receives each outward-oriented triangle (v1, v2, v3) of a TelescopicStool ring.
type TelescopicRingTriSink func(kind TelescopicRingFacetKind, v1, v2, v3 [3]float64)

type ringHoleSpec struct {
	thetaCenter float64
	yCenter     float64
	radius      float64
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
// TelescopicStool ring at angular shift thetaOffset and vertical shift dy, optionally including:
//   - hasBottomHoriz: horizontal floor-contact strengthening band [minY, minY + hHoriz]
//   - hasTopHoriz:    horizontal seat-support band [maxY - hHoriz, maxY]
//   - hasJ0Holes:     circular radial through-holes for lower strut joints J0
//   - hasJ1Holes:     circular radial through-holes for upper strut joints J1
func EmitTelescopicStoolRingFacets(
	plant *PlantAbstract,
	thetaOffset, dy float64,
	hasBottomHoriz, hasTopHoriz bool,
	hasJ0Holes, hasJ1Holes bool,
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

	// Collect active radial joint holes in [0, 2*pi).
	var rawHoles []ringHoleSpec
	addHoleSet := func(localX, localY float64) {
		for rep := range radialReps {
			baseTheta := float64(rep) * 2.0 * math.Pi / float64(radialReps)
			th := localX/rIn + thetaOffset + baseTheta
			thMod := math.Mod(th, 2.0*math.Pi)
			if thMod < 0 {
				thMod += 2.0 * math.Pi
			}
			yb, yt := evalLocalBotTop(thMod)
			availHalfH := 0.40 * (yt - yb)
			rh := kin.HoleRadius
			if availHalfH > 0.2 && rh > availHalfH {
				rh = availHalfH
			}
			if rh <= 0.1 || rh >= 0.85*rIn {
				continue
			}
			rawHoles = append(rawHoles, ringHoleSpec{
				thetaCenter: thMod,
				yCenter:     localY + dy,
				radius:      rh,
			})
		}
	}
	if hasJ0Holes {
		addHoleSet(kin.BottomLocalX, kin.BottomLocalY)
	}
	if hasJ1Holes {
		addHoleSet(kin.TopLocalX, kin.TopLocalY)
	}

	// Sort and deduplicate/filter holes that are too close in angle (e.g. if user set manual u0 == u1).
	sort.Slice(rawHoles, func(i, j int) bool {
		return rawHoles[i].thetaCenter < rawHoles[j].thetaCenter
	})
	var holes []ringHoleSpec
	for _, cand := range rawHoles {
		tooClose := false
		for _, kept := range holes {
			dth := math.Abs(cand.thetaCenter - kept.thetaCenter)
			if dth > math.Pi {
				dth = 2.0*math.Pi - dth
			}
			minArc := 2.4 * math.Max(cand.radius, kept.radius)
			if dth*rIn < minArc {
				tooClose = true
				break
			}
		}
		if !tooClose {
			holes = append(holes, cand)
		}
	}

	// Choose periodic seam origin at the midpoint of the widest angular gap between holes
	// so no hole window ever crosses the periodic seam.
	thetaOrigin := 0.0
	if len(holes) > 0 {
		sort.Slice(holes, func(i, j int) bool {
			return holes[i].thetaCenter < holes[j].thetaCenter
		})
		bestGap := -1.0
		for i := range holes {
			a := holes[i].thetaCenter
			b := holes[(i+1)%len(holes)].thetaCenter
			if i == len(holes)-1 {
				b += 2.0 * math.Pi
			}
			if b-a > bestGap {
				bestGap = b - a
				thetaOrigin = math.Mod(0.5*(a+b), 2.0*math.Pi)
			}
		}
	}

	const holeGridSubdivs = 8
	for i := range holes {
		holes[i].thetaCenter = normalizeAnglePositive(holes[i].thetaCenter, thetaOrigin)
		halfWin := math.Asin(math.Min(0.9, holes[i].radius/rIn)) * 1.38
		holes[i].thetaL = holes[i].thetaCenter - halfWin
		holes[i].thetaR = holes[i].thetaCenter + halfWin
	}
	sort.Slice(holes, func(i, j int) bool {
		return holes[i].thetaCenter < holes[j].thetaCenter
	})
	// Clamp adjacent hole windows if needed so windows stay strictly disjoint.
	for i := 0; i+1 < len(holes); i++ {
		if holes[i].thetaR >= holes[i+1].thetaL-1e-4 {
			mid := 0.5 * (holes[i].thetaR + holes[i+1].thetaL)
			holes[i].thetaR = mid - 2e-4
			holes[i+1].thetaL = mid + 2e-4
		}
	}

	// Build initial angular samples outside hole windows, plus exact hole window subdivisions.
	nbBaseSteps := max(int(math.Round(360.0/degreeStep)), 72)
	var baseThetas []float64
	baseThetas = append(baseThetas, thetaOrigin, thetaOrigin+2.0*math.Pi)
	for i := 1; i < nbBaseSteps; i++ {
		th := thetaOrigin + float64(i)*2.0*math.Pi/float64(nbBaseSteps)
		inWin := false
		for _, h := range holes {
			if th > h.thetaL-1e-5 && th < h.thetaR+1e-5 {
				inWin = true
				break
			}
		}
		if !inWin {
			baseThetas = append(baseThetas, th)
		}
	}
	for _, h := range holes {
		for m := 0; m <= holeGridSubdivs; m++ {
			th := h.thetaL + float64(m)*(h.thetaR-h.thetaL)/float64(holeGridSubdivs)
			baseThetas = append(baseThetas, th)
		}
	}
	sort.Float64s(baseThetas)
	thetas := dedupSortedAngles(baseThetas, 1e-6)

	// Evaluate minY_bottom and maxY_top across the ring.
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

	hHoriz := EffectiveHorizontalRingsHeight(plant)
	if hHoriz <= 1e-4 {
		hasBottomHoriz = false
		hasTopHoriz = false
	}
	// If both bottom and top horizontal bands are active on a 1-ring stack, prevent them from crossing.
	if hasBottomHoriz && hasTopHoriz && minYBot+hHoriz >= maxYTop-hHoriz {
		hasTopHoriz = false
	}

	yHB := minYBot + hHoriz
	yHT := maxYTop - hHoriz

	inAnyHoleInterior := func(th float64) (bool, ringHoleSpec) {
		for _, h := range holes {
			if th >= h.thetaL-1e-6 && th <= h.thetaR+1e-6 {
				return true, h
			}
		}
		return false, ringHoleSpec{}
	}

	// Effective horizontal band thresholds keep each hole window purely merged or purely split
	// so bifurcation points never occur inside a hole patch.
	effYHB := func(th float64) float64 {
		if inH, h := inAnyHoleInterior(th); inH {
			ybC, _ := evalLocalBotTop(h.thetaCenter)
			if ybC <= yHB+0.35 {
				ybL, _ := evalLocalBotTop(h.thetaL)
				ybR, _ := evalLocalBotTop(h.thetaR)
				ybHere, _ := evalLocalBotTop(th)
				return math.Max(yHB, math.Max(ybHere, math.Max(ybL, ybR))+1e-3)
			}
		}
		return yHB
	}
	effYHT := func(th float64) float64 {
		if inH, h := inAnyHoleInterior(th); inH {
			_, ytC := evalLocalBotTop(h.thetaCenter)
			if ytC >= yHT-0.35 {
				_, ytL := evalLocalBotTop(h.thetaL)
				_, ytR := evalLocalBotTop(h.thetaR)
				_, ytHere := evalLocalBotTop(th)
				return math.Min(yHT, math.Min(ytHere, math.Min(ytL, ytR))-1e-3)
			}
		}
		return yHT
	}

	// Insert exact root crossings where yBot(theta) == effYHB(theta) or yTop(theta) == effYHT(theta)
	// outside hole windows so every slice is purely merged or purely split.
	const splitEps = 0.05
	var extraRoots []float64
	for i := 0; i < len(thetas)-1; i++ {
		t0, t1 := thetas[i], thetas[i+1]
		mid := 0.5 * (t0 + t1)
		if inH, _ := inAnyHoleInterior(mid); inH {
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
		thetas = append(thetas, extraRoots...)
		sort.Float64s(thetas)
		thetas = dedupSortedAngles(thetas, 1e-6)
	}

	N := len(thetas) - 1 // thetas[N] == thetaOrigin + 2*pi wraps to index 0
	if N < 6 {
		return false
	}

	// Locate exact index range [startIdx, endIdx] for each hole window.
	holeStartMap := make(map[int]ringHoleSpec)
	inHoleSlice := make([]bool, N)
	for hi := range holes {
		sIdx := nearestAngleIdx(thetas[:N], holes[hi].thetaL)
		eIdx := nearestAngleIdx(thetas, holes[hi].thetaR)
		if eIdx > sIdx+1 && eIdx <= N {
			holes[hi].startIdx = sIdx
			holes[hi].endIdx = eIdx
			holeStartMap[sIdx] = holes[hi]
			for k := sIdx; k < eIdx; k++ {
				inHoleSlice[k] = true
			}
		}
	}

	// Precompute exact wrapped 3D cylindrical point helper so index N and index 0 are bit-for-bit identical.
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

	// Classify each slice [i, i+1] for bottom arch split and top valley split.
	// First enforce uniform split/merged state across every hole window [startIdx, endIdx]
	// so no bifurcation midpoint ever lands inside a hole patch.
	botSplitSlice := make([]bool, N)
	topSplitSlice := make([]bool, N)
	for _, hole := range holes {
		if hole.endIdx <= hole.startIdx {
			continue
		}
		if hasBottomHoriz {
			allAbove := true
			for k := hole.startIdx; k <= hole.endIdx; k++ {
				if yBotArr[k] <= yHBArr[k]+1e-4 {
					allAbove = false
					break
				}
			}
			if allAbove {
				for k := hole.startIdx; k < hole.endIdx; k++ {
					botSplitSlice[k] = true
				}
			} else {
				for k := hole.startIdx; k <= hole.endIdx; k++ {
					if yHBArr[k] < yBotArr[k] {
						yHBArr[k] = yBotArr[k]
					}
				}
			}
		}
		if hasTopHoriz {
			allBelow := true
			for k := hole.startIdx; k <= hole.endIdx; k++ {
				if yTopArr[k] >= yHTArr[k]-1e-4 {
					allBelow = false
					break
				}
			}
			if allBelow {
				for k := hole.startIdx; k < hole.endIdx; k++ {
					topSplitSlice[k] = true
				}
			} else {
				for k := hole.startIdx; k <= hole.endIdx; k++ {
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
		if inHoleSlice[i] {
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

	// Identify exact bifurcation vertices where a split slice meets a merged slice.
	isBotBifurc := make([]bool, N+1)
	isTopBifurc := make([]bool, N+1)
	for i := range N {
		prev := (i - 1 + N) % N
		if botSplitSlice[prev] != botSplitSlice[i] {
			isBotBifurc[i] = true
			// Snap yBotArr[i] and yHBArr[i] to identical float64 at the bifurcation seam.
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

	// Main band vertical bounds [mainBot(i, splitB, splitT), mainTop(i, splitB, splitT)].
	mainBotY := func(idx int, splitB, splitT bool) float64 {
		if hasBottomHoriz && !splitB {
			return minYBot
		}
		if hasTopHoriz && !splitT {
			return math.Min(yBotArr[idx], yHTArr[idx])
		}
		return yBotArr[idx]
	}
	mainTopY := func(idx int, splitB, splitT bool) float64 {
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

	// Emit wall triangles given CCW-in-(theta, y) vertices on inner & outer cylinders.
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

	// Emit detached horizontal lower band slices [minYBot, yHBArr] where botSplitSlice[i] is true,
	// and detached horizontal upper seat-support slices [yHTArr, maxYTop] where topSplitSlice[i] is true.
	for i := range N {
		if botSplitSlice[i] {
			emitSimpleBandSlice(i, i+1, minYBot, yHBArr[i], minYBot, yHBArr[i+1])
		}
		if topSplitSlice[i] {
			emitSimpleBandSlice(i, i+1, yHTArr[i], maxYTop, yHTArr[i+1], maxYTop)
		}
	}

	// Emit Main Band around 0 .. N-1, stitching circular radial hole patches at holeStartMap[i].
	i := 0
	for i < N {
		if hole, isHoleStart := holeStartMap[i]; isHoleStart {
			splitB := botSplitSlice[i]
			splitT := topSplitSlice[i]
			M := hole.endIdx - hole.startIdx

			// Outer boundary of the hole patch on Main Band:
			inB := make([][3]float64, M+1)
			outB := make([][3]float64, M+1)
			inT := make([][3]float64, M+1)
			outT := make([][3]float64, M+1)
			for m := 0; m <= M; m++ {
				idx := hole.startIdx + m
				yb := mainBotY(idx, splitB, splitT)
				yt := mainTopY(idx, splitB, splitT)
				inB[m] = ptAt(rIn, idx, yb)
				outB[m] = ptAt(rOut, idx, yb)
				inT[m] = ptAt(rIn, idx, yt)
				outT[m] = ptAt(rOut, idx, yt)
				if m > 0 {
					idxPrev := hole.startIdx + m - 1
					emitBottomCapSlice(idxPrev, idx, mainBotY(idxPrev, splitB, splitT), yb)
					emitTopCapSlice(idxPrev, idx, mainTopY(idxPrev, splitB, splitT), yt)
				}
			}

			// Hole bore projection helper onto cylinder of radius R along true radial hole axis.
			axX, axZ := math.Cos(hole.thetaCenter), math.Sin(hole.thetaCenter)
			tanX, tanZ := -axZ, axX
			borePt := func(r, alpha float64) [3]float64 {
				u := hole.radius * math.Cos(alpha)
				v := hole.yCenter + hole.radius*math.Sin(alpha)
				s := math.Sqrt(math.Max(0.0, r*r-u*u))
				return [3]float64{
					s*axX + u*tanX,
					v,
					s*axZ + u*tanZ,
				}
			}

			const sideHalfSegs = 4 // 2*4 = 8 segments on right arc and 8 on left arc
			// Circle vertices ordered strictly by increasing polar angle alpha in [-pi/4, 7*pi/4):
			//   - Right arc:  alpha in [-pi/4 .. +pi/4],  2*sideHalfSegs segments
			//   - Top arc:    alpha in [+pi/4 .. +3*pi/4], M segments
			//   - Left arc:   alpha in [+3*pi/4 .. +5*pi/4], 2*sideHalfSegs segments
			//   - Bottom arc: alpha in [+5*pi/4 .. +7*pi/4], M segments
			totalCirclePts := 2*M + 4*sideHalfSegs
			alphas := make([]float64, 0, totalCirclePts)
			for s := range 2 * sideHalfSegs {
				alphas = append(alphas, -0.25*math.Pi+float64(s)*(0.5*math.Pi)/float64(2*sideHalfSegs))
			}
			for m := range M {
				alphas = append(alphas, 0.25*math.Pi+float64(m)*(0.5*math.Pi)/float64(M))
			}
			for s := range 2 * sideHalfSegs {
				alphas = append(alphas, 0.75*math.Pi+float64(s)*(0.5*math.Pi)/float64(2*sideHalfSegs))
			}
			for m := range M {
				alphas = append(alphas, 1.25*math.Pi+float64(m)*(0.5*math.Pi)/float64(M))
			}

			oIn := make([][3]float64, totalCirclePts)
			oOut := make([][3]float64, totalCirclePts)
			for p, a := range alphas {
				oIn[p] = borePt(rIn, a)
				oOut[p] = borePt(rOut, a)
			}

			idxRightStart := 0
			idxTopRight := 2 * sideHalfSegs
			idxTopLeft := idxTopRight + M
			idxBotLeft := idxTopLeft + 2*sideHalfSegs

			cIdx := func(p int) int {
				return ((p % totalCirclePts) + totalCirclePts) % totalCirclePts
			}

			// 1. Top strip (left-to-right m = 0..M-1: circle index goes from idxTopLeft down to idxTopRight)
			for m := range M {
				c0 := cIdx(idxTopLeft - m)
				c1 := cIdx(idxTopLeft - (m + 1))
				emitWallTriPair(oIn[c0], oIn[c1], inT[m], oOut[c0], oOut[c1], outT[m])
				emitWallTriPair(inT[m], oIn[c1], inT[m+1], outT[m], oOut[c1], outT[m+1])
			}

			// 2. Bottom strip (left-to-right m = 0..M-1: circle index goes from idxBotLeft up to idxBotLeft+M == totalCirclePts == 0)
			for m := range M {
				c0 := cIdx(idxBotLeft + m)
				c1 := cIdx(idxBotLeft + m + 1)
				emitWallTriPair(inB[m], inB[m+1], oIn[c0], outB[m], outB[m+1], oOut[c0])
				emitWallTriPair(oIn[c0], inB[m+1], oIn[c1], oOut[c0], outB[m+1], oOut[c1])
			}

			// 3. Right side fan (circle indices idxRightStart .. idxTopRight, midpoint at idxRightMid)
			idxRightMid := idxRightStart + sideHalfSegs
			emitWallTriPair(inB[M], inT[M], oIn[idxRightMid], outB[M], outT[M], oOut[idxRightMid])
			for s := range sideHalfSegs {
				c0 := cIdx(idxRightStart + s)
				c1 := cIdx(idxRightStart + s + 1)
				emitWallTriPair(inB[M], oIn[c1], oIn[c0], outB[M], oOut[c1], oOut[c0])
			}
			for s := sideHalfSegs; s < 2*sideHalfSegs; s++ {
				c0 := cIdx(idxRightStart + s)
				c1 := cIdx(idxRightStart + s + 1)
				emitWallTriPair(inT[M], oIn[c1], oIn[c0], outT[M], oOut[c1], oOut[c0])
			}

			// 4. Left side fan (circle indices idxTopLeft .. idxBotLeft, midpoint at idxLeftMid)
			idxLeftMid := idxTopLeft + sideHalfSegs
			emitWallTriPair(inT[0], inB[0], oIn[idxLeftMid], outT[0], outB[0], oOut[idxLeftMid])
			for s := range sideHalfSegs {
				c0 := cIdx(idxTopLeft + s)
				c1 := cIdx(idxTopLeft + s + 1)
				emitWallTriPair(inT[0], oIn[c1], oIn[c0], outT[0], oOut[c1], oOut[c0])
			}
			for s := sideHalfSegs; s < 2*sideHalfSegs; s++ {
				c0 := cIdx(idxTopLeft + s)
				c1 := cIdx(idxTopLeft + s + 1)
				emitWallTriPair(inB[0], oIn[c1], oIn[c0], outB[0], oOut[c1], oOut[c0])
			}

			// 5. Cylindrical hole bore wall (normals facing inward into the hole cavity)
			for p := range totalCirclePts {
				nextP := (p + 1) % totalCirclePts
				emitNonDegen(TelescopicFacetHoleBore, oIn[p], oIn[nextP], oOut[p])
				emitNonDegen(TelescopicFacetHoleBore, oOut[p], oIn[nextP], oOut[nextP])
			}

			i = hole.endIdx
			continue
		}

		// Standard non-hole slice [i, i+1] on Main Band, with optional bifurcation midpoint vertices at i or i+1.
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

		// Triangulate monotonically between left vertical chain (at index i) and right vertical chain (at index i+1).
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

// StrutSnapJoint3DPoints returns the 3D positions along the radial snap-fit joint pins for a ring pair
// (used for 3D Three.js visualization of the pin passing through the ring hole and inner snap-fit bulb).
func (k *TelescopicStoolStrutKinematics) StrutSnapJoint3DPoints(
	dxBottom, dyBottom, dxTop, dyTop float64, rep int,
) (snapTip0, innerWall0, outerCollar0, joint0, snapTip1, innerWall1, outerCollar1, joint1 [3]float64) {
	baseTheta := 0.0
	if k.RadialReps > 0 {
		baseTheta = float64(rep) * 2.0 * math.Pi / float64(k.RadialReps)
	}
	theta0 := (k.BottomLocalX+dxBottom)/k.GlobalR + baseTheta
	theta1 := (k.BottomLocalX+k.UDiff+dxTop)/k.GlobalR + baseTheta

	y0 := k.BottomLocalY + dyBottom
	y1 := k.TopLocalY + dyTop

	c0, s0 := math.Cos(theta0), math.Sin(theta0)
	c1, s1 := math.Cos(theta1), math.Sin(theta1)

	snapExtend := math.Max(1.6*k.SnapRadius, 1.2)
	rSnapTip := math.Max(1.0, k.GlobalR-snapExtend)
	rInner := k.GlobalR
	rOuterCollar := k.OuterR + 0.15*k.StrutRadius

	snapTip0 = [3]float64{rSnapTip * c0, y0, rSnapTip * s0}
	innerWall0 = [3]float64{rInner * c0, y0, rInner * s0}
	outerCollar0 = [3]float64{rOuterCollar * c0, y0, rOuterCollar * s0}
	joint0 = [3]float64{k.JointR * c0, y0, k.JointR * s0}

	snapTip1 = [3]float64{rSnapTip * c1, y1, rSnapTip * s1}
	innerWall1 = [3]float64{rInner * c1, y1, rInner * s1}
	outerCollar1 = [3]float64{rOuterCollar * c1, y1, rOuterCollar * s1}
	joint1 = [3]float64{k.JointR * c1, y1, k.JointR * s1}
	return
}

// GenerateStrutSTL generates a strict 2-manifold watertight ASCII STL of one TelescopicStool exterior
// strut including both force-insertion snap-fit radial swivel/torsion joints, laid flat on the XY bed (Z >= 0).
func GenerateStrutSTL(plant *PlantAbstract) string {
	return GenerateSTLWithPart(plant, STLExportStrut)
}

func writeTelescopicStoolStrutSTL(sb *strings.Builder, plant *PlantAbstract) {
	if plant == nil || plant.PlantType != TelescopicStool || plant.TubeVaseAbstract == nil {
		return
	}
	kin := ComputeTelescopicStoolStrutKinematics(plant)
	if kin == nil || !kin.Valid || kin.StrutLength3D <= 0 {
		return
	}

	// Orient the two radial joint pins at the neutral mid-swing torsion angle halfway between r=0 and r=1
	// so torsional twist is cut in half at both closed and deployed extremes.
	dx0, _, _ := ComputeContactGrowthCurveDYForRatio(plant, 0.0)
	dx1, _, _ := ComputeContactGrowthCurveDYForRatio(plant, 1.0)
	dth0 := (kin.UDiff + dx0) / kin.GlobalR
	dth1 := (kin.UDiff + dx1) / kin.GlobalR
	dthNeutral := 0.5 * (dth0 + dth1)

	chordNeutral := 2.0 * kin.JointR * math.Sin(0.5*dthNeutral)
	vertNeutral := math.Sqrt(math.Max(0.0, kin.StrutLength3D*kin.StrutLength3D-chordNeutral*chordNeutral))

	// Construct exact 3D points in cylinder space:
	// J0 at theta = -0.5*dthNeutral, y = 0; J1 at theta = +0.5*dthNeutral, y = vertNeutral.
	thA := -0.5 * dthNeutral
	thB := +0.5 * dthNeutral
	n0 := vec3Norm(vector3{X: math.Cos(thA), Y: 0, Z: math.Sin(thA)}) // outward radial normal at J0
	n1 := vec3Norm(vector3{X: math.Cos(thB), Y: 0, Z: math.Sin(thB)}) // outward radial normal at J1

	j0 := vector3{X: kin.JointR * n0.X, Y: 0, Z: kin.JointR * n0.Z}
	j1 := vector3{X: kin.JointR * n1.X, Y: vertNeutral, Z: kin.JointR * n1.Z}

	uRod := vec3Norm(j1.sub(j0))
	rodLen := vec3Len(j1.sub(j0))
	if rodLen <= 1e-4 {
		return
	}

	rRod := kin.StrutRadius
	rPin := kin.PinRadius
	rSnap := kin.SnapRadius
	rCollar := kin.CollarRadius
	wallT := kin.WallThickness
	standoff := kin.JointStandoff

	axialPlay := math.Max(0.15, 0.12*rRod)
	collarThick := math.Max(0.45*rRod, 0.35)
	collarRamp := math.Max(0.25*rRod, 0.20)
	collarEndFromOuter := axialPlay + collarThick + collarRamp

	// Elbow bend radius R_bend > rRod so the inner side of the ~90-deg turn never self-intersects.
	availStem := standoff - collarEndFromOuter
	rBend := 1.35 * rRod
	if availStem > 0.3*rRod && rBend > 0.75*availStem {
		rBend = math.Max(1.12*rRod, 0.75*availStem)
	}
	if rBend > 0.30*rodLen {
		rBend = 0.30 * rodLen
	}

	type spineSample struct {
		pos vector3
		rad float64
	}

	// Build smooth filleted arc between incoming unit tangent dIn (entering corner P)
	// and outgoing unit tangent dOut (leaving corner P), with radius of curvature rBend.
	buildCornerArc := func(corner, dIn, dOut vector3, arcRadius, tubeRad float64, steps int) (dTan float64, pts []spineSample) {
		cosG := math.Max(-0.999, math.Min(0.999, vec3Dot(dIn, dOut)))
		gamma := math.Acos(cosG) // turn angle in (0, pi)
		if gamma < 1e-3 {
			return 0, []spineSample{{pos: corner, rad: tubeRad}}
		}
		dTan = arcRadius * math.Tan(0.5*gamma)
		pStart := vec3Add(corner, vec3Scale(dIn, -dTan))
		pEnd := vec3Add(corner, vec3Scale(dOut, dTan))
		bisector := vec3Norm(vec3Sub(dOut, dIn))
		distCenter := arcRadius / math.Cos(0.5*gamma)
		arcCenter := vec3Add(corner, vec3Scale(bisector, distCenter))

		vStart := vec3Sub(pStart, arcCenter)
		vEnd := vec3Sub(pEnd, arcCenter)
		e1 := vec3Norm(vStart)
		e2 := vec3Norm(vec3Sub(vEnd, vec3Scale(e1, vec3Dot(vEnd, e1))))

		for s := 0; s <= steps; s++ {
			ang := float64(s) * gamma / float64(steps)
			dir := vec3Add(vec3Scale(e1, math.Cos(ang)), vec3Scale(e2, math.Sin(ang)))
			pts = append(pts, spineSample{
				pos: vec3Add(arcCenter, vec3Scale(dir, arcRadius)),
				rad: tubeRad,
			})
		}
		return dTan, pts
	}

	dTan0, elbow0 := buildCornerArc(j0, n0, uRod, rBend, rRod, 10)
	dTan1, elbow1 := buildCornerArc(j1, uRod, vec3Scale(n1, -1.0), rBend, rRod, 10)

	// Radial pin profile distances measured inward from J (s = 0 at J, s = standoff at OuterR,
	// s = standoff + wallT at GlobalR, s > standoff + wallT inside the ring).
	sElbowEnd0 := dTan0
	sElbowEnd1 := dTan1
	sCollarOuter := math.Max(sElbowEnd0+0.15*rRod, standoff-collarEndFromOuter)
	if sCollarOuter < sElbowEnd1+0.15*rRod {
		sCollarOuter = sElbowEnd1 + 0.15*rRod
	}
	sCollarPeakStart := standoff - (axialPlay + collarThick)
	sCollarPeakEnd := standoff - axialPlay
	if sCollarOuter > sCollarPeakStart-0.12 {
		sCollarOuter = sCollarPeakStart - 0.12
	}
	sJournalStart := standoff - 0.5*axialPlay
	sJournalEnd := standoff + wallT + 0.12
	snapRetentionRamp := math.Max(0.35, 1.35*(rSnap-rPin)+0.15)
	snapPeakLen := math.Max(0.25, 0.45*rRod)
	snapLeadRamp := math.Max(0.65, 1.45*rSnap)
	sSnapPeak0 := sJournalEnd + snapRetentionRamp
	sSnapPeak1 := sSnapPeak0 + snapPeakLen
	sTipBase := sSnapPeak1 + snapLeadRamp
	rTipBase := math.Max(0.18, 0.35*rPin)
	tipConeLen := math.Max(0.20, 0.75*rTipBase)

	var spine []spineSample
	appendUniqueSample := func(pos vector3, rad float64) {
		if len(spine) > 0 {
			last := spine[len(spine)-1]
			if vec3Len(pos.sub(last.pos)) < 1e-4 && math.Abs(rad-last.rad) < 1e-4 {
				return
			}
		}
		spine = append(spine, spineSample{pos: pos, rad: rad})
	}

	ptOnPin0 := func(s float64) vector3 {
		return vec3Add(j0, vec3Scale(n0, -s))
	}
	ptOnPin1 := func(s float64) vector3 {
		return vec3Add(j1, vec3Scale(n1, -s))
	}

	// 1. Pin 0 inward-to-outward (from snap tip base out to elbow 0 start)
	pinProfile0 := [][2]float64{
		{sTipBase, rTipBase},
		{sSnapPeak1, rSnap},
		{sSnapPeak0, rSnap},
		{sJournalEnd, rPin},
		{sJournalStart, rPin},
		{sCollarPeakEnd, rCollar},
		{sCollarPeakStart, rCollar},
	}
	if sCollarOuter > sElbowEnd0+1e-3 {
		pinProfile0 = append(pinProfile0, [2]float64{sCollarOuter, rRod})
	}
	for _, sr := range pinProfile0 {
		if sr[0] > sElbowEnd0+1e-3 {
			appendUniqueSample(ptOnPin0(sr[0]), sr[1])
		}
	}

	// 2. Elbow 0 around J0
	for _, sp := range elbow0 {
		appendUniqueSample(sp.pos, sp.rad)
	}

	// 3. Straight rigid strut rod (midpoint station keeps parallel transport rock steady)
	rodMid := vec3Scale(vec3Add(elbow0[len(elbow0)-1].pos, elbow1[0].pos), 0.5)
	appendUniqueSample(rodMid, rRod)

	// 4. Elbow 1 around J1
	for _, sp := range elbow1 {
		appendUniqueSample(sp.pos, sp.rad)
	}

	// 5. Pin 1 outward-to-inward (from elbow 1 end in to snap tip base)
	var pinProfile1 [][2]float64
	if sCollarOuter > sElbowEnd1+1e-3 {
		pinProfile1 = append(pinProfile1, [2]float64{sCollarOuter, rRod})
	}
	pinProfile1 = append(pinProfile1,
		[2]float64{sCollarPeakStart, rCollar},
		[2]float64{sCollarPeakEnd, rCollar},
		[2]float64{sJournalStart, rPin},
		[2]float64{sJournalEnd, rPin},
		[2]float64{sSnapPeak0, rSnap},
		[2]float64{sSnapPeak1, rSnap},
		[2]float64{sTipBase, rTipBase},
	)
	for _, sr := range pinProfile1 {
		if sr[0] > sElbowEnd1+1e-3 {
			appendUniqueSample(ptOnPin1(sr[0]), sr[1])
		}
	}

	if len(spine) < 4 {
		return
	}

	startCapApex := ptOnPin0(sTipBase + tipConeLen)
	endCapApex := ptOnPin1(sTipBase + tipConeLen)

	// Build a rigid-body Print-Bed coordinate frame:
	//   +X = uRod (centered between J0 and J1),
	//   +Y = component of average inward pin direction (-n0 - n1) perpendicular to uRod,
	//   +Z = X cross Y (shifted so min Z == 0 rests flat on the printer build plate).
	eX := uRod
	avgPinDir := vec3Scale(vec3Add(n0, n1), -0.5)
	avgPinPerp := vec3Sub(avgPinDir, vec3Scale(eX, vec3Dot(avgPinDir, eX)))
	if vec3Len(avgPinPerp) < 1e-6 {
		avgPinPerp = vector3{X: 0, Y: 1, Z: 0}
	}
	eY := vec3Norm(avgPinPerp)
	eZ := vec3Norm(eX.cross(eY))
	rodCenter := vec3Scale(vec3Add(j0, j1), 0.5)

	toBed := func(p vector3) vector3 {
		d := p.sub(rodCenter)
		return vector3{
			X: vec3Dot(d, eX),
			Y: vec3Dot(d, eY),
			Z: vec3Dot(d, eZ),
		}
	}

	for i := range spine {
		spine[i].pos = toBed(spine[i].pos)
	}
	startCapApex = toBed(startCapApex)
	endCapApex = toBed(endCapApex)

	// Parallel-transport (Bishop) frames along the spine for twist-free 2-manifold tube rings.
	M := len(spine)
	tangents := make([]vector3, M)
	for i := range M {
		switch i {
		case 0:
			tangents[i] = vec3Norm(spine[1].pos.sub(spine[0].pos))
		case M - 1:
			tangents[i] = vec3Norm(spine[M-1].pos.sub(spine[M-2].pos))
		default:
			dPrev := vec3Norm(spine[i].pos.sub(spine[i-1].pos))
			dNext := vec3Norm(spine[i+1].pos.sub(spine[i].pos))
			sum := vec3Add(dPrev, dNext)
			if vec3Len(sum) < 1e-6 {
				tangents[i] = dNext
			} else {
				tangents[i] = vec3Norm(sum)
			}
		}
	}

	normals := make([]vector3, M)
	binormals := make([]vector3, M)
	refUp := vector3{X: 0, Y: 0, Z: 1}
	if math.Abs(vec3Dot(tangents[0], refUp)) > 0.9 {
		refUp = vector3{X: 1, Y: 0, Z: 0}
	}
	normals[0] = vec3Norm(vec3Sub(refUp, vec3Scale(tangents[0], vec3Dot(refUp, tangents[0]))))
	binormals[0] = vec3Norm(tangents[0].cross(normals[0]))

	for i := 1; i < M; i++ {
		nProj := vec3Sub(normals[i-1], vec3Scale(tangents[i], vec3Dot(normals[i-1], tangents[i])))
		if vec3Len(nProj) < 1e-6 {
			nProj = binormals[i-1]
		}
		normals[i] = vec3Norm(nProj)
		binormals[i] = vec3Norm(tangents[i].cross(normals[i]))
	}

	const radialSegs = 24
	rings := make([][]vector3, M)
	minZ := math.Min(startCapApex.Z, endCapApex.Z)
	for i := range M {
		rings[i] = make([]vector3, radialSegs)
		for q := range radialSegs {
			phi := float64(q) * 2.0 * math.Pi / float64(radialSegs)
			cp, sp := math.Cos(phi), math.Sin(phi)
			offset := vec3Scale(vec3Add(vec3Scale(normals[i], cp), vec3Scale(binormals[i], sp)), spine[i].rad)
			pt := vec3Add(spine[i].pos, offset)
			rings[i][q] = pt
			if pt.Z < minZ {
				minZ = pt.Z
			}
		}
	}

	// Shift Z so minZ == 0 (sits directly on the 3D printer build plate).
	startCapApex.Z -= minZ
	endCapApex.Z -= minZ
	for i := range M {
		for q := range radialSegs {
			rings[i][q].Z -= minZ
		}
	}

	// Emit start tip cone cap (outward normal -T_0)
	for q := range radialSegs {
		nextQ := (q + 1) % radialSegs
		writeFacet(sb, startCapApex, rings[0][nextQ], rings[0][q])
	}
	// Emit swept tube segments (outward normal +N*cos + B*sin)
	for i := 0; i < M-1; i++ {
		for q := range radialSegs {
			nextQ := (q + 1) % radialSegs
			writeFacet(sb, rings[i][q], rings[i][nextQ], rings[i+1][q])
			writeFacet(sb, rings[i+1][q], rings[i][nextQ], rings[i+1][nextQ])
		}
	}
	// Emit end tip cone cap (outward normal +T_{M-1})
	for q := range radialSegs {
		nextQ := (q + 1) % radialSegs
		writeFacet(sb, endCapApex, rings[M-1][q], rings[M-1][nextQ])
	}
}

func vec3Add(a, b vector3) vector3    { return vector3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func vec3Sub(a, b vector3) vector3    { return vector3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func vec3Scale(a vector3, s float64) vector3 { return vector3{a.X * s, a.Y * s, a.Z * s} }
func vec3Dot(a, b vector3) float64    { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func vec3Len(a vector3) float64       { return math.Sqrt(vec3Dot(a, a)) }
func vec3Norm(a vector3) vector3      { return a.normalize() }

func writeTelescopicStoolRingSTL(
	sb *strings.Builder,
	plant *PlantAbstract,
	thetaOffset, dy float64,
	hasBottomHoriz, hasTopHoriz bool,
	hasJ0Holes, hasJ1Holes bool,
) {
	EmitTelescopicStoolRingFacets(
		plant,
		thetaOffset, dy,
		hasBottomHoriz, hasTopHoriz,
		hasJ0Holes, hasJ1Holes,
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

// Summary helper for debugging / readout
func DescribeTelescopicStoolStrutJointFit(kin *TelescopicStoolStrutKinematics) string {
	if kin == nil || !kin.Valid {
		return ""
	}
	return fmt.Sprintf("Pin Ø%.2f  Hole Ø%.2f  Snap Ø%.2f",
		2.0*kin.PinRadius, 2.0*kin.HoleRadius, 2.0*kin.SnapRadius)
}
