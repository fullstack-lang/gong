package models

import (
	"math"
)

// TubeVaseLayerConfig describes the horizontal offset, vertical elevation shift,
// and cylindrical rotation angle (in radians) of one stacked ring in a TubeVase.
type TubeVaseLayerConfig struct {
	Index       int
	DX          float64
	DY          float64
	ThetaOffset float64
}

// TubeVaseVoidLamp describes a spherical white luminaire placed at one phyllotactic void
// between consecutive stacked rings (LayerIndex and LayerIndex+1) of a TubeVase:
//   - Located inside the suspension (CenterRadius <= InnerRadius) along the radial ray
//     (AxisX, 0, AxisZ) = (cos ThetaCenter, 0, sin ThetaCenter) at elevation YCenter.
//   - Sized with SphereDiameter = VoidLampDiameter * (2 * VoidInscribedRadius) (a bit bigger
//     than the void opening when VoidLampDiameter > 1.0) and pushed outward until the sphere
//     rests tangentially against the inner edges/walls of the surrounding rings without penetrating them.
type TubeVaseVoidLamp struct {
	LayerIndex int
	VoidIndex  int

	ThetaCenter float64 // radians in [0, 2*pi)
	YCenter     float64 // mm (elevation in Three.js Y-up coordinates)

	// Outward unit radial vector from tube axis (0, YCenter, 0) through the void center.
	AxisX float64
	AxisY float64
	AxisZ float64

	VoidHeight          float64 // mm (vertical opening at ThetaCenter)
	VoidAngularSpan     float64 // radians (full angular opening of the void)
	VoidInscribedRadius float64 // mm (largest 3D sphere radius at the inner void center clearing all rings)

	InnerRadius    float64 // mm (tube interior radius R_in = globalR)
	OuterRadius    float64 // mm (tube exterior radius R_out = globalR + radialThickness)
	SphereRadius   float64 // mm (0.5 * SphereDiameter)
	SphereDiameter float64 // mm (spherical white lamp diameter)
	CenterRadius   float64 // mm (radial distance of sphere center from tube axis, <= InnerRadius)
	CenterX        float64 // mm (Three.js X = CenterRadius * cos ThetaCenter)
	CenterY        float64 // mm (Three.js Y = YCenter)
	CenterZ        float64 // mm (Three.js Z = CenterRadius * sin ThetaCenter)
}

// TubeVaseLampMesh holds explicit 3D vertices and triangle indices (0-based, outward normals)
// in Three.js Y-up coordinates (mm) for a single spherical white void lamp.
type TubeVaseLampMesh struct {
	GlassVerts   [][3]float64
	GlassFaces   [][3]int
	HousingVerts [][3]float64
	HousingFaces [][3]int
}

func posMod2Pi(a float64) float64 {
	const twoPi = 2.0 * math.Pi
	m := math.Mod(a, twoPi)
	if m < 0 {
		m += twoPi
	}
	return m
}

// ComputeTubeVaseResampledBaseCurves samples the TubeVase 2D growth curves onto the 3D cylinder
// of radius globalR and resamples bottom and top curves at 0.5-degree intervals.
func ComputeTubeVaseResampledBaseCurves(plant *PlantAbstract) (globalR, radialThickness float64, resampledBottom, resampledTop []vector3, ok bool) {
	if plant == nil || plant.TubeVaseAbstract == nil {
		return 0, 0, nil, nil, false
	}
	vase := plant.TubeVaseAbstract
	radialRepetitions := max(vase.RadialRepetitions, 1)
	sideLength := plant.RhombusSideLength
	if sideLength <= 0 {
		sideLength = 200.0
	}

	radialThickness = 5.0
	if vase.RelativeRadialThickness*sideLength > 0 {
		radialThickness = vase.RelativeRadialThickness * sideLength
	}

	circumference := 10.0
	if plant.RhombusStuff != nil && plant.RhombusStuff.PlantCircumferenceShape != nil && plant.RhombusStuff.PlantCircumferenceShape.Length > 0 {
		circumference = plant.RhombusStuff.PlantCircumferenceShape.Length
	} else if plant.PerpendicularVectorGrid != nil && len(plant.PerpendicularVectorGrid.PerpendicularVectors) > 0 {
		pGrid := plant.PerpendicularVectorGrid
		first := pGrid.PerpendicularVectors[0]
		last := pGrid.PerpendicularVectors[len(pGrid.PerpendicularVectors)-1]
		circumference = last.StartX - first.StartX
	}
	if circumference <= 0 {
		circumference = 10.0
	}
	globalR = circumference * float64(radialRepetitions) / (2.0 * math.Pi)
	if globalR <= 0 {
		return 0, 0, nil, nil, false
	}

	if plant.GrowthCurve2D == nil || vase.TopGrowthCurve2D == nil ||
		plant.GrowthCurve2D.StartHalfwayArcShapeGrid == nil ||
		vase.TopGrowthCurve2D.TopStartHalfwayArcShapeGrid == nil ||
		len(plant.GrowthCurve2D.StartHalfwayArcShapeGrid.StartHalfwayArcShapes) == 0 ||
		len(vase.TopGrowthCurve2D.TopStartHalfwayArcShapeGrid.TopStartHalfwayArcShapes) == 0 {
		return 0, 0, nil, nil, false
	}

	gc := plant.GrowthCurve2D
	tgc := vase.TopGrowthCurve2D
	startArcs := gc.StartHalfwayArcShapeGrid.StartHalfwayArcShapes
	var endArcs []*EndHalfwayArcShape
	if gc.EndHalfwayArcShapeGrid != nil {
		endArcs = gc.EndHalfwayArcShapeGrid.EndHalfwayArcShapes
	}
	topStartArcs := tgc.TopStartHalfwayArcShapeGrid.TopStartHalfwayArcShapes
	var topEndArcs []*TopEndHalfwayArcShape
	if tgc.TopEndHalfwayArcShapeGrid != nil {
		topEndArcs = tgc.TopEndHalfwayArcShapeGrid.TopEndHalfwayArcShapes
	}

	var curvePoints, topCurvePoints []vector3
	appendArcPts := func(targetCurve *[]vector3, x1, y1, x2, y2, r float64, sweepFlag bool, largeArcFlag bool) {
		cx, cy, rad := computeArcCenterFromEndpoints(x1, y1, x2, y2, r, sweepFlag, largeArcFlag)
		startAngle := math.Atan2(y1-cy, x1-cx)
		endAngle := math.Atan2(y2-cy, x2-cx)
		if sweepFlag {
			for endAngle < startAngle {
				endAngle += 2.0 * math.Pi
			}
		} else {
			for endAngle > startAngle {
				endAngle -= 2.0 * math.Pi
			}
		}
		const steps = 50
		for i := 0; i <= steps; i++ {
			if i == 0 && len(*targetCurve) > 0 {
				continue
			}
			t := float64(i) / float64(steps)
			angle := startAngle + t*(endAngle-startAngle)
			x2d := cx + rad*math.Cos(angle)
			y2d := cy + rad*math.Sin(angle)
			theta := x2d / globalR
			*targetCurve = append(*targetCurve, vector3{
				X: globalR * math.Cos(theta),
				Y: y2d,
				Z: globalR * math.Sin(theta),
			})
		}
	}

	for i := range startArcs {
		sa := startArcs[i]
		appendArcPts(&curvePoints, sa.StartX, sa.StartY, sa.EndX, sa.EndY, sa.RadiusX, !sa.SweepFlag, sa.LargeArcFlag)
		if i < len(endArcs) {
			ea := endArcs[i]
			appendArcPts(&curvePoints, ea.StartX, ea.StartY, ea.EndX, ea.EndY, ea.RadiusX, !ea.SweepFlag, ea.LargeArcFlag)
		}
	}
	for i := range topStartArcs {
		tsa := topStartArcs[i]
		appendArcPts(&topCurvePoints, tsa.StartX, tsa.StartY, tsa.EndX, tsa.EndY, tsa.RadiusX, !tsa.SweepFlag, tsa.LargeArcFlag)
		if i < len(topEndArcs) {
			ea := topEndArcs[i]
			appendArcPts(&topCurvePoints, ea.StartX, ea.StartY, ea.EndX, ea.EndY, ea.RadiusX, !ea.SweepFlag, ea.LargeArcFlag)
		}
	}

	if len(curvePoints) < 2 || len(topCurvePoints) < 2 {
		return 0, 0, nil, nil, false
	}

	targetAngles, anglesBottom, bottomPoints, anglesTop, topPoints := getTargetAnglesSTL(curvePoints, topCurvePoints, 0.5, radialRepetitions)
	expectedDegrees := 360.0 / float64(radialRepetitions)
	resampledBottom = resampleCurveAtAnglesSTL(anglesBottom, bottomPoints, targetAngles, expectedDegrees)
	resampledTop = resampleCurveAtAnglesSTL(anglesTop, topPoints, targetAngles, expectedDegrees)
	if len(resampledBottom) < 3 || len(resampledTop) < 3 {
		return 0, 0, nil, nil, false
	}
	return globalR, radialThickness, resampledBottom, resampledTop, true
}

// ComputeTubeVaseResampledRingCurves returns per-ring resampled 3D bottom and top curves
// on the cylinder of radius globalR for rings h = 0 .. max(plant.StackHeight, 1)-1.
// When variable vertical thickness is inactive, all rings share Ring 0's resampled curves.
func ComputeTubeVaseResampledRingCurves(plant *PlantAbstract) (globalR, radialThickness float64, ringBottoms, ringTops [][]vector3, ok bool) {
	globalR, radialThickness, resBot0, resTop0, ok := ComputeTubeVaseResampledBaseCurves(plant)
	if !ok {
		return 0, 0, nil, nil, false
	}
	ringCount := max(plant.StackHeight, 1)
	ringBottoms = make([][]vector3, ringCount)
	ringTops = make([][]vector3, ringCount)
	ringBottoms[0] = resBot0
	ringTops[0] = resTop0

	if !IsTubeVaseVariableVerticalThicknessActive(plant) || plant.PerpendicularVectorGrid == nil {
		for h := 1; h < ringCount; h++ {
			ringBottoms[h] = resBot0
			ringTops[h] = resTop0
		}
		return globalR, radialThickness, ringBottoms, ringTops, true
	}

	radialRepetitions := max(plant.TubeVaseAbstract.RadialRepetitions, 1)
	expectedDegrees := 360.0 / float64(radialRepetitions)
	radInterval := 0.5 * math.Pi / 180.0
	nbPoints := int(math.Round(expectedDegrees / 0.5))
	targetAngles := make([]float64, nbPoints+1)
	for i := 0; i <= nbPoints; i++ {
		targetAngles[i] = float64(i) * radInterval
	}

	appendArcPts := func(targetCurve *[]vector3, x1, y1, x2, y2, r float64, sweepFlag bool, largeArcFlag bool) {
		cx, cy, rad := computeArcCenterFromEndpoints(x1, y1, x2, y2, r, sweepFlag, largeArcFlag)
		startAngle := math.Atan2(y1-cy, x1-cx)
		endAngle := math.Atan2(y2-cy, x2-cx)
		if sweepFlag {
			for endAngle < startAngle {
				endAngle += 2.0 * math.Pi
			}
		} else {
			for endAngle > startAngle {
				endAngle -= 2.0 * math.Pi
			}
		}
		const steps = 50
		for i := 0; i <= steps; i++ {
			if i == 0 && len(*targetCurve) > 0 {
				continue
			}
			t := float64(i) / float64(steps)
			angle := startAngle + t*(endAngle-startAngle)
			x2d := cx + rad*math.Cos(angle)
			y2d := cy + rad*math.Sin(angle)
			theta := x2d / globalR
			*targetCurve = append(*targetCurve, vector3{
				X: globalR * math.Cos(theta),
				Y: y2d,
				Z: globalR * math.Sin(theta),
			})
		}
	}

	for h := 1; h < ringCount; h++ {
		botStart, botEnd, topStart, topEnd := ComputeTubeVaseHalfwayArcsForThickness(
			plant.PerpendicularVectorGrid,
			TubeVaseRingVerticalThickness(plant, h),
		)
		if len(botStart) == 0 || len(topStart) == 0 {
			ringBottoms[h] = resBot0
			ringTops[h] = resTop0
			continue
		}
		var curvePoints, topCurvePoints []vector3
		for i := range botStart {
			sa := botStart[i]
			appendArcPts(&curvePoints, sa.StartX, sa.StartY, sa.EndX, sa.EndY, sa.RadiusX, !sa.SweepFlag, sa.LargeArcFlag)
			if i < len(botEnd) {
				ea := botEnd[i]
				appendArcPts(&curvePoints, ea.StartX, ea.StartY, ea.EndX, ea.EndY, ea.RadiusX, !ea.SweepFlag, ea.LargeArcFlag)
			}
		}
		for i := range topStart {
			tsa := topStart[i]
			appendArcPts(&topCurvePoints, tsa.StartX, tsa.StartY, tsa.EndX, tsa.EndY, tsa.RadiusX, !tsa.SweepFlag, tsa.LargeArcFlag)
			if i < len(topEnd) {
				ea := topEnd[i]
				appendArcPts(&topCurvePoints, ea.StartX, ea.StartY, ea.EndX, ea.EndY, ea.RadiusX, !ea.SweepFlag, ea.LargeArcFlag)
			}
		}
		anglesBottom, bottomPoints := unwrapAnglesSTL(curvePoints)
		anglesTop, topPoints := unwrapAnglesSTL(topCurvePoints)
		rb := resampleCurveAtAnglesSTL(anglesBottom, bottomPoints, targetAngles, expectedDegrees)
		rt := resampleCurveAtAnglesSTL(anglesTop, topPoints, targetAngles, expectedDegrees)
		if len(rb) == len(resBot0) && len(rt) == len(resTop0) {
			ringBottoms[h] = rb
			ringTops[h] = rt
		} else {
			ringBottoms[h] = resBot0
			ringTops[h] = resTop0
		}
	}

	return globalR, radialThickness, ringBottoms, ringTops, true
}

// ComputeTubeVaseActiveLayerConfigs returns the active stacked ring configurations for a TubeVase
// according to the checked 3D diagram (defaulting to the partially rotated stack).
func ComputeTubeVaseActiveLayerConfigs(plant *PlantAbstract, checkedDiagram *TubeVase3DDiagram, globalR float64) []TubeVaseLayerConfig {
	if plant == nil || plant.TubeVaseAbstract == nil || globalR <= 0 {
		return nil
	}
	vase := plant.TubeVaseAbstract
	sideLength := plant.RhombusSideLength
	if sideLength <= 0 {
		sideLength = 200.0
	}
	stackHeight := max(plant.StackHeight, 1)

	computePartiallyRotatedStack := func() []TubeVaseLayerConfig {
		numSteps := stackHeight - 1
		dxs := make([]float64, stackHeight)
		dys := make([]float64, stackHeight)
		if numSteps > 0 {
			totalProgress := vase.RotationRatio * float64(numSteps)
			var cumDX, cumDY float64
			for k := 1; k <= numSteps; k++ {
				var rK float64
				kFloat := float64(numSteps - k + 1)
				if totalProgress >= kFloat {
					rK = 1.0
				} else if totalProgress <= kFloat-1.0 {
					rK = 0.0
				} else {
					rK = totalProgress - (kFloat - 1.0)
				}
				stepDX, stepDY, _ := ComputePartiallyGrowthCurveDYForStep(plant, k-1, k, rK)
				cumDX += stepDX
				cumDY += stepDY
				dxs[k] = cumDX
				dys[k] = cumDY
			}
		}
		out := make([]TubeVaseLayerConfig, 0, stackHeight)
		for h := range stackHeight {
			dx := dxs[h]
			dy := dys[h]
			out = append(out, TubeVaseLayerConfig{Index: h, DX: dx, DY: dy, ThetaOffset: dx / globalR})
		}
		return out
	}

	computeTorusStack := func() []TubeVaseLayerConfig {
		if IsTubeVaseVariableVerticalThicknessActive(plant) {
			out := make([]TubeVaseLayerConfig, 0, stackHeight)
			var cumDX, cumDY float64
			out = append(out, TubeVaseLayerConfig{Index: 0, DX: 0, DY: 0, ThetaOffset: 0})
			for h := 1; h < stackHeight; h++ {
				stepDX, stepDY, _ := ComputePartiallyGrowthCurveDYForStep(plant, h-1, h, 1.0)
				cumDX += stepDX
				cumDY += stepDY
				out = append(out, TubeVaseLayerConfig{Index: h, DX: cumDX, DY: cumDY, ThetaOffset: cumDX / globalR})
			}
			return out
		}
		var growthVectorX, growthVectorY float64
		if plant.GrowthVectorShape != nil {
			growthVectorX = plant.GrowthVectorShape.X
			growthVectorY = plant.GrowthVectorShape.Y
		}
		var vx, vy float64
		if plant.PerpendicularVectorGrid != nil && len(plant.PerpendicularVectorGrid.PerpendicularVectors) > 0 {
			vFirst := plant.PerpendicularVectorGrid.PerpendicularVectors[0]
			vx = vFirst.EndX - vFirst.StartX
			vy = vFirst.EndY - vFirst.StartY
			vLen := math.Hypot(vx, vy)
			if vLen == 0 {
				vLen = 1
			}
			vx, vy = vx/vLen, vy/vLen
		}
		verticalThickness := vase.RelativeVerticalThickness * sideLength
		rotatedSeparation := vase.RelativeRotatedTorusSeparation * sideLength

		out := make([]TubeVaseLayerConfig, 0, stackHeight)
		for h := range stackHeight {
			dx := float64(h)*growthVectorX + float64(h)*verticalThickness*vx
			dy := float64(h)*growthVectorY + float64(h)*verticalThickness*vy + float64(h)*rotatedSeparation
			out = append(out, TubeVaseLayerConfig{Index: h, DX: dx, DY: dy, ThetaOffset: dx / globalR})
		}
		return out
	}

	if checkedDiagram != nil {
		if !checkedDiagram.IsHiddenStackOfPartiallyRotatedTorusShape {
			return computePartiallyRotatedStack()
		}
		if !checkedDiagram.IsHiddenTorusStackShape {
			return computeTorusStack()
		}
		if !checkedDiagram.IsHiddenVerticalTorusStackShape {
			out := make([]TubeVaseLayerConfig, 0, stackHeight)
			for h := range stackHeight {
				dy := float64(h) * vase.RelativeCuttedStackFloorHeight * sideLength
				out = append(out, TubeVaseLayerConfig{Index: h, DX: 0, DY: dy, ThetaOffset: 0})
			}
			return out
		}
		if !checkedDiagram.IsHiddenPartiallyRotatedTorusShape {
			dx, dy, _ := ComputePartiallyGrowthCurveDY(plant)
			return []TubeVaseLayerConfig{
				{Index: 0, DX: 0, DY: 0, ThetaOffset: 0},
				{Index: 1, DX: dx, DY: dy, ThetaOffset: dx / globalR},
			}
		}
	}
	return computePartiallyRotatedStack()
}

// ComputeTubeVaseVoidLamps detects every phyllotactic void opening between consecutive
// stacked rings of a TubeVase and computes the spherical white lamp nestled inside the
// suspension tangentially against the inner edges of the rings at each void.
func ComputeTubeVaseVoidLamps(plant *PlantAbstract, checkedDiagram *TubeVase3DDiagram) []TubeVaseVoidLamp {
	if plant == nil || plant.PlantType != Suspension || plant.TubeVaseAbstract == nil {
		return nil
	}
	globalR, radialThickness, ringBots, ringTops, ok := ComputeTubeVaseResampledRingCurves(plant)
	if !ok {
		return nil
	}
	layerConfigs := ComputeTubeVaseActiveLayerConfigs(plant, checkedDiagram, globalR)
	diamRatio := plant.TubeVaseAbstract.VoidLampDiameter
	if diamRatio <= 0 {
		diamRatio = DefaultTubeVaseVoidLampDiameter
	}
	return ComputeTubeVaseVoidLampsFromRingCurves(
		max(plant.TubeVaseAbstract.RadialRepetitions, 1),
		globalR,
		radialThickness,
		ringBots,
		ringTops,
		layerConfigs,
		diamRatio,
	)
}

// ComputeTubeVaseVoidLampsFromCurves computes all spherical white void lamps directly from the
// resampled base curves, layer configurations, and lamp-to-void diameter ratio.
func ComputeTubeVaseVoidLampsFromCurves(
	radialRepetitions int,
	globalR float64,
	radialThickness float64,
	resampledBottom []vector3,
	resampledTop []vector3,
	layerConfigs []TubeVaseLayerConfig,
	lampDiameterRatio ...float64,
) []TubeVaseVoidLamp {
	if len(resampledBottom) == 0 || len(resampledTop) == 0 {
		return nil
	}
	return ComputeTubeVaseVoidLampsFromRingCurves(
		radialRepetitions,
		globalR,
		radialThickness,
		[][]vector3{resampledBottom},
		[][]vector3{resampledTop},
		layerConfigs,
		lampDiameterRatio...,
	)
}

// ComputeTubeVaseVoidLampsFromRingCurves computes all spherical white void lamps from per-ring
// resampled bottom and top curves, layer configurations, and lamp-to-void diameter ratio.
func ComputeTubeVaseVoidLampsFromRingCurves(
	radialRepetitions int,
	globalR float64,
	radialThickness float64,
	ringBottoms [][]vector3,
	ringTops [][]vector3,
	layerConfigs []TubeVaseLayerConfig,
	lampDiameterRatio ...float64,
) []TubeVaseVoidLamp {
	if len(layerConfigs) < 2 || globalR <= 0 || len(ringBottoms) == 0 || len(ringTops) == 0 {
		return nil
	}
	diamRatio := DefaultTubeVaseVoidLampDiameter
	if len(lampDiameterRatio) > 0 && lampDiameterRatio[0] > 0 {
		diamRatio = lampDiameterRatio[0]
	}

	reps := max(radialRepetitions, 1)
	nBase := min(len(ringBottoms[0]), len(ringTops[0]))
	for h := range min(len(ringBottoms), len(ringTops)) {
		nBase = min(nBase, len(ringBottoms[h]), len(ringTops[h]))
	}
	if nBase < 3 {
		return nil
	}

	ptsPerRep := nBase - 1
	if ptsPerRep < 2 {
		ptsPerRep = nBase
	}
	M := ptsPerRep * reps

	buildPeriodicRingY := func(src []vector3) []float64 {
		ys := make([]float64, M)
		for k := range reps {
			for i := range ptsPerRep {
				ys[k*ptsPerRep+i] = src[i].Y
			}
		}
		return ys
	}

	numLayers := len(layerConfigs)
	layerBotY := make([][]float64, numLayers)
	layerTopY := make([][]float64, numLayers)
	for idx, cfg := range layerConfigs {
		bIdx := min(max(cfg.Index, 0), len(ringBottoms)-1)
		tIdx := min(max(cfg.Index, 0), len(ringTops)-1)
		layerBotY[idx] = buildPeriodicRingY(ringBottoms[bIdx])
		layerTopY[idx] = buildPeriodicRingY(ringTops[tIdx])
	}

	evalPeriodicY := func(ringY []float64, thetaRad, thetaOffset, dy float64) float64 {
		rel := posMod2Pi(thetaRad - thetaOffset)
		f := (rel / (2.0 * math.Pi)) * float64(M)
		i0 := int(math.Floor(f)) % M
		if i0 < 0 {
			i0 += M
		}
		i1 := (i0 + 1) % M
		frac := f - math.Floor(f)
		return (1.0-frac)*ringY[i0] + frac*ringY[i1] + dy
	}

	innerR := globalR
	outerR := globalR + radialThickness

	var lamps []TubeVaseVoidLamp
	gaps := make([]float64, M)

	for h := 0; h < len(layerConfigs)-1; h++ {
		lowCfg := layerConfigs[h]
		highCfg := layerConfigs[h+1]

		minGap := math.MaxFloat64
		maxGap := -math.MaxFloat64
		minIdx := 0

		for j := range M {
			th := 2.0 * math.Pi * float64(j) / float64(M)
			yLow := evalPeriodicY(layerTopY[h], th, lowCfg.ThetaOffset, lowCfg.DY)
			yHigh := evalPeriodicY(layerBotY[h+1], th, highCfg.ThetaOffset, highCfg.DY)
			g := yHigh - yLow
			gaps[j] = g
			if g < minGap {
				minGap = g
				minIdx = j
			}
			if g > maxGap {
				maxGap = g
			}
		}

		if maxGap-minGap <= 0.15 || maxGap <= 0.30 {
			continue
		}

		thresh := minGap + math.Max(0.06, 0.035*(maxGap-minGap))
		inRun := false
		runStart := 0
		voidIdx := 0

		flushRun := func(sOff, eOff int) {
			runLen := eOff - sOff + 1
			if runLen < 2 {
				return
			}
			bestOff := sOff
			bestGap := -math.MaxFloat64
			for off := sOff; off <= eOff; off++ {
				j := (minIdx + off) % M
				if gaps[j] > bestGap {
					bestGap = gaps[j]
					bestOff = off
				}
			}
			if bestGap-minGap < 0.25*(maxGap-minGap) || bestGap < 0.40 {
				return
			}

			jPeak := (minIdx + bestOff) % M
			gPrev := gaps[(jPeak+M-1)%M]
			gCurr := gaps[jPeak]
			gNext := gaps[(jPeak+1)%M]
			denom := gPrev - 2.0*gCurr + gNext
			sub := 0.0
			if math.Abs(denom) > 1e-9 {
				sub = 0.5 * (gPrev - gNext) / denom
				sub = math.Max(-0.5, math.Min(0.5, sub))
			}

			thetaCenter := posMod2Pi((float64(jPeak) + sub) * 2.0 * math.Pi / float64(M))
			yLowC := evalPeriodicY(layerTopY[h], thetaCenter, lowCfg.ThetaOffset, lowCfg.DY)
			yHighC := evalPeriodicY(layerBotY[h+1], thetaCenter, highCfg.ThetaOffset, highCfg.DY)
			voidH := yHighC - yLowC
			if voidH <= 0.35 {
				return
			}
			yCenter := 0.5 * (yLowC + yHighC)
			voidSpanRad := float64(runLen) * 2.0 * math.Pi / float64(M)

			// 1. Measure exact 3D inscribed void opening radius on the inner cylinder r = innerR
			const scanSamples = 181
			const maxScanDTh = 0.48 * math.Pi
			minDistSq := (0.5 * voidH) * (0.5 * voidH)
			for s := range scanSamples {
				dth := -maxScanDTh + (2.0*maxScanDTh*float64(s))/float64(scanSamples-1)
				th := thetaCenter + dth
				chordSq := 2.0 * innerR * innerR * (1.0 - math.Cos(dth))
				if chordSq >= minDistSq {
					continue
				}
				for cIdx, cfg := range layerConfigs {
					yb := evalPeriodicY(layerBotY[cIdx], th, cfg.ThetaOffset, cfg.DY)
					yt := evalPeriodicY(layerTopY[cIdx], th, cfg.ThetaOffset, cfg.DY)
					if yt < yb {
						yb, yt = yt, yb
					}
					yNear := math.Max(yb, math.Min(yCenter, yt))
					dy := yNear - yCenter
					dSq := chordSq + dy*dy
					if dSq < minDistSq {
						minDistSq = dSq
					}
				}
			}
			rVoid := math.Max(0.20, math.Sqrt(math.Max(0.04, minDistSq)))

			// 2. Compute spherical lamp radius (parameterized relative to the void opening)
			// and push the sphere radially outward from inside the suspension until it rests
			// tangentially AGAINST the inner edges/walls of the rings without penetrating any ring!
			rSphere := math.Max(0.25, math.Min(diamRatio*rVoid, 0.90*innerR))
			var rCenter float64
			if rSphere <= rVoid+1e-6 {
				// Even if user sets diameter <= void, keep the sphere inside the suspension
				rCenter = math.Max(0.0, innerR-rSphere)
			} else {
				rCenter = innerR
				for s := range scanSamples {
					dth := -maxScanDTh + (2.0*maxScanDTh*float64(s))/float64(scanSamples-1)
					cosD, sinD := math.Cos(dth), math.Sin(dth)
					if cosD <= 0.0 {
						continue
					}
					sinTermSq := (innerR * sinD) * (innerR * sinD)
					if sinTermSq >= rSphere*rSphere {
						continue
					}
					th := thetaCenter + dth
					for cIdx, cfg := range layerConfigs {
						yb := evalPeriodicY(layerBotY[cIdx], th, cfg.ThetaOffset, cfg.DY)
						yt := evalPeriodicY(layerTopY[cIdx], th, cfg.ThetaOffset, cfg.DY)
						if yt < yb {
							yb, yt = yt, yb
						}
						yNear := math.Max(yb, math.Min(yCenter, yt))
						dy := yNear - yCenter
						rhs := rSphere*rSphere - sinTermSq - dy*dy
						if rhs > 0.0 {
							rBound := innerR*cosD - math.Sqrt(rhs)
							if rBound < rCenter {
								rCenter = rBound
							}
						}
					}
				}
				rCenter = math.Max(0.0, math.Min(innerR, rCenter))
			}

			cosC, sinC := math.Cos(thetaCenter), math.Sin(thetaCenter)
			lamps = append(lamps, TubeVaseVoidLamp{
				LayerIndex:          lowCfg.Index,
				VoidIndex:           voidIdx,
				ThetaCenter:         thetaCenter,
				YCenter:             yCenter,
				AxisX:               cosC,
				AxisY:               0.0,
				AxisZ:               sinC,
				VoidHeight:          voidH,
				VoidAngularSpan:     voidSpanRad,
				VoidInscribedRadius: rVoid,
				InnerRadius:         innerR,
				OuterRadius:         outerR,
				SphereRadius:        rSphere,
				SphereDiameter:      2.0 * rSphere,
				CenterRadius:        rCenter,
				CenterX:             rCenter * cosC,
				CenterY:             yCenter,
				CenterZ:             rCenter * sinC,
			})
			voidIdx++
		}

		for off := 0; off <= M; off++ {
			j := (minIdx + off) % M
			if off < M && gaps[j] > thresh {
				if !inRun {
					inRun = true
					runStart = off
				}
			} else if inRun {
				flushRun(runStart, off-1)
				inRun = false
			}
		}
	}

	return lamps
}

// BuildTubeVaseVoidLampMesh constructs a clean, watertight 3D UV sphere mesh (outward normals)
// in Three.js Y-up coordinates (mm) for one spherical white void lamp centered at
// (CenterX, CenterY, CenterZ) with radius SphereRadius.
func BuildTubeVaseVoidLampMesh(lamp TubeVaseVoidLamp, angularSegments int) TubeVaseLampMesh {
	nLon := max(angularSegments, 16)
	nLat := max(angularSegments/2, 10)
	rad := math.Max(0.1, lamp.SphereRadius)
	cx, cy, cz := lamp.CenterX, lamp.CenterY, lamp.CenterZ

	var verts [][3]float64
	var faces [][3]int

	// North pole (+Y)
	verts = append(verts, [3]float64{cx, cy + rad, cz})

	// Latitude rings j = 1 .. nLat-1
	for j := 1; j < nLat; j++ {
		phi := math.Pi * float64(j) / float64(nLat)
		sp, cp := math.Sin(phi), math.Cos(phi)
		for s := range nLon {
			th := 2.0 * math.Pi * float64(s) / float64(nLon)
			verts = append(verts, [3]float64{
				cx + rad*sp*math.Cos(th),
				cy + rad*cp,
				cz + rad*sp*math.Sin(th),
			})
		}
	}

	// South pole (-Y)
	southIdx := len(verts)
	verts = append(verts, [3]float64{cx, cy - rad, cz})

	// North cap triangles (outward normal +Y / +u_r)
	for s := range nLon {
		sNext := (s + 1) % nLon
		faces = append(faces, [3]int{0, 1 + sNext, 1 + s})
	}

	// Middle latitude quads split into two outward-normal triangles
	for j := 1; j < nLat-1; j++ {
		r0 := 1 + (j-1)*nLon
		r1 := 1 + j*nLon
		for s := range nLon {
			sNext := (s + 1) % nLon
			faces = append(faces,
				[3]int{r0 + s, r0 + sNext, r1 + sNext},
				[3]int{r0 + s, r1 + sNext, r1 + s},
			)
		}
	}

	// South cap triangles (outward normal -Y / +u_r)
	lastBase := 1 + (nLat-2)*nLon
	for s := range nLon {
		sNext := (s + 1) % nLon
		faces = append(faces, [3]int{southIdx, lastBase + s, lastBase + sNext})
	}

	return TubeVaseLampMesh{
		GlassVerts: verts,
		GlassFaces: faces,
	}
}
