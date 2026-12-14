package models

import "math"

// DefaultVaseTrapezeLipExtraRatio is the default LipHeight ratio (multiplied by RhombusSideLength)
// controlling the anti-wedging clearance margin at the lower-pot contact edge (~5.04 mm for RhombusSideLength = 120 mm).
const DefaultVaseTrapezeLipExtraRatio = 0.042

func canUseVaseTrapezeConstantThickness(plant *PlantAbstract) bool {
	if plant == nil || plant.PlantType != VaseTrapeze || plant.TubeVaseAbstract == nil || !plant.TubeVaseAbstract.HasConstantThickness {
		return false
	}
	if plant.PerpendicularVectorGrid == nil || len(plant.PerpendicularVectorGrid.PerpendicularVectors) < 2 {
		return false
	}
	tanAlpha := math.Tan(-plant.TubeVaseAbstract.ProjectionAngle * math.Pi / 180.0)
	return math.Abs(tanAlpha) >= 1e-6
}

// IsVaseTrapezeLipActive reports whether the load-bearing outer stacking lip
// is enabled and has valid dimensions for a VaseTrapeze plant.
func IsVaseTrapezeLipActive(plant *PlantAbstract) bool {
	return plant != nil &&
		plant.PlantType == VaseTrapeze &&
		plant.TubeVaseAbstract != nil &&
		plant.TubeVaseAbstract.HasLip &&
		plant.TubeVaseAbstract.LipHeight >= 0 &&
		plant.TubeVaseAbstract.LipWidth > 1e-9 &&
		plant.RhombusSideLength > 1e-9
}

// IsVaseTrapezeSteppedLipActive reports whether the uniform-thickness stepped lip
// (for moulded plastic pots, stepping both outer and inner walls outward by LipWidth
// instead of thickening the upper collar) is active on a VaseTrapeze plant.
func IsVaseTrapezeSteppedLipActive(plant *PlantAbstract) bool {
	return IsVaseTrapezeLipActive(plant) && plant.TubeVaseAbstract.IsSteppedLip
}

// VaseTrapezeSteppedLipWallMetrics computes the nominal horizontal perpendicular wall
// thickness wPerp, the matching 3D-normal vertical step shelf thickness stepShelfH,
// tanAlpha, and denomVertex for a VaseTrapeze plant.
func VaseTrapezeSteppedLipWallMetrics(
	plant *PlantAbstract,
	hasConstantThickness bool,
) (wPerp, stepShelfH, tanAlpha, denomVertex float64) {
	denomVertex = 1.0
	if plant == nil || plant.TubeVaseAbstract == nil || plant.RhombusSideLength <= 1e-9 {
		return 1.0, 1.0, 0.0, 1.0
	}
	vase := plant.TubeVaseAbstract
	side := plant.RhombusSideLength
	scaleY := vase.RibbonVerticalScale
	if scaleY == 0 {
		scaleY = 1.0
	}
	projAngleRad := -vase.ProjectionAngle * math.Pi / 180.0
	tanAlpha = math.Tan(projAngleRad)
	absTan := math.Abs(tanAlpha)
	verticalThickness := math.Abs(vase.RelativeVerticalThickness * side)

	vx, vy := 0.0, 1.0
	if plant.PerpendicularVectorGrid != nil && len(plant.PerpendicularVectorGrid.PerpendicularVectors) > 0 {
		vFirst := plant.PerpendicularVectorGrid.PerpendicularVectors[0]
		dx := vFirst.EndX - vFirst.StartX
		dy := vFirst.EndY - vFirst.StartY
		if vLen := math.Hypot(dx, dy); vLen > 1e-9 {
			vx, vy = dx/vLen, dy/vLen
		}
	}

	deltaYV := verticalThickness * math.Abs(vy*scaleY)
	if hasConstantThickness && math.Abs(vy) > 1e-6 {
		deltaYV = math.Abs((verticalThickness / vy) * scaleY)
		if absTan > 1e-6 {
			circumference := 0.0
			if plant.RhombusStuff != nil && plant.RhombusStuff.PlantCircumferenceShape != nil && plant.RhombusStuff.PlantCircumferenceShape.Length > 0 {
				circumference = plant.RhombusStuff.PlantCircumferenceShape.Length
			} else if plant.PerpendicularVectorGrid != nil && len(plant.PerpendicularVectorGrid.PerpendicularVectors) > 1 {
				pGrid := plant.PerpendicularVectorGrid
				circumference = pGrid.PerpendicularVectors[len(pGrid.PerpendicularVectors)-1].StartX - pGrid.PerpendicularVectors[0].StartX
			}
			radialReps := max(vase.RadialRepetitions, 1)
			globalR := circumference * float64(radialReps) / (2.0 * math.Pi)
			if globalR > 1e-3 {
				sV := (-vx / vy) * globalR * scaleY
				kSlope := tanAlpha / globalR
				denomVertex = math.Hypot(1.0, sV*kSlope)
			}
		}
	}

	deltaYUniform := deltaYV / denomVertex
	wPerp = deltaYUniform * absTan
	if wPerp <= 1e-6 {
		wPerp = math.Max(1e-3, verticalThickness)
	}
	stepShelfH = wPerp * math.Cos(projAngleRad)
	if stepShelfH <= 1e-4 {
		stepShelfH = wPerp
	}
	return wPerp, stepShelfH, tanAlpha, denomVertex
}

// VaseTrapezeSteppedLipShelfHeight returns the vertical shelf thickness separating the
// exterior step underside yLipBot and interior step ledge yInnerStep when IsSteppedLip is active,
// matching the 3D wall thickness so the entire moulded-plastic pot has uniform wall thickness.
func VaseTrapezeSteppedLipShelfHeight(plant *PlantAbstract, hasConstantThickness bool) float64 {
	if !IsVaseTrapezeSteppedLipActive(plant) {
		return 0.0
	}
	_, stepShelfH, _, _ := VaseTrapezeSteppedLipWallMetrics(plant, hasConstantThickness)
	return stepShelfH
}

// VaseTrapezeSteppedLipBottomY computes the clamped exterior step underside height yLipBot
// and interior step ledge height yInnerStep = yLipBot + effShelf at a single azimuth sample,
// preserving at least 2% wall span on both lower and upper bands of the outer and inner walls.
func VaseTrapezeSteppedLipBottomY(
	yOuterBot, yOuterTop, yInnerBot, yInnerTop, lipHeight, stepShelfH float64,
) (yLipBot, yInnerStep float64) {
	availOut := yOuterTop - yOuterBot
	availIn := yInnerTop - yInnerBot
	if availOut <= 1e-9 || availIn <= 1e-9 {
		return yOuterBot, yInnerBot
	}
	effShelf := math.Max(0.0, math.Min(stepShelfH, 0.35*math.Min(availOut, availIn)))
	minLipBot := math.Max(yOuterBot+0.02*availOut, yInnerBot+0.02*availIn-effShelf)
	maxLipBot := math.Min(yOuterTop-0.02*availOut, yInnerTop-0.02*availIn-effShelf)

	yNom := yOuterTop - lipHeight
	if maxLipBot <= minLipBot {
		yLipBot = 0.5 * (minLipBot + maxLipBot)
	} else if yNom < minLipBot {
		yLipBot = minLipBot
	} else if yNom > maxLipBot {
		yLipBot = maxLipBot
	} else {
		yLipBot = yNom
	}

	yInnerStep = yLipBot + effShelf
	minInStep := yInnerBot + 0.02*availIn
	maxInStep := yInnerTop - 0.02*availIn
	if maxInStep <= minInStep {
		yInnerStep = 0.5 * (minInStep + maxInStep)
	} else if yInnerStep < minInStep {
		yInnerStep = minInStep
	} else if yInnerStep > maxInStep {
		yInnerStep = maxInStep
	}
	return yLipBot, yInnerStep
}

// VaseTrapezeLipDimensionsForMode returns:
//   - lipHeight: total vertical extent of the lip measured downward from the pot top rim:
//   - for clay (IsSteppedLip == false): rotated lower-pot contact step plus LipHeight * RhombusSideLength (~5mm)
//   - for plastic (IsSteppedLip == true): seated stepped-rim contact height where the upper pot's
//     horizontal step underside rests squarely on the lower pot's constant-thickness stepped top rim
//     while preserving anti-wedging radial clearance inside the rim
//   - lipWidth: outward horizontal perpendicular lip / step width (LipWidth * RhombusSideLength)
//   - lipExtra: the clearance margin parameter (LipHeight * RhombusSideLength)
func VaseTrapezeLipDimensionsForMode(plant *PlantAbstract, hasConstantThickness bool) (lipHeight, lipWidth, lipExtra float64, ok bool) {
	if !IsVaseTrapezeLipActive(plant) {
		return 0, 0, 0, false
	}
	vase := plant.TubeVaseAbstract
	side := plant.RhombusSideLength
	lipExtra = math.Max(0.0, vase.LipHeight) * side
	baseContactDY := math.Max(0.0, ComputeVaseTrapezeRotatedContactStepDY(plant, hasConstantThickness))
	lipWidth = vase.LipWidth * side

	if vase.IsSteppedLip {
		scaleY := vase.RibbonVerticalScale
		if scaleY == 0 {
			scaleY = 1.0
		}
		zStart := vase.Z_Ribbon * side
		p1H := zStart + vase.TopPlaneHeight*side*scaleY
		p2H := zStart + vase.BottomPlaneHeight*side*scaleY
		ringHeight := p1H - p2H
		wPerp, stepShelfH, tanAlpha, denomVertex := VaseTrapezeSteppedLipWallMetrics(plant, hasConstantThickness)
		absTan := math.Abs(tanAlpha)
		if ringHeight > 1e-6 && baseContactDY > 1e-6 && absTan > 1e-6 {
			desiredClearance := (lipExtra * absTan) / denomVertex
			clearance := math.Min(desiredClearance, 0.45*lipWidth)
			availGain := math.Max(0.0, lipWidth-clearance)
			targetGainPerp := math.Min(wPerp, availGain)

			yContact := p1H - baseContactDY
			isCurved := IsVaseTrapezeCurvedWallActive(plant)
			gainAtRise := func(rise float64) float64 {
				y := yContact + rise
				dr := 0.0
				if isCurved {
					dr = EvalVaseTrapezeRingWallDeltaR(plant, y, p1H, p2H, baseContactDY)
				}
				return (rise*absTan + dr) / denomVertex
			}

			maxRise := math.Max(0.0, math.Min(baseContactDY-stepShelfH-0.02*ringHeight, ringHeight-stepShelfH-0.04*ringHeight))
			rise := 0.0
			if maxRise > 1e-6 && targetGainPerp > 1e-9 {
				const nScan = 16
				foundBracket := false
				var bLo, bHi float64
				prevR := 0.0
				prevG := gainAtRise(0.0)
				for s := 1; s <= nScan; s++ {
					curR := (float64(s) / float64(nScan)) * maxRise
					curG := gainAtRise(curR)
					if prevG <= targetGainPerp && curG >= targetGainPerp {
						bLo, bHi = prevR, curR
						foundBracket = true
						break
					}
					prevR, prevG = curR, curG
				}
				if foundBracket {
					for range 28 {
						mid := 0.5 * (bLo + bHi)
						if gainAtRise(mid) < targetGainPerp {
							bLo = mid
						} else {
							bHi = mid
						}
					}
					rise = 0.5 * (bLo + bHi)
				} else if prevG <= targetGainPerp {
					rise = maxRise
				}
			}
			lipHeight = baseContactDY - rise
		} else {
			lipHeight = baseContactDY + lipExtra
		}
	} else {
		lipHeight = baseContactDY + lipExtra
	}

	if lipHeight <= 1e-9 || lipWidth <= 1e-9 {
		return 0, 0, 0, false
	}
	return lipHeight, lipWidth, lipExtra, true
}

// VaseTrapezeLipDimensions returns the total scaled lip height (measured downward from pot top rim)
// and outward lip / step width when active.
func VaseTrapezeLipDimensions(plant *PlantAbstract) (lipHeight, lipWidth float64, ok bool) {
	h, w, _, active := VaseTrapezeLipDimensionsForMode(plant, canUseVaseTrapezeConstantThickness(plant))
	return h, w, active
}

// ComputeVaseTrapezeLipRotatedStepDY returns the vertical step between consecutive rotated
// VaseTrapeze pots so that when HasLip is active, the upper pot's horizontal lip / step underside
// rests directly on the lower pot's horizontal top rim with radial anti-wedging clearance.
func ComputeVaseTrapezeLipRotatedStepDY(
	plant *PlantAbstract,
	baseRotatedStepDY, ringHeight float64,
	hasConstantThickness bool,
) float64 {
	lipHeight, _, _, hasLip := VaseTrapezeLipDimensionsForMode(plant, hasConstantThickness)
	if !hasLip || ringHeight <= 1e-6 {
		return baseRotatedStepDY
	}
	rotContactDY := ComputeVaseTrapezeRotatedContactStepDY(plant, hasConstantThickness)
	sepDY := baseRotatedStepDY - rotContactDY
	if IsVaseTrapezeSteppedLipActive(plant) {
		vase := plant.TubeVaseAbstract
		stepShelfH := VaseTrapezeSteppedLipShelfHeight(plant, hasConstantThickness)
		hasBot := vase.HasRingBottom && vase.BasePlateHeight > 0
		hRingBot := 0.0
		if hasBot {
			hRingBot = math.Min(vase.BasePlateHeight*plant.RhombusSideLength, ringHeight)
		}
		yOuterBot := ComputeVaseTrapezeFootRimHeight(plant, hRingBot, hasBot)
		yLipBot, _ := VaseTrapezeSteppedLipBottomY(yOuterBot, ringHeight, hRingBot, ringHeight, lipHeight, stepShelfH)
		actualLipHeight := ringHeight - yLipBot
		return actualLipHeight + sepDY
	}
	actualLipHeight := ringHeight - VaseTrapezeLipBottomY(0.0, ringHeight, lipHeight)
	return math.Max(rotContactDY, actualLipHeight) + sepDY
}

// VaseTrapezeLipBottomY computes the bottom Y coordinate of the lip band at a single
// azimuth sample between outer wall bottom yBot and outer top rim yTop, preserving
// at least 2% of the outer wall span below the lip to avoid degenerate zero-height faces.
func VaseTrapezeLipBottomY(yBot, yTop, lipHeight float64) float64 {
	avail := yTop - yBot
	if avail <= 1e-9 {
		return yBot
	}
	minWallY := yBot + 0.02*avail
	yLipBot := yTop - lipHeight
	if yLipBot < minWallY {
		return minWallY
	}
	if yLipBot > yTop {
		return yTop
	}
	return yLipBot
}

// ComputeRadialLipOffsets computes the outward radial shift deltaR[i] along each point's
// cylindrical ray theta_i so that the horizontal perpendicular width of the lip normal
// to the wavy contour (xs, zs) equals lipWidth everywhere around the circumference.
func ComputeRadialLipOffsets(xs, zs []float64, lipWidth float64) []float64 {
	n := min(len(xs), len(zs))
	out := make([]float64, n)
	if n == 0 || lipWidth <= 0 {
		return out
	}
	if n < 3 {
		for i := range n {
			out[i] = lipWidth
		}
		return out
	}
	radii := make([]float64, n)
	thetas := make([]float64, n)
	for i := range n {
		radii[i] = math.Hypot(xs[i], zs[i])
		thetas[i] = math.Atan2(zs[i], xs[i])
	}
	for i := range n {
		prevI := (i - 1 + n) % n
		nextI := (i + 1) % n
		dTh := thetas[nextI] - thetas[prevI]
		for dTh <= -math.Pi {
			dTh += 2 * math.Pi
		}
		for dTh > math.Pi {
			dTh -= 2 * math.Pi
		}
		rCur := radii[i]
		factor := 1.0
		if rCur > 1e-6 && math.Abs(dTh) > 1e-6 {
			slopeNorm := (radii[nextI] - radii[prevI]) / (rCur * dTh)
			factor = math.Min(3.0, math.Hypot(1.0, slopeNorm))
		}
		out[i] = lipWidth * factor
	}
	return out
}

// ComputeVaseTrapezeSteppedLipGrid builds synchronized outer and inner stepped lip grids
// (in raw float64 coordinates for cross-package use by ThreeJS, STL, GLB, SVG, and Blender)
// when IsSteppedLip is active, preserving exact constant wall thickness above, across, and
// below the horizontal step:
//   - wallLipBotX/Y/Z: top boundary of lower outer wall & inner edge of exterior step underside (at yLipBot)
//   - outerCollarX/Y/Z (sCollar+1 rows): exterior stepped upper collar from yLipBot up to cOuterTop
//   - innerWallStepBotX/Y/Z: top boundary of lower inner wall & inner edge of interior step shelf (at yInnerStep)
//   - innerCollarX/Y/Z (sCollar+1 rows): interior stepped upper collar from yInnerStep up to cInnerLipTop
//   - innerStepOffs, topOffs: radial step offsets at yInnerStep and top rim for fill-groove interpolation
func ComputeVaseTrapezeSteppedLipGrid(
	cOutBotX, cOutBotY, cOutBotZ []float64,
	cOutTopX, cOutTopY, cOutTopZ []float64,
	cOutStBotX, cOutStBotZ, cOutStTopX, cOutStTopZ []float64,
	cInBotX, cInBotY, cInBotZ []float64,
	cInTopX, cInTopY, cInTopZ []float64,
	cInStBotX, cInStBotZ, cInStTopX, cInStTopZ []float64,
	yBotRef, spanH, dy, lipHeight, lipWidth, stepShelfH float64,
	sCollar int,
	isCurvedWall bool,
	outerDeltaRAtLocalY func(float64) float64,
	innerDeltaRAtLocalY func(float64) float64,
) (
	wallLipBotX, wallLipBotY, wallLipBotZ []float64,
	outerCollarX, outerCollarY, outerCollarZ [][]float64,
	innerWallStepBotX, innerWallStepBotY, innerWallStepBotZ []float64,
	innerCollarX, innerCollarY, innerCollarZ [][]float64,
	innerStepOffs, topOffs []float64,
) {
	M := min(
		len(cOutBotX), len(cOutBotY), len(cOutBotZ),
		len(cOutTopX), len(cOutTopY), len(cOutTopZ),
		len(cOutStBotX), len(cOutStBotZ), len(cOutStTopX), len(cOutStTopZ),
		len(cInBotX), len(cInBotY), len(cInBotZ),
		len(cInTopX), len(cInTopY), len(cInTopZ),
		len(cInStBotX), len(cInStBotZ), len(cInStTopX), len(cInStTopZ),
	)
	if M == 0 {
		return
	}
	if !isCurvedWall || sCollar < 1 {
		sCollar = 1
	}

	wallLipBotX = make([]float64, M)
	wallLipBotY = make([]float64, M)
	wallLipBotZ = make([]float64, M)
	innerWallStepBotX = make([]float64, M)
	innerWallStepBotY = make([]float64, M)
	innerWallStepBotZ = make([]float64, M)

	outerAtStepXs := make([]float64, M)
	outerAtStepZs := make([]float64, M)

	evalOut := func(i int, y float64) (float64, float64, float64) {
		u := 0.0
		if math.Abs(spanH) > 1e-9 {
			u = (y - yBotRef) / spanH
		}
		sx := (1.0-u)*cOutStBotX[i] + u*cOutStTopX[i]
		sz := (1.0-u)*cOutStBotZ[i] + u*cOutStTopZ[i]
		if isCurvedWall && outerDeltaRAtLocalY != nil {
			return OffsetRadialPoint(sx, y, sz, outerDeltaRAtLocalY(y-dy))
		}
		return sx, y, sz
	}

	evalIn := func(i int, y float64) (float64, float64, float64) {
		u := 0.0
		if math.Abs(spanH) > 1e-9 {
			u = (y - yBotRef) / spanH
		}
		sx := (1.0-u)*cInStBotX[i] + u*cInStTopX[i]
		sz := (1.0-u)*cInStBotZ[i] + u*cInStTopZ[i]
		if isCurvedWall && innerDeltaRAtLocalY != nil {
			return OffsetRadialPoint(sx, y, sz, innerDeltaRAtLocalY(y-dy))
		}
		return sx, y, sz
	}

	for i := range M {
		yLipBot, yInnerStep := VaseTrapezeSteppedLipBottomY(
			cOutBotY[i], cOutTopY[i], cInBotY[i], cInTopY[i], lipHeight, stepShelfH,
		)
		ox, oy, oz := evalOut(i, yLipBot)
		wallLipBotX[i], wallLipBotY[i], wallLipBotZ[i] = ox, oy, oz

		ix, iy, iz := evalIn(i, yInnerStep)
		innerWallStepBotX[i], innerWallStepBotY[i], innerWallStepBotZ[i] = ix, iy, iz

		osx, _, osz := evalOut(i, yInnerStep)
		outerAtStepXs[i], outerAtStepZs[i] = osx, osz
	}

	botOffs := ComputeRadialLipOffsets(wallLipBotX, wallLipBotZ, lipWidth)
	innerStepOffs = ComputeRadialLipOffsets(outerAtStepXs, outerAtStepZs, lipWidth)
	topOffs = ComputeRadialLipOffsets(cOutTopX, cOutTopZ, lipWidth)

	allocGrid := func(rows int) ([][]float64, [][]float64, [][]float64) {
		gx := make([][]float64, rows)
		gy := make([][]float64, rows)
		gz := make([][]float64, rows)
		for r := range rows {
			gx[r] = make([]float64, M)
			gy[r] = make([]float64, M)
			gz[r] = make([]float64, M)
		}
		return gx, gy, gz
	}

	outerCollarX, outerCollarY, outerCollarZ = allocGrid(sCollar + 1)
	innerCollarX, innerCollarY, innerCollarZ = allocGrid(sCollar + 1)

	for i := range M {
		obx, oby, obz := OffsetRadialPoint(wallLipBotX[i], wallLipBotY[i], wallLipBotZ[i], botOffs[i])
		outerCollarX[0][i], outerCollarY[0][i], outerCollarZ[0][i] = obx, oby, obz

		otx, oty, otz := OffsetRadialPoint(cOutTopX[i], cOutTopY[i], cOutTopZ[i], topOffs[i])
		outerCollarX[sCollar][i], outerCollarY[sCollar][i], outerCollarZ[sCollar][i] = otx, oty, otz

		ibx, iby, ibz := OffsetRadialPoint(innerWallStepBotX[i], innerWallStepBotY[i], innerWallStepBotZ[i], innerStepOffs[i])
		innerCollarX[0][i], innerCollarY[0][i], innerCollarZ[0][i] = ibx, iby, ibz

		itx, ity, itz := OffsetRadialPoint(cInTopX[i], cInTopY[i], cInTopZ[i], topOffs[i])
		innerCollarX[sCollar][i], innerCollarY[sCollar][i], innerCollarZ[sCollar][i] = itx, ity, itz
	}

	for s := 1; s < sCollar; s++ {
		t := float64(s) / float64(sCollar)
		for i := range M {
			yo := (1.0-t)*wallLipBotY[i] + t*cOutTopY[i]
			ox, oy, oz := evalOut(i, yo)
			offO := (1.0-t)*botOffs[i] + t*topOffs[i]
			lox, loy, loz := OffsetRadialPoint(ox, oy, oz, offO)
			outerCollarX[s][i], outerCollarY[s][i], outerCollarZ[s][i] = lox, loy, loz

			yi := (1.0-t)*innerWallStepBotY[i] + t*cInTopY[i]
			ix, iy, iz := evalIn(i, yi)
			offI := (1.0-t)*innerStepOffs[i] + t*topOffs[i]
			lix, liy, liz := OffsetRadialPoint(ix, iy, iz, offI)
			innerCollarX[s][i], innerCollarY[s][i], innerCollarZ[s][i] = lix, liy, liz
		}
	}

	return
}

func computeVaseTrapezeSteppedLipGridVec3(
	cOuterBot, cOuterTop, cOuterStraightBot, cOuterUncarvedP1 []vector3,
	cInnerBot, cInnerTop, cInnerStraightBot, cInnerUncarvedP1 []vector3,
	yBotRef, spanH, dy, lipHeight, lipWidth, stepShelfH float64,
	sCollar int,
	isCurvedWall bool,
	outerDeltaRAtLocalY func(float64) float64,
	innerDeltaRAtLocalY func(float64) float64,
) (
	cWallLipBot []vector3,
	outerCollarRows [][]vector3,
	cInnerWallStepBot []vector3,
	innerCollarRows [][]vector3,
	innerStepOffs, topOffs []float64,
) {
	M := min(
		len(cOuterBot), len(cOuterTop), len(cOuterStraightBot), len(cOuterUncarvedP1),
		len(cInnerBot), len(cInnerTop), len(cInnerStraightBot), len(cInnerUncarvedP1),
	)
	if M == 0 {
		return
	}
	unpack := func(pts []vector3) (xs, ys, zs []float64) {
		xs = make([]float64, M)
		ys = make([]float64, M)
		zs = make([]float64, M)
		for i := range M {
			xs[i], ys[i], zs[i] = pts[i].X, pts[i].Y, pts[i].Z
		}
		return
	}
	pack := func(xs, ys, zs []float64) []vector3 {
		out := make([]vector3, len(xs))
		for i := range xs {
			out[i] = vector3{X: xs[i], Y: ys[i], Z: zs[i]}
		}
		return out
	}
	packGrid := func(gx, gy, gz [][]float64) [][]vector3 {
		out := make([][]vector3, len(gx))
		for r := range gx {
			out[r] = pack(gx[r], gy[r], gz[r])
		}
		return out
	}

	obX, obY, obZ := unpack(cOuterBot)
	otX, otY, otZ := unpack(cOuterTop)
	osbX, _, osbZ := unpack(cOuterStraightBot)
	ostX, _, ostZ := unpack(cOuterUncarvedP1)
	ibX, ibY, ibZ := unpack(cInnerBot)
	itX, itY, itZ := unpack(cInnerTop)
	isbX, _, isbZ := unpack(cInnerStraightBot)
	istX, _, istZ := unpack(cInnerUncarvedP1)

	wlbX, wlbY, wlbZ, ocX, ocY, ocZ, iwsX, iwsY, iwsZ, icX, icY, icZ, stepOffs, tOffs := ComputeVaseTrapezeSteppedLipGrid(
		obX, obY, obZ, otX, otY, otZ, osbX, osbZ, ostX, ostZ,
		ibX, ibY, ibZ, itX, itY, itZ, isbX, isbZ, istX, istZ,
		yBotRef, spanH, dy, lipHeight, lipWidth, stepShelfH,
		sCollar, isCurvedWall, outerDeltaRAtLocalY, innerDeltaRAtLocalY,
	)
	return pack(wlbX, wlbY, wlbZ), packGrid(ocX, ocY, ocZ), pack(iwsX, iwsY, iwsZ), packGrid(icX, icY, icZ), stepOffs, tOffs
}

func computeVaseTrapezeLipGridVec3(
	cOuterBot, cOuterTop, cOuterStraightBot, cOuterUncarvedP1 []vector3,
	yBotRef, spanH, dy, lipHeight, lipWidth float64,
	sCollar int,
	isCurvedWall bool,
	outerDeltaRAtLocalY func(float64) float64,
) (cWallLipBot []vector3, collarRows [][]vector3) {
	M := min(len(cOuterBot), len(cOuterTop), len(cOuterStraightBot), len(cOuterUncarvedP1))
	if M == 0 {
		return nil, nil
	}
	if !isCurvedWall || sCollar < 1 {
		sCollar = 1
	}

	cWallLipBot = make([]vector3, M)
	wallBotXs := make([]float64, M)
	wallBotZs := make([]float64, M)
	topXs := make([]float64, M)
	topZs := make([]float64, M)

	for i := range M {
		yLipBot := VaseTrapezeLipBottomY(cOuterBot[i].Y, cOuterTop[i].Y, lipHeight)
		u := 0.0
		if math.Abs(spanH) > 1e-9 {
			u = (yLipBot - yBotRef) / spanH
		}
		sx := (1.0-u)*cOuterStraightBot[i].X + u*cOuterUncarvedP1[i].X
		sz := (1.0-u)*cOuterStraightBot[i].Z + u*cOuterUncarvedP1[i].Z
		wx, wy, wz := sx, yLipBot, sz
		if isCurvedWall && outerDeltaRAtLocalY != nil {
			wx, wy, wz = OffsetRadialPoint(sx, yLipBot, sz, outerDeltaRAtLocalY(yLipBot-dy))
		}
		cWallLipBot[i] = vector3{X: wx, Y: wy, Z: wz}
		wallBotXs[i] = wx
		wallBotZs[i] = wz
		topXs[i] = cOuterTop[i].X
		topZs[i] = cOuterTop[i].Z
	}

	botOffsets := ComputeRadialLipOffsets(wallBotXs, wallBotZs, lipWidth)
	topOffsets := ComputeRadialLipOffsets(topXs, topZs, lipWidth)

	collarRows = make([][]vector3, sCollar+1)
	collarRows[0] = make([]vector3, M)
	collarRows[sCollar] = make([]vector3, M)
	for i := range M {
		bx, by, bz := OffsetRadialPoint(cWallLipBot[i].X, cWallLipBot[i].Y, cWallLipBot[i].Z, botOffsets[i])
		collarRows[0][i] = vector3{X: bx, Y: by, Z: bz}

		tx, ty, tz := OffsetRadialPoint(cOuterTop[i].X, cOuterTop[i].Y, cOuterTop[i].Z, topOffsets[i])
		collarRows[sCollar][i] = vector3{X: tx, Y: ty, Z: tz}
	}

	for s := 1; s < sCollar; s++ {
		t := float64(s) / float64(sCollar)
		row := make([]vector3, M)
		for i := range M {
			y := (1.0-t)*cWallLipBot[i].Y + t*cOuterTop[i].Y
			u := 0.0
			if math.Abs(spanH) > 1e-9 {
				u = (y - yBotRef) / spanH
			}
			sx := (1.0-u)*cOuterStraightBot[i].X + u*cOuterUncarvedP1[i].X
			sz := (1.0-u)*cOuterStraightBot[i].Z + u*cOuterUncarvedP1[i].Z
			wx, wy, wz := sx, y, sz
			if isCurvedWall && outerDeltaRAtLocalY != nil {
				wx, wy, wz = OffsetRadialPoint(sx, y, sz, outerDeltaRAtLocalY(y-dy))
			}
			off := (1.0-t)*botOffsets[i] + t*topOffsets[i]
			lx, ly, lz := OffsetRadialPoint(wx, wy, wz, off)
			row[i] = vector3{X: lx, Y: ly, Z: lz}
		}
		collarRows[s] = row
	}

	return cWallLipBot, collarRows
}

func computeVaseTrapezeLipCurvesVec3(
	cOuterBot, cOuterTop, cOuterStraightBot, cOuterUncarvedP1 []vector3,
	yBotRef, spanH, dy, lipHeight, lipWidth float64,
	isCurvedWall bool,
	outerDeltaRAtLocalY func(float64) float64,
) (cWallLipBot, cLipBot, cLipTop []vector3) {
	cWallLipBot, rows := computeVaseTrapezeLipGridVec3(
		cOuterBot, cOuterTop, cOuterStraightBot, cOuterUncarvedP1,
		yBotRef, spanH, dy, lipHeight, lipWidth, 1, isCurvedWall, outerDeltaRAtLocalY,
	)
	if len(rows) == 0 {
		return nil, nil, nil
	}
	return cWallLipBot, rows[0], rows[len(rows)-1]
}
