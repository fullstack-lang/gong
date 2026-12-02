package models

import (
	"fmt"
	"math"
	"strings"
)

type blenderCrystalRingLayer struct {
	ringIndex  int
	dyMM       float64
	thetaRad   float64
	paletteHex string
}

// GenerateVaseTrapezeCrystalTableBlenderPy generates a self-contained Blender Python (.py) script
// that builds and renders the Vase Trapeze (bulbous Base_Plate + stacked rotated rings) standing
// on a French walnut salon table with fresh cut flowers on top.
//
// Key physical & artistic specifications:
//   - Vase base (Base_Plate, spanning from Z=0 on the tabletop up to the top rim of bottom ring h=0)
//     is normalized to an exact height of 25.0 cm (0.250 m), scaling all upper stacked rings proportionally.
//   - Vase base and stacked rings use authentic multi-colored full-lead crystal shaders (IOR = 1.565 +
//     Beer–Lambert Volume Absorption) inspired by the haute cristalleries of Eastern France
//     (Saint-Louis, Baccarat, Daum Nancy, Lalique Alsace).
//   - Interior crystal water column with concave meniscus + airy bouquet of sculpted cut flowers rising
//     through the open rings and blooming gracefully above the top crystal ring.
func GenerateVaseTrapezeCrystalTableBlenderPy(plant *PlantAbstract) string {
	if plant == nil || plant.PlantType != VaseTrapeze || plant.TubeVaseAbstract == nil {
		return ""
	}

	vase := plant.TubeVaseAbstract
	radialRepetitions := max(vase.RadialRepetitions, 1)
	sideLength := plant.RhombusSideLength
	if sideLength <= 0 {
		sideLength = 100.0
	}
	relativeVerticalThickness := vase.RelativeVerticalThickness
	relativeRotatedTorusSeparation := vase.RelativeRotatedTorusSeparation
	rotRatio := vase.RotationRatio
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
	globalR := circumference * float64(radialRepetitions) / (2 * math.Pi)

	gc := plant.GrowthCurve2D
	tgc := vase.TopGrowthCurve2D
	if gc == nil || tgc == nil ||
		gc.StartHalfwayArcShapeGrid == nil ||
		tgc.TopStartHalfwayArcShapeGrid == nil ||
		len(gc.StartHalfwayArcShapeGrid.StartHalfwayArcShapes) == 0 ||
		len(tgc.TopStartHalfwayArcShapeGrid.TopStartHalfwayArcShapes) == 0 {
		return ""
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
		return ""
	}
	expectedDegrees := 360.0 / float64(radialRepetitions)
	resampledBaseBottom := resampleCurveAtAnglesSTL(anglesBottom, bottomPoints, targetAngles, expectedDegrees)
	resampledBaseTop := resampleCurveAtAnglesSTL(anglesTop, topPoints, targetAngles, expectedDegrees)

	var trapezeUnrotatedStepDY, trapezeRotatedStepDX, trapezeRotatedStepDY float64
	var hasTrapezeConstantThickness bool
	if len(resampledBaseBottom) == len(targetAngles) && len(resampledBaseTop) == len(targetAngles) {
		baseBottomY := make([]float64, len(targetAngles))
		for i, pt := range resampledBaseBottom {
			baseBottomY[i] = pt.Y
		}
		if newBottomY, newTopY, unrotDY, rotDX, rotDY, ok := ComputeVaseTrapezeConstant3DThickness(plant, globalR, targetAngles, baseBottomY); ok {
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

	p1H := zStart + vase.TopPlaneHeight*sideLength*scaleY
	p2H := zStart + vase.BottomPlaneHeight*sideLength*scaleY
	p2HBase := zStart + vase.BaseRingBottomPlaneHeight*sideLength*scaleY
	if p2HBase <= 1e-3 {
		p2HBase = p2H
	}
	if p1H <= p2H+1e-6 || p1H <= p2HBase+1e-6 || p2HBase <= 1e-6 {
		return ""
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
	sWall := VaseTrapezeWallSubdivisions(plant)
	if sWall < 8 {
		sWall = 8
	}
	isCurvedWall := IsVaseTrapezeCurvedWallActive(plant)
	lipHeight, lipWidth, _, hasLip := VaseTrapezeLipDimensionsForMode(plant, hasTrapezeConstantThickness)

	// Compute stack offsets for h = 0 .. effectiveStackHeight-1 (at least 1 upper crystal ring)
	effectiveStackHeight := max(stackHeight, 2)
	dxs := make([]float64, effectiveStackHeight)
	dys := make([]float64, effectiveStackHeight)
	{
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
		verticalThickness := relativeVerticalThickness * sideLength
		rotatedSeparation := relativeRotatedTorusSeparation * sideLength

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
		if rotRatio+1e-9 < float64(numSteps)/float64(effectiveStackHeight) && len(resampledBotYs) > 0 {
			unrotatedStepDYBase, unrotatedStepDYRing = ComputeVaseTrapezeUnrotatedStepDYs(
				plant, globalR, resampledBotYs, resampledTopYs, hasTrapezeConstantThickness,
			)
		}
		var cumDX, cumDY float64
		for k := 1; k <= numSteps; k++ {
			stepOrder := numSteps - k + 1
			threshold := float64(stepOrder) / float64(effectiveStackHeight)
			if rotRatio+1e-9 >= threshold {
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

	// Build canonical curves at thetaOffset = 0
	curBottom, curTop := buildBaseRingSTL(resampledBaseBottom, resampledBaseTop, radialRepetitions, 0.0)
	rawN := min(len(curBottom), len(curTop))
	if rawN < 3 {
		return ""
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
		return ""
	}

	var sumRTopBase, sumRBotBase, sumRTopRing, sumRBotRing float64
	for i := range M {
		sumRTopBase += math.Hypot(topP2Base[i].X, topP2Base[i].Z)
		sumRBotBase += math.Hypot(botP2Base[i].X, botP2Base[i].Z)
		sumRTopRing += math.Hypot(topP2[i].X, topP2[i].Z)
		sumRBotRing += math.Hypot(botP2[i].X, botP2[i].Z)
	}

	bottomIsOuterBase := sumRBotBase > sumRTopBase
	cBaseOutP2 := topP2Base
	cBaseInP2 := botP2Base
	cBaseOutStP1 := topP1
	cBaseInStP1 := botP1
	if bottomIsOuterBase {
		cBaseOutP2 = botP2Base
		cBaseInP2 = topP2Base
		cBaseOutStP1 = botP1
		cBaseInStP1 = topP1
	}

	bottomIsOuterRing := sumRBotRing > sumRTopRing
	cRingOutStP2 := topP2
	cRingInStP2 := botP2
	cRingOutStP1 := topP1
	cRingInStP1 := botP1
	if bottomIsOuterRing {
		cRingOutStP2 = botP2
		cRingInStP2 = topP2
		cRingOutStP1 = botP1
		cRingInStP1 = topP1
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
		rMin := math.MaxFloat64
		rMax := -math.MaxFloat64
		for i := range M {
			r := math.Hypot(cTop[i].X, cTop[i].Z)
			if r < rMin {
				rMin = r
			}
			if r > rMax {
				rMax = r
			}
		}
		rRange := rMax - rMin
		out := make([]vector3, M)
		for i := range M {
			ptT := cTop[i]
			ptB := cBot[i]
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

	cBaseWallLipBot := cBaseOutCarvedP1
	cBaseLipBot := cBaseOutCarvedP1
	cBaseLipTop := cBaseOutCarvedP1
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

	cRingWallLipBot := cRingOutCarvedP1
	cRingLipBot := cRingOutCarvedP1
	cRingLipTop := cRingOutCarvedP1
	if hasLip {
		cRingWallLipBot, cRingLipBot, cRingLipTop = computeVaseTrapezeLipCurvesVec3(
			cRingOutP2, cRingOutCarvedP1, cRingOutStP2, cRingOutStP1,
			p2H, ringHeight, 0.0, lipHeight, lipWidth, isCurvedWall, ringDeltaR,
		)
	}

	// Base plate bulbous Hermite/Bezier parameters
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

	// Sample 1D radial curvature LUTs
	const lutSteps = 128
	baseOutDeltaRLUT := make([]float64, lutSteps+1)
	baseInDeltaRLUT := make([]float64, lutSteps+1)
	ringDeltaRLUT := make([]float64, lutSteps+1)
	for s := 0; s <= lutSteps; s++ {
		u := float64(s) / float64(lutSteps)
		lyBase := p2HBase + u*baseRingSpan
		lyRing := p2H + u*ringHeight
		baseOutDeltaRLUT[s] = baseOuterDeltaR(lyBase)
		baseInDeltaRLUT[s] = baseInnerDeltaR(lyBase)
		ringDeltaRLUT[s] = ringDeltaR(lyRing)
	}

	var upperLayers []blenderCrystalRingLayer
	for h := 1; h < effectiveStackHeight; h++ {
		upperLayers = append(upperLayers, blenderCrystalRingLayer{
			ringIndex:  h,
			dyMM:       dys[h],
			thetaRad:   dxs[h] / globalR,
			paletteHex: GetVaseRingColor(vase.ColorCombination, h),
		})
	}

	// Reference camera direction from ThreeJS diagram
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
	refCamDX := 1.0
	refCamDZ := 1.0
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

	slug := sanitizeBlenderSlug(plant.Name)
	var sb strings.Builder
	sb.Grow(160 * 1024)

	sb.WriteString(fmt.Sprintf(`# -*- coding: utf-8 -*-
"""
Blender East-of-France Haute Cristallerie Table Vase Script — Generated by Phylla (Gong DSM)
Plant: %s (N=%d, M=%d, RadialRepetitions=%d, StackHeight=%d, Angle=%.1f°, Side=%.1f mm)

Scene overview:
  • Vase Trapeze bulbous crystal base (exact 25.0 cm / 0.250 m height) + %d stacked rotated crystal rings
  • Multi-colored full-lead crystal shaders (IOR 1.565 + Beer–Lambert Volume Absorption) inspired by
    the haute cristalleries of Eastern France (Saint-Louis, Baccarat, Daum Nancy, Lalique Alsace)
  • Crystal water column with concave capillary meniscus + airy bouquet of sculpted cut flowers on top
  • Standing on a satin-polished French walnut salon guéridon table (Z = 0.750 m) backlit by a
    Lorraine/Haussmannian casement window

How to use in Blender (4.x / 5.x LTS):
  1. Open Blender -> switch to the 'Scripting' workspace tab.
  2. Click 'Open', select this .py file, and click 'Run Script' (▶).
  3. Or run headlessly:
       blender --background --python %s_crystal_vase_blender.py
"""

import math
import os
import random
import bpy
from mathutils import Vector, Matrix

# ==============================================================================
# USER CONFIGURATION
# ==============================================================================
PLANT_NAME = %q
PLANT_SLUG = %q

# Exact physical height of the Vase Base (Base_Plate + integrated bottom ring h=0): 25.0 cm
VASE_BASE_TARGET_HEIGHT_M = 0.250000
TABLE_TOP_Z_M = 0.750000

# Scene & botanical toggles
USE_EAST_FRANCE_CRYSTAL_PALETTE = True
ADD_WATER_AND_FLOWERS = True
ADD_SALON_TABLE_AND_ROOM = True
RANDOM_SEED = 42

# Render settings (override via PHYLLA_* env vars for quick headless previews)
RENDERING_PRECISION = %q
AUTO_RENDER_IMAGE = os.environ.get("PHYLLA_NO_RENDER", "0") != "1"
RENDER_RESOLUTION_X = int(os.environ.get("PHYLLA_RES_X", "%d"))
RENDER_RESOLUTION_Y = int(os.environ.get("PHYLLA_RES_Y", "%d"))
CYCLES_SAMPLES = int(os.environ.get("PHYLLA_SAMPLES", "%d"))

# ==============================================================================
# PHYLLA VASE TRAPEZE GEOMETRY DATA (millimeters, degrees & radians)
# ==============================================================================
GLOBAL_RADIUS_MM = %.6f
P1_H_MM = %.6f
P2_H_MM = %.6f
P2_BASE_H_MM = %.6f
RING_HEIGHT_MM = %.6f
BASE_RING_SPAN_MM = %.6f
H_PLANCHER_MM = %.6f
BULBOUS_START_MAG_MM = %.6f
BULBOUS_END_ANGLE_DEG = %.6f
BULBOUS_END_MAG_MM = %.6f
D_BASE_OUT_DY_AT_BOTTOM = %.6f
WALL_SUBDIVISIONS = %d
IS_CURVED_WALL = %s
HAS_LIP = %s
RADIAL_REPETITIONS = %d
HAS_REF_CAMERA = %s
REF_CAM_DX = %.6f
REF_CAM_DZ = %.6f

`,
		plant.Name, plant.N, plant.M, radialRepetitions, effectiveStackHeight, plant.RhombusInsideAngle, sideLength,
		len(upperLayers),
		slug,
		plant.Name, slug,
		string(ResolvePlantRenderingPrecision(plant)),
		ResolvePlantRenderingPrecision(plant).ScaleResolution(1440),
		ResolvePlantRenderingPrecision(plant).ScaleResolution(1800),
		ResolvePlantRenderingPrecision(plant).ScaleSamples(192),
		globalR, p1H, p2H, p2HBase, ringHeight, baseRingSpan, hPlancher,
		startMag, endAngleDeg, endMag, dBaseOutDyAtBottom,
		sWall, pyBool(isCurvedWall), pyBool(hasLip), radialRepetitions,
		pyBool(hasRefCamera), refCamDX, refCamDZ,
	))

	writeFloatLUT := func(varName string, vals []float64) {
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

	writeFloatLUT("BASE_OUT_DELTA_R_LUT", baseOutDeltaRLUT)
	writeFloatLUT("BASE_IN_DELTA_R_LUT", baseInDeltaRLUT)
	writeFloatLUT("RING_DELTA_R_LUT", ringDeltaRLUT)

	sb.WriteString("UPPER_CRYSTAL_RINGS = [\n")
	for _, l := range upperLayers {
		sb.WriteString(fmt.Sprintf(
			"    {\"ring_index\": %d, \"dy_mm\": %.5f, \"theta_rad\": %.6f, \"palette_hex\": %q},\n",
			l.ringIndex, l.dyMM, l.thetaRad, l.paletteHex,
		))
	}
	sb.WriteString("]\n\n")

	// BASE_PROFILE per azimuth i in 0..M-1:
	// (th_out, th_in, r_out_p2base, r_out_st_p1, r_out_top, y_out_top,
	//  r_in_p2base, r_in_st_p1, r_in_top, y_in_top,
	//  r_wall_lip_bot, y_lip_bot, r_lip_bot, r_lip_top)
	sb.WriteString("BASE_PROFILE = [\n")
	for i := range M {
		thOut := math.Atan2(cBaseOutP2[i].Z, cBaseOutP2[i].X)
		thIn := math.Atan2(cBaseInP2[i].Z, cBaseInP2[i].X)
		rOutP2B := math.Hypot(cBaseOutP2[i].X, cBaseOutP2[i].Z)
		rOutStP1 := math.Hypot(cBaseOutStP1[i].X, cBaseOutStP1[i].Z)
		rOutTop := math.Hypot(cBaseOutCarvedP1[i].X, cBaseOutCarvedP1[i].Z)
		yOutTop := cBaseOutCarvedP1[i].Y

		rInP2B := math.Hypot(cBaseInP2[i].X, cBaseInP2[i].Z)
		rInStP1 := math.Hypot(cBaseInStP1[i].X, cBaseInStP1[i].Z)
		rInTop := math.Hypot(cBaseInCarvedP1[i].X, cBaseInCarvedP1[i].Z)
		yInTop := cBaseInCarvedP1[i].Y

		rWallLipBot := math.Hypot(cBaseWallLipBot[i].X, cBaseWallLipBot[i].Z)
		yLipBot := cBaseWallLipBot[i].Y
		rLipBot := math.Hypot(cBaseLipBot[i].X, cBaseLipBot[i].Z)
		rLipTop := math.Hypot(cBaseLipTop[i].X, cBaseLipTop[i].Z)

		sb.WriteString(fmt.Sprintf(
			"    (%.6f, %.6f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f),\n",
			thOut, thIn,
			rOutP2B, rOutStP1, rOutTop, yOutTop,
			rInP2B, rInStP1, rInTop, yInTop,
			rWallLipBot, yLipBot, rLipBot, rLipTop,
		))
	}
	sb.WriteString("]\n\n")

	// RING_PROFILE per azimuth i in 0..M-1:
	// (th_out, th_in, r_out_st_p2, r_out_st_p1, r_out_p2, r_out_top, y_out_top,
	//  r_in_st_p2, r_in_st_p1, r_in_p2, r_in_top, y_in_top,
	//  r_wall_lip_bot, y_lip_bot, r_lip_bot, r_lip_top)
	sb.WriteString("RING_PROFILE = [\n")
	for i := range M {
		thOut := math.Atan2(cRingOutStP2[i].Z, cRingOutStP2[i].X)
		thIn := math.Atan2(cRingInStP2[i].Z, cRingInStP2[i].X)
		rOutStP2 := math.Hypot(cRingOutStP2[i].X, cRingOutStP2[i].Z)
		rOutStP1 := math.Hypot(cRingOutStP1[i].X, cRingOutStP1[i].Z)
		rOutP2 := math.Hypot(cRingOutP2[i].X, cRingOutP2[i].Z)
		rOutTop := math.Hypot(cRingOutCarvedP1[i].X, cRingOutCarvedP1[i].Z)
		yOutTop := cRingOutCarvedP1[i].Y

		rInStP2 := math.Hypot(cRingInStP2[i].X, cRingInStP2[i].Z)
		rInStP1 := math.Hypot(cRingInStP1[i].X, cRingInStP1[i].Z)
		rInP2 := math.Hypot(cRingInP2[i].X, cRingInP2[i].Z)
		rInTop := math.Hypot(cRingInCarvedP1[i].X, cRingInCarvedP1[i].Z)
		yInTop := cRingInCarvedP1[i].Y

		rWallLipBot := math.Hypot(cRingWallLipBot[i].X, cRingWallLipBot[i].Z)
		yLipBot := cRingWallLipBot[i].Y
		rLipBot := math.Hypot(cRingLipBot[i].X, cRingLipBot[i].Z)
		rLipTop := math.Hypot(cRingLipTop[i].X, cRingLipTop[i].Z)

		sb.WriteString(fmt.Sprintf(
			"    (%.6f, %.6f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f, %.3f),\n",
			thOut, thIn,
			rOutStP2, rOutStP1, rOutP2, rOutTop, yOutTop,
			rInStP2, rInStP1, rInP2, rInTop, yInTop,
			rWallLipBot, yLipBot, rLipBot, rLipTop,
		))
	}
	sb.WriteString("]\n\n")

	sb.WriteString(blenderCrystalVasePythonEngine)
	return sb.String()
}

const blenderCrystalVasePythonEngine = `# ==============================================================================
# EAST-OF-FRANCE HAUTE CRISTALLERIE & FLORAL STILL-LIFE ENGINE
# ==============================================================================

GOLDEN_ANGLE = math.radians(137.507764)

# Authentic colors inspired by the crystal manufactories of Eastern France
# (Lorraine & Alsace: Saint-Louis 1586, Baccarat 1764, Daum Nancy 1878, Lalique 1921).
# Each entry specifies:
#   - name: heritage glassmaker color title
#   - absorb_rgb: linear RGB transmittance color for Beer–Lambert Volume Absorption
#   - shadow_rgb: tinted caustic shadow transmittance cast onto the polished tabletop
#   - optical_depth: target 2-wall Beer–Lambert strength (higher = deeper jewel saturation)
EAST_OF_FRANCE_CRYSTAL_PALETTE = [
    {
        "name": "Bleu_Cobalt_de_Saint_Louis",
        "absorb_rgb": (0.018, 0.165, 0.965),
        "shadow_rgb": (0.14, 0.34, 0.92),
        "optical_depth": 1.95,
    },
    {
        "name": "Rouge_a_l_Or_de_Baccarat",
        "absorb_rgb": (0.965, 0.024, 0.075),
        "shadow_rgb": (0.92, 0.14, 0.22),
        "optical_depth": 2.05,
    },
    {
        "name": "Ambre_Imperial_Daum_Nancy",
        "absorb_rgb": (0.975, 0.460, 0.025),
        "shadow_rgb": (0.95, 0.58, 0.14),
        "optical_depth": 1.80,
    },
    {
        "name": "Vert_Chartreuse_de_Saint_Louis",
        "absorb_rgb": (0.055, 0.910, 0.280),
        "shadow_rgb": (0.18, 0.84, 0.36),
        "optical_depth": 1.85,
    },
    {
        "name": "Amethyste_de_Lorraine",
        "absorb_rgb": (0.520, 0.055, 0.935),
        "shadow_rgb": (0.58, 0.20, 0.88),
        "optical_depth": 1.95,
    },
    {
        "name": "Aigue_Marine_d_Alsace",
        "absorb_rgb": (0.045, 0.780, 0.945),
        "shadow_rgb": (0.20, 0.76, 0.90),
        "optical_depth": 1.65,
    },
    {
        "name": "Rose_Tourmaline_Lalique",
        "absorb_rgb": (0.955, 0.210, 0.480),
        "shadow_rgb": (0.92, 0.38, 0.58),
        "optical_depth": 1.75,
    },
]


def ensure_node_tree(id_block):
    if getattr(id_block, "node_tree", None) is None and hasattr(id_block, "use_nodes"):
        id_block.use_nodes = True
    return id_block.node_tree


def srgb_to_linear(c):
    if c <= 0.04045:
        return c / 12.92
    return ((c + 0.055) / 1.055) ** 2.4


def hex_to_linear_rgb(hex_str):
    s = hex_str.strip().lstrip("#")
    if len(s) != 6:
        return (0.2, 0.4, 0.9)
    return (
        srgb_to_linear(int(s[0:2], 16) / 255.0),
        srgb_to_linear(int(s[2:4], 16) / 255.0),
        srgb_to_linear(int(s[4:6], 16) / 255.0),
    )


def set_socket(node, names, value):
    if isinstance(names, str):
        names = (names,)
    for name in names:
        if name in node.inputs:
            try:
                node.inputs[name].default_value = value
                return True
            except Exception:
                continue
    return False


def clear_all_datablocks():
    fresh_scene = bpy.data.scenes.new("__phylla_crystal_vase_init__")
    if bpy.context.window is not None:
        bpy.context.window.scene = fresh_scene
    for sc in list(bpy.data.scenes):
        if sc != fresh_scene:
            bpy.data.scenes.remove(sc, do_unlink=True)

    for block_collection in (
        bpy.data.objects,
        bpy.data.meshes,
        bpy.data.curves,
        bpy.data.materials,
        bpy.data.lights,
        bpy.data.cameras,
        bpy.data.collections,
        bpy.data.worlds,
    ):
        for item in list(block_collection):
            block_collection.remove(item, do_unlink=True)

    return fresh_scene


def make_collection(name, parent=None):
    col = bpy.data.collections.new(name)
    if parent is not None:
        parent.children.link(col)
    return col


def add_mesh_object(name, verts, faces, collection, material=None, smooth=True):
    if not verts or not faces:
        return None
    mesh = bpy.data.meshes.new(name + "_Mesh")
    mesh.from_pydata(verts, [], faces)
    mesh.update(calc_edges=True)
    if smooth:
        if hasattr(mesh, "shade_smooth"):
            mesh.shade_smooth()
        else:
            for poly in mesh.polygons:
                poly.use_smooth = True
    else:
        if hasattr(mesh, "shade_flat"):
            mesh.shade_flat()

    obj = bpy.data.objects.new(name, mesh)
    collection.objects.link(obj)
    if material is not None:
        obj.data.materials.append(material)
    return obj


class MeshBuilder:
    """Fast batch accumulator for botanical & furniture geometry sharing one material."""

    def __init__(self):
        self.verts = []
        self.faces = []

    def add_verts_faces(self, new_verts, new_faces):
        base = len(self.verts)
        self.verts.extend(new_verts)
        for f in new_faces:
            self.faces.append(tuple(base + idx for idx in f))

    def add_grid(self, rows, cyclic_u=False, flip=False):
        if len(rows) < 2:
            return
        nu = len(rows[0])
        if nu < 2:
            return
        idx_rows = []
        for row in rows:
            base = len(self.verts)
            self.verts.extend(row)
            idx_rows.append(list(range(base, base + nu)))
        u_limit = nu if cyclic_u else nu - 1
        for r in range(len(rows) - 1):
            r0 = idx_rows[r]
            r1 = idx_rows[r + 1]
            for i in range(u_limit):
                ni = (i + 1) % nu
                if flip:
                    self.faces.append((r0[i], r1[i], r1[ni], r0[ni]))
                else:
                    self.faces.append((r0[i], r0[ni], r1[ni], r1[i]))

    def add_tube_along_frames(self, centers, normals, binormals, radii, segs=12, cap_start=True, cap_end=True):
        if len(centers) < 2:
            return
        rings = []
        for k, c in enumerate(centers):
            n_vec = normals[k]
            b_vec = binormals[k]
            rad = radii[k]
            ring = []
            for s in range(segs):
                ang = (2.0 * math.pi * s) / segs
                ca, sa = math.cos(ang), math.sin(ang)
                ring.append(c + (n_vec * ca + b_vec * sa) * rad)
            rings.append(ring)
        self.add_grid(rings, cyclic_u=True, flip=False)
        if cap_start:
            c0_idx = len(self.verts)
            self.verts.append(centers[0])
            first_base = c0_idx - len(rings) * segs
            for s in range(segs):
                ns = (s + 1) % segs
                self.faces.append((c0_idx, first_base + ns, first_base + s))
        if cap_end:
            ce_idx = len(self.verts)
            self.verts.append(centers[-1])
            last_base = ce_idx - segs - (1 if cap_start else 0)
            for s in range(segs):
                ns = (s + 1) % segs
                self.faces.append((ce_idx, last_base + s, last_base + ns))

    def build_object(self, name, collection, material=None, smooth=True):
        return add_mesh_object(name, self.verts, self.faces, collection, material=material, smooth=smooth)


def eval_lut(lut, y_val, y_min, y_span):
    if not IS_CURVED_WALL or y_span <= 1e-9 or not lut:
        return 0.0
    u = max(0.0, min(1.0, (y_val - y_min) / y_span))
    pos = u * (len(lut) - 1)
    idx = min(int(pos), len(lut) - 2)
    frac = pos - idx
    return (1.0 - frac) * lut[idx] + frac * lut[idx + 1]


# ==============================================================================
# 1. EAST-OF-FRANCE LEAD CRYSTAL, WATER, BOTANICAL & FURNITURE MATERIALS
# ==============================================================================
def create_east_france_crystal_material(piece_index, wall_thickness_m, fallback_hex="#2255cc"):
    if USE_EAST_FRANCE_CRYSTAL_PALETTE:
        spec = EAST_OF_FRANCE_CRYSTAL_PALETTE[piece_index % len(EAST_OF_FRANCE_CRYSTAL_PALETTE)]
        mat_name = f"Crystal_{piece_index:02d}_{spec['name']}"
        absorb_rgb = spec["absorb_rgb"]
        shadow_rgb = spec["shadow_rgb"]
        opt_depth = spec["optical_depth"]
    else:
        rgb = hex_to_linear_rgb(fallback_hex)
        mat_name = f"Crystal_{piece_index:02d}_Palette"
        peak = max(rgb[0], rgb[1], rgb[2], 0.05)
        absorb_rgb = (
            min(0.97, max(0.02, rgb[0] / peak * 0.95)),
            min(0.97, max(0.02, rgb[1] / peak * 0.95)),
            min(0.97, max(0.02, rgb[2] / peak * 0.95)),
        )
        shadow_rgb = rgb
        opt_depth = 1.85

    mat = bpy.data.materials.new(mat_name)
    nt = ensure_node_tree(mat)
    nodes = nt.nodes
    links = nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (640, 60)

    # Full-lead crystal (24-30% PbO: IOR 1.565) with pure diamond-white Fresnel reflections
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (60, 180)
    surf_tint = (
        0.965 + 0.035 * absorb_rgb[0],
        0.965 + 0.035 * absorb_rgb[1],
        0.965 + 0.035 * absorb_rgb[2],
        1.0,
    )
    set_socket(bsdf, "Base Color", surf_tint)
    set_socket(bsdf, "Roughness", 0.012)
    set_socket(bsdf, "IOR", 1.565)
    set_socket(bsdf, ("Transmission Weight", "Transmission"), 1.0)
    set_socket(bsdf, ("Specular IOR Level", "Specular"), 0.58)
    set_socket(bsdf, ("Coat Weight", "Clearcoat"), 0.25)
    set_socket(bsdf, ("Coat Roughness", "Clearcoat Roughness"), 0.008)
    set_socket(bsdf, "Coat IOR", 1.565)

    # Subtle jewel-caustic shadow assistance so sunlight casts rich Lorraine stained-crystal
    # colored patches onto the walnut tabletop without noise
    lp = nodes.new("ShaderNodeLightPath")
    lp.location = (-180, -80)

    shadow_fac = nodes.new("ShaderNodeMath")
    shadow_fac.operation = "MULTIPLY"
    shadow_fac.location = (80, -80)
    shadow_fac.inputs[1].default_value = 0.64
    links.new(lp.outputs["Is Shadow Ray"], shadow_fac.inputs[0])

    transp = nodes.new("ShaderNodeBsdfTransparent")
    transp.location = (80, -220)
    set_socket(transp, "Color", (shadow_rgb[0], shadow_rgb[1], shadow_rgb[2], 1.0))

    mix_sh = nodes.new("ShaderNodeMixShader")
    mix_sh.location = (360, 120)
    links.new(shadow_fac.outputs["Value"], mix_sh.inputs["Fac"])
    links.new(bsdf.outputs["BSDF"], mix_sh.inputs[1])
    links.new(transp.outputs["BSDF"], mix_sh.inputs[2])
    links.new(mix_sh.outputs["Shader"], out.inputs["Surface"])

    # Beer–Lambert Volume Absorption calibrated to actual crystal wall thickness
    eff_wall = max(wall_thickness_m, 0.0032)
    density = opt_depth / (2.0 * eff_wall)
    vol = nodes.new("ShaderNodeVolumeAbsorption")
    vol.location = (320, -180)
    set_socket(vol, "Color", (absorb_rgb[0], absorb_rgb[1], absorb_rgb[2], 1.0))
    set_socket(vol, "Density", density)
    links.new(vol.outputs["Volume"], out.inputs["Volume"])

    return mat


def create_crystal_water_material():
    mat = bpy.data.materials.new("Crystal_Vase_Water")
    nt = ensure_node_tree(mat)
    nodes = nt.nodes
    links = nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (520, 40)

    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (40, 140)
    set_socket(bsdf, "Base Color", (0.99, 0.998, 1.0, 1.0))
    set_socket(bsdf, "Roughness", 0.006)
    set_socket(bsdf, "IOR", 1.333)
    set_socket(bsdf, ("Transmission Weight", "Transmission"), 1.0)

    lp = nodes.new("ShaderNodeLightPath")
    lp.location = (-180, -100)
    shadow_fac = nodes.new("ShaderNodeMath")
    shadow_fac.operation = "MULTIPLY"
    shadow_fac.location = (40, -100)
    shadow_fac.inputs[1].default_value = 0.78
    links.new(lp.outputs["Is Shadow Ray"], shadow_fac.inputs[0])

    transp = nodes.new("ShaderNodeBsdfTransparent")
    transp.location = (40, -220)
    set_socket(transp, "Color", (0.94, 0.98, 1.0, 1.0))

    mix_sh = nodes.new("ShaderNodeMixShader")
    mix_sh.location = (300, 80)
    links.new(shadow_fac.outputs["Value"], mix_sh.inputs["Fac"])
    links.new(bsdf.outputs["BSDF"], mix_sh.inputs[1])
    links.new(transp.outputs["BSDF"], mix_sh.inputs[2])
    links.new(mix_sh.outputs["Shader"], out.inputs["Surface"])

    vol = nodes.new("ShaderNodeVolumeAbsorption")
    vol.location = (280, -160)
    set_socket(vol, "Color", (0.88, 0.97, 0.99, 1.0))
    set_socket(vol, "Density", 1.4)
    links.new(vol.outputs["Volume"], out.inputs["Volume"])
    return mat


def create_petal_material(name, inner_rgb, outer_rgb, sss_radius=(1.0, 0.45, 0.35)):
    mat = bpy.data.materials.new(name)
    nt = ensure_node_tree(mat)
    nodes = nt.nodes
    links = nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (520, 0)
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (220, 0)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    tex_coord = nodes.new("ShaderNodeTexCoord")
    tex_coord.location = (-480, 40)
    noise = nodes.new("ShaderNodeTexNoise")
    noise.location = (-280, 40)
    set_socket(noise, "Scale", 24.0)
    set_socket(noise, "Detail", 4.0)
    links.new(tex_coord.outputs["Object"], noise.inputs["Vector"])

    ramp = nodes.new("ShaderNodeMapRange")
    ramp.location = (-100, 40)
    ramp.inputs["From Min"].default_value = 0.32
    ramp.inputs["From Max"].default_value = 0.68
    ramp.inputs["To Min"].default_value = 0.0
    ramp.inputs["To Max"].default_value = 1.0
    links.new(noise.outputs["Fac"], ramp.inputs["Value"])

    mix_col = nodes.new("ShaderNodeMix")
    mix_col.data_type = "RGBA"
    mix_col.location = (60, 80)
    links.new(ramp.outputs["Result"], mix_col.inputs["Factor"])
    mix_col.inputs[6].default_value = (*inner_rgb, 1.0)
    mix_col.inputs[7].default_value = (*outer_rgb, 1.0)
    links.new(mix_col.outputs[2], bsdf.inputs["Base Color"])

    set_socket(bsdf, "Roughness", 0.34)
    set_socket(bsdf, ("Subsurface Weight", "Subsurface"), 0.42)
    set_socket(bsdf, "Subsurface Scale", 0.006)
    set_socket(bsdf, "Subsurface Radius", sss_radius)
    set_socket(bsdf, ("Sheen Weight", "Sheen"), 0.30)
    return mat


def create_foliage_material(name, base_rgb, tip_rgb, roughness=0.32):
    mat = bpy.data.materials.new(name)
    nt = ensure_node_tree(mat)
    nodes = nt.nodes
    links = nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (440, 0)
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (160, 0)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    tex_coord = nodes.new("ShaderNodeTexCoord")
    tex_coord.location = (-420, 0)
    noise = nodes.new("ShaderNodeTexNoise")
    noise.location = (-220, 0)
    set_socket(noise, "Scale", 18.0)
    links.new(tex_coord.outputs["Object"], noise.inputs["Vector"])

    mix_col = nodes.new("ShaderNodeMix")
    mix_col.data_type = "RGBA"
    mix_col.location = (-20, 40)
    links.new(noise.outputs["Fac"], mix_col.inputs["Factor"])
    mix_col.inputs[6].default_value = (*base_rgb, 1.0)
    mix_col.inputs[7].default_value = (*tip_rgb, 1.0)
    links.new(mix_col.outputs[2], bsdf.inputs["Base Color"])

    set_socket(bsdf, "Roughness", roughness)
    set_socket(bsdf, ("Subsurface Weight", "Subsurface"), 0.24)
    set_socket(bsdf, "Subsurface Scale", 0.003)
    # Botanical chlorophyll green subsurface scattering (prevents red/brown skin-SSS tint!)
    set_socket(bsdf, "Subsurface Radius", (0.22, 0.95, 0.18))
    return mat


def create_french_walnut_table_material():
    mat = bpy.data.materials.new("French_Walnut_Gueridon_Wood")
    nt = ensure_node_tree(mat)
    nodes = nt.nodes
    links = nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (640, 0)
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (340, 0)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    tex_coord = nodes.new("ShaderNodeTexCoord")
    tex_coord.location = (-680, 0)
    mapping = nodes.new("ShaderNodeMapping")
    mapping.location = (-480, 0)
    # Long, subtle cathedral French walnut grain (vernis au tampon)
    mapping.inputs["Scale"].default_value = (0.65, 9.5, 1.5)
    mapping.inputs["Rotation"].default_value = (0.0, 0.0, math.radians(8.0))
    links.new(tex_coord.outputs["Object"], mapping.inputs["Vector"])

    wave = nodes.new("ShaderNodeTexWave")
    wave.location = (-260, 110)
    wave.wave_type = "RINGS"
    wave.rings_direction = "Y"
    wave.wave_profile = "SIN"
    set_socket(wave, "Scale", 2.4)
    set_socket(wave, "Distortion", 3.6)
    set_socket(wave, "Detail", 6.0)
    set_socket(wave, "Detail Roughness", 0.65)
    links.new(mapping.outputs["Vector"], wave.inputs["Vector"])

    fine_noise = nodes.new("ShaderNodeTexNoise")
    fine_noise.location = (-260, -110)
    set_socket(fine_noise, "Scale", 95.0)
    set_socket(fine_noise, "Detail", 7.0)
    links.new(mapping.outputs["Vector"], fine_noise.inputs["Vector"])

    grain_blend = nodes.new("ShaderNodeMix")
    grain_blend.data_type = "FLOAT"
    grain_blend.location = (-80, 80)
    grain_blend.inputs["Factor"].default_value = 0.38
    links.new(wave.outputs["Fac"], grain_blend.inputs[2])
    links.new(fine_noise.outputs["Fac"], grain_blend.inputs[3])

    mix_wood = nodes.new("ShaderNodeMix")
    mix_wood.data_type = "RGBA"
    mix_wood.location = (90, 120)
    links.new(grain_blend.outputs[0], mix_wood.inputs["Factor"])
    # Deep rich French walnut heartwood (low-contrast artisanal finish so crystal caustics shine)
    mix_wood.inputs[6].default_value = (0.038, 0.018, 0.008, 1.0)
    mix_wood.inputs[7].default_value = (0.082, 0.041, 0.018, 1.0)
    links.new(mix_wood.outputs[2], bsdf.inputs["Base Color"])

    rough_map = nodes.new("ShaderNodeMapRange")
    rough_map.location = (80, -60)
    rough_map.inputs["From Min"].default_value = 0.0
    rough_map.inputs["From Max"].default_value = 1.0
    rough_map.inputs["To Min"].default_value = 0.14
    rough_map.inputs["To Max"].default_value = 0.22
    links.new(fine_noise.outputs["Fac"], rough_map.inputs["Value"])
    links.new(rough_map.outputs["Result"], bsdf.inputs["Roughness"])

    bump = nodes.new("ShaderNodeBump")
    bump.location = (140, -210)
    set_socket(bump, "Strength", 0.022)
    set_socket(bump, "Distance", 0.0005)
    links.new(fine_noise.outputs["Fac"], bump.inputs["Height"])
    links.new(bump.outputs["Normal"], bsdf.inputs["Normal"])

    # Satin French varnish (vernis au tampon) reflecting the colorful crystal vase
    set_socket(bsdf, ("Coat Weight", "Clearcoat"), 0.52)
    set_socket(bsdf, ("Coat Roughness", "Clearcoat Roughness"), 0.07)
    set_socket(bsdf, "IOR", 1.52)
    return mat


def create_simple_pbr_material(name, rgba, roughness=0.45, metallic=0.0, emission_strength=0.0):
    mat = bpy.data.materials.new(name)
    nt = ensure_node_tree(mat)
    nodes = nt.nodes
    links = nt.links
    nodes.clear()
    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (300, 0)
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (0, 0)
    set_socket(bsdf, "Base Color", rgba)
    set_socket(bsdf, "Roughness", roughness)
    set_socket(bsdf, "Metallic", metallic)
    if emission_strength > 0.0:
        set_socket(bsdf, ("Emission Color", "Emission"), rgba)
        set_socket(bsdf, "Emission Strength", emission_strength)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])
    return mat


# ==============================================================================
# 2. VASE TRAPEZE CRYSTAL GEOMETRY (EXACT 25 CM BASE + STACKED RINGS)
# ==============================================================================
def build_crystal_vase(col_vase, cam_dir_xy):
    n_az = len(BASE_PROFILE)
    if n_az < 3:
        return None, [], {}

    # Align Phylla's reference ThreeJS camera azimuth with Blender's camera direction
    view_align_rot = 0.0
    if HAS_REF_CAMERA:
        three_az = math.atan2(REF_CAM_DZ, REF_CAM_DX)
        bl_cam_az = math.atan2(cam_dir_xy[1], cam_dir_xy[0])
        view_align_rot = bl_cam_az - three_az

    # ------------------------------------------------------------------
    # Step A: Build unscaled raw Base_Plate (mm, Y-up) from floorY=0..top
    # ------------------------------------------------------------------
    s_bulb = 28
    s_wall = max(WALL_SUBDIVISIONS, 8)
    rim_u_steps = (0.10, 0.28, 0.50, 0.72, 0.90)

    beta = math.radians(BULBOUS_END_ANGLE_DEG)
    v1_r = BULBOUS_END_MAG_MM * (-math.sin(beta))
    v1_y = BULBOUS_END_MAG_MM * (-math.cos(beta))

    plancher_y = H_PLANCHER_MM
    vert_scale = (P2_BASE_H_MM - plancher_y) / max(P2_BASE_H_MM, 1e-6)

    # Collect meridian rows for clean quad-grid topology:
    # Outer path from bottom center -> bulbous foot -> bulbous wall -> Ring_0 outer wall -> lip -> fire-polished semicircular rim -> Ring_0 inner -> inner bulbous -> plancher center
    base_ring_outer_rows = [[] for _ in range(s_wall + 1)]
    base_ring_inner_rows = [[] for _ in range(s_wall + 1)]
    bulb_outer_rows = [[] for _ in range(s_bulb + 1)]
    bulb_inner_rows = [[] for _ in range(s_bulb + 1)]
    lip_rows = [[] for _ in range(3)] if HAS_LIP else []
    rim_rows = [[] for _ in range(len(rim_u_steps))]  # 5 semicircular fire-polished rim rows eliminate dark flat-rim TIR!

    raw_wall_thickness_sum = 0.0
    sum_out_x = 0.0
    sum_out_z = 0.0
    sum_in_x = 0.0
    sum_in_z = 0.0

    for i in range(n_az):
        (
            th_out0, th_in0,
            r_out_p2b, r_out_st_p1, r_out_top, y_out_top,
            r_in_p2b, r_in_st_p1, r_in_top, y_in_top,
            r_wall_lip_bot, y_lip_bot, r_lip_bot, r_lip_top,
        ) = BASE_PROFILE[i]

        th_out = th_out0 + view_align_rot
        th_in = th_in0 + view_align_rot
        co, so = math.cos(th_out), math.sin(th_out)
        ci, si = math.cos(th_in), math.sin(th_in)

        raw_wall_thickness_sum += abs(r_out_top - r_in_top)
        sum_out_x += r_out_p2b * co
        sum_out_z += r_out_p2b * so
        sum_in_x += r_in_p2b * ci
        sum_in_z += r_in_p2b * si

        # 1. Ring_0 wall rows (from top rw=0 down to p2HBase at rw=s_wall)
        y_top_wall_out = y_lip_bot if HAS_LIP else y_out_top
        r_top_wall_out = r_wall_lip_bot if HAS_LIP else r_out_top

        for rw in range(s_wall + 1):
            t_w = rw / float(s_wall)
            if rw == 0:
                ro, yo = r_top_wall_out, y_top_wall_out
                ri, yi = r_in_top, y_in_top
            elif rw == s_wall:
                ro, yo = r_out_p2b, P2_BASE_H_MM
                ri, yi = r_in_p2b, P2_BASE_H_MM
            else:
                yo = (1.0 - t_w) * y_top_wall_out + t_w * P2_BASE_H_MM
                uo = (yo - P2_BASE_H_MM) / max(BASE_RING_SPAN_MM, 1e-6)
                ro = (1.0 - uo) * r_out_p2b + uo * r_out_st_p1 + eval_lut(BASE_OUT_DELTA_R_LUT, yo, P2_BASE_H_MM, BASE_RING_SPAN_MM)

                yi = (1.0 - t_w) * y_in_top + t_w * P2_BASE_H_MM
                ui = (yi - P2_BASE_H_MM) / max(BASE_RING_SPAN_MM, 1e-6)
                ri = (1.0 - ui) * r_in_p2b + ui * r_in_st_p1 + eval_lut(BASE_IN_DELTA_R_LUT, yi, P2_BASE_H_MM, BASE_RING_SPAN_MM)

            base_ring_outer_rows[rw].append((ro * co, yo, ro * so))
            base_ring_inner_rows[rw].append((ri * ci, yi, ri * si))

        if HAS_LIP:
            lip_rows[0].append((r_wall_lip_bot * co, y_lip_bot, r_wall_lip_bot * so))
            lip_rows[1].append((r_lip_bot * co, y_lip_bot, r_lip_bot * so))
            lip_rows[2].append((r_lip_top * co, y_out_top, r_lip_top * so))
            r_rim_out = r_lip_top
        else:
            r_rim_out = r_out_top

        # True semicircular fire-polished crystal top rim (5 meridian steps, arch = 0.42 * local wall thickness)
        local_w_mm = max(2.0, abs(r_rim_out - r_in_top))
        for kr, u_rim in enumerate(rim_u_steps):
            arch = math.sin(u_rim * math.pi) * (0.42 * local_w_mm)
            rr = (1.0 - u_rim) * r_rim_out + u_rim * r_in_top
            yr = (1.0 - u_rim) * y_out_top + u_rim * y_in_top + arch
            px = (1.0 - u_rim) * (r_rim_out * co) + u_rim * (r_in_top * ci)
            pz = (1.0 - u_rim) * (r_rim_out * so) + u_rim * (r_in_top * si)
            cur_r = math.hypot(px, pz)
            if cur_r > 1e-6:
                px, pz = px * (rr / cur_r), pz * (rr / cur_r)
            rim_rows[kr].append((px, yr, pz))

        # 2. Bulbous Bezier curve from p2HBase (s=0) down to tabletop floorY=0 (s=s_bulb)
        radial_scale = r_in_p2b / max(r_out_p2b, 1e-6)
        delta_r = r_out_p2b - r_out_st_p1
        delta_y = P2_BASE_H_MM - P1_H_MM
        if abs(delta_y) > 1e-6:
            delta_r += D_BASE_OUT_DY_AT_BOTTOM * delta_y
        l_ring = math.hypot(delta_r, delta_y)
        t0_r, t0_y = (delta_r / l_ring, delta_y / l_ring) if l_ring > 1e-6 else (0.0, -1.0)
        v0_r, v0_y = BULBOUS_START_MAG_MM * t0_r, BULBOUS_START_MAG_MM * t0_y

        p0_r, p0_y = r_out_p2b, P2_BASE_H_MM
        p1_r, p1_y = r_out_p2b + v0_r / 3.0, P2_BASE_H_MM + v0_y / 3.0
        p2_r, p2_y = r_out_p2b - v1_r / 3.0, 0.0 - v1_y / 3.0
        p3_r, p3_y = r_out_p2b, 0.0

        foot_bevel_mm = 0.0055 * P1_H_MM
        for s in range(s_bulb + 1):
            t = s / float(s_bulb)
            omt = 1.0 - t
            b0 = omt * omt * omt
            b1 = 3.0 * omt * omt * t
            b2 = 3.0 * omt * t * t
            b3 = t * t * t
            rs = b0 * p0_r + b1 * p1_r + b2 * p2_r + b3 * p3_r
            ys = b0 * p0_y + b1 * p1_y + b2 * p2_y + b3 * p3_y
            if s == 0:
                rs, ys = r_out_p2b, P2_BASE_H_MM
            elif s == s_bulb:
                # Subtle fire-polished bottom foot chamfer for crisp tabletop contact highlight
                rs, ys = r_out_p2b - 0.65 * foot_bevel_mm, 0.0
            elif s == s_bulb - 1 and ys < foot_bevel_mm:
                ys = max(ys, foot_bevel_mm)

            bulb_outer_rows[s].append((rs * co, ys, rs * so))

            rs_in = rs * radial_scale
            ys_in = plancher_y + ys * vert_scale
            if s == 0:
                bulb_inner_rows[s].append((r_in_p2b * ci, P2_BASE_H_MM, r_in_p2b * si))
            elif s == s_bulb:
                bulb_inner_rows[s].append((0.88 * r_in_p2b * ci, plancher_y, 0.88 * r_in_p2b * si))
            else:
                bulb_inner_rows[s].append((rs_in * ci, ys_in, rs_in * si))

    # Assemble raw Base_Plate meridian loop (from outer floor -> outer wall -> rim -> inner wall -> inner plancher)
    raw_meridian_rows = []
    # Outer bottom -> top
    for s in range(s_bulb, 0, -1):
        raw_meridian_rows.append(bulb_outer_rows[s])
    for rw in range(s_wall, -1, -1):
        raw_meridian_rows.append(base_ring_outer_rows[rw])
    if HAS_LIP:
        raw_meridian_rows.append(lip_rows[1])
        raw_meridian_rows.append(lip_rows[2])
    for kr in range(len(rim_u_steps)):
        raw_meridian_rows.append(rim_rows[kr])
    # Inner top -> bottom
    for rw in range(0, s_wall):
        raw_meridian_rows.append(base_ring_inner_rows[rw])
    for s in range(0, s_bulb + 1):
        raw_meridian_rows.append(bulb_inner_rows[s])

    min_raw_y = min(pt[1] for row in raw_meridian_rows for pt in row)
    max_raw_y = max(pt[1] for row in raw_meridian_rows for pt in row)
    raw_base_height_mm = max(max_raw_y - min_raw_y, 1e-6)

    # Exact scale factor so Base_Plate spans EXACTLY VASE_BASE_TARGET_HEIGHT_M (0.250 m = 25.0 cm)
    scale = VASE_BASE_TARGET_HEIGHT_M / raw_base_height_mm
    mean_wall_thickness_m = (raw_wall_thickness_sum / float(n_az)) * scale

    def to_world(pt_raw, extra_z_m=0.0):
        return Vector((
            pt_raw[0] * scale,
            pt_raw[2] * scale,
            TABLE_TOP_Z_M + (pt_raw[1] - min_raw_y) * scale + extra_z_m,
        ))

    base_mb = MeshBuilder()
    world_base_rows = [[to_world(pt) for pt in row] for row in raw_meridian_rows]
    # In Blender right-handed coords (X, Z_phylla, Y_phylla), verify outward normal orientation:
    # Check winding on first outer quad so normals point strictly outward from central axis
    p_a = world_base_rows[1][0]
    p_b = world_base_rows[1][1]
    p_c = world_base_rows[2][0]
    test_n = (p_b - p_a).cross(p_c - p_a)
    radial_ref = Vector((p_a.x, p_a.y, 0.0))
    flip_base = test_n.dot(radial_ref) < 0.0
    base_mb.add_grid(world_base_rows, cyclic_u=True, flip=flip_base)

    # Sealed flat standing bottom cap (Z = TABLE_TOP_Z_M) and interior plancher cap
    floor_center = to_world((sum_out_x / n_az, min_raw_y, sum_out_z / n_az))
    plancher_center = to_world((sum_in_x / n_az, plancher_y, sum_in_z / n_az))

    outer_floor_ring = world_base_rows[0]
    c_floor_idx = len(base_mb.verts)
    base_mb.verts.append(floor_center)
    ring_floor_base = len(base_mb.verts)
    base_mb.verts.extend(outer_floor_ring)
    for i in range(n_az):
        ni = (i + 1) % n_az
        v0 = outer_floor_ring[i] - floor_center
        v1 = outer_floor_ring[ni] - floor_center
        if v0.cross(v1).z < 0.0:
            base_mb.faces.append((c_floor_idx, ring_floor_base + i, ring_floor_base + ni))
        else:
            base_mb.faces.append((c_floor_idx, ring_floor_base + ni, ring_floor_base + i))

    inner_floor_ring = world_base_rows[-1]
    c_pl_idx = len(base_mb.verts)
    base_mb.verts.append(plancher_center)
    ring_pl_base = len(base_mb.verts)
    base_mb.verts.extend(inner_floor_ring)
    for i in range(n_az):
        ni = (i + 1) % n_az
        v0 = inner_floor_ring[i] - plancher_center
        v1 = inner_floor_ring[ni] - plancher_center
        if v0.cross(v1).z > 0.0:
            base_mb.faces.append((c_pl_idx, ring_pl_base + i, ring_pl_base + ni))
        else:
            base_mb.faces.append((c_pl_idx, ring_pl_base + ni, ring_pl_base + i))

    base_mat = create_east_france_crystal_material(0, mean_wall_thickness_m, "#1c49a8")
    base_obj = base_mb.build_object("Crystal_Vase_00_Base_25cm", col_vase, material=base_mat, smooth=True)

    # ------------------------------------------------------------------
    # Step B: Build Stacked Rotated Crystal Rings (Ring_1 .. Ring_K)
    # ------------------------------------------------------------------
    ring_objs = []
    optical_air_gap_m = 0.00018  # 0.18 mm microscopic air cushion prevents Cycles coplanar glass artifacts
    ring_rim_crown_mm = 0.0018 * P1_H_MM

    top_ring_inner_pts = []
    max_crystal_z_m = TABLE_TOP_Z_M + VASE_BASE_TARGET_HEIGHT_M
    max_outer_radius_m = max(math.hypot(v.x, v.y) for v in base_mb.verts)
    min_throat_radius_m = min(
        math.hypot(pt[0] * scale, pt[2] * scale) for pt in base_ring_inner_rows[0]
    )

    for layer_idx, layer in enumerate(UPPER_CRYSTAL_RINGS):
        h_idx = layer["ring_index"]
        dy_mm = layer["dy_mm"]
        rot_theta = layer["theta_rad"] + view_align_rot
        extra_z = (layer_idx + 1) * optical_air_gap_m

        r_outer_rows = [[] for _ in range(s_wall + 1)]
        r_inner_rows = [[] for _ in range(s_wall + 1)]
        r_lip_rows = [[] for _ in range(3)] if HAS_LIP else []
        r_top_rim_rows = [[] for _ in range(len(rim_u_steps))]
        r_bot_rim_rows = [[] for _ in range(len(rim_u_steps))]

        for i in range(len(RING_PROFILE)):
            (
                th_out0, th_in0,
                r_out_st_p2, r_out_st_p1, r_out_p2, r_out_top, y_out_top,
                r_in_st_p2, r_in_st_p1, r_in_p2, r_in_top, y_in_top,
                r_wall_lip_bot, y_lip_bot, r_lip_bot, r_lip_top,
            ) = RING_PROFILE[i]

            th_out = th_out0 + rot_theta
            th_in = th_in0 + rot_theta
            co, so = math.cos(th_out), math.sin(th_out)
            ci, si = math.cos(th_in), math.sin(th_in)

            y_top_w_out = y_lip_bot if HAS_LIP else y_out_top
            r_top_w_out = r_wall_lip_bot if HAS_LIP else r_out_top

            for rw in range(s_wall + 1):
                tw = rw / float(s_wall)
                if rw == 0:
                    ro, yo = r_top_w_out, y_top_w_out
                    ri, yi = r_in_top, y_in_top
                elif rw == s_wall:
                    ro, yo = r_out_p2, P2_H_MM
                    ri, yi = r_in_p2, P2_H_MM
                else:
                    yo = (1.0 - tw) * y_top_w_out + tw * P2_H_MM
                    uo = (yo - P2_H_MM) / max(RING_HEIGHT_MM, 1e-6)
                    ro = (1.0 - uo) * r_out_st_p2 + uo * r_out_st_p1 + eval_lut(RING_DELTA_R_LUT, yo, P2_H_MM, RING_HEIGHT_MM)

                    yi = (1.0 - tw) * y_in_top + tw * P2_H_MM
                    ui = (yi - P2_H_MM) / max(RING_HEIGHT_MM, 1e-6)
                    ri = (1.0 - ui) * r_in_st_p2 + ui * r_in_st_p1 + eval_lut(RING_DELTA_R_LUT, yi, P2_H_MM, RING_HEIGHT_MM)

                r_outer_rows[rw].append((ro * co, yo + dy_mm, ro * so))
                r_inner_rows[rw].append((ri * ci, yi + dy_mm, ri * si))

            if HAS_LIP:
                r_lip_rows[0].append((r_wall_lip_bot * co, y_lip_bot + dy_mm, r_wall_lip_bot * so))
                r_lip_rows[1].append((r_lip_bot * co, y_lip_bot + dy_mm, r_lip_bot * so))
                r_lip_rows[2].append((r_lip_top * co, y_out_top + dy_mm, r_lip_top * so))
                r_rim_o = r_lip_top
            else:
                r_rim_o = r_out_top

            w_top_mm = max(2.0, abs(r_rim_o - r_in_top))
            w_bot_mm = max(2.0, abs(r_out_p2 - r_in_p2))
            for kr, u_rim in enumerate(rim_u_steps):
                arch_t = math.sin(u_rim * math.pi) * (0.42 * w_top_mm)
                rr_t = (1.0 - u_rim) * r_rim_o + u_rim * r_in_top
                yr_t = (1.0 - u_rim) * y_out_top + u_rim * y_in_top + dy_mm + arch_t
                px_t = (1.0 - u_rim) * (r_rim_o * co) + u_rim * (r_in_top * ci)
                pz_t = (1.0 - u_rim) * (r_rim_o * so) + u_rim * (r_in_top * si)
                cr_t = math.hypot(px_t, pz_t)
                if cr_t > 1e-6:
                    px_t, pz_t = px_t * (rr_t / cr_t), pz_t * (rr_t / cr_t)
                r_top_rim_rows[kr].append((px_t, yr_t, pz_t))

                # Bottom fire-polished semicircular rim (from inner P2 -> outer P2)
                arch_b = -math.sin(u_rim * math.pi) * (0.36 * w_bot_mm)
                rr_b = (1.0 - u_rim) * r_in_p2 + u_rim * r_out_p2
                yr_b = P2_H_MM + dy_mm + arch_b
                px_b = (1.0 - u_rim) * (r_in_p2 * ci) + u_rim * (r_out_p2 * co)
                pz_b = (1.0 - u_rim) * (r_in_p2 * si) + u_rim * (r_out_p2 * so)
                cr_b = math.hypot(px_b, pz_b)
                if cr_b > 1e-6:
                    px_b, pz_b = px_b * (rr_b / cr_b), pz_b * (rr_b / cr_b)
                r_bot_rim_rows[kr].append((px_b, yr_b, pz_b))

        # Closed toroidal meridian loop for open crystal ring
        ring_loop_raw = []
        for rw in range(s_wall, -1, -1):
            ring_loop_raw.append(r_outer_rows[rw])
        if HAS_LIP:
            ring_loop_raw.append(r_lip_rows[1])
            ring_loop_raw.append(r_lip_rows[2])
        for kr in range(len(rim_u_steps)):
            ring_loop_raw.append(r_top_rim_rows[kr])
        for rw in range(0, s_wall + 1):
            ring_loop_raw.append(r_inner_rows[rw])
        for kr in range(len(rim_u_steps)):
            ring_loop_raw.append(r_bot_rim_rows[kr])
        # Close loop back to r_outer_rows[s_wall]
        ring_loop_raw.append(r_outer_rows[s_wall])

        world_ring_rows = [[to_world(pt, extra_z) for pt in row] for row in ring_loop_raw]
        pa = world_ring_rows[0][0]
        pb = world_ring_rows[0][1]
        pc = world_ring_rows[1][0]
        tn = (pb - pa).cross(pc - pa)
        flip_ring = tn.dot(Vector((pa.x, pa.y, 0.0))) < 0.0

        ring_mb = MeshBuilder()
        ring_mb.add_grid(world_ring_rows, cyclic_u=True, flip=flip_ring)

        ring_mat = create_east_france_crystal_material(h_idx, mean_wall_thickness_m, layer["palette_hex"])
        ring_obj = ring_mb.build_object(
            f"Crystal_Vase_{h_idx:02d}_Ring",
            col_vase,
            material=ring_mat,
            smooth=True,
        )
        ring_objs.append(ring_obj)

        for v in ring_mb.verts:
            if v.z > max_crystal_z_m:
                max_crystal_z_m = v.z
            rv = math.hypot(v.x, v.y)
            if rv > max_outer_radius_m:
                max_outer_radius_m = rv

        for pt in r_inner_rows[0]:
            ri_m = math.hypot(pt[0] * scale, pt[2] * scale)
            if ri_m < min_throat_radius_m:
                min_throat_radius_m = ri_m
        for pt in r_inner_rows[s_wall]:
            ri_m = math.hypot(pt[0] * scale, pt[2] * scale)
            if ri_m < min_throat_radius_m:
                min_throat_radius_m = ri_m

        if layer_idx == len(UPPER_CRYSTAL_RINGS) - 1:
            top_ring_inner_pts = [to_world(pt, extra_z) for pt in r_inner_rows[0]]

    # Collect interior water cavity rows from Base_Plate (plancher up to ~77% of 25 cm base)
    water_top_raw_y = min_raw_y + 0.77 * raw_base_height_mm
    vase_info = {
        "scale": scale,
        "min_raw_y": min_raw_y,
        "plancher_z_m": TABLE_TOP_Z_M + (plancher_y - min_raw_y) * scale,
        "base_top_z_m": TABLE_TOP_Z_M + VASE_BASE_TARGET_HEIGHT_M,
        "stack_top_z_m": max_crystal_z_m,
        "max_outer_r_m": max_outer_radius_m,
        "min_throat_r_m": min_throat_radius_m,
        "water_z_m": TABLE_TOP_Z_M + (water_top_raw_y - min_raw_y) * scale,
        "bulb_inner_rows_world": [[to_world(pt) for pt in row] for row in bulb_inner_rows],
        "base_ring_inner_rows_world": [[to_world(pt) for pt in row] for row in base_ring_inner_rows],
        "top_ring_inner_pts": top_ring_inner_pts,
    }
    return base_obj, ring_objs, vase_info


# ==============================================================================
# 3. INTERIOR WATER COLUMN & SCULPTED FRESH CUT FLOWERS ON TOP
# ==============================================================================
def build_crystal_water_column(vase_info, col_flowers):
    bulb_in = vase_info["bulb_inner_rows_world"]
    ring_in = vase_info["base_ring_inner_rows_world"]
    water_z = vase_info["water_z_m"]
    inset = 0.992  # tiny inset inside inner crystal wall

    # Gather inner cavity rings ascending from plancher up to water_z
    cavity_rings = []
    for row in reversed(bulb_in):
        mean_z = sum(v.z for v in row) / len(row)
        if mean_z <= water_z:
            cavity_rings.append([Vector((v.x * inset, v.y * inset, v.z + 0.0003)) for v in row])
    for row in reversed(ring_in):
        mean_z = sum(v.z for v in row) / len(row)
        if mean_z <= water_z and (not cavity_rings or mean_z > cavity_rings[-1][0].z + 0.001):
            cavity_rings.append([Vector((v.x * inset, v.y * inset, v.z)) for v in row])

    if len(cavity_rings) < 3:
        return None

    top_wall_ring = [Vector((v.x, v.y, water_z)) for v in cavity_rings[-1]]
    cavity_rings.append(top_wall_ring)

    # Concave capillary meniscus rings across water surface
    meniscus_drop = 0.0016
    for frac, dz in ((0.88, -0.75 * meniscus_drop), (0.62, -meniscus_drop), (0.28, -meniscus_drop)):
        cavity_rings.append([Vector((v.x * frac, v.y * frac, water_z + dz)) for v in top_wall_ring])

    n_az = len(top_wall_ring)
    w_mb = MeshBuilder()
    pa = cavity_rings[1][0]
    pb = cavity_rings[1][1]
    pc = cavity_rings[2][0]
    flip_w = (pb - pa).cross(pc - pa).dot(Vector((pa.x, pa.y, 0.0))) < 0.0
    w_mb.add_grid(cavity_rings, cyclic_u=True, flip=flip_w)

    # Bottom & top center caps
    bot_c = sum(cavity_rings[0], Vector((0.0, 0.0, 0.0))) / n_az
    ib = len(w_mb.verts)
    w_mb.verts.append(bot_c)
    rb = len(w_mb.verts)
    w_mb.verts.extend(cavity_rings[0])
    for i in range(n_az):
        ni = (i + 1) % n_az
        if (cavity_rings[0][i] - bot_c).cross(cavity_rings[0][ni] - bot_c).z < 0.0:
            w_mb.faces.append((ib, rb + i, rb + ni))
        else:
            w_mb.faces.append((ib, rb + ni, rb + i))

    top_c = sum(cavity_rings[-1], Vector((0.0, 0.0, 0.0))) / n_az
    it = len(w_mb.verts)
    w_mb.verts.append(top_c)
    rt = len(w_mb.verts)
    w_mb.verts.extend(cavity_rings[-1])
    for i in range(n_az):
        ni = (i + 1) % n_az
        if (cavity_rings[-1][i] - top_c).cross(cavity_rings[-1][ni] - top_c).z > 0.0:
            w_mb.faces.append((it, rt + i, rt + ni))
        else:
            w_mb.faces.append((it, rt + ni, rt + i))

    water_mat = create_crystal_water_material()
    return w_mb.build_object("Crystal_Vase_Water", col_flowers, material=water_mat, smooth=True)


def add_sculpted_petal(mb, origin, frame_mat, length, width, open_ang, cup_depth, curl_tip, rng):
    nu, nv = 7, 9
    rows = []
    asym = rng.uniform(-0.08, 0.08)
    for iv in range(nv):
        v = iv / float(nv - 1)
        # Rounded botanical obovate petal silhouette (narrow base, full upper lobe, soft scalloped crest)
        env = math.sin(min(1.0, v * 0.94 + 0.06) * math.pi * 0.88) ** 0.72
        if v > 0.75:
            env *= 1.0 - 0.14 * ((v - 0.75) / 0.25) ** 2
        half_w = 0.5 * width * max(0.10, env)

        # Longitudinal arch + gentle outward tip reflex
        r_local = length * (v * math.sin(open_ang) + curl_tip * max(0.0, v - 0.62) ** 2)
        z_local = length * (v * math.cos(open_ang) - 0.18 * (v ** 2) * math.sin(open_ang))

        row = []
        for iu in range(nu):
            u = (iu / float(nu - 1)) * 2.0 - 1.0  # -1..+1
            lat = u * half_w
            # Transverse parabolic cupping + delicate ruffled crest edge
            cup = cup_depth * width * (1.0 - u * u) * math.sin(v * math.pi)
            ruffle = 0.045 * width * (v ** 2) * math.sin(u * math.pi * 2.5 + asym * 5.0)
            p_loc = Vector((lat, r_local - cup + ruffle, z_local))
            row.append(origin + frame_mat @ p_loc)
        rows.append(row)
    mb.add_grid(rows, cyclic_u=False, flip=False)


def add_ranunculus_blossom(petal_mb, stamen_mb, calyx_mb, tip_pos, tip_dir, bloom_radius, openness, rng):
    z_axis = tip_dir.normalized()
    ref_up = Vector((0.0, 1.0, 0.0)) if abs(z_axis.y) < 0.9 else Vector((1.0, 0.0, 0.0))
    x_axis = ref_up.cross(z_axis).normalized()
    y_axis = z_axis.cross(x_axis).normalized()
    head_basis = Matrix((x_axis, y_axis, z_axis)).transposed()

    # Green sepal calyx cup under blossom
    for s in range(5):
        az = s * (2.0 * math.pi / 5.0) + rng.uniform(-0.1, 0.1)
        rot_z = Matrix.Rotation(az, 3, "Z")
        add_sculpted_petal(
            calyx_mb,
            tip_pos - z_axis * (0.12 * bloom_radius),
            head_basis @ rot_z,
            length=0.52 * bloom_radius,
            width=0.26 * bloom_radius,
            open_ang=math.radians(82.0),
            cup_depth=0.16,
            curl_tip=0.22,
            rng=rng,
        )

    # Phyllotactic golden-angle cupped petals (34 layered silky garden-rose / ranunculus petals)
    n_petals = 34 if openness > 0.65 else 18
    for k in range(n_petals):
        t = k / float(max(n_petals - 1, 1))
        az = k * GOLDEN_ANGLE + rng.uniform(-0.04, 0.04)
        rot_z = Matrix.Rotation(az, 3, "Z")
        open_deg = (9.0 + 60.0 * (t ** 0.90)) * openness
        p_len = bloom_radius * (0.50 + 0.56 * (t ** 0.62))
        p_wid = p_len * (0.76 + 0.22 * t)
        cup = 0.34 * (1.0 - 0.35 * t)
        curl = 0.24 * (t ** 1.6)
        base_lift = z_axis * (0.12 * bloom_radius * (1.0 - t))
        add_sculpted_petal(
            petal_mb,
            tip_pos + base_lift,
            head_basis @ rot_z,
            length=p_len,
            width=p_wid,
            open_ang=math.radians(open_deg),
            cup_depth=cup,
            curl_tip=curl,
            rng=rng,
        )

    # Warm golden stamen heart
    for j in range(14):
        rj = math.sqrt((j + 0.5) / 14.0) * (0.16 * bloom_radius)
        aj = j * GOLDEN_ANGLE
        p0 = tip_pos + head_basis @ Vector((rj * math.cos(aj), rj * math.sin(aj), 0.04 * bloom_radius))
        p1 = p0 + head_basis @ Vector((0.25 * rj * math.cos(aj), 0.25 * rj * math.sin(aj), 0.20 * bloom_radius))
        t_vec = (p1 - p0).normalized()
        nx = ref_up.cross(t_vec).normalized()
        bx = t_vec.cross(nx).normalized()
        stamen_mb.add_tube_along_frames(
            [p0, 0.5 * (p0 + p1), p1],
            [nx, nx, nx],
            [bx, bx, bx],
            [0.0009, 0.0008, 0.0018],
            segs=6,
            cap_start=False,
            cap_end=True,
        )


def add_botanical_leaf(leaf_mb, attach_pos, out_dir, length, width, droop_rad):
    d = out_dir.normalized()
    d = Vector((d.x, d.y, d.z - math.sin(droop_rad))).normalized()
    up_ref = Vector((0.0, 0.0, 1.0)) if abs(d.z) < 0.92 else Vector((1.0, 0.0, 0.0))
    side = d.cross(up_ref).normalized()
    up_n = side.cross(d).normalized()

    nu, nv = 5, 7
    rows = []
    for iv in range(nv):
        v = iv / float(nv - 1)
        w = 0.5 * width * math.sin(v * math.pi) ** 0.78
        arch_z = -0.18 * length * (v ** 1.8)
        c_pos = attach_pos + d * (v * length) + up_n * arch_z
        row = []
        for iu in range(nu):
            u = (iu / float(nu - 1)) * 2.0 - 1.0
            fold = 0.09 * width * abs(u) * math.sin(v * math.pi)
            row.append(c_pos + side * (u * w) + up_n * fold)
        rows.append(row)
    leaf_mb.add_grid(rows, cyclic_u=False, flip=False)


def eval_cubic_bezier(p0, p1, p2, p3, t):
    omt = 1.0 - t
    return (
        p0 * (omt ** 3)
        + p1 * (3.0 * omt * omt * t)
        + p2 * (3.0 * omt * t * t)
        + p3 * (t ** 3)
    )


def build_flowers_and_water(vase_info, col_flowers, cam_dir_xy):
    rng = random.Random(RANDOM_SEED)
    build_crystal_water_column(vase_info, col_flowers)

    plancher_z = vase_info["plancher_z_m"]
    stack_top_z = vase_info["stack_top_z_m"]
    throat_r = max(0.014, vase_info["min_throat_r_m"])
    vase_r = vase_info["max_outer_r_m"]

    # Camera coordinate frame so the airy floral composition faces the viewer naturally
    fwd = Vector((-cam_dir_xy[0], -cam_dir_xy[1], 0.0))
    if fwd.length < 1e-6:
        fwd = Vector((0.0, 1.0, 0.0))
    fwd.normalize()
    right = Vector((-fwd.y, fwd.x, 0.0))

    stem_mb = MeshBuilder()
    leaf_mb = MeshBuilder()
    stamen_mb = MeshBuilder()
    ivory_petal_mb = MeshBuilder()
    blush_petal_mb = MeshBuilder()
    apricot_petal_mb = MeshBuilder()

    # Five restrained, sculptural stems ("a few flowers on top"):
    #   3 main French garden peony-ranunculus + 1 half-opened rosebud + 1 airy eucalyptus/ruscus sprig
    # All stems pass safely inside 0.44 * throat_r so they never intersect the crystal rings!
    safe_r = 0.44 * throat_r
    out_reach = max(0.82 * vase_r, 0.058)

    stem_specs = [
        # (base_xy_factors, neck_xy_factors, tip_offset_right_fwd_up, bloom_r, openness, palette_key, n_leaves)
        ((-0.25, 0.20), (0.16, -0.12), (-0.54 * out_reach, -0.24 * out_reach, 0.112), 0.038, 0.92, "ivory", 3),
        ((0.30, -0.15), (-0.22, -0.16), (0.62 * out_reach, -0.22 * out_reach, 0.078), 0.036, 0.95, "blush", 3),
        ((-0.12, -0.28), (0.08, 0.18), (0.10 * out_reach, 0.16 * out_reach, 0.148), 0.034, 0.86, "apricot", 3),
        ((0.22, 0.26), (-0.30, 0.10), (-0.82 * out_reach, 0.10 * out_reach, 0.062), 0.023, 0.56, "blush", 3),
        ((-0.28, 0.06), (0.32, 0.12), (0.86 * out_reach, 0.12 * out_reach, 0.105), 0.0, 0.0, "foliage", 5),
    ]

    petal_builders = {
        "ivory": ivory_petal_mb,
        "blush": blush_petal_mb,
        "apricot": apricot_petal_mb,
    }

    max_flower_z = stack_top_z
    for bx, nxy, (tx_r, ty_f, tz_up), bloom_r, openness, p_key, n_leaves in stem_specs:
        p0 = right * (bx[0] * safe_r) + fwd * (bx[1] * safe_r) + Vector((0.0, 0.0, plancher_z + 0.008))
        p_neck = right * (nxy[0] * safe_r) + fwd * (nxy[1] * safe_r) + Vector((0.0, 0.0, stack_top_z - 0.015))
        p3 = right * tx_r + fwd * ty_f + Vector((0.0, 0.0, stack_top_z + tz_up))

        # Two smooth Bezier segments: submerged/enclosed stem (p0 -> p_neck) + graceful arch above rim (p_neck -> p3)
        neck_dir = Vector(((p3.x - p0.x) * 0.18, (p3.y - p0.y) * 0.18, 1.0)).normalized()
        span1 = p_neck.z - p0.z
        c0 = p0
        c1 = p0 + Vector((0.0, 0.0, 0.42 * span1))
        c2 = p_neck - neck_dir * (0.34 * span1)
        c3 = p_neck

        span2 = (p3 - p_neck).length
        d0 = p_neck
        d1 = p_neck + neck_dir * (0.48 * span2)
        d2 = p3 - Vector(((p3.x - p_neck.x) * 0.38, (p3.y - p_neck.y) * 0.38, 0.28 * span2))
        d3 = p3

        centers = []
        for s in range(18):
            centers.append(eval_cubic_bezier(c0, c1, c2, c3, s / 18.0))
        for s in range(15):
            centers.append(eval_cubic_bezier(d0, d1, d2, d3, s / 14.0))

        # Parallel-transport frames along stem
        normals = []
        binormals = []
        radii = []
        n_pts = len(centers)
        prev_n = Vector((1.0, 0.0, 0.0))
        for k in range(n_pts):
            if k == 0:
                tang = (centers[1] - centers[0]).normalized()
            elif k == n_pts - 1:
                tang = (centers[-1] - centers[-2]).normalized()
            else:
                tang = (centers[k + 1] - centers[k - 1]).normalized()
            n_vec = prev_n - tang * prev_n.dot(tang)
            if n_vec.length < 1e-5:
                n_vec = Vector((0.0, 1.0, 0.0)).cross(tang).normalized()
            else:
                n_vec.normalize()
            b_vec = tang.cross(n_vec).normalized()
            prev_n = n_vec
            normals.append(n_vec)
            binormals.append(b_vec)
            u_s = k / float(n_pts - 1)
            radii.append(0.0019 * (1.0 - 0.32 * u_s))

        stem_mb.add_tube_along_frames(centers, normals, binormals, radii, segs=8, cap_start=True, cap_end=True)

        # Attach airy leaves ONLY above stack_top_z + 1.2 cm so crystal rings remain crisp and unobstructed
        above_indices = [idx for idx, pt in enumerate(centers) if pt.z > stack_top_z + 0.014 and idx < n_pts - 2]
        if above_indices and n_leaves > 0:
            for li in range(n_leaves):
                pick = above_indices[min(len(above_indices) - 1, int((li + 0.4) * len(above_indices) / n_leaves))]
                az_l = li * GOLDEN_ANGLE + rng.uniform(-0.3, 0.3)
                out_l = (normals[pick] * math.cos(az_l) + binormals[pick] * math.sin(az_l) + Vector((0.0, 0.0, 0.35))).normalized()
                add_botanical_leaf(
                    leaf_mb,
                    centers[pick],
                    out_l,
                    length=rng.uniform(0.036, 0.048),
                    width=rng.uniform(0.015, 0.021),
                    droop_rad=rng.uniform(0.18, 0.42),
                )

        if bloom_r > 0.0 and p_key in petal_builders:
            tip_tang = (centers[-1] - centers[-2]).normalized()
            # Tilt flower cups gracefully toward the viewer so layered hearts & stamens are visible
            nod_dir = (tip_tang * 0.55 + (-fwd) * 0.45).normalized()
            add_ranunculus_blossom(
                petal_builders[p_key],
                stamen_mb,
                stem_mb,
                centers[-1],
                nod_dir,
                bloom_r,
                openness,
                rng,
            )
            max_flower_z = max(max_flower_z, centers[-1].z + bloom_r)
        else:
            # Terminal leaf tip on foliage sprig
            tip_tang = (centers[-1] - centers[-2]).normalized()
            add_botanical_leaf(leaf_mb, centers[-1], tip_tang, length=0.042, width=0.019, droop_rad=0.25)
            max_flower_z = max(max_flower_z, centers[-1].z + 0.025)

    # Single fallen silk-blush petal resting gently on the polished walnut tabletop beside the 25 cm crystal base
    petal_table_pos = right * (1.42 * vase_r) + (-fwd) * (0.95 * vase_r) + Vector((0.0, 0.0, TABLE_TOP_Z_M + 0.0012))
    flat_basis = Matrix.Rotation(math.radians(38.0), 3, "Z") @ Matrix.Rotation(math.radians(84.0), 3, "X")
    add_sculpted_petal(
        blush_petal_mb,
        petal_table_pos,
        flat_basis,
        length=0.028,
        width=0.022,
        open_ang=math.radians(8.0),
        cup_depth=0.20,
        curl_tip=0.08,
        rng=rng,
    )

    stem_mat = create_foliage_material("Botanical_Stems_And_Calyx", (0.024, 0.145, 0.032), (0.055, 0.245, 0.058), roughness=0.34)
    leaf_mat = create_foliage_material("Eucalyptus_Ruscus_Foliage", (0.032, 0.155, 0.068), (0.095, 0.275, 0.125), roughness=0.32)
    stamen_mat = create_simple_pbr_material("Blossom_Golden_Stamens", (0.88, 0.56, 0.05, 1.0), roughness=0.38)
    ivory_mat = create_petal_material(
        "Petals_Champagne_Ivory",
        (0.88, 0.72, 0.46),
        (0.99, 0.96, 0.90),
        sss_radius=(1.0, 0.85, 0.65),
    )
    blush_mat = create_petal_material(
        "Petals_Peony_Blush_Rose",
        (0.72, 0.11, 0.22),
        (0.96, 0.58, 0.66),
        sss_radius=(1.0, 0.32, 0.38),
    )
    apricot_mat = create_petal_material(
        "Petals_Lorraine_Mirabelle_Apricot",
        (0.86, 0.31, 0.07),
        (0.98, 0.76, 0.42),
        sss_radius=(1.0, 0.55, 0.25),
    )

    stem_mb.build_object("Bouquet_Stems", col_flowers, material=stem_mat, smooth=True)
    leaf_mb.build_object("Bouquet_Foliage", col_flowers, material=leaf_mat, smooth=True)
    stamen_mb.build_object("Bouquet_Stamens", col_flowers, material=stamen_mat, smooth=True)
    ivory_petal_mb.build_object("Bouquet_Blossoms_Ivory", col_flowers, material=ivory_mat, smooth=True)
    blush_petal_mb.build_object("Bouquet_Blossoms_Blush", col_flowers, material=blush_mat, smooth=True)
    apricot_petal_mb.build_object("Bouquet_Blossoms_Apricot", col_flowers, material=apricot_mat, smooth=True)

    return max_flower_z


# ==============================================================================
# 4. FRENCH WALNUT GUÉRIDON TABLE & LUMINOUS LORRAINE SALON INTERIOR
# ==============================================================================
def build_salon_table_and_interior(col_table, col_room, cam_dir_xy):
    walnut_mat = create_french_walnut_table_material()
    brass_mat = create_simple_pbr_material("Brushed_Gilt_Brass", (0.78, 0.58, 0.24, 1.0), roughness=0.22, metallic=0.92)
    wall_mat = create_simple_pbr_material("Salon_Warm_Boiserie_Plaster", (0.56, 0.52, 0.46, 1.0), roughness=0.68)
    trim_mat = create_simple_pbr_material("Salon_Cream_Woodwork", (0.76, 0.73, 0.67, 1.0), roughness=0.36)
    floor_mat = create_simple_pbr_material("Parquet_Oak_Floor", (0.18, 0.11, 0.06, 1.0), roughness=0.35)

    # Orient oval French salon guéridon table subtly toward camera
    cam_az = math.atan2(cam_dir_xy[1], cam_dir_xy[0])
    table_rot = cam_az + math.pi * 0.5

    # Center table slightly behind origin so front molded edge curves gracefully across the lower frame
    fwd_x = -math.cos(cam_az)
    fwd_y = -math.sin(cam_az)
    tcx = 0.055 * fwd_x
    tcy = 0.055 * fwd_y

    rx = 0.49  # 98 cm wide oval French salon table
    ry = 0.35  # 70 cm deep oval tabletop
    top_thick = 0.032

    # 1. Oval tabletop with smooth molded bec-de-corbin beveled profile (Z = TABLE_TOP_Z_M at top face)
    n_seg = 96
    profile = [
        # (radial_scale, z_offset_from_top)
        (0.00, 0.0),
        (0.65, 0.0),
        (0.955, 0.0),
        (0.985, -0.0020),
        (1.000, -0.0075),
        (0.996, -0.0150),
        (0.972, -0.0245),
        (0.935, -top_thick),
        (0.450, -top_thick),
        (0.00, -top_thick),
    ]

    table_mb = MeshBuilder()
    brass_mb = MeshBuilder()

    # Build top cap + molded rim + underside cap
    ring_rows = []
    for r_sc, dz in profile[1:-1]:
        row = []
        for i in range(n_seg):
            ang = (2.0 * math.pi * i) / n_seg
            lx = rx * r_sc * math.cos(ang)
            ly = ry * r_sc * math.sin(ang)
            wx = tcx + lx * math.cos(table_rot) - ly * math.sin(table_rot)
            wy = tcy + lx * math.sin(table_rot) + ly * math.cos(table_rot)
            row.append(Vector((wx, wy, TABLE_TOP_Z_M + dz)))
        ring_rows.append(row)

    pa, pb, pc = ring_rows[2][0], ring_rows[2][1], ring_rows[3][0]
    flip_t = (pb - pa).cross(pc - pa).dot(Vector((pa.x - tcx, pa.y - tcy, 0.0))) < 0.0
    table_mb.add_grid(ring_rows, cyclic_u=True, flip=flip_t)

    top_center = Vector((tcx, tcy, TABLE_TOP_Z_M))
    itop = len(table_mb.verts)
    table_mb.verts.append(top_center)
    rtop = len(table_mb.verts)
    table_mb.verts.extend(ring_rows[0])
    for i in range(n_seg):
        ni = (i + 1) % n_seg
        if (ring_rows[0][i] - top_center).cross(ring_rows[0][ni] - top_center).z > 0.0:
            table_mb.faces.append((itop, rtop + i, rtop + ni))
        else:
            table_mb.faces.append((itop, rtop + ni, rtop + i))

    bot_center = Vector((tcx, tcy, TABLE_TOP_Z_M - top_thick))
    ibot = len(table_mb.verts)
    table_mb.verts.append(bot_center)
    rbot = len(table_mb.verts)
    table_mb.verts.extend(ring_rows[-1])
    for i in range(n_seg):
        ni = (i + 1) % n_seg
        if (ring_rows[-1][i] - bot_center).cross(ring_rows[-1][ni] - bot_center).z < 0.0:
            table_mb.faces.append((ibot, rbot + i, rbot + ni))
        else:
            table_mb.faces.append((ibot, rbot + ni, rbot + i))

    # 2. Recessed oval apron + fine Louis XVI gilt-brass beading molding
    apron_h = 0.058
    apron_rows = []
    for r_sc, z_val in ((0.84, TABLE_TOP_Z_M - top_thick), (0.84, TABLE_TOP_Z_M - top_thick - apron_h), (0.80, TABLE_TOP_Z_M - top_thick - apron_h)):
        row = []
        for i in range(n_seg):
            ang = (2.0 * math.pi * i) / n_seg
            lx = rx * r_sc * math.cos(ang)
            ly = ry * r_sc * math.sin(ang)
            wx = tcx + lx * math.cos(table_rot) - ly * math.sin(table_rot)
            wy = tcy + lx * math.sin(table_rot) + ly * math.cos(table_rot)
            row.append(Vector((wx, wy, z_val)))
        apron_rows.append(row)
    pa, pb, pc = apron_rows[0][0], apron_rows[0][1], apron_rows[1][0]
    flip_ap = (pb - pa).cross(pc - pa).dot(Vector((pa.x - tcx, pa.y - tcy, 0.0))) < 0.0
    table_mb.add_grid(apron_rows, cyclic_u=True, flip=flip_ap)

    # Delicate brass bead along lower apron edge
    bead_z = TABLE_TOP_Z_M - top_thick - apron_h + 0.008
    bead_rows = []
    for k_b in range(8):
        ba = (2.0 * math.pi * k_b) / 8.0
        dr = 0.0032 * math.cos(ba)
        dz = 0.0032 * math.sin(ba)
        row = []
        for i in range(n_seg):
            ang = (2.0 * math.pi * i) / n_seg
            lx = (rx * 0.842 + dr) * math.cos(ang)
            ly = (ry * 0.842 + dr) * math.sin(ang)
            wx = tcx + lx * math.cos(table_rot) - ly * math.sin(table_rot)
            wy = tcy + lx * math.sin(table_rot) + ly * math.cos(table_rot)
            row.append(Vector((wx, wy, bead_z + dz)))
        bead_rows.append(row)
    brass_mb.add_grid(bead_rows, cyclic_u=True, flip=False)

    # 3. Four tapered French Louis XVI legs with brass collars & sabots
    for leg_deg in (38.0, 142.0, 218.0, 322.0):
        la = math.radians(leg_deg)
        lx = rx * 0.77 * math.cos(la)
        ly = ry * 0.77 * math.sin(la)
        wx = tcx + lx * math.cos(table_rot) - ly * math.sin(table_rot)
        wy = tcy + lx * math.sin(table_rot) + ly * math.cos(table_rot)

        z_top = TABLE_TOP_Z_M - top_thick - 0.01
        centers = [
            Vector((wx, wy, z_top)),
            Vector((wx, wy, 0.52)),
            Vector((wx, wy, 0.085)),
            Vector((wx, wy, 0.0)),
        ]
        n_v = [Vector((1.0, 0.0, 0.0))] * 4
        b_v = [Vector((0.0, 1.0, 0.0))] * 4
        table_mb.add_tube_along_frames(centers[:3], n_v[:3], b_v[:3], [0.023, 0.019, 0.013], segs=16, cap_start=True, cap_end=True)
        # Brass upper ring collar & lower sabot
        brass_mb.add_tube_along_frames(
            [Vector((wx, wy, z_top - 0.042)), Vector((wx, wy, z_top - 0.058))],
            n_v[:2], b_v[:2], [0.0245, 0.0240], segs=16,
        )
        brass_mb.add_tube_along_frames(
            [Vector((wx, wy, 0.088)), Vector((wx, wy, 0.0))],
            n_v[:2], b_v[:2], [0.0138, 0.0115], segs=16,
        )

    table_mb.build_object("French_Walnut_Gueridon_Table", col_table, material=walnut_mat, smooth=True)
    brass_mb.build_object("Gueridon_Gilt_Brass_Mounts", col_table, material=brass_mat, smooth=True)

    # 4. Softly out-of-focus Lorraine salon architecture behind the table
    # Room floor
    bpy.ops.mesh.primitive_plane_add(size=8.0, location=(0.0, 0.0, 0.0))
    fl_obj = bpy.context.active_object
    fl_obj.name = "Salon_Parquet_Floor"
    for c in list(fl_obj.users_collection):
        c.objects.unlink(fl_obj)
    col_room.objects.link(fl_obj)
    fl_obj.data.materials.append(floor_mat)

    # Rear boiserie wall placed perpendicular to camera line of sight (distance ~1.95 m behind vase)
    right_x = -fwd_y
    right_y = fwd_x
    wall_dist = 1.95
    wall_cx = wall_dist * fwd_x
    wall_cy = wall_dist * fwd_y
    wall_rot_z = math.atan2(fwd_y, fwd_x) - math.pi * 0.5

    bpy.ops.mesh.primitive_cube_add(size=1.0, location=(wall_cx - 0.55 * right_x, wall_cy - 0.55 * right_y, 1.55))
    wall_obj = bpy.context.active_object
    wall_obj.name = "Salon_Boiserie_Backdrop_Wall"
    wall_obj.scale = (2.85, 0.08, 3.10)
    wall_obj.rotation_euler = (0.0, 0.0, wall_rot_z)
    for c in list(wall_obj.users_collection):
        c.objects.unlink(wall_obj)
    col_room.objects.link(wall_obj)
    wall_obj.data.materials.append(wall_mat)

    # Classic French boiserie wainscot rail & rectangular panel moldings on backdrop wall
    for z_rail, thick_z in ((0.88, 0.045), (2.28, 0.055)):
        bpy.ops.mesh.primitive_cube_add(
            size=1.0,
            location=(wall_cx - 0.55 * right_x - 0.045 * fwd_x, wall_cy - 0.55 * right_y - 0.045 * fwd_y, z_rail),
        )
        rail = bpy.context.active_object
        rail.name = f"Salon_Boiserie_Rail_{int(z_rail*100)}"
        rail.scale = (2.85, 0.025, thick_z)
        rail.rotation_euler = (0.0, 0.0, wall_rot_z)
        for c in list(rail.users_collection):
            c.objects.unlink(rail)
        col_room.objects.link(rail)
        rail.data.materials.append(trim_mat)

    for offset_r in (-0.95, -0.10):
        for dx_m, dz_m, sx, sz in (
            (-0.30, 1.56, 0.022, 0.98),
            (0.30, 1.56, 0.022, 0.98),
            (0.0, 2.04, 0.62, 0.022),
            (0.0, 1.08, 0.62, 0.022),
        ):
            px = wall_cx + (offset_r + dx_m) * right_x - 0.044 * fwd_x
            py = wall_cy + (offset_r + dx_m) * right_y - 0.044 * fwd_y
            bpy.ops.mesh.primitive_cube_add(size=1.0, location=(px, py, dz_m))
            mld = bpy.context.active_object
            mld.name = "Salon_Panel_Molding"
            mld.scale = (sx, 0.018, sz)
            mld.rotation_euler = (0.0, 0.0, wall_rot_z)
            for c in list(mld.users_collection):
                c.objects.unlink(mld)
            col_room.objects.link(mld)
            mld.data.materials.append(trim_mat)

    # Tall French casement window frame (Porte-Fenêtre) off to rear-right, admitting natural daylight
    win_cx = wall_cx + 1.25 * right_x
    win_cy = wall_cy + 1.25 * right_y
    for bar_r, bar_z, sx, sz in (
        (-0.38, 1.55, 0.07, 2.40),
        (0.38, 1.55, 0.07, 2.40),
        (0.0, 1.55, 0.035, 2.35),
        (0.0, 1.25, 0.76, 0.028),
        (0.0, 1.85, 0.76, 0.028),
    ):
        px = win_cx + bar_r * right_x - 0.03 * fwd_x
        py = win_cy + bar_r * right_y - 0.03 * fwd_y
        bpy.ops.mesh.primitive_cube_add(size=1.0, location=(px, py, bar_z))
        mullion = bpy.context.active_object
        mullion.name = "French_Window_Mullion"
        mullion.scale = (sx, 0.04, sz)
        mullion.rotation_euler = (0.0, 0.0, wall_rot_z)
        for c in list(mullion.users_collection):
            c.objects.unlink(mullion)
        col_room.objects.link(mullion)
        mullion.data.materials.append(trim_mat)


# ==============================================================================
# 5. STUDIO-CALIBRATED CRYSTAL LIGHTING & EDITORIAL PORTRAIT CAMERA
# ==============================================================================
def setup_crystal_lighting_and_camera(vase_info, max_flower_z, cam_dir_xy, col_lights):
    cam_az = math.atan2(cam_dir_xy[1], cam_dir_xy[0])
    fwd = Vector((-math.cos(cam_az), -math.sin(cam_az), 0.0))
    right = Vector((-fwd.y, fwd.x, 0.0))

    total_subject_h = max(0.45, max_flower_z - TABLE_TOP_Z_M)
    target_z = TABLE_TOP_Z_M + 0.36 * total_subject_h
    cam_target = Vector((0.0, 0.0, target_z))

    # 56 mm portrait lens: showcases the oval walnut table & sculpted legs, 25 cm crystal base, 4 crystal rings & flowers
    cam_dist = max(1.38, 2.48 * total_subject_h)
    cam_loc = Vector((
        math.cos(cam_az) * cam_dist,
        math.sin(cam_az) * cam_dist,
        TABLE_TOP_Z_M + 0.58 * total_subject_h,
    ))

    cam_data = bpy.data.cameras.new("Crystal_Vase_Camera")
    cam_data.lens = 56.0
    cam_data.sensor_width = 36.0
    cam_data.clip_start = 0.05
    cam_data.clip_end = 50.0
    cam_data.dof.use_dof = True
    cam_data.dof.focus_distance = (cam_target - cam_loc).length
    cam_data.dof.aperture_fstop = 3.5

    cam_obj = bpy.data.objects.new("Crystal_Vase_Camera", cam_data)
    cam_obj.location = cam_loc
    cam_obj.rotation_euler = (cam_target - cam_loc).to_track_quat("-Z", "Y").to_euler()
    col_lights.objects.link(cam_obj)

    # 1. Luminous French salon world so top crystal rims reflect soft ivory plaster ceiling instead of dark void
    world = bpy.data.worlds.new("Lorraine_Salon_Daylight")
    nt = ensure_node_tree(world)
    nodes = nt.nodes
    links = nt.links
    nodes.clear()
    out = nodes.new("ShaderNodeOutputWorld")
    out.location = (320, 0)
    bg = nodes.new("ShaderNodeBackground")
    bg.location = (100, 0)
    set_socket(bg, "Color", (0.72, 0.74, 0.78, 1.0))
    set_socket(bg, "Strength", 0.38)
    links.new(bg.outputs["Background"], out.inputs["Surface"])

    # 2. Main Porte-Fenêtre Window Back-Side Light (rear-right: drives transmitted jewel colors through crystal!)
    win_loc = cam_target + fwd * 1.45 + right * 1.25 + Vector((0.0, 0.0, 0.55))
    win_light = bpy.data.lights.new("Porte_Fenetre_Backlight", type="AREA")
    win_light.shape = "RECTANGLE"
    win_light.size = 0.88
    win_light.size_y = 1.95
    win_light.energy = 155.0
    win_light.color = (0.96, 0.98, 1.0)
    win_obj = bpy.data.objects.new("Porte_Fenetre_Backlight", win_light)
    win_obj.location = win_loc
    win_obj.rotation_euler = (cam_target - win_loc).to_track_quat("-Z", "Y").to_euler()
    col_lights.objects.link(win_obj)

    # 3. Warm Afternoon Sunbeam streaming diagonally through the crystal onto the satin walnut tabletop!
    sun_dir_from = fwd * 0.95 + right * 1.35 + Vector((0.0, 0.0, 1.55))
    sun_data = bpy.data.lights.new("Lorraine_Afternoon_Sun", type="SUN")
    sun_data.energy = 4.2
    sun_data.color = (1.0, 0.93, 0.82)
    if hasattr(sun_data, "angle"):
        sun_data.angle = math.radians(1.1)
    sun_obj = bpy.data.objects.new("Lorraine_Afternoon_Sun", sun_data)
    sun_obj.location = cam_target + sun_dir_from
    sun_obj.rotation_euler = (-sun_dir_from).to_track_quat("-Z", "Y").to_euler()
    col_lights.objects.link(sun_obj)

    # 4. Crisp Vertical Specular Strip Light (front-left: paints liquid-mercury rim highlights on crystal lobes & flowers)
    key_loc = cam_target - fwd * 1.35 - right * 1.15 + Vector((0.0, 0.0, 0.48))
    key_light = bpy.data.lights.new("Crystal_Specular_Key_Strip", type="AREA")
    key_light.shape = "RECTANGLE"
    key_light.size = 0.38
    key_light.size_y = 1.65
    key_light.energy = 68.0
    key_light.color = (1.0, 0.97, 0.93)
    key_obj = bpy.data.objects.new("Crystal_Specular_Key_Strip", key_light)
    key_obj.location = key_loc
    key_obj.rotation_euler = (cam_target - key_loc).to_track_quat("-Z", "Y").to_euler()
    col_lights.objects.link(key_obj)

    # 5. Wide Overhead Salon Ceiling Softbox (turns fire-polished top crystal rims into luminous diamond bands!)
    top_loc = Vector((0.0, 0.0, TABLE_TOP_Z_M + total_subject_h + 0.95)) - fwd * 0.15
    top_light = bpy.data.lights.new("Floral_Crown_Softbox", type="AREA")
    top_light.shape = "DISK"
    top_light.size = 1.85
    top_light.energy = 88.0
    top_light.color = (1.0, 0.98, 0.95)
    top_obj = bpy.data.objects.new("Floral_Crown_Softbox", top_light)
    top_obj.location = top_loc
    top_obj.rotation_euler = (cam_target - top_loc).to_track_quat("-Z", "Y").to_euler()
    col_lights.objects.link(top_obj)

    return cam_obj, world


def enable_cycles_gpu():
    try:
        cprefs = bpy.context.preferences.addons["cycles"].preferences
    except Exception:
        return "CPU"

    preferred_backends = ("METAL", "OPTIX", "CUDA", "HIP", "ONEAPI")
    try:
        available = [item[0] for item in cprefs.get_device_types(bpy.context)]
    except Exception:
        available = list(preferred_backends)

    for backend in preferred_backends:
        if backend not in available:
            continue
        try:
            cprefs.compute_device_type = backend
            if hasattr(cprefs, "refresh_devices"):
                cprefs.refresh_devices()
            elif hasattr(cprefs, "get_devices"):
                cprefs.get_devices()
            found_gpu = False
            for dev in cprefs.devices:
                if dev.type == backend:
                    dev.use = True
                    found_gpu = True
                elif dev.type == "CPU":
                    dev.use = False
            if found_gpu:
                return backend
        except Exception:
            continue

    return "CPU"


def configure_scene_render(scene, camera_obj, world, samples):
    scene.camera = camera_obj
    scene.world = world

    rd = scene.render
    rd.engine = "CYCLES"
    rd.resolution_x = RENDER_RESOLUTION_X
    rd.resolution_y = RENDER_RESOLUTION_Y
    rd.resolution_percentage = 100
    rd.image_settings.file_format = "PNG"
    rd.image_settings.color_mode = "RGBA"
    rd.image_settings.color_depth = "8"

    vs = scene.view_settings
    for vt in ("AgX", "Filmic", "Standard"):
        try:
            vs.view_transform = vt
            break
        except Exception:
            continue
    for lk in ("AgX - Medium High Contrast", "Medium High Contrast", "None"):
        try:
            vs.look = lk
            break
        except Exception:
            continue
    vs.exposure = 0.08

    cscene = scene.cycles
    cscene.samples = samples
    cscene.use_adaptive_sampling = True
    cscene.adaptive_threshold = 0.01
    cscene.use_denoising = True
    if hasattr(cscene, "use_preview_denoising"):
        cscene.use_preview_denoising = True
    if hasattr(cscene, "use_light_tree"):
        cscene.use_light_tree = True

    # High-transmission ray depth essential for multi-ring lead crystal + water column
    cscene.max_bounces = 16
    cscene.diffuse_bounces = 4
    cscene.glossy_bounces = 10
    cscene.transmission_bounces = 14
    if hasattr(cscene, "volume_bounces"):
        cscene.volume_bounces = 2
    cscene.transparent_max_bounces = 12
    if hasattr(cscene, "caustics_reflective"):
        cscene.caustics_reflective = True
    if hasattr(cscene, "caustics_refractive"):
        cscene.caustics_refractive = True
    if hasattr(cscene, "blur_glossy"):
        cscene.blur_glossy = 0.32
    elif hasattr(cscene, "filter_glossy"):
        cscene.filter_glossy = 0.32
    cscene.sample_clamp_indirect = 12.0


def resolve_output_directory():
    env_out = os.environ.get("PHYLLA_OUT_DIR", "").strip()
    if env_out and os.path.isdir(env_out) and os.access(env_out, os.W_OK):
        return env_out

    try:
        space = getattr(bpy.context, "space_data", None)
        if space is not None and getattr(space, "text", None) is not None and space.text.filepath:
            p = bpy.path.abspath(space.text.filepath)
            if os.path.isdir(os.path.dirname(p)):
                return os.path.dirname(p)
    except Exception:
        pass

    try:
        if "__file__" in globals() and __file__:
            d = os.path.dirname(os.path.abspath(__file__))
            if os.path.isdir(d) and os.access(d, os.W_OK):
                return d
    except Exception:
        pass

    dl = os.path.expanduser("~/Downloads")
    if os.path.isdir(dl) and os.access(dl, os.W_OK):
        return dl
    return "/tmp"


def build_and_render():
    scene = clear_all_datablocks()
    scene.name = "East_France_Crystal_Vase_Table"
    gpu_backend = enable_cycles_gpu()

    col_vase = make_collection("01_East_France_Crystal_Vase", scene.collection)
    col_flowers = make_collection("02_Water_And_Cut_Flowers", scene.collection)
    col_table = make_collection("03_French_Walnut_Table", scene.collection)
    col_room = make_collection("04_Lorraine_Salon_Backdrop", scene.collection)
    col_lights = make_collection("05_Lights_And_Camera", scene.collection)

    cam_dir_xy = (-0.34, -1.0)
    base_obj, ring_objs, vase_info = build_crystal_vase(col_vase, cam_dir_xy)

    base_height_m = vase_info["base_top_z_m"] - TABLE_TOP_Z_M
    crystal_total_h_m = vase_info["stack_top_z_m"] - TABLE_TOP_Z_M

    max_flower_z = vase_info["stack_top_z_m"] + 0.14
    if ADD_WATER_AND_FLOWERS and base_obj is not None:
        max_flower_z = build_flowers_and_water(vase_info, col_flowers, cam_dir_xy)

    if ADD_SALON_TABLE_AND_ROOM:
        build_salon_table_and_interior(col_table, col_room, cam_dir_xy)

    cam_obj, world = setup_crystal_lighting_and_camera(vase_info, max_flower_z, cam_dir_xy, col_lights)
    configure_scene_render(scene, cam_obj, world, CYCLES_SAMPLES)
    if gpu_backend != "CPU":
        scene.cycles.device = "GPU"

    out_dir = resolve_output_directory()
    out_path = os.path.join(out_dir, f"{PLANT_SLUG}_crystal_vase_table.png")
    scene.render.filepath = out_path

    bpy.context.view_layer.update()
    base_dims = base_obj.dimensions if base_obj is not None else Vector((0.0, 0.0, 0.0))
    print(
        f"[Phylla Crystal Vase] Built 1 crystal base (dims={base_dims.x*100.0:.2f}x{base_dims.y*100.0:.2f}x{base_dims.z*100.0:.2f} cm, "
        f"target={base_height_m * 100.0:.2f} cm) + {len(ring_objs)} crystal rings "
        f"(total crystal height {crystal_total_h_m * 100.0:.2f} cm) on table Z={TABLE_TOP_Z_M:.3f} m using Cycles ({gpu_backend})."
    )
    print(f"  Render output: {out_path}")

    if AUTO_RENDER_IMAGE:
        bpy.ops.render.render(write_still=True, scene=scene.name)
        if os.path.isfile(out_path):
            img = bpy.data.images.load(out_path, check_existing=True)
            img.name = "Render_East_France_Crystal_Vase"
        print("[Phylla Crystal Vase] Render complete!")

    if bpy.context.window is not None:
        bpy.context.window.scene = scene
        for screen in bpy.data.screens:
            for area in screen.areas:
                if area.type == "VIEW_3D":
                    for space in area.spaces:
                        if space.type == "VIEW_3D" and space.region_3d is not None:
                            space.region_3d.view_perspective = "CAMERA"


if __name__ == "__main__":
    build_and_render()
`
