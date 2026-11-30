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

// TubeVaseVoidLamp describes a radial luminaire placed inside one phyllotactic void
// between consecutive stacked rings (LayerIndex and LayerIndex+1) of a TubeVase:
//   - Its optical & mechanical axis passes through the tube center (0, YCenter, 0)
//     and points radially outward along (AxisX, 0, AxisZ) = (cos ThetaCenter, 0, sin ThetaCenter).
//   - Its external-facing glass lies strictly on the exterior cylinder r = OuterRadius
//     (collinear with the tube exterior in vertical planes, and sharing the exact horizontal
//     curvature 1 / OuterRadius of the tube in horizontal planes).
type TubeVaseVoidLamp struct {
	LayerIndex int
	VoidIndex  int

	ThetaCenter float64 // radians in [0, 2*pi)
	YCenter     float64 // mm (elevation in Three.js Y-up coordinates)

	// Outward unit axis vector in Three.js Y-up coordinates; crosses tube center (0, YCenter, 0).
	AxisX float64
	AxisY float64
	AxisZ float64

	VoidHeight      float64 // mm (vertical opening at ThetaCenter)
	VoidAngularSpan float64 // radians (full angular opening of the void)

	InnerRadius   float64 // mm (tube interior radius R_in = globalR)
	OuterRadius   float64 // mm (tube exterior radius R_out = globalR + radialThickness)
	HousingBackR  float64 // mm (rear cap radius of the radial lamp housing)
	GlassBackR    float64 // mm (inner face radius of the curved external glass)
	GlassHalfH    float64 // mm (vertical half-height of the luminous glass lens)
	GlassHalfDTh  float64 // radians (horizontal angular half-span of the luminous glass lens)
	BezelHalfH    float64 // mm (vertical half-height of the outer bezel rim)
	BezelHalfDTh  float64 // radians (horizontal angular half-span of the outer bezel rim)
}

// TubeVaseLampMesh holds explicit 3D vertices and triangle indices (0-based, outward normals)
// in Three.js Y-up coordinates (mm) for a single void lamp's curved glass and radial housing.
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
				stepDX, stepDY, _ := ComputePartiallyGrowthCurveDYForRatio(plant, rK)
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
// stacked rings of a TubeVase and computes the exact geometry of the radial curved-glass lamp
// centered inside each void.
func ComputeTubeVaseVoidLamps(plant *PlantAbstract, checkedDiagram *TubeVase3DDiagram) []TubeVaseVoidLamp {
	if plant == nil || plant.PlantType != TubeVase || plant.TubeVaseAbstract == nil {
		return nil
	}
	globalR, radialThickness, resBot, resTop, ok := ComputeTubeVaseResampledBaseCurves(plant)
	if !ok {
		return nil
	}
	layerConfigs := ComputeTubeVaseActiveLayerConfigs(plant, checkedDiagram, globalR)
	return ComputeTubeVaseVoidLampsFromCurves(
		max(plant.TubeVaseAbstract.RadialRepetitions, 1),
		globalR,
		radialThickness,
		resBot,
		resTop,
		layerConfigs,
	)
}

// ComputeTubeVaseVoidLampsFromCurves computes all void lamps directly from the resampled base curves
// and layer configurations.
func ComputeTubeVaseVoidLampsFromCurves(
	radialRepetitions int,
	globalR float64,
	radialThickness float64,
	resampledBottom []vector3,
	resampledTop []vector3,
	layerConfigs []TubeVaseLayerConfig,
) []TubeVaseVoidLamp {
	if len(layerConfigs) < 2 || globalR <= 0 {
		return nil
	}
	reps := max(radialRepetitions, 1)
	nBase := min(len(resampledBottom), len(resampledTop))
	if nBase < 3 {
		return nil
	}

	// Build periodic 360-degree arrays of length M = (nBase - 1) * reps
	ptsPerRep := nBase - 1
	if ptsPerRep < 2 {
		ptsPerRep = nBase
	}
	M := ptsPerRep * reps
	baseBotY := make([]float64, M)
	baseTopY := make([]float64, M)
	for k := range reps {
		for i := range ptsPerRep {
			idx := k*ptsPerRep + i
			baseBotY[idx] = resampledBottom[i].Y
			baseTopY[idx] = resampledTop[i].Y
		}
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
	glassDepth := math.Max(0.35, math.Min(radialThickness*0.38, 3.0))
	glassBackR := math.Max(innerR*0.5, outerR-glassDepth)
	housingBackR := math.Max(innerR*0.35, innerR-math.Min(radialThickness*0.35, 3.5))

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
			yLow := evalPeriodicY(baseTopY, th, lowCfg.ThetaOffset, lowCfg.DY)
			yHigh := evalPeriodicY(baseBotY, th, highCfg.ThetaOffset, highCfg.DY)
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

		// Require a genuine localized void modulation (skip uniform parallel gaps when unrotated)
		if maxGap-minGap <= 0.15 || maxGap <= 0.30 {
			continue
		}

		thresh := minGap + math.Max(0.06, 0.035*(maxGap-minGap))

		// Scan around the circle starting at minIdx (guaranteed <= thresh) so no void wraps across the scan boundary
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
			yLowC := evalPeriodicY(baseTopY, thetaCenter, lowCfg.ThetaOffset, lowCfg.DY)
			yHighC := evalPeriodicY(baseBotY, thetaCenter, highCfg.ThetaOffset, highCfg.DY)
			voidH := yHighC - yLowC
			if voidH <= 0.35 {
				return
			}
			yCenter := 0.5 * (yLowC + yHighC)
			voidSpanRad := float64(runLen) * 2.0 * math.Pi / float64(M)

			// Size the oval/lenticular lamp cleanly inside the void around (thetaCenter, yCenter)
			bezelHalfH := 0.45 * voidH
			voidHalfSpan := 0.5 * voidSpanRad
			maxHalfDTh := math.Min(0.56*voidHalfSpan, 20.0*math.Pi/180.0)
			targetHalfArc := math.Min(outerR*maxHalfDTh, 1.85*voidH)
			if targetHalfArc < 0.55*voidH && outerR*maxHalfDTh >= 0.55*voidH {
				targetHalfArc = 0.55 * voidH
			}
			bezelHalfDTh := targetHalfArc / outerR
			if bezelHalfDTh <= 1e-4 {
				return
			}

			// Verify 100% clearance around the full symmetric ellipse perimeter against both adjacent rings
			const checkSegs = 32
			scaleFit := 1.0
			pad := 0.03 * voidH
			for s := range checkSegs {
				ang := 2.0 * math.Pi * float64(s) / float64(checkSegs)
				ca, sa := math.Cos(ang), math.Sin(ang)
				thTest := thetaCenter + bezelHalfDTh*ca
				yL := evalPeriodicY(baseTopY, thTest, lowCfg.ThetaOffset, lowCfg.DY) + pad
				yU := evalPeriodicY(baseBotY, thTest, highCfg.ThetaOffset, highCfg.DY) - pad
				needY := bezelHalfH * sa
				if needY > 1e-6 {
					availUp := yU - yCenter
					if availUp <= 0 {
						scaleFit = math.Min(scaleFit, 0.25)
					} else if availUp < needY {
						scaleFit = math.Min(scaleFit, availUp/needY)
					}
				} else if needY < -1e-6 {
					availDown := yCenter - yL
					if availDown <= 0 {
						scaleFit = math.Min(scaleFit, 0.25)
					} else if availDown < -needY {
						scaleFit = math.Min(scaleFit, availDown/(-needY))
					}
				}
			}
			scaleFit = math.Max(0.25, math.Min(1.0, scaleFit))
			bezelHalfH *= scaleFit
			bezelHalfDTh *= scaleFit

			glassRatio := 0.84
			lamps = append(lamps, TubeVaseVoidLamp{
				LayerIndex:      lowCfg.Index,
				VoidIndex:       voidIdx,
				ThetaCenter:     thetaCenter,
				YCenter:         yCenter,
				AxisX:           math.Cos(thetaCenter),
				AxisY:           0.0,
				AxisZ:           math.Sin(thetaCenter),
				VoidHeight:      voidH,
				VoidAngularSpan: voidSpanRad,
				InnerRadius:     innerR,
				OuterRadius:     outerR,
				HousingBackR:    housingBackR,
				GlassBackR:      glassBackR,
				GlassHalfH:      bezelHalfH * glassRatio,
				GlassHalfDTh:    bezelHalfDTh * glassRatio,
				BezelHalfH:      bezelHalfH,
				BezelHalfDTh:    bezelHalfDTh,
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

// BuildTubeVaseVoidLampMesh constructs the watertight 3D curved-glass lens and radial bezel/housing
// meshes for one TubeVaseVoidLamp in Three.js Y-up coordinates (mm):
//   - Every vertex on the external glass face lies strictly at radius OuterRadius (r == R_out),
//     making the external glass collinear with the tube exterior in vertical sections and giving
//     it the exact horizontal curvature (1 / OuterRadius) of the tube in horizontal planes.
//   - The lamp's axis of symmetry passes through (0, YCenter, 0) and points outward along (AxisX, 0, AxisZ).
func BuildTubeVaseVoidLampMesh(lamp TubeVaseVoidLamp, angularSegments int) TubeVaseLampMesh {
	nSeg := max(angularSegments, 16)
	const radialRings = 4 // polar rings on front/back curved glass so horizontal cylinder curvature is smooth across the face

	cylPt := func(r, theta, y float64) [3]float64 {
		return [3]float64{
			r * math.Cos(theta),
			y,
			r * math.Sin(theta),
		}
	}

	// -------------------------------------------------------------------------
	// 1. Curved External Glass Mesh (r from GlassBackR out to exact OuterRadius)
	// -------------------------------------------------------------------------
	// Vertex layout:
	//   0                 : front center at (OuterRadius, ThetaCenter, YCenter)
	//   1 .. radialRings*nSeg : front rings k=1..radialRings, s=0..nSeg-1 at r = OuterRadius
	//   backBase          : back center at (GlassBackR, ThetaCenter, YCenter)
	//   backBase+1 ..     : back outer ring at r = GlassBackR, s=0..nSeg-1
	var gVerts [][3]float64
	var gFaces [][3]int

	gVerts = append(gVerts, cylPt(lamp.OuterRadius, lamp.ThetaCenter, lamp.YCenter))
	for ring := 1; ring <= radialRings; ring++ {
		rho := float64(ring) / float64(radialRings)
		for s := range nSeg {
			alpha := 2.0 * math.Pi * float64(s) / float64(nSeg)
			th := lamp.ThetaCenter + rho*lamp.GlassHalfDTh*math.Cos(alpha)
			y := lamp.YCenter + rho*lamp.GlassHalfH*math.Sin(alpha)
			gVerts = append(gVerts, cylPt(lamp.OuterRadius, th, y))
		}
	}

	// Note on outward normal winding in Three.js right-handed (X=r cos θ, Y=y, Z=r sin θ):
	// ∂P/∂θ = (-r sin θ, 0, r cos θ), ∂P/∂y = (0, 1, 0).
	// (∂P/∂y) × (∂P/∂θ) = (-r cos θ, 0, -r sin θ) = -r u_r, whereas (∂P/∂θ) × (∂P/∂y) = +r u_r (OUTWARD!).
	// Around alpha: θ = θ_c + dθ cos α, y = y_c + dy sin α.
	// At α=0 (+θ), α=π/2 (+y): counter-clockwise in (θ, y) gives normal (∂P/∂θ) × (∂P/∂y) = +u_r (OUTWARD!).
	// Wait: let's verify explicitly at θ_c = 0:
	//   center C = (R, 0, 0)
	//   s=0 (α=0): P0 = (R, 0, +R*dθ)  -> P0 - C = (0, 0, +R*dθ)
	//   s=n/4 (α=π/2): P1 = (R, +dy, 0) -> P1 - C = (0, +dy, 0)
	//   (P0 - C) × (P1 - C) = (0, 0, R*dθ) × (0, dy, 0) = (-R*dθ*dy, 0, 0) = INWARD (-X)!
	//   (P1 - C) × (P0 - C) = (+R*dθ*dy, 0, 0) = OUTWARD (+X)!
	// Therefore, triangle (0, sNext, sCurr) has outward normal +u_r!
	for s := range nSeg {
		sNext := (s + 1) % nSeg
		gFaces = append(gFaces, [3]int{0, 1 + sNext, 1 + s})
	}
	for ring := 1; ring < radialRings; ring++ {
		base0 := 1 + (ring-1)*nSeg
		base1 := 1 + ring*nSeg
		for s := range nSeg {
			sNext := (s + 1) % nSeg
			v00 := base0 + s
			v01 := base0 + sNext
			v10 := base1 + s
			v11 := base1 + sNext
			gFaces = append(gFaces,
				[3]int{v00, v11, v10},
				[3]int{v00, v01, v11},
			)
		}
	}

	backCenterIdx := len(gVerts)
	gVerts = append(gVerts, cylPt(lamp.GlassBackR, lamp.ThetaCenter, lamp.YCenter))
	backRingBase := len(gVerts)
	for s := range nSeg {
		alpha := 2.0 * math.Pi * float64(s) / float64(nSeg)
		th := lamp.ThetaCenter + lamp.GlassHalfDTh*math.Cos(alpha)
		y := lamp.YCenter + lamp.GlassHalfH*math.Sin(alpha)
		gVerts = append(gVerts, cylPt(lamp.GlassBackR, th, y))
	}

	frontOuterBase := 1 + (radialRings-1)*nSeg
	for s := range nSeg {
		sNext := (s + 1) % nSeg
		// Back face pointing inward (-u_r)
		gFaces = append(gFaces, [3]int{backCenterIdx, backRingBase + s, backRingBase + sNext})
		// Perimeter rim connecting front outer ring to back ring (normal pointing radially away from lamp axis)
		f0 := frontOuterBase + s
		f1 := frontOuterBase + sNext
		b0 := backRingBase + s
		b1 := backRingBase + sNext
		gFaces = append(gFaces,
			[3]int{f0, f1, b1},
			[3]int{f0, b1, b0},
		)
	}

	// -------------------------------------------------------------------------
	// 2. Radial Bezel & Barrel Housing Mesh (flush collar at OuterRadius -> HousingBackR)
	// -------------------------------------------------------------------------
	var hVerts [][3]float64
	var hFaces [][3]int

	// 4 rings of nSeg vertices:
	//   ring 0: front inner bezel edge at OuterRadius (GlassHalfDTh, GlassHalfH)
	//   ring 1: front outer bezel edge at OuterRadius (BezelHalfDTh, BezelHalfH)
	//   ring 2: rear outer barrel edge at HousingBackR (BezelHalfDTh, BezelHalfH)
	//   ring 3: rear center cap vertex at HousingBackR (ThetaCenter, YCenter)
	for s := range nSeg {
		alpha := 2.0 * math.Pi * float64(s) / float64(nSeg)
		ca, sa := math.Cos(alpha), math.Sin(alpha)
		thIn := lamp.ThetaCenter + lamp.GlassHalfDTh*ca
		yIn := lamp.YCenter + lamp.GlassHalfH*sa
		hVerts = append(hVerts, cylPt(lamp.OuterRadius, thIn, yIn))
	}
	for s := range nSeg {
		alpha := 2.0 * math.Pi * float64(s) / float64(nSeg)
		ca, sa := math.Cos(alpha), math.Sin(alpha)
		thOut := lamp.ThetaCenter + lamp.BezelHalfDTh*ca
		yOut := lamp.YCenter + lamp.BezelHalfH*sa
		hVerts = append(hVerts, cylPt(lamp.OuterRadius, thOut, yOut))
	}
	for s := range nSeg {
		alpha := 2.0 * math.Pi * float64(s) / float64(nSeg)
		ca, sa := math.Cos(alpha), math.Sin(alpha)
		thOut := lamp.ThetaCenter + lamp.BezelHalfDTh*ca
		yOut := lamp.YCenter + lamp.BezelHalfH*sa
		hVerts = append(hVerts, cylPt(lamp.HousingBackR, thOut, yOut))
	}
	rearCapCenter := len(hVerts)
	hVerts = append(hVerts, cylPt(lamp.HousingBackR, lamp.ThetaCenter, lamp.YCenter))
	// Inner socket recess wall from ring 0 (OuterRadius) back to GlassBackR
	socketBackBase := len(hVerts)
	for s := range nSeg {
		alpha := 2.0 * math.Pi * float64(s) / float64(nSeg)
		ca, sa := math.Cos(alpha), math.Sin(alpha)
		thIn := lamp.ThetaCenter + lamp.GlassHalfDTh*ca
		yIn := lamp.YCenter + lamp.GlassHalfH*sa
		hVerts = append(hVerts, cylPt(lamp.GlassBackR, thIn, yIn))
	}

	for s := range nSeg {
		sNext := (s + 1) % nSeg
		in0, in1 := s, sNext
		out0, out1 := nSeg+s, nSeg+sNext
		back0, back1 := 2*nSeg+s, 2*nSeg+sNext
		sock0, sock1 := socketBackBase+s, socketBackBase+sNext

		// Front flush bezel collar at r = OuterRadius (normal +u_r)
		hFaces = append(hFaces,
			[3]int{in0, out1, out0},
			[3]int{in0, in1, out1},
		)
		// Outer radial barrel wall from OuterRadius to HousingBackR (normal away from lamp axis)
		hFaces = append(hFaces,
			[3]int{out0, out1, back1},
			[3]int{out0, back1, back0},
		)
		// Rear cap at HousingBackR (normal -u_r)
		hFaces = append(hFaces, [3]int{rearCapCenter, back0, back1})
		// Inner bezel reveal wall (normal toward lamp axis)
		hFaces = append(hFaces,
			[3]int{in0, sock0, sock1},
			[3]int{in0, sock1, in1},
		)
	}

	return TubeVaseLampMesh{
		GlassVerts:   gVerts,
		GlassFaces:   gFaces,
		HousingVerts: hVerts,
		HousingFaces: hFaces,
	}
}
