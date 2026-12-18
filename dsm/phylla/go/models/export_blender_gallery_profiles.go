package models

import (
	"fmt"
	"math"
	"strings"
)

type GalleryExporterInterface interface {
	GenerateGalleryMuseumBlenderPy(stager *Stager) string
}

func sampleVaseTrapezeCanonicalArcs(plant *PlantAbstract) (
	globalR, sideLength, scaleY, zStart float64,
	radialRepetitions int,
	targetAngles []float64,
	resampledBaseBottom, resampledBaseTop []vector3,
	trapezeUnrotatedStepDY, trapezeRotatedStepDX, trapezeRotatedStepDY float64,
	hasTrapezeConstantThickness bool,
	ok bool,
) {
	if plant == nil || plant.PlantType != VaseTrapeze || plant.TubeVaseAbstract == nil {
		return
	}
	vase := plant.TubeVaseAbstract
	radialRepetitions = max(vase.RadialRepetitions, 1)
	sideLength = plant.RhombusSideLength
	if sideLength <= 0 {
		sideLength = 100.0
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
	globalR = circumference * float64(radialRepetitions) / (2 * math.Pi)

	gc := plant.GrowthCurve2D
	tgc := vase.TopGrowthCurve2D
	if gc == nil || tgc == nil ||
		gc.StartHalfwayArcShapeGrid == nil ||
		tgc.TopStartHalfwayArcShapeGrid == nil ||
		len(gc.StartHalfwayArcShapeGrid.StartHalfwayArcShapes) == 0 ||
		len(tgc.TopStartHalfwayArcShapeGrid.TopStartHalfwayArcShapes) == 0 {
		return
	}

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
	appendArcPoints := func(targetCurve *[]vector3, x1, y1, x2, y2, r float64, sweepFlag bool, largeArcFlag bool) {
		dx := (x1 - x2) / 2.0
		dy := (y1 - y2) / 2.0
		d2 := dx*dx + dy*dy
		var cx, cy float64
		if d2 == 0 || r*r < d2 {
			cx = (x1 + x2) / 2.0
			cy = (y1 + y2) / 2.0
			r = math.Sqrt(d2)
		} else {
			root := math.Sqrt(r*r/d2 - 1.0)
			if largeArcFlag == sweepFlag {
				root = -root
			}
			cx = (x1+x2)/2.0 + root*dy
			cy = (y1+y2)/2.0 - root*dx
		}
		startAngle := math.Atan2(y1-cy, x1-cx)
		endAngle := math.Atan2(y2-cy, x2-cx)
		if sweepFlag {
			for endAngle < startAngle {
				endAngle += 2 * math.Pi
			}
		} else {
			for endAngle > startAngle {
				endAngle -= 2 * math.Pi
			}
		}
		const steps = 50
		for i := 0; i <= steps; i++ {
			if i == 0 && len(*targetCurve) > 0 {
				continue
			}
			t := float64(i) / float64(steps)
			angle := startAngle + t*(endAngle-startAngle)
			x2d := cx + r*math.Cos(angle)
			y2d := cy + r*math.Sin(angle)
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
		appendArcPoints(&curvePoints, sa.StartX, sa.StartY, sa.EndX, sa.EndY, sa.RadiusX, !sa.SweepFlag, sa.LargeArcFlag)
		if i < len(endArcs) {
			ea := endArcs[i]
			appendArcPoints(&curvePoints, ea.StartX, ea.StartY, ea.EndX, ea.EndY, ea.RadiusX, !ea.SweepFlag, ea.LargeArcFlag)
		}
	}
	for i := range topStartArcs {
		tsa := topStartArcs[i]
		appendArcPoints(&topCurvePoints, tsa.StartX, tsa.StartY, tsa.EndX, tsa.EndY, tsa.RadiusX, !tsa.SweepFlag, tsa.LargeArcFlag)
		if i < len(topEndArcs) {
			ea := topEndArcs[i]
			appendArcPoints(&topCurvePoints, ea.StartX, ea.StartY, ea.EndX, ea.EndY, ea.RadiusX, !ea.SweepFlag, ea.LargeArcFlag)
		}
	}

	scaleY = vase.RibbonVerticalScale
	if scaleY == 0 {
		scaleY = 1.0
	}
	zStart = vase.Z_Ribbon * sideLength
	if len(curvePoints) > 0 {
		y0 := curvePoints[0].Y
		for i := range curvePoints {
			curvePoints[i].Y = zStart + scaleY*(curvePoints[i].Y-y0)
		}
		for i := range topCurvePoints {
			topCurvePoints[i].Y = zStart + scaleY*(topCurvePoints[i].Y-y0)
		}
	}

	var anglesBottom, anglesTop []float64
	var bottomPoints, topPoints []vector3
	targetAngles, anglesBottom, bottomPoints, anglesTop, topPoints = getTargetAnglesSTL(curvePoints, topCurvePoints, 0.5, radialRepetitions)
	if len(targetAngles) < 4 {
		return
	}
	expectedDegrees := 360.0 / float64(radialRepetitions)
	resampledBaseBottom = resampleCurveAtAnglesSTL(anglesBottom, bottomPoints, targetAngles, expectedDegrees)
	resampledBaseTop = resampleCurveAtAnglesSTL(anglesTop, topPoints, targetAngles, expectedDegrees)

	if len(resampledBaseBottom) == len(targetAngles) && len(resampledBaseTop) == len(targetAngles) {
		baseBottomY := make([]float64, len(targetAngles))
		for i, pt := range resampledBaseBottom {
			baseBottomY[i] = pt.Y
		}
		if newBottomY, newTopY, unrotDY, rotDX, rotDY, okConst := ComputeVaseTrapezeConstant3DThickness(plant, globalR, targetAngles, baseBottomY); okConst {
			for i := range targetAngles {
				resampledBaseBottom[i].Y = newBottomY[i]
				resampledBaseTop[i].Y = newTopY[i]
			}
			trapezeUnrotatedStepDY = unrotDY
			trapezeRotatedStepDX = rotDX
			trapezeRotatedStepDY = rotDY
			hasTrapezeConstantThickness = true
		}
	}

	ok = true
	return
}

func writePyFloatSlice(sb *strings.Builder, varName string, vals []float64) {
	sb.WriteString(varName + " = [\n    ")
	for s, v := range vals {
		sb.WriteString(fmt.Sprintf("%.5f,", v))
		if (s+1)%12 == 0 && s < len(vals)-1 {
			sb.WriteString("\n    ")
		} else if s < len(vals)-1 {
			sb.WriteByte(' ')
		}
	}
	sb.WriteString("\n]\n\n")
}

// WritePyGalleryCrystalVaseData writes prefixed VASE_* Python geometry tables for rendering
// the East-of-France multi-colored crystal Vase Trapeze on top of the Low Table.
func WritePyGalleryCrystalVaseData(sb *strings.Builder, plant *PlantAbstract) bool {
	globalR, sideLength, scaleY, zStart, radialRepetitions,
		_, resampledBaseBottom, resampledBaseTop,
		trapezeUnrotatedStepDY, trapezeRotatedStepDX, trapezeRotatedStepDY,
		hasTrapezeConstantThickness, ok := sampleVaseTrapezeCanonicalArcs(plant)
	if !ok {
		sb.WriteString("VASE_HAS_DATA = False\n\n")
		return false
	}

	vase := plant.TubeVaseAbstract
	p1H := zStart + vase.TopPlaneHeight*sideLength*scaleY
	p2H := zStart + vase.BottomPlaneHeight*sideLength*scaleY
	p2HBase := zStart + vase.BaseRingBottomPlaneHeight*sideLength*scaleY
	if p2HBase <= 1e-3 {
		p2HBase = p2H
	}
	if p1H <= p2H+1e-6 || p1H <= p2HBase+1e-6 || p2HBase <= 1e-6 {
		sb.WriteString("VASE_HAS_DATA = False\n\n")
		return false
	}

	ringHeight := p1H - p2H
	baseRingSpan := p1H - p2HBase
	projAngleRad := -vase.ProjectionAngle * math.Pi / 180.0
	carvedParam := math.Max(0.0, math.Min(1.0, vase.CarvedOutTopRingsParameter))

	nResampled := min(len(resampledBaseBottom), len(resampledBaseTop))
	resampledBotYs := make([]float64, nResampled)
	resampledTopYs := make([]float64, nResampled)
	for i := range nResampled {
		resampledBotYs[i] = resampledBaseBottom[i].Y
		resampledTopYs[i] = resampledBaseTop[i].Y
	}

	deltaYContact := ComputeVaseTrapezeContactStepDYForCurves(plant, hasTrapezeConstantThickness, resampledBotYs, resampledTopYs)
	sWall := max(VaseTrapezeWallSubdivisions(plant), 8)
	isCurvedWall := IsVaseTrapezeCurvedWallActive(plant)
	lipHeight, lipWidth, _, hasLip := VaseTrapezeLipDimensionsForMode(plant, hasTrapezeConstantThickness)

	if plant.StackHeight <= 0 {
		sb.WriteString("VASE_HAS_DATA = False\n\n")
		return false
	}

	effectiveStackHeight := plant.StackHeight
	dxs := make([]float64, effectiveStackHeight)
	dys := make([]float64, effectiveStackHeight)
	if effectiveStackHeight > 1 {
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
			if vLen := math.Hypot(vx, vy); vLen > 0 {
				vx, vy = vx/vLen, vy/vLen
			}
		}
		verticalThickness := vase.RelativeVerticalThickness * sideLength
		rotatedSeparation := vase.RelativeRotatedTorusSeparation * sideLength

		_, unrotatedStepDY, _ := ComputePartiallyGrowthCurveDYForRatio(plant, 0.0)
		unrotatedStepDY *= scaleY
		rotatedStepDX := growthVectorX + verticalThickness*vx
		rotatedStepDY := (growthVectorY + verticalThickness*vy + rotatedSeparation) * scaleY
		if hasTrapezeConstantThickness {
			unrotatedStepDY = trapezeUnrotatedStepDY
			rotatedStepDX = trapezeRotatedStepDX
			rotatedStepDY = trapezeRotatedStepDY
		}
		rotatedStepDY = ComputeVaseTrapezeLipRotatedStepDY(plant, rotatedStepDY, ringHeight, hasTrapezeConstantThickness)

		numSteps := effectiveStackHeight - 1
		unrotatedStepDYBase := unrotatedStepDY
		unrotatedStepDYRing := unrotatedStepDY
		if vase.RotationRatio+1e-9 < float64(numSteps)/float64(effectiveStackHeight) && len(resampledBotYs) > 0 {
			unrotatedStepDYBase, unrotatedStepDYRing = ComputeVaseTrapezeUnrotatedStepDYs(
				plant, globalR, resampledBotYs, resampledTopYs, hasTrapezeConstantThickness,
			)
		}
		var cumDX, cumDY float64
		for k := 1; k <= numSteps; k++ {
			stepOrder := numSteps - k + 1
			threshold := float64(stepOrder) / float64(effectiveStackHeight)
			if vase.RotationRatio+1e-9 >= threshold {
				cumDX += rotatedStepDX
				cumDY += rotatedStepDY
			} else if k == 1 {
				cumDY += unrotatedStepDYBase
			} else {
				cumDY += unrotatedStepDYRing
			}
			dxs[k] = cumDX
			dys[k] = cumDY
		}
	}

	curBottom, curTop := buildBaseRingSTL(resampledBaseBottom, resampledBaseTop, radialRepetitions, 0.0)
	rawN := min(len(curBottom), len(curTop))
	if rawN < 3 {
		sb.WriteString("VASE_HAS_DATA = False\n\n")
		return false
	}

	projectPoint := func(pt vector3, planeHeight float64) vector3 {
		origTheta := math.Atan2(pt.Z, pt.X)
		r := math.Hypot(pt.X, pt.Z)
		deltaY := planeHeight - pt.Y
		rProj := math.Max(1e-3, r+deltaY*math.Tan(projAngleRad))
		return vector3{
			X: rProj * math.Cos(origTheta),
			Y: planeHeight,
			Z: rProj * math.Sin(origTheta),
		}
	}

	var topP1, botP1, topP2, botP2, topP2Base, botP2Base []vector3
	for i := range rawN {
		tp1 := projectPoint(curTop[i], p1H)
		bp1 := projectPoint(curBottom[i], p1H)
		tp2 := projectPoint(curTop[i], p2H)
		bp2 := projectPoint(curBottom[i], p2H)
		tp2b := projectPoint(curTop[i], p2HBase)
		bp2b := projectPoint(curBottom[i], p2HBase)
		if len(topP1) > 0 {
			prevT := topP1[len(topP1)-1]
			prevB := botP1[len(botP1)-1]
			if math.Hypot(tp1.X-prevT.X, tp1.Z-prevT.Z) < 1e-3 && math.Hypot(bp1.X-prevB.X, bp1.Z-prevB.Z) < 1e-3 {
				continue
			}
		}
		topP1 = append(topP1, tp1)
		botP1 = append(botP1, bp1)
		topP2 = append(topP2, tp2)
		botP2 = append(botP2, bp2)
		topP2Base = append(topP2Base, tp2b)
		botP2Base = append(botP2Base, bp2b)
	}
	if len(topP1) > 2 {
		last := len(topP1) - 1
		if math.Hypot(topP1[last].X-topP1[0].X, topP1[last].Z-topP1[0].Z) < 1e-3 &&
			math.Hypot(botP1[last].X-botP1[0].X, botP1[last].Z-botP1[0].Z) < 1e-3 {
			topP1 = topP1[:last]
			botP1 = botP1[:last]
			topP2 = topP2[:last]
			botP2 = botP2[:last]
			topP2Base = topP2Base[:last]
			botP2Base = botP2Base[:last]
		}
	}

	M := len(topP1)
	if M < 3 {
		sb.WriteString("VASE_HAS_DATA = False\n\n")
		return false
	}

	var sumRTopBase, sumRBotBase, sumRTopRing, sumRBotRing float64
	for i := range M {
		sumRTopBase += math.Hypot(topP2Base[i].X, topP2Base[i].Z)
		sumRBotBase += math.Hypot(botP2Base[i].X, botP2Base[i].Z)
		sumRTopRing += math.Hypot(topP2[i].X, topP2[i].Z)
		sumRBotRing += math.Hypot(botP2[i].X, botP2[i].Z)
	}

	bottomIsOuterBase := sumRBotBase > sumRTopBase
	cBaseOutP2, cBaseInP2, cBaseOutStP1, cBaseInStP1 := topP2Base, botP2Base, topP1, botP1
	if bottomIsOuterBase {
		cBaseOutP2, cBaseInP2, cBaseOutStP1, cBaseInStP1 = botP2Base, topP2Base, botP1, topP1
	}

	bottomIsOuterRing := sumRBotRing > sumRTopRing
	cRingOutStP2, cRingInStP2, cRingOutStP1, cRingInStP1 := topP2, botP2, topP1, botP1
	if bottomIsOuterRing {
		cRingOutStP2, cRingInStP2, cRingOutStP1, cRingInStP1 = botP2, topP2, botP1, topP1
	}

	baseOuterDeltaR := func(localY float64) float64 {
		dr, _ := EvalVaseTrapezeBaseRingOuterDeltaRAndSlope(plant, localY, p1H, p2HBase, deltaYContact)
		return dr
	}
	baseInnerDeltaR := func(localY float64) float64 {
		return EvalVaseTrapezeBaseRingInnerDeltaR(plant, localY, p1H, p2HBase, p2H, deltaYContact, bottomIsOuterBase)
	}
	ringDeltaR := func(localY float64) float64 {
		return EvalVaseTrapezeRingWallDeltaR(plant, localY, p1H, p2H, deltaYContact)
	}

	computeCarved := func(cTop, cBot []vector3, param float64, deltaRFn func(float64) float64) []vector3 {
		rMin, rMax := math.MaxFloat64, -math.MaxFloat64
		for i := range M {
			r := math.Hypot(cTop[i].X, cTop[i].Z)
			rMin = math.Min(rMin, r)
			rMax = math.Max(rMax, r)
		}
		rRange := rMax - rMin
		out := make([]vector3, M)
		for i := range M {
			ptT, ptB := cTop[i], cBot[i]
			r := math.Hypot(ptT.X, ptT.Z)
			coeff := 0.0
			if rRange > 1e-6 {
				coeff = param * (rMax - r) / rRange
			}
			sx := (1.0-coeff)*ptT.X + coeff*ptB.X
			sy := (1.0-coeff)*ptT.Y + coeff*ptB.Y
			sz := (1.0-coeff)*ptT.Z + coeff*ptB.Z
			if isCurvedWall && deltaRFn != nil {
				sx, sy, sz = OffsetRadialPoint(sx, sy, sz, deltaRFn(sy))
			}
			out[i] = vector3{X: sx, Y: sy, Z: sz}
		}
		return out
	}
	offsetCurve := func(src []vector3, deltaRFn func(float64) float64) []vector3 {
		if !isCurvedWall || deltaRFn == nil {
			return src
		}
		out := make([]vector3, M)
		for i, pt := range src {
			nx, ny, nz := OffsetRadialPoint(pt.X, pt.Y, pt.Z, deltaRFn(pt.Y))
			out[i] = vector3{X: nx, Y: ny, Z: nz}
		}
		return out
	}

	cBaseOutCarvedP1 := computeCarved(cBaseOutStP1, cBaseOutP2, carvedParam, baseOuterDeltaR)
	cBaseInCarvedP1 := computeCarved(cBaseInStP1, cBaseInP2, carvedParam, baseInnerDeltaR)
	cBaseWallLipBot, cBaseLipBot, cBaseLipTop := cBaseOutCarvedP1, cBaseOutCarvedP1, cBaseOutCarvedP1
	if hasLip {
		cBaseWallLipBot, cBaseLipBot, cBaseLipTop = computeVaseTrapezeLipCurvesVec3(
			cBaseOutP2, cBaseOutCarvedP1, cBaseOutP2, cBaseOutStP1,
			p2HBase, baseRingSpan, 0.0, lipHeight, lipWidth, isCurvedWall, baseOuterDeltaR,
		)
	}

	cRingOutCarvedP1 := computeCarved(cRingOutStP1, cRingOutStP2, carvedParam, ringDeltaR)
	cRingInCarvedP1 := computeCarved(cRingInStP1, cRingInStP2, carvedParam, ringDeltaR)
	cRingOutP2 := offsetCurve(cRingOutStP2, ringDeltaR)
	cRingInP2 := offsetCurve(cRingInStP2, ringDeltaR)
	cRingWallLipBot, cRingLipBot, cRingLipTop := cRingOutCarvedP1, cRingOutCarvedP1, cRingOutCarvedP1
	if hasLip {
		cRingWallLipBot, cRingLipBot, cRingLipTop = computeVaseTrapezeLipCurvesVec3(
			cRingOutP2, cRingOutCarvedP1, cRingOutStP2, cRingOutStP1,
			p2H, ringHeight, 0.0, lipHeight, lipWidth, isCurvedWall, ringDeltaR,
		)
	}

	hPlancher := math.Max(0.0, math.Min(p2HBase*0.85, vase.BasePlateHeight*sideLength))
	if hPlancher < 0.025*p1H {
		hPlancher = 0.045 * p1H
	}
	startMag := vase.BulbousStartTangentMagnitude * sideLength
	endAngleDeg := 30.0
	if vase.BulbousEndAngle != 0.0 {
		endAngleDeg = vase.BulbousEndAngle
	}
	endMag := vase.BulbousEndTangentMagnitude * sideLength
	_, dBaseOutDyAtBottom := EvalVaseTrapezeBaseRingOuterDeltaRAndSlope(plant, p2HBase, p1H, p2HBase, deltaYContact)

	const lutSteps = 128
	baseOutDeltaRLUT := make([]float64, lutSteps+1)
	baseInDeltaRLUT := make([]float64, lutSteps+1)
	ringDeltaRLUT := make([]float64, lutSteps+1)
	for s := 0; s <= lutSteps; s++ {
		u := float64(s) / float64(lutSteps)
		baseOutDeltaRLUT[s] = baseOuterDeltaR(p2HBase + u*baseRingSpan)
		baseInDeltaRLUT[s] = baseInnerDeltaR(p2HBase + u*baseRingSpan)
		ringDeltaRLUT[s] = ringDeltaR(p2H + u*ringHeight)
	}

	hasRefCamera := false
	refCamDX, refCamDZ := 1.0, 1.0
	for _, diagram := range plant.TubeVase3DDiagrams {
		if diagram.Rendered3DShape != nil {
			dx := diagram.Rendered3DShape.ViewX - diagram.Rendered3DShape.TargetX
			dz := diagram.Rendered3DShape.ViewZ - diagram.Rendered3DShape.TargetZ
			if math.Hypot(dx, dz) > 1e-4 {
				refCamDX, refCamDZ, hasRefCamera = dx, dz, true
			}
			if diagram.IsChecked {
				break
			}
		}
	}

	baseColorHex := GetVaseRingColor(vase.ColorCombination, 0)
	vaseTransparency := math.Max(0.0, math.Min(1.0, vase.Transparency))

	sb.WriteString(fmt.Sprintf(`VASE_HAS_DATA = True
VASE_PLANT_NAME = %q
VASE_STACK_HEIGHT = %d
VASE_COLOR_COMBINATION = %d
VASE_BASE_COLOR_HEX = %q
VASE_TRANSPARENCY = %.6f
VASE_GLOBAL_RADIUS_MM = %.6f
VASE_P1_H_MM = %.6f
VASE_P2_H_MM = %.6f
VASE_P2_BASE_H_MM = %.6f
VASE_RING_HEIGHT_MM = %.6f
VASE_BASE_RING_SPAN_MM = %.6f
VASE_H_PLANCHER_MM = %.6f
VASE_BULBOUS_START_MAG_MM = %.6f
VASE_BULBOUS_END_ANGLE_DEG = %.6f
VASE_BULBOUS_END_MAG_MM = %.6f
VASE_D_BASE_OUT_DY_AT_BOTTOM = %.6f
VASE_WALL_SUBDIVISIONS = %d
VASE_IS_CURVED_WALL = %s
VASE_HAS_LIP = %s
VASE_RADIAL_REPETITIONS = %d
VASE_HAS_REF_CAMERA = %s
VASE_REF_CAM_DX = %.6f
VASE_REF_CAM_DZ = %.6f

`,
		plant.Name, effectiveStackHeight, vase.ColorCombination, baseColorHex, vaseTransparency,
		globalR, p1H, p2H, p2HBase, ringHeight, baseRingSpan, hPlancher,
		startMag, endAngleDeg, endMag, dBaseOutDyAtBottom,
		sWall, pyBool(isCurvedWall), pyBool(hasLip), radialRepetitions,
		pyBool(hasRefCamera), refCamDX, refCamDZ,
	))

	writePyFloatSlice(sb, "VASE_BASE_OUT_DELTA_R_LUT", baseOutDeltaRLUT)
	writePyFloatSlice(sb, "VASE_BASE_IN_DELTA_R_LUT", baseInDeltaRLUT)
	writePyFloatSlice(sb, "VASE_RING_DELTA_R_LUT", ringDeltaRLUT)

	sb.WriteString("VASE_UPPER_CRYSTAL_RINGS = [\n")
	for h := 1; h < effectiveStackHeight; h++ {
		sb.WriteString(fmt.Sprintf(
			"    {\"ring_index\": %d, \"dy_mm\": %.5f, \"theta_rad\": %.6f, \"palette_hex\": %q},\n",
			h, dys[h], dxs[h]/globalR, GetVaseRingColor(vase.ColorCombination, h),
		))
	}
	sb.WriteString("]\n\n")

	sb.WriteString("VASE_BASE_PROFILE = [\n")
	for i := range M {
		thOut := math.Atan2(cBaseOutP2[i].Z, cBaseOutP2[i].X)
		thIn := math.Atan2(cBaseInP2[i].Z, cBaseInP2[i].X)
		sb.WriteString(fmt.Sprintf(
			"    (%.6f, %.6f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f),\n",
			thOut, thIn,
			math.Hypot(cBaseOutP2[i].X, cBaseOutP2[i].Z),
			math.Hypot(cBaseOutStP1[i].X, cBaseOutStP1[i].Z),
			math.Hypot(cBaseOutCarvedP1[i].X, cBaseOutCarvedP1[i].Z),
			cBaseOutCarvedP1[i].Y,
			math.Hypot(cBaseInP2[i].X, cBaseInP2[i].Z),
			math.Hypot(cBaseInStP1[i].X, cBaseInStP1[i].Z),
			math.Hypot(cBaseInCarvedP1[i].X, cBaseInCarvedP1[i].Z),
			cBaseInCarvedP1[i].Y,
			math.Hypot(cBaseWallLipBot[i].X, cBaseWallLipBot[i].Z),
			cBaseWallLipBot[i].Y,
			math.Hypot(cBaseLipBot[i].X, cBaseLipBot[i].Z),
			math.Hypot(cBaseLipTop[i].X, cBaseLipTop[i].Z),
		))
	}
	sb.WriteString("]\n\n")

	sb.WriteString("VASE_RING_PROFILE = [\n")
	for i := range M {
		thOut := math.Atan2(cRingOutStP2[i].Z, cRingOutStP2[i].X)
		thIn := math.Atan2(cRingInStP2[i].Z, cRingInStP2[i].X)
		sb.WriteString(fmt.Sprintf(
			"    (%.6f, %.6f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f),\n",
			thOut, thIn,
			math.Hypot(cRingOutStP2[i].X, cRingOutStP2[i].Z),
			math.Hypot(cRingOutStP1[i].X, cRingOutStP1[i].Z),
			math.Hypot(cRingOutP2[i].X, cRingOutP2[i].Z),
			math.Hypot(cRingOutCarvedP1[i].X, cRingOutCarvedP1[i].Z),
			cRingOutCarvedP1[i].Y,
			math.Hypot(cRingInStP2[i].X, cRingInStP2[i].Z),
			math.Hypot(cRingInStP1[i].X, cRingInStP1[i].Z),
			math.Hypot(cRingInP2[i].X, cRingInP2[i].Z),
			math.Hypot(cRingInCarvedP1[i].X, cRingInCarvedP1[i].Z),
			cRingInCarvedP1[i].Y,
			math.Hypot(cRingWallLipBot[i].X, cRingWallLipBot[i].Z),
			cRingWallLipBot[i].Y,
			math.Hypot(cRingLipBot[i].X, cRingLipBot[i].Z),
			math.Hypot(cRingLipTop[i].X, cRingLipTop[i].Z),
		))
	}
	sb.WriteString("]\n\n")
	return true
}

// WritePyGalleryGueridonData writes prefixed GUERIDON_* Python geometry tables for rendering
// the 3-ring rotated/stacked black Guéridon with flush glass windows on its horizontal areas.
func WritePyGalleryGueridonData(sb *strings.Builder, plant *PlantAbstract, numRings int) bool {
	if numRings < 1 {
		numRings = 3
	}
	globalR, sideLength, scaleY, zStart, radialRepetitions,
		_, resampledBaseBottom, resampledBaseTop,
		_, trapezeRotatedStepDX, trapezeRotatedStepDY,
		hasTrapezeConstantThickness, ok := sampleVaseTrapezeCanonicalArcs(plant)
	if !ok {
		sb.WriteString("GUERIDON_HAS_DATA = False\n\n")
		return false
	}

	vase := plant.TubeVaseAbstract
	p1H := zStart + vase.TopPlaneHeight*sideLength*scaleY
	p2H := zStart + vase.BottomPlaneHeight*sideLength*scaleY
	if p1H <= p2H+1e-6 {
		sb.WriteString("GUERIDON_HAS_DATA = False\n\n")
		return false
	}
	ringHeight := p1H - p2H
	projAngleRad := -vase.ProjectionAngle * math.Pi / 180.0
	carvedParam := math.Max(0.0, math.Min(1.0, vase.CarvedOutTopRingsParameter))

	nResampled := min(len(resampledBaseBottom), len(resampledBaseTop))
	resampledBotYs := make([]float64, nResampled)
	resampledTopYs := make([]float64, nResampled)
	for i := range nResampled {
		resampledBotYs[i] = resampledBaseBottom[i].Y
		resampledTopYs[i] = resampledBaseTop[i].Y
	}

	deltaYContact := ComputeVaseTrapezeContactStepDYForCurves(plant, hasTrapezeConstantThickness, resampledBotYs, resampledTopYs)
	sWall := max(VaseTrapezeWallSubdivisions(plant), 8)
	isCurvedWall := IsVaseTrapezeCurvedWallActive(plant)
	lipHeight, lipWidth, _, hasLip := VaseTrapezeLipDimensionsForMode(plant, hasTrapezeConstantThickness)

	// Compute exact seated rotated step (independent of preview sliders or StackHeight)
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
		if vLen := math.Hypot(vx, vy); vLen > 0 {
			vx, vy = vx/vLen, vy/vLen
		}
	}
	verticalThickness := vase.RelativeVerticalThickness * sideLength
	rotatedStepDX := growthVectorX + verticalThickness*vx
	rotatedStepDY := (growthVectorY + verticalThickness*vy) * scaleY
	if hasTrapezeConstantThickness {
		rotatedStepDX = trapezeRotatedStepDX
		rotatedStepDY = trapezeRotatedStepDY
	}
	if rotContact := ComputeVaseTrapezeRotatedContactStepDY(plant, hasTrapezeConstantThickness); rotContact > 1e-6 {
		rotatedStepDY = rotContact
	}
	rotatedStepDY = ComputeVaseTrapezeLipRotatedStepDY(plant, rotatedStepDY, ringHeight, hasTrapezeConstantThickness)
	if rotatedStepDY <= 1e-3 {
		rotatedStepDY = 0.62 * ringHeight
	}
	rotatedStepTheta := rotatedStepDX / globalR

	curBottom, curTop := buildBaseRingSTL(resampledBaseBottom, resampledBaseTop, radialRepetitions, 0.0)
	rawN := min(len(curBottom), len(curTop))
	if rawN < 3 {
		sb.WriteString("GUERIDON_HAS_DATA = False\n\n")
		return false
	}

	projectPoint := func(pt vector3, planeHeight float64) vector3 {
		origTheta := math.Atan2(pt.Z, pt.X)
		r := math.Hypot(pt.X, pt.Z)
		deltaY := planeHeight - pt.Y
		rProj := math.Max(1e-3, r+deltaY*math.Tan(projAngleRad))
		return vector3{
			X: rProj * math.Cos(origTheta),
			Y: planeHeight,
			Z: rProj * math.Sin(origTheta),
		}
	}

	var ringTopP1, ringBottomP1, ringTopP2, ringBottomP2 []vector3
	for i := range rawN {
		tp1 := projectPoint(curTop[i], p1H)
		bp1 := projectPoint(curBottom[i], p1H)
		tp2 := projectPoint(curTop[i], p2H)
		bp2 := projectPoint(curBottom[i], p2H)
		if len(ringTopP1) > 0 {
			prevT := ringTopP1[len(ringTopP1)-1]
			prevB := ringBottomP1[len(ringBottomP1)-1]
			if math.Hypot(tp1.X-prevT.X, tp1.Z-prevT.Z) < 1e-3 && math.Hypot(bp1.X-prevB.X, bp1.Z-prevB.Z) < 1e-3 {
				continue
			}
		}
		ringTopP1 = append(ringTopP1, tp1)
		ringBottomP1 = append(ringBottomP1, bp1)
		ringTopP2 = append(ringTopP2, tp2)
		ringBottomP2 = append(ringBottomP2, bp2)
	}
	if len(ringTopP1) > 2 {
		last := len(ringTopP1) - 1
		if math.Hypot(ringTopP1[last].X-ringTopP1[0].X, ringTopP1[last].Z-ringTopP1[0].Z) < 1e-3 &&
			math.Hypot(ringBottomP1[last].X-ringBottomP1[0].X, ringBottomP1[last].Z-ringBottomP1[0].Z) < 1e-3 {
			ringTopP1 = ringTopP1[:last]
			ringBottomP1 = ringBottomP1[:last]
			ringTopP2 = ringTopP2[:last]
			ringBottomP2 = ringBottomP2[:last]
		}
	}

	M := len(ringTopP1)
	if M < 3 {
		sb.WriteString("GUERIDON_HAS_DATA = False\n\n")
		return false
	}

	var sumRTop, sumRBottom float64
	for i := range M {
		sumRTop += math.Hypot(ringTopP2[i].X, ringTopP2[i].Z)
		sumRBottom += math.Hypot(ringBottomP2[i].X, ringBottomP2[i].Z)
	}

	cOuterUncarvedP1, cInnerUncarvedP1 := ringTopP1, ringBottomP1
	cOuterStraightP2, cInnerStraightP2 := ringTopP2, ringBottomP2
	if sumRBottom > sumRTop {
		cOuterUncarvedP1, cInnerUncarvedP1 = ringBottomP1, ringTopP1
		cOuterStraightP2, cInnerStraightP2 = ringBottomP2, ringTopP2
	}

	basePlateHeight := vase.BasePlateHeight * sideLength
	hRingBottom := 0.09 * ringHeight
	if vase.HasRingBottom && basePlateHeight > 0 {
		hRingBottom = math.Min(basePlateHeight, 0.35*ringHeight)
	}

	ringDeltaR := func(localY float64) float64 {
		return EvalVaseTrapezeRingWallDeltaR(plant, localY, p1H, p2H, deltaYContact)
	}
	offsetCurve := func(src []vector3) []vector3 {
		if !isCurvedWall {
			return src
		}
		out := make([]vector3, len(src))
		for i, pt := range src {
			nx, ny, nz := OffsetRadialPoint(pt.X, pt.Y, pt.Z, ringDeltaR(pt.Y))
			out[i] = vector3{X: nx, Y: ny, Z: nz}
		}
		return out
	}
	interpolatePlancher := func(cP2, cUncarvedP1 []vector3, u float64) []vector3 {
		plancher := make([]vector3, M)
		for i := range M {
			p2, p1 := cP2[i], cUncarvedP1[i]
			plancher[i] = vector3{
				X: (1.0-u)*p2.X + u*p1.X,
				Y: (1.0-u)*p2.Y + u*p1.Y,
				Z: (1.0-u)*p2.Z + u*p1.Z,
			}
		}
		return plancher
	}

	uPlancher := hRingBottom / ringHeight
	cOuterFloorStraight := interpolatePlancher(cOuterStraightP2, cOuterUncarvedP1, uPlancher)
	cInnerFloorStraight := interpolatePlancher(cInnerStraightP2, cInnerUncarvedP1, uPlancher)
	cInnerPlancher := offsetCurve(cInnerFloorStraight)

	computeCarvedOut := func(cTop, cBottom []vector3, param float64) []vector3 {
		rMin, rMax := math.MaxFloat64, -math.MaxFloat64
		for i := range M {
			r := math.Hypot(cTop[i].X, cTop[i].Z)
			rMin = math.Min(rMin, r)
			rMax = math.Max(rMax, r)
		}
		rRange := rMax - rMin
		carved := make([]vector3, M)
		for i := range M {
			ptTop, ptBottom := cTop[i], cBottom[i]
			r := math.Hypot(ptTop.X, ptTop.Z)
			coeff := 0.0
			if rRange > 1e-6 {
				coeff = param * (rMax - r) / rRange
			}
			sx := (1.0-coeff)*ptTop.X + coeff*ptBottom.X
			sy := (1.0-coeff)*ptTop.Y + coeff*ptBottom.Y
			sz := (1.0-coeff)*ptTop.Z + coeff*ptBottom.Z
			if isCurvedWall {
				sx, sy, sz = OffsetRadialPoint(sx, sy, sz, ringDeltaR(sy))
			}
			carved[i] = vector3{X: sx, Y: sy, Z: sz}
		}
		return carved
	}

	cOuterP1 := computeCarvedOut(cOuterUncarvedP1, cOuterFloorStraight, carvedParam)
	cInnerP1 := computeCarvedOut(cInnerUncarvedP1, cInnerFloorStraight, carvedParam)
	cOuterP2 := offsetCurve(cOuterStraightP2)

	apparatus := computeRingBottomApparatusVec3(
		plant, cOuterStraightP2, cOuterUncarvedP1, cInnerPlancher,
		p2H, ringHeight, hRingBottom, 0.0, isCurvedWall, ringDeltaR,
	)
	cOuterWallBot := cOuterP2
	if apparatus.activeFootRim {
		cOuterWallBot = apparatus.cOuterWallBot
	}

	cWallLipBot, cLipBot, cLipTop := cOuterP1, cOuterP1, cOuterP1
	if hasLip {
		cWallLipBot, cLipBot, cLipTop = computeVaseTrapezeLipCurvesVec3(
			cOuterWallBot, cOuterP1, cOuterStraightP2, cOuterUncarvedP1,
			p2H, ringHeight, 0.0, lipHeight, lipWidth, isCurvedWall, ringDeltaR,
		)
	}

	const lutSteps = 256
	deltaRLUT := make([]float64, lutSteps+1)
	for s := 0; s <= lutSteps; s++ {
		deltaRLUT[s] = ringDeltaR(p2H + (float64(s)/float64(lutSteps))*ringHeight)
	}

	hasRefCamera := false
	refCamDX, refCamDZ := 1.0, 1.0
	for _, diagram := range plant.TubeVase3DDiagrams {
		if diagram.Rendered3DShape != nil {
			dx := diagram.Rendered3DShape.ViewX - diagram.Rendered3DShape.TargetX
			dz := diagram.Rendered3DShape.ViewZ - diagram.Rendered3DShape.TargetZ
			if math.Hypot(dx, dz) > 1e-4 {
				refCamDX, refCamDZ, hasRefCamera = dx, dz, true
			}
			if diagram.IsChecked {
				break
			}
		}
	}

	sb.WriteString(fmt.Sprintf(`GUERIDON_HAS_DATA = True
GUERIDON_PLANT_NAME = %q
GUERIDON_GLOBAL_RADIUS_MM = %.6f
GUERIDON_P1_H_MM = %.6f
GUERIDON_P2_H_MM = %.6f
GUERIDON_RING_HEIGHT_MM = %.6f
GUERIDON_H_RING_BOTTOM_MM = %.6f
GUERIDON_DELTA_Y_CONTACT_MM = %.6f
GUERIDON_WALL_SUBDIVISIONS = %d
GUERIDON_IS_CURVED_WALL = %s
GUERIDON_HAS_LIP = %s
GUERIDON_HAS_FOOT_RIM = %s
GUERIDON_Y_RECESS_MM = %.6f
GUERIDON_FLOOR_CENTER_X_MM = %.6f
GUERIDON_FLOOR_CENTER_Z_MM = %.6f
GUERIDON_HAS_REF_CAMERA = %s
GUERIDON_REF_CAM_DX = %.6f
GUERIDON_REF_CAM_DZ = %.6f

`,
		plant.Name, globalR, p1H, p2H, ringHeight, hRingBottom, deltaYContact, sWall,
		pyBool(isCurvedWall), pyBool(hasLip), pyBool(apparatus.activeFootRim),
		apparatus.yRecess, apparatus.centerX, apparatus.centerZ,
		pyBool(hasRefCamera), refCamDX, refCamDZ,
	))

	writePyFloatSlice(sb, "GUERIDON_DELTA_R_LUT", deltaRLUT)

	sb.WriteString("GUERIDON_LAYERS = [\n")
	for k := range numRings {
		sb.WriteString(fmt.Sprintf(
			"    {\"ring_index\": %d, \"dy_rel_mm\": %.5f, \"theta_rad\": %.6f},\n",
			k+1, float64(k)*rotatedStepDY, float64(k)*rotatedStepTheta,
		))
	}
	sb.WriteString("]\n\n")

	sb.WriteString("GUERIDON_RING_PROFILE = [\n")
	for i := range M {
		thOut := math.Atan2(cOuterStraightP2[i].Z, cOuterStraightP2[i].X)
		thIn := math.Atan2(cInnerStraightP2[i].Z, cInnerStraightP2[i].X)
		sb.WriteString(fmt.Sprintf(
			"    (%.6f, %.6f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f),\n",
			thOut, thIn,
			math.Hypot(cOuterStraightP2[i].X, cOuterStraightP2[i].Z),
			math.Hypot(cOuterUncarvedP1[i].X, cOuterUncarvedP1[i].Z),
			math.Hypot(cOuterP2[i].X, cOuterP2[i].Z),
			math.Hypot(cOuterP1[i].X, cOuterP1[i].Z),
			cOuterP1[i].Y,
			math.Hypot(cInnerStraightP2[i].X, cInnerStraightP2[i].Z),
			math.Hypot(cInnerUncarvedP1[i].X, cInnerUncarvedP1[i].Z),
			math.Hypot(cInnerPlancher[i].X, cInnerPlancher[i].Z),
			cInnerPlancher[i].Y,
			math.Hypot(cInnerP1[i].X, cInnerP1[i].Z),
			cInnerP1[i].Y,
			math.Hypot(cWallLipBot[i].X, cWallLipBot[i].Z),
			cWallLipBot[i].Y,
			math.Hypot(cLipBot[i].X, cLipBot[i].Z),
			math.Hypot(cLipTop[i].X, cLipTop[i].Z),
		))
	}
	sb.WriteString("]\n\n")

	sb.WriteString("GUERIDON_FOOT_RIM_PROFILE = [\n")
	if apparatus.activeFootRim {
		for i := range M {
			ow := apparatus.cOuterWallBot[i]
			fo := apparatus.cFootOut[i]
			fi := apparatus.cFootIn[i]
			ro := apparatus.cRecessOut[i]
			sb.WriteString(fmt.Sprintf(
				"    (%.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f),\n",
				ow.X, ow.Y, ow.Z, fo.X, fo.Y, fo.Z, fi.X, fi.Y, fi.Z, ro.X, ro.Y, ro.Z,
			))
		}
	}
	sb.WriteString("]\n\n")
	return true
}

// WritePyGallerySuspensionData writes prefixed SUSP_* Python geometry tables for rendering
// the Tube Vase ceiling suspension (sculptural phyllotactic rings + spherical white opal
// void lamps nestled inside against the rings + fine ceiling suspension cables) inside the Gallery / Museum scene.
func WritePyGallerySuspensionData(sb *strings.Builder, plant *PlantAbstract) bool {
	if plant == nil || plant.PlantType != Suspension || plant.TubeVaseAbstract == nil {
		sb.WriteString("SUSP_HAS_DATA = False\n\n")
		return false
	}

	vase := plant.TubeVaseAbstract
	radialRepetitions := max(vase.RadialRepetitions, 1)
	sideLength := plant.RhombusSideLength
	if sideLength <= 0 {
		sideLength = 200.0
	}

	globalR, thickness, ringBottoms, ringTops, ok := ComputeTubeVaseResampledRingCurves(plant)
	if !ok || len(ringBottoms) == 0 || len(ringTops) == 0 {
		sb.WriteString("SUSP_HAS_DATA = False\n\n")
		return false
	}
	resampledBaseBottom := ringBottoms[0]
	resampledBaseTop := ringTops[0]

	var checkedDiagram *TubeVase3DDiagram
	for _, diagram := range plant.TubeVase3DDiagrams {
		if diagram.IsChecked {
			checkedDiagram = diagram
			break
		}
	}
	if checkedDiagram == nil && len(plant.TubeVase3DDiagrams) > 0 {
		checkedDiagram = plant.TubeVase3DDiagrams[0]
	}

	hasRefCamera := false
	refCamDX := -1.0
	refCamDZ := 0.0
	if checkedDiagram != nil && checkedDiagram.Rendered3DShape != nil {
		rs := checkedDiagram.Rendered3DShape
		dx := rs.ViewX - rs.TargetX
		dz := rs.ViewZ - rs.TargetZ
		if math.Hypot(dx, dz) > 1e-4 {
			refCamDX = dx
			refCamDZ = dz
			hasRefCamera = true
		}
	}

	layerConfigs := ComputeTubeVaseActiveLayerConfigs(plant, checkedDiagram, globalR)
	if len(layerConfigs) == 0 {
		sb.WriteString("SUSP_HAS_DATA = False\n\n")
		return false
	}

	voidLampDiameter := vase.VoidLampDiameter
	if voidLampDiameter <= 0 {
		voidLampDiameter = DefaultTubeVaseVoidLampDiameter
	}

	voidLamps := ComputeTubeVaseVoidLampsFromRingCurves(
		radialRepetitions,
		globalR,
		thickness,
		ringBottoms,
		ringTops,
		layerConfigs,
		voidLampDiameter,
	)

	var layers []blenderSuspensionLayer
	for h, cfg := range layerConfigs {
		layers = append(layers, blenderSuspensionLayer{
			index:    h,
			dyMM:     cfg.DY,
			thetaRad: cfg.ThetaOffset,
			colorHex: GetVaseRingColor(vase.ColorCombination, h),
		})
	}

	hHoriz := EffectiveHorizontalRingsHeight(plant)
	if hHoriz > 0 && len(layerConfigs) > 0 {
		massiveBot0, _ := buildBaseRingSTL(resampledBaseBottom, resampledBaseTop, radialRepetitions, layerConfigs[0].ThetaOffset)
		minYBottom := math.MaxFloat64
		for _, p := range massiveBot0 {
			if p.Y+layerConfigs[0].DY < minYBottom {
				minYBottom = p.Y + layerConfigs[0].DY
			}
		}
		layers = append(layers, blenderSuspensionLayer{
			index:      0,
			dyMM:       0,
			thetaRad:   layerConfigs[0].ThetaOffset,
			colorHex:   GetVaseRingColor(vase.ColorCombination, 0),
			isHorizCap: true,
			horizMinY:  minYBottom,
			horizMaxY:  minYBottom + hHoriz,
		})

		lastIdx := len(layerConfigs) - 1
		lastCurveIdx := min(max(layerConfigs[lastIdx].Index, 0), len(ringBottoms)-1)
		_, massiveTopLast := buildBaseRingSTL(ringBottoms[lastCurveIdx], ringTops[lastCurveIdx], radialRepetitions, layerConfigs[lastIdx].ThetaOffset)
		maxYTop := -math.MaxFloat64
		for _, p := range massiveTopLast {
			if p.Y+layerConfigs[lastIdx].DY > maxYTop {
				maxYTop = p.Y + layerConfigs[lastIdx].DY
			}
		}
		layers = append(layers, blenderSuspensionLayer{
			index:      lastIdx,
			dyMM:       0,
			thetaRad:   layerConfigs[lastIdx].ThetaOffset,
			colorHex:   GetVaseRingColor(vase.ColorCombination, lastIdx),
			isHorizCap: true,
			horizMinY:  maxYTop - hHoriz,
			horizMaxY:  maxYTop,
		})
	}

	nBase := min(len(resampledBaseBottom), len(resampledBaseTop))
	if nBase < 3 {
		sb.WriteString("SUSP_HAS_DATA = False\n\n")
		return false
	}

	transparency := math.Max(0.0, math.Min(0.95, vase.Transparency))
	voidLampIntensity := vase.VoidLampIntensity
	if voidLampIntensity <= 0 {
		voidLampIntensity = DefaultTubeVaseVoidLampIntensity
	}

	sb.WriteString(fmt.Sprintf(`SUSP_HAS_DATA = True
SUSP_PLANT_NAME = %q
SUSP_RADIAL_REPETITIONS = %d
SUSP_RADIAL_THICKNESS_MM = %.6f
SUSP_GLOBAL_RADIUS_MM = %.6f
SUSP_OUTER_RADIUS_MM = %.6f
SUSP_TRANSPARENCY = %.4f
SUSP_VOID_LAMP_INTENSITY = %.4f
SUSP_VOID_LAMP_DIAMETER = %.4f
SUSP_EMITTED_LAMP_DIAMETER = %.4f
SUSP_HAS_REF_CAMERA = %s
SUSP_REF_CAM_DX = %.6f
SUSP_REF_CAM_DZ = %.6f

`,
		plant.Name,
		radialRepetitions, thickness, globalR, globalR+thickness,
		transparency, voidLampIntensity, voidLampDiameter, voidLampDiameter,
		pyBool(hasRefCamera), refCamDX, refCamDZ,
	))

	sb.WriteString("SUSP_BASE_BOTTOM = [\n")
	for i := range nBase {
		p := resampledBaseBottom[i]
		th := math.Atan2(p.Z, p.X)
		r := math.Hypot(p.X, p.Z)
		sb.WriteString(fmt.Sprintf("    (%.6f, %.4f, %.4f),\n", th, r, p.Y))
	}
	sb.WriteString("]\n\n")

	sb.WriteString("SUSP_BASE_TOP = [\n")
	for i := range nBase {
		p := resampledBaseTop[i]
		th := math.Atan2(p.Z, p.X)
		r := math.Hypot(p.X, p.Z)
		sb.WriteString(fmt.Sprintf("    (%.6f, %.4f, %.4f),\n", th, r, p.Y))
	}
	sb.WriteString("]\n\n")

	if IsTubeVaseVariableVerticalThicknessActive(plant) {
		sb.WriteString("SUSP_RING_BOTTOMS = [\n")
		for _, rb := range ringBottoms {
			sb.WriteString("    [\n")
			nPts := min(nBase, len(rb))
			for i := range nPts {
				p := rb[i]
				th := math.Atan2(p.Z, p.X)
				r := math.Hypot(p.X, p.Z)
				sb.WriteString(fmt.Sprintf("        (%.6f, %.4f, %.4f),\n", th, r, p.Y))
			}
			sb.WriteString("    ],\n")
		}
		sb.WriteString("]\n\n")

		sb.WriteString("SUSP_RING_TOPS = [\n")
		for _, rt := range ringTops {
			sb.WriteString("    [\n")
			nPts := min(nBase, len(rt))
			for i := range nPts {
				p := rt[i]
				th := math.Atan2(p.Z, p.X)
				r := math.Hypot(p.X, p.Z)
				sb.WriteString(fmt.Sprintf("        (%.6f, %.4f, %.4f),\n", th, r, p.Y))
			}
			sb.WriteString("    ],\n")
		}
		sb.WriteString("]\n\n")
	} else {
		sb.WriteString("SUSP_RING_BOTTOMS = []\nSUSP_RING_TOPS = []\n\n")
	}

	sb.WriteString("SUSP_LAYERS = [\n")
	for _, l := range layers {
		sb.WriteString(fmt.Sprintf(
			"    {\"index\": %d, \"dy_mm\": %.5f, \"theta_rad\": %.6f, \"color_hex\": %q, \"is_horiz\": %s, \"horiz_min_y\": %.5f, \"horiz_max_y\": %.5f},\n",
			l.index, l.dyMM, l.thetaRad, l.colorHex, pyBool(l.isHorizCap), l.horizMinY, l.horizMaxY,
		))
	}
	sb.WriteString("]\n\n")

	sb.WriteString("SUSP_VOID_LAMPS = [\n")
	for _, vl := range voidLamps {
		sb.WriteString(fmt.Sprintf(
			"    {\"layer\": %d, \"void_idx\": %d, \"theta_rad\": %.6f, \"y_mm\": %.5f, \"r_in_mm\": %.5f, \"r_out_mm\": %.5f, \"void_radius_mm\": %.5f, \"sphere_radius_mm\": %.5f, \"center_r_mm\": %.5f},\n",
			vl.LayerIndex, vl.VoidIndex, vl.ThetaCenter, vl.YCenter,
			vl.InnerRadius, vl.OuterRadius, vl.VoidInscribedRadius,
			vl.SphereRadius, vl.CenterRadius,
		))
	}
	sb.WriteString("]\n\n")
	return true
}
