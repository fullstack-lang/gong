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
//   - hasJ0Sockets:   radial through-holes J0 for the split links going to the ring above
//   - hasJ1Sockets:   radial through-holes J1 for the split links coming from the ring below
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

	// In Dyneema cord mode, carve a shallow compressive self-locking dimple (default 1.2 mm deep)
	// at each deployed top contact peak so stacked rings self-lock by gravity under a seated load.
	var peakThetas []float64
	var dimpleHalfTheta, dimpleDepth float64
	if kin.IsDyneemaCord && kin.CordPeakDimpleDepth > 0 && !hasTopHoriz {
		dimpleDepth = kin.CordPeakDimpleDepth
		dimpleHalfArc := math.Max(4.5*dimpleDepth, 6.0)
		dimpleHalfTheta = dimpleHalfArc / rIn
		for rep := range radialReps {
			baseTheta := float64(rep) * 2.0 * math.Pi / float64(radialReps)
			th := kin.DeployedContactPeakX/rIn + thetaOffset + baseTheta
			peakThetas = append(peakThetas, th)
		}
	}

	evalLocalBotTop := func(theta float64) (yBot, yTop float64) {
		x := (theta - thetaOffset) * rIn
		yb, yt, _, ok := EvalRingBottomTopCenterY(plant, x)
		if !ok {
			return dy, dy + kin.VertThickness
		}
		if dimpleDepth > 0 && len(peakThetas) > 0 {
			for _, pk := range peakThetas {
				dth := math.Mod(theta-pk, 2.0*math.Pi)
				if dth < -math.Pi {
					dth += 2.0 * math.Pi
				} else if dth > math.Pi {
					dth -= 2.0 * math.Pi
				}
				if math.Abs(dth) < dimpleHalfTheta {
					u := math.Abs(dth) / dimpleHalfTheta
					bump := 0.5 * (1.0 + math.Cos(math.Pi*u))
					yt -= dimpleDepth * bump
					if yt < yb+2.0 {
						yt = yb + 2.0
					}
					break
				}
			}
		}
		return yb + dy, yt + dy
	}

	// Hole patch window half-width (tangential) derived from the largest hole opening radius.
	pedHalfWidth := 1.15 * math.Max(kin.HoleOuterEdgeRadius, kin.HoleInnerEdgeRadius)
	baseDThetaAtt := math.Asin(math.Min(0.80, pedHalfWidth/rOut))
	if baseDThetaAtt < 0.008 {
		baseDThetaAtt = 0.008
	}

	// Collect active radial link holes in [0, 2*pi).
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
			if dth*rOut < 3.4*math.Max(kin.HoleOuterEdgeRadius, kin.HoleInnerEdgeRadius) {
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

	// Build a world-anchored angular grid outside socket patches, include exact 2D circular-arc
	// junction/inflection angles, add exact socket patch subdivisions, and adaptively bisect
	// steep/curved non-socket spans so 3D ring caps match the 2D arcs seamlessly across rings.
	nbBaseSteps := max(int(math.Round(360.0/degreeStep)), 72)
	baseStepRad := 2.0 * math.Pi / float64(nbBaseSteps)
	winPad := 0.35 * baseStepRad
	canInsertOutsideSockets := func(th, pad float64) bool {
		if th <= thetaOrigin+pad || th >= thetaOrigin+2.0*math.Pi-pad {
			return false
		}
		for _, s := range sockets {
			if th > s.thetaL-pad && th < s.thetaR+pad {
				return false
			}
		}
		return true
	}

	var baseThetas []float64
	baseThetas = append(baseThetas, thetaOrigin, thetaOrigin+2.0*math.Pi)
	for i := range nbBaseSteps {
		th := normalizeAnglePositive(float64(i)*baseStepRad, thetaOrigin)
		if canInsertOutsideSockets(th, winPad) {
			baseThetas = append(baseThetas, th)
		}
	}

	// Include exact 2D arc-endpoint / inflection local X positions across all radial repetitions.
	arcPad := math.Max(1.5e-3, 0.2*winPad)
	var arcLocalXs []float64
	if plant.GrowthCurve2D != nil {
		if plant.GrowthCurve2D.StartHalfwayArcShapeGrid != nil {
			for _, sa := range plant.GrowthCurve2D.StartHalfwayArcShapeGrid.StartHalfwayArcShapes {
				arcLocalXs = append(arcLocalXs, sa.StartX, sa.EndX)
			}
		}
		if plant.GrowthCurve2D.EndHalfwayArcShapeGrid != nil {
			for _, ea := range plant.GrowthCurve2D.EndHalfwayArcShapeGrid.EndHalfwayArcShapes {
				arcLocalXs = append(arcLocalXs, ea.StartX, ea.EndX)
			}
		}
	}
	if plant.TubeVaseAbstract.TopGrowthCurve2D != nil {
		if plant.TubeVaseAbstract.TopGrowthCurve2D.TopStartHalfwayArcShapeGrid != nil {
			for _, sa := range plant.TubeVaseAbstract.TopGrowthCurve2D.TopStartHalfwayArcShapeGrid.TopStartHalfwayArcShapes {
				arcLocalXs = append(arcLocalXs, sa.StartX, sa.EndX)
			}
		}
		if plant.TubeVaseAbstract.TopGrowthCurve2D.TopEndHalfwayArcShapeGrid != nil {
			for _, ea := range plant.TubeVaseAbstract.TopGrowthCurve2D.TopEndHalfwayArcShapeGrid.TopEndHalfwayArcShapes {
				arcLocalXs = append(arcLocalXs, ea.StartX, ea.EndX)
			}
		}
	}
	for _, lx := range arcLocalXs {
		for rep := range radialReps {
			baseTheta := float64(rep) * 2.0 * math.Pi / float64(radialReps)
			th := normalizeAnglePositive(lx/rIn+thetaOffset+baseTheta, thetaOrigin)
			if canInsertOutsideSockets(th, arcPad) {
				baseThetas = append(baseThetas, th)
			}
		}
	}

	for _, s := range sockets {
		for m := 0; m <= patchGridSubdivs; m++ {
			th := s.thetaL + float64(m)*(s.thetaR-s.thetaL)/float64(patchGridSubdivs)
			baseThetas = append(baseThetas, th)
		}
	}
	if dimpleDepth > 0 && len(peakThetas) > 0 {
		for _, pkRaw := range peakThetas {
			pk := normalizeAnglePositive(pkRaw, thetaOrigin)
			for k := -3; k <= 3; k++ {
				th := normalizeAnglePositive(pk+float64(k)/3.0*dimpleHalfTheta, thetaOrigin)
				if canInsertOutsideSockets(th, winPad) {
					baseThetas = append(baseThetas, th)
				}
			}
		}
	}
	sort.Float64s(baseThetas)
	seedThetas := dedupSortedAngles(baseThetas, 5e-4)

	// Adaptively bisect non-socket angular spans whose chordal sagitta on yBot or yTop exceeds
	// sagittaTol (checking midpoint and quarter-points so steep S-curve inflections are resolved).
	sagittaTol := math.Max(0.005, 4e-5*rIn*degreeStep)
	const minRefineSpanRad = 1.6e-3
	const maxRefineDepth = 5
	isInsideSocketSpan := func(mid float64) bool {
		for _, s := range sockets {
			if mid >= s.thetaL-1e-6 && mid <= s.thetaR+1e-6 {
				return true
			}
		}
		return false
	}
	refinedThetas := make([]float64, 0, len(seedThetas)*2)
	var refineSpan func(t0, yb0, yt0, t1, yb1, yt1 float64, depth int)
	refineSpan = func(t0, yb0, yt0, t1, yb1, yt1 float64, depth int) {
		if depth < maxRefineDepth && t1-t0 >= minRefineSpanRad {
			tm := 0.5 * (t0 + t1)
			ybm, ytm := evalLocalBotTop(tm)
			needsSplit := math.Abs(ybm-0.5*(yb0+yb1)) > sagittaTol || math.Abs(ytm-0.5*(yt0+yt1)) > sagittaTol
			if !needsSplit {
				for _, u := range [2]float64{0.25, 0.75} {
					tu := t0 + u*(t1-t0)
					ybu, ytu := evalLocalBotTop(tu)
					if math.Abs(ybu-(yb0+u*(yb1-yb0))) > sagittaTol || math.Abs(ytu-(yt0+u*(yt1-yt0))) > sagittaTol {
						needsSplit = true
						break
					}
				}
			}
			if needsSplit {
				refineSpan(t0, yb0, yt0, tm, ybm, ytm, depth+1)
				refineSpan(tm, ybm, ytm, t1, yb1, yt1, depth+1)
				return
			}
		}
		refinedThetas = append(refinedThetas, t0)
	}
	if len(seedThetas) >= 2 {
		ybPrev, ytPrev := evalLocalBotTop(seedThetas[0])
		for i := 0; i < len(seedThetas)-1; i++ {
			t0, t1 := seedThetas[i], seedThetas[i+1]
			yb1, yt1 := evalLocalBotTop(t1)
			if isInsideSocketSpan(0.5 * (t0 + t1)) {
				refinedThetas = append(refinedThetas, t0)
			} else {
				refineSpan(t0, ybPrev, ytPrev, t1, yb1, yt1, 0)
			}
			ybPrev, ytPrev = yb1, yt1
		}
		refinedThetas = append(refinedThetas, seedThetas[len(seedThetas)-1])
	} else {
		refinedThetas = seedThetas
	}
	thetas := refinedThetas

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
				}
			}

			// Radial hourglass through-hole for a snap-fit split link, with 45° edge relief chamfers
			// on both the outer and inner openings. The hole is built directly into the ring mesh:
			//   outer wall patch  -> stitched to the outer opening loop (on r = rOut)
			//   bore              -> outer chamfer, outer flare, throat (r = JointR), inner flare, inner chamfer
			//   inner wall patch  -> stitched to the inner opening loop (on r = rIn)
			const V = socketVHalf
			nX, nZ := math.Cos(sock.thetaCenter), math.Sin(sock.thetaCenter)
			tX, tZ := -nZ, nX
			rC := kin.JointR
			if rC <= rIn || rC >= rOut {
				rC = 0.5 * (rIn + rOut)
			}
			throatR := kin.HoleThroatRadius
			chamf := math.Min(kin.HoleChamfer, 0.3*(rOut-rIn))
			tanF := math.Tan(kin.HoleFlareRad)
			outerFaceR := throatR + math.Max(0, rOut-chamf-rC)*tanF
			innerFaceR := throatR + math.Max(0, rC-chamf-rIn)*tanF

			// Fit the openings inside the patch window (vertical band and angular window)
			// while keeping the hole centered at sock.yCenter across bottom, middle, and top rings.
			// Measure perpendicular 2D clearance in unrolled cylinder coordinates (tc, y) from the hole
			// center (0, sock.yCenter) to the actual sloping top and bottom patch polylines (outT/inT, outB/inB),
			// rather than comparing sock.yCenter against min_m(outT[m].Y) at the far patch corners.
			bandSpan := maxPatchTopY - minPatchBotY
			if kin.VertThickness > 0 && kin.VertThickness < bandSpan {
				bandSpan = kin.VertThickness
			}
			marginY := math.Max(0.55, math.Min(1.0, 0.05*bandSpan))

			ptSegDist2D := func(px, py, ax, ay, bx, by float64) float64 {
				dx, dySeg := bx-ax, by-ay
				l2 := dx*dx + dySeg*dySeg
				if l2 <= 1e-12 {
					return math.Hypot(px-ax, py-ay)
				}
				t := ((px-ax)*dx + (py-ay)*dySeg) / l2
				if t < 0 {
					t = 0
				} else if t > 1 {
					t = 1
				}
				return math.Hypot(px-(ax+t*dx), py-(ay+t*dySeg))
			}

			rMid := 0.5 * (rIn + rOut)
			centerInsideBand := sock.yCenter > outB[M/2][1]+marginY && sock.yCenter < outT[M/2][1]-marginY
			availPerpR := math.MaxFloat64
			if centerInsideBand {
				for m := 0; m < M; m++ {
					idx0 := sock.startIdx + m
					idx1 := sock.startIdx + m + 1
					x0 := (thetas[idx0] - sock.thetaCenter) * rMid
					x1 := (thetas[idx1] - sock.thetaCenter) * rMid
					dT := ptSegDist2D(0, sock.yCenter, x0, outT[m][1], x1, outT[m+1][1]) - marginY
					dB := ptSegDist2D(0, sock.yCenter, x0, outB[m][1], x1, outB[m+1][1]) - marginY
					if dT < availPerpR {
						availPerpR = dT
					}
					if dB < availPerpR {
						availPerpR = dB
					}
				}
			}
			if !centerInsideBand {
				availPerpR = 0
			}

			availHalfH := availPerpR
			if availHalfH <= 0.5 {
				availHalfH = 0.5*(maxPatchTopY-minPatchBotY) - marginY
			}
			halfAng := 0.5 * (sock.thetaR - sock.thetaL)
			maxEdge := math.Min(availHalfH, 0.82*math.Min(rOut*math.Sin(halfAng), rIn*math.Sin(halfAng)))
			if e := math.Max(outerFaceR, innerFaceR) + chamf; e > maxEdge && e > 0 {
				s := math.Max(0.05, maxEdge/e)
				throatR *= s
				outerFaceR *= s
				innerFaceR *= s
				chamf *= s
			}
			outerEdgeR := outerFaceR + chamf
			innerEdgeR := innerFaceR + chamf
			maxEdgeR := math.Max(outerEdgeR, innerEdgeR)
			yC := sock.yCenter
			if availPerpR <= 0.5 {
				yLo := minPatchBotY + marginY + maxEdgeR
				yHi := maxPatchTopY - marginY - maxEdgeR
				if yLo <= yHi {
					yC = math.Max(yLo, math.Min(yHi, yC))
				} else {
					yC = 0.5 * (minPatchBotY + maxPatchTopY)
				}
			}

			// Loop angles matching the 32-point rectangular patch boundary ordering:
			//   0..7:   Right edge going UP
			//   8..15:  Top edge going LEFT
			//   16..23: Left edge going DOWN
			//   24..31: Bottom edge going RIGHT
			const sideHalfSegs = V
			totalFootPts := 2*M + 4*sideHalfSegs
			loopAngles := make([]float64, 0, totalFootPts)
			for iv := 0; iv < 2*V; iv++ {
				loopAngles = append(loopAngles, math.Atan2(-1.0+2.0*float64(iv)/float64(2*V), 1.0))
			}
			for m := 0; m < M; m++ {
				loopAngles = append(loopAngles, math.Atan2(1.0, 1.0-2.0*float64(m)/float64(M)))
			}
			for s := 0; s < 2*V; s++ {
				loopAngles = append(loopAngles, math.Atan2(1.0-2.0*float64(s)/float64(2*V), -1.0))
			}
			for m := 0; m < M; m++ {
				loopAngles = append(loopAngles, math.Atan2(-1.0, -1.0+2.0*float64(m)/float64(M)))
			}

			// holeLoop returns the loop of radius rho around the radial hole axis, lying exactly on the cylinder r = rr.
			holeLoop := func(rr, rho float64) [][3]float64 {
				loop := make([][3]float64, totalFootPts)
				for p, phi := range loopAngles {
					tc := rho * math.Cos(phi)
					yv := yC + rho*math.Sin(phi)
					rN := math.Sqrt(math.Max(1e-9, rr*rr-tc*tc))
					loop[p] = [3]float64{rN*nX + tc*tX, yv, rN*nZ + tc*tZ}
				}
				return loop
			}
			oOut := holeLoop(rOut, outerEdgeR)
			iIn := holeLoop(rIn, innerEdgeR)
			var boreLoops [][][3]float64
			if kin.IsDyneemaCord {
				// Smooth 3-step quarter-circle fillet of radius `chamf` (1.0-1.5 mm) on both inner
				// and outer openings transitioning tangentially into a straight cylindrical bore
				// (default Ø 3.2 mm) so braided Dyneema cord never snags or frays on sharp edges.
				const a1 = math.Pi / 6.0
				const a2 = math.Pi / 3.0
				boreLoops = [][][3]float64{
					oOut,
					holeLoop(rOut-chamf*(1.0-math.Cos(a1)), throatR+chamf*(1.0-math.Sin(a1))),
					holeLoop(rOut-chamf*(1.0-math.Cos(a2)), throatR+chamf*(1.0-math.Sin(a2))),
					holeLoop(rOut-chamf, throatR),
					holeLoop(rIn+chamf, throatR),
					holeLoop(rIn+chamf*(1.0-math.Cos(a2)), throatR+chamf*(1.0-math.Sin(a2))),
					holeLoop(rIn+chamf*(1.0-math.Cos(a1)), throatR+chamf*(1.0-math.Sin(a1))),
					iIn,
				}
			} else {
				boreLoops = [][][3]float64{
					oOut,
					holeLoop(rOut-chamf, outerFaceR),
					holeLoop(rC, throatR),
					holeLoop(rIn+chamf, innerFaceR),
					iIn,
				}
			}

			idxRightStart := 0
			idxTopRight := 2 * sideHalfSegs
			idxTopLeft := idxTopRight + M
			idxBotLeft := idxTopLeft + 2*sideHalfSegs
			cIdx := func(p int) int {
				return ((p % totalFootPts) + totalFootPts) % totalFootPts
			}
			boundaryCol := func(r float64, cIdx int, pBot, pTop [3]float64) [][3]float64 {
				col := [][3]float64{pBot}
				cBot, cTop := pBot[1], pTop[1]
				if !splitB && isBotBifurc[cIdx] && yHBArr[cIdx] > cBot+1e-5 && yHBArr[cIdx] < cTop-1e-5 {
					col = append(col, ptAt(r, cIdx, yHBArr[cIdx]))
				}
				if !splitT && isTopBifurc[cIdx] && yHTArr[cIdx] > col[len(col)-1][1]+1e-5 && yHTArr[cIdx] < cTop-1e-5 {
					col = append(col, ptAt(r, cIdx, yHTArr[cIdx]))
				}
				col = append(col, pTop)
				return col
			}

			// stitchPatch stitches the cylinder patch [thetaL, thetaR] x [bottom, top] at radius r to the
			// opening loop. tri receives (a, b, c) counter-clockwise in (theta, y).
			triSignedArea2D := func(a, b, c [3]float64) float64 {
				ta := a[0]*tX + a[2]*tZ
				tb := b[0]*tX + b[2]*tZ
				tc := c[0]*tX + c[2]*tZ
				return (tb-ta)*(c[1]-a[1]) - (b[1]-a[1])*(tc-ta)
			}
			stitchPatch := func(r float64, pB, pT, loop [][3]float64, tri func(a, b, c [3]float64)) {
				for m := range M {
					c0 := cIdx(idxTopLeft - m)
					c1 := cIdx(idxTopLeft - (m + 1))
					minOpt1 := math.Min(triSignedArea2D(loop[c0], loop[c1], pT[m]), triSignedArea2D(pT[m], loop[c1], pT[m+1]))
					minOpt2 := math.Min(triSignedArea2D(loop[c0], loop[c1], pT[m+1]), triSignedArea2D(loop[c0], pT[m+1], pT[m]))
					if minOpt2 > minOpt1 {
						tri(loop[c0], loop[c1], pT[m+1])
						tri(loop[c0], pT[m+1], pT[m])
					} else {
						tri(loop[c0], loop[c1], pT[m])
						tri(pT[m], loop[c1], pT[m+1])
					}
				}
				for m := range M {
					c0 := cIdx(idxBotLeft + m)
					c1 := cIdx(idxBotLeft + m + 1)
					minOpt1 := math.Min(triSignedArea2D(pB[m], pB[m+1], loop[c0]), triSignedArea2D(loop[c0], pB[m+1], loop[c1]))
					minOpt2 := math.Min(triSignedArea2D(pB[m], pB[m+1], loop[c1]), triSignedArea2D(pB[m], loop[c1], loop[c0]))
					if minOpt2 > minOpt1 {
						tri(pB[m], pB[m+1], loop[c1])
						tri(pB[m], loop[c1], loop[c0])
					} else {
						tri(pB[m], pB[m+1], loop[c0])
						tri(loop[c0], pB[m+1], loop[c1])
					}
				}
				idxRightMid := idxRightStart + sideHalfSegs
				rightCol := boundaryCol(r, sock.endIdx, pB[M], pT[M])
				for k := 0; k < len(rightCol)-1; k++ {
					tri(rightCol[k], rightCol[k+1], loop[idxRightMid])
				}
				for s := range sideHalfSegs {
					tri(pB[M], loop[cIdx(idxRightStart+s+1)], loop[cIdx(idxRightStart+s)])
				}
				for s := sideHalfSegs; s < 2*sideHalfSegs; s++ {
					tri(pT[M], loop[cIdx(idxRightStart+s+1)], loop[cIdx(idxRightStart+s)])
				}
				idxLeftMid := idxTopLeft + sideHalfSegs
				leftCol := boundaryCol(r, sock.startIdx, pB[0], pT[0])
				for k := len(leftCol) - 1; k > 0; k-- {
					tri(leftCol[k], leftCol[k-1], loop[idxLeftMid])
				}
				for s := range sideHalfSegs {
					tri(pT[0], loop[cIdx(idxTopLeft+s+1)], loop[cIdx(idxTopLeft+s)])
				}
				for s := sideHalfSegs; s < 2*sideHalfSegs; s++ {
					tri(pB[0], loop[cIdx(idxTopLeft+s+1)], loop[cIdx(idxTopLeft+s)])
				}
			}

			// Outer wall: (a, b, c) CCW in (theta, y) -> (a, c, b) has outward +r normal.
			stitchPatch(rOut, outB, outT, oOut, func(a, b, c [3]float64) {
				emitNonDegen(TelescopicFacetOuter, a, c, b)
			})
			// Inner wall: (a, b, c) CCW in (theta, y) has the inner-wall normal pointing toward the axis.
			stitchPatch(rIn, inB, inT, iIn, func(a, b, c [3]float64) {
				emitNonDegen(TelescopicFacetInner, a, b, c)
			})

			// Bore (chamfers + hourglass flare + throat), normals pointing toward the hole axis.
			for k := 0; k+1 < len(boreLoops); k++ {
				X := boreLoops[k]
				Y := boreLoops[k+1]
				for p := range totalFootPts {
					p1 := (p + 1) % totalFootPts
					emitNonDegen(TelescopicFacetSocket, X[p], Y[p], X[p1])
					emitNonDegen(TelescopicFacetSocket, X[p1], Y[p], Y[p1])
				}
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
