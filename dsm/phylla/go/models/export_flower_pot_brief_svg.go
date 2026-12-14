package models

import "math"

// FlowerPotBriefSpecs holds the exact mathematical and engineering specifications
// of a VaseTrapeze Flower Pot for the editorial brief PDF and 2D technical drawings.
type FlowerPotBriefSpecs struct {
	PlantName          string
	N, M               int
	RhombusAngleDeg    float64
	RhombusSideMM      float64
	StackPotCount      int
	SinglePotHeightMM  float64
	OuterRimEqDiamMM   float64
	OuterMaxSpanXMM    float64
	OuterMaxSpanZMM    float64
	BaseEqDiamMM       float64
	WallThickMM        float64
	LipThickMM         float64
	LipOverhangMM      float64
	LipCollarHeightMM  float64
	BottomGrossMM      float64
	BottomSlabMM       float64
	FootRimHeightMM    float64
	FootRimWidthMM     float64
	DrainageHoleDiamMM float64
	FillLineHeightMM   float64
	StackPitchDYMM        float64
	StackRotationDeg      float64
	TotalStackHeightMM    float64
	TotalStackWidthMM     float64
	ShippingNestPitchDYMM float64
	Shipping3PotHeightMM  float64
	WeightKg              float64
	SolidVolumeCm3        float64
	StepShelfHeightMM     float64
	HasLip                bool
	IsSteppedLip          bool
	HasFillLine           bool
	HasDrainageHole       bool
	HasFootRim            bool
	HasRingBottom         bool
}

type flowerPot2DGeometry struct {
	specs             FlowerPotBriefSpecs
	p1H, p2H          float64
	ringHeight        float64
	hRingBottom       float64
	deltaYContact     float64
	isCurvedWall      bool
	hasLip            bool
	isSteppedLip      bool
	stepShelfH        float64
	hasFillLine       bool
	yFillLocal        float64
	grooveDepth       float64
	grooveHalfH       float64
	cOuterP2          []vector3
	cOuterP1          []vector3
	cInnerP2          []vector3
	cInnerP1          []vector3
	cInnerPlancher    []vector3
	cWallLipBot       []vector3
	cLipBot           []vector3
	cLipTop           []vector3
	cInnerWallStepBot []vector3
	cInnerStepOut     []vector3
	cInnerLipTop      []vector3
	apparatus         ringBottomApparatusVec3
	layers            []blenderTerraceLayer
	deltaRAtY         func(localY float64) float64
}

func extractFlowerPot2DGeometry(plant *PlantAbstract) (*flowerPot2DGeometry, bool) {
	if plant == nil || plant.PlantType != VaseTrapeze || plant.TubeVaseAbstract == nil {
		return nil, false
	}
	metrics, ok := computeVaseTrapezePotMetrics(plant)
	if !ok {
		return nil, false
	}

	vase := plant.TubeVaseAbstract
	radialRepetitions := max(vase.RadialRepetitions, 1)
	sideLength := plant.RhombusSideLength
	if sideLength <= 0 {
		sideLength = 120.0
	}
	stackHeight := max(plant.StackHeight, 1)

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
	globalR := circumference * float64(radialRepetitions) / (2.0 * math.Pi)

	gc := plant.GrowthCurve2D
	tgc := vase.TopGrowthCurve2D
	if gc == nil || tgc == nil ||
		gc.StartHalfwayArcShapeGrid == nil ||
		tgc.TopStartHalfwayArcShapeGrid == nil ||
		len(gc.StartHalfwayArcShapeGrid.StartHalfwayArcShapes) == 0 ||
		len(tgc.TopStartHalfwayArcShapeGrid.TopStartHalfwayArcShapes) == 0 {
		return nil, false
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

	scaleY := vase.RibbonVerticalScale
	if scaleY == 0 {
		scaleY = 1.0
	}
	zStart := vase.Z_Ribbon * sideLength
	if len(curvePoints) > 0 {
		y0 := curvePoints[0].Y
		for i := range curvePoints {
			curvePoints[i].Y = zStart + scaleY*(curvePoints[i].Y-y0)
		}
		for i := range topCurvePoints {
			topCurvePoints[i].Y = zStart + scaleY*(topCurvePoints[i].Y-y0)
		}
	}

	targetAngles, anglesBottom, bottomPoints, anglesTop, topPoints := getTargetAnglesSTL(curvePoints, topCurvePoints, 0.5, radialRepetitions)
	if len(targetAngles) < 4 {
		return nil, false
	}
	expectedDegrees := 360.0 / float64(radialRepetitions)
	resampledBaseBottom := resampleCurveAtAnglesSTL(anglesBottom, bottomPoints, targetAngles, expectedDegrees)
	resampledBaseTop := resampleCurveAtAnglesSTL(anglesTop, topPoints, targetAngles, expectedDegrees)

	var trapezeRotatedStepDX, trapezeRotatedStepDY float64
	var hasTrapezeConstantThickness bool
	if len(resampledBaseBottom) == len(targetAngles) && len(resampledBaseTop) == len(targetAngles) {
		baseBottomY := make([]float64, len(targetAngles))
		for i, pt := range resampledBaseBottom {
			baseBottomY[i] = pt.Y
		}
		if newBottomY, newTopY, _, rotDX, rotDY, okC := ComputeVaseTrapezeConstant3DThickness(plant, globalR, targetAngles, baseBottomY); okC {
			for i := range targetAngles {
				resampledBaseBottom[i].Y = newBottomY[i]
				resampledBaseTop[i].Y = newTopY[i]
			}
			trapezeRotatedStepDX = rotDX
			trapezeRotatedStepDY = rotDY
			hasTrapezeConstantThickness = true
		}
	}

	p1H := zStart + vase.TopPlaneHeight*sideLength*scaleY
	p2H := zStart + vase.BottomPlaneHeight*sideLength*scaleY
	if p1H <= p2H+1e-6 {
		return nil, false
	}
	ringHeight := p1H - p2H
	projAngleRad := -vase.ProjectionAngle * math.Pi / 180.0

	nResampled := min(len(resampledBaseBottom), len(resampledBaseTop))
	resampledBotYs := make([]float64, nResampled)
	resampledTopYs := make([]float64, nResampled)
	for i := range nResampled {
		resampledBotYs[i] = resampledBaseBottom[i].Y
		resampledTopYs[i] = resampledBaseTop[i].Y
	}
	deltaYContact := ComputeVaseTrapezeContactStepDYForCurves(plant, hasTrapezeConstantThickness, resampledBotYs, resampledTopYs)
	isCurvedWall := IsVaseTrapezeCurvedWallActive(plant)
	deltaRFn := func(localY float64) float64 {
		if !isCurvedWall {
			return 0.0
		}
		return EvalVaseTrapezeRingWallDeltaR(plant, localY, p1H, p2H, deltaYContact)
	}

	projectPoint := func(pt vector3, planeH float64) vector3 {
		dy := planeH - pt.Y
		r := math.Hypot(pt.X, pt.Z)
		if r < 1e-6 {
			return vector3{X: pt.X, Y: planeH, Z: pt.Z}
		}
		rNew := r + dy*math.Tan(projAngleRad)
		if rNew < 0.1 {
			rNew = 0.1
		}
		return vector3{X: pt.X * (rNew / r), Y: planeH, Z: pt.Z * (rNew / r)}
	}

	M := nResampled
	cOuterStraightP2 := make([]vector3, M)
	cOuterUncarvedP1 := make([]vector3, M)
	cInnerStraightP2 := make([]vector3, M)
	cInnerUncarvedP1 := make([]vector3, M)
	cOuterP2 := make([]vector3, M)
	cOuterP1 := make([]vector3, M)
	cInnerP2 := make([]vector3, M)
	cInnerP1 := make([]vector3, M)

	for i := range M {
		cOuterStraightP2[i] = projectPoint(resampledBaseBottom[i], p2H)
		cOuterUncarvedP1[i] = projectPoint(resampledBaseBottom[i], p1H)
		cInnerStraightP2[i] = projectPoint(resampledBaseTop[i], p2H)
		cInnerUncarvedP1[i] = projectPoint(resampledBaseTop[i], p1H)

		drBot := deltaRFn(p2H)
		drTop := deltaRFn(p1H)
		ox2, oy2, oz2 := OffsetRadialPoint(cOuterStraightP2[i].X, cOuterStraightP2[i].Y, cOuterStraightP2[i].Z, drBot)
		ox1, oy1, oz1 := OffsetRadialPoint(cOuterUncarvedP1[i].X, cOuterUncarvedP1[i].Y, cOuterUncarvedP1[i].Z, drTop)
		ix2, iy2, iz2 := OffsetRadialPoint(cInnerStraightP2[i].X, cInnerStraightP2[i].Y, cInnerStraightP2[i].Z, drBot)
		ix1, iy1, iz1 := OffsetRadialPoint(cInnerUncarvedP1[i].X, cInnerUncarvedP1[i].Y, cInnerUncarvedP1[i].Z, drTop)
		cOuterP2[i] = vector3{X: ox2, Y: oy2, Z: oz2}
		cOuterP1[i] = vector3{X: ox1, Y: oy1, Z: oz1}
		cInnerP2[i] = vector3{X: ix2, Y: iy2, Z: iz2}
		cInnerP1[i] = vector3{X: ix1, Y: iy1, Z: iz1}
	}

	hRingBottom := 0.0
	if vase.HasRingBottom && vase.BasePlateHeight > 0 {
		hRingBottom = math.Min(vase.BasePlateHeight*sideLength, ringHeight)
	}
	cInnerPlancher := make([]vector3, M)
	if hRingBottom > 0 {
		u := hRingBottom / ringHeight
		for i := range M {
			px := (1.0-u)*cInnerStraightP2[i].X + u*cInnerUncarvedP1[i].X
			py := (1.0-u)*cInnerStraightP2[i].Y + u*cInnerUncarvedP1[i].Y
			pz := (1.0-u)*cInnerStraightP2[i].Z + u*cInnerUncarvedP1[i].Z
			if isCurvedWall {
				px, py, pz = OffsetRadialPoint(px, py, pz, deltaRFn(py))
			}
			cInnerPlancher[i] = vector3{X: px, Y: py, Z: pz}
		}
	} else {
		copy(cInnerPlancher, cInnerP2)
	}

	apparatus := computeRingBottomApparatusVec3(
		plant, cOuterStraightP2, cOuterUncarvedP1, cInnerPlancher,
		p2H, ringHeight, hRingBottom, 0.0, isCurvedWall, deltaRFn,
	)
	cOuterWallBot := cOuterP2
	if apparatus.activeFootRim && len(apparatus.cOuterWallBot) == M {
		cOuterWallBot = apparatus.cOuterWallBot
	}

	lipHeightMM, lipWidthMM, _, hasLip := VaseTrapezeLipDimensionsForMode(plant, hasTrapezeConstantThickness)
	isSteppedLip := IsVaseTrapezeSteppedLipActive(plant)
	stepShelfH := VaseTrapezeSteppedLipShelfHeight(plant, hasTrapezeConstantThickness)
	cWallLipBot := make([]vector3, M)
	cLipBot := make([]vector3, M)
	cLipTop := make([]vector3, M)
	cInnerWallStepBot := make([]vector3, M)
	cInnerStepOut := make([]vector3, M)
	cInnerLipTop := make([]vector3, M)
	copy(cInnerWallStepBot, cInnerP1)
	copy(cInnerStepOut, cInnerP1)
	copy(cInnerLipTop, cInnerP1)
	if hasLip && isSteppedLip {
		wlb, ocRows, iws, icRows, _, _ := computeVaseTrapezeSteppedLipGridVec3(
			cOuterWallBot, cOuterP1, cOuterStraightP2, cOuterUncarvedP1,
			cInnerPlancher, cInnerP1, cInnerStraightP2, cInnerUncarvedP1,
			p2H, ringHeight, 0.0, lipHeightMM, lipWidthMM, stepShelfH, 1, isCurvedWall, deltaRFn, deltaRFn,
		)
		if len(ocRows) >= 2 && len(icRows) >= 2 {
			cWallLipBot = wlb
			cLipBot = ocRows[0]
			cLipTop = ocRows[len(ocRows)-1]
			cInnerWallStepBot = iws
			cInnerStepOut = icRows[0]
			cInnerLipTop = icRows[len(icRows)-1]
		}
	} else if hasLip {
		cWallLipBot, cLipBot, cLipTop = computeVaseTrapezeLipCurvesVec3(
			cOuterWallBot, cOuterP1, cOuterStraightP2, cOuterUncarvedP1,
			p2H, ringHeight, 0.0, lipHeightMM, lipWidthMM, isCurvedWall, deltaRFn,
		)
	} else {
		copy(cWallLipBot, cOuterP1)
		copy(cLipBot, cOuterP1)
		copy(cLipTop, cOuterP1)
	}

	yFillLocal, grooveDepth, grooveHalfH, hasFillLine := ComputeVaseTrapezeFillLevelLineParams(
		plant, p1H, p2H, hRingBottom, hasTrapezeConstantThickness,
	)

	// Stacking pitch and rotation
	rotStepTheta := ComputeVaseTrapezeRotatedStepTheta(plant, hasTrapezeConstantThickness)
	rotContact := ComputeVaseTrapezeRotatedContactStepDY(plant, hasTrapezeConstantThickness)
	stackPitchDY := ComputeVaseTrapezeLipRotatedStepDY(plant, rotContact, ringHeight, hasTrapezeConstantThickness)
	if hasTrapezeConstantThickness && trapezeRotatedStepDY > 0 && stackPitchDY <= 0 {
		stackPitchDY = trapezeRotatedStepDY
	}
	if hasTrapezeConstantThickness && math.Abs(trapezeRotatedStepDX) > 1e-9 && math.Abs(rotStepTheta) < 1e-9 {
		rotStepTheta = trapezeRotatedStepDX / globalR
	}

	// Unrotated nesting pitch for compact shipping stack (DeltaTheta == 0)
	_, shippingNestPitchDY := ComputeVaseTrapezeUnrotatedStepDYs(
		plant, globalR, resampledBotYs, resampledTopYs, hasTrapezeConstantThickness,
	)
	if shippingNestPitchDY <= 1e-3 {
		shippingNestPitchDY = ringHeight * 0.25
	}
	shipping3PotHeight := 2.0*shippingNestPitchDY + ringHeight

	potCount := max(stackHeight-1, 1)
	layers := make([]blenderTerraceLayer, 0, potCount)
	for k := 0; k < potCount; k++ {
		layers = append(layers, blenderTerraceLayer{
			ringIndex: k + 1,
			dyRelMM:   float64(k) * stackPitchDY,
			thetaRad:  float64(k) * rotStepTheta,
		})
	}

	// Bounding extents of single pot (lip top) and base
	minX, maxX := math.Inf(1), math.Inf(-1)
	minZ, maxZ := math.Inf(1), math.Inf(-1)
	for _, pt := range cLipTop {
		if pt.X < minX {
			minX = pt.X
		}
		if pt.X > maxX {
			maxX = pt.X
		}
		if pt.Z < minZ {
			minZ = pt.Z
		}
		if pt.Z > maxZ {
			maxZ = pt.Z
		}
	}

	baseArea := polygonSignedAreaXZ(cOuterP2)
	baseEqDiam := 2.0 * math.Sqrt(baseArea/math.Pi)

	drainDiam := 0.0
	if apparatus.activeHole && len(apparatus.cHoleTop) > 0 {
		var rSum float64
		for _, pt := range apparatus.cHoleTop {
			rSum += math.Hypot(pt.X-apparatus.centerX, pt.Z-apparatus.centerZ)
		}
		drainDiam = 2.0 * (rSum / float64(len(apparatus.cHoleTop)))
	}

	// Overall stacked bounding width in X
	stackMinX, stackMaxX := math.Inf(1), math.Inf(-1)
	for _, layer := range layers {
		cosT := math.Cos(layer.thetaRad)
		sinT := math.Sin(layer.thetaRad)
		for _, pt := range cLipTop {
			rx := pt.X*cosT - pt.Z*sinT
			if rx < stackMinX {
				stackMinX = rx
			}
			if rx > stackMaxX {
				stackMaxX = rx
			}
		}
	}

	rotDeg := math.Mod(rotStepTheta*180.0/math.Pi, 360.0)
	if rotDeg < 0 {
		rotDeg += 360.0
	}

	specs := FlowerPotBriefSpecs{
		PlantName:          plant.Name,
		N:                  plant.N,
		M:                  plant.M,
		RhombusAngleDeg:    plant.RhombusInsideAngle,
		RhombusSideMM:      sideLength,
		StackPotCount:      potCount,
		SinglePotHeightMM:  ringHeight,
		OuterRimEqDiamMM:   metrics.outerRimDiamMM,
		OuterMaxSpanXMM:    maxX - minX,
		OuterMaxSpanZMM:    maxZ - minZ,
		BaseEqDiamMM:       baseEqDiam,
		WallThickMM:        metrics.wallThickMM,
		LipThickMM:         metrics.lipThickMM,
		LipOverhangMM:      metrics.lipOverhangMM,
		LipCollarHeightMM:  metrics.lipCollarHeightMM,
		BottomGrossMM:      metrics.bottomGrossMM,
		BottomSlabMM:       metrics.bottomSlabMM,
		FootRimHeightMM:    metrics.footRimHeightMM,
		FootRimWidthMM:     vase.FootRimWidth * sideLength,
		DrainageHoleDiamMM: drainDiam,
		FillLineHeightMM:   yFillLocal - p2H,
		StackPitchDYMM:        stackPitchDY,
		StackRotationDeg:      rotDeg,
		TotalStackHeightMM:    float64(potCount-1)*stackPitchDY + ringHeight,
		TotalStackWidthMM:     stackMaxX - stackMinX,
		ShippingNestPitchDYMM: shippingNestPitchDY,
		Shipping3PotHeightMM:  shipping3PotHeight,
		WeightKg:              metrics.weightKg,
		SolidVolumeCm3:        metrics.solidVolumeCm3,
		StepShelfHeightMM:     stepShelfH,
		HasLip:                hasLip,
		IsSteppedLip:          isSteppedLip,
		HasFillLine:           hasFillLine,
		HasDrainageHole:       apparatus.activeHole,
		HasFootRim:            apparatus.activeFootRim,
		HasRingBottom:         hRingBottom > 0,
	}

	return &flowerPot2DGeometry{
		specs:             specs,
		p1H:               p1H,
		p2H:               p2H,
		ringHeight:        ringHeight,
		hRingBottom:       hRingBottom,
		deltaYContact:     deltaYContact,
		isCurvedWall:      isCurvedWall,
		hasLip:            hasLip,
		isSteppedLip:      isSteppedLip,
		stepShelfH:        stepShelfH,
		hasFillLine:       hasFillLine,
		yFillLocal:        yFillLocal,
		grooveDepth:       grooveDepth,
		grooveHalfH:       grooveHalfH,
		cOuterP2:          cOuterP2,
		cOuterP1:          cOuterP1,
		cInnerP2:          cInnerP2,
		cInnerP1:          cInnerP1,
		cInnerPlancher:    cInnerPlancher,
		cWallLipBot:       cWallLipBot,
		cLipBot:           cLipBot,
		cLipTop:           cLipTop,
		cInnerWallStepBot: cInnerWallStepBot,
		cInnerStepOut:     cInnerStepOut,
		cInnerLipTop:      cInnerLipTop,
		apparatus:         apparatus,
		layers:            layers,
		deltaRAtY:         deltaRFn,
	}, true
}
