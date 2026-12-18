package models

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

type vector3 struct {
	X, Y, Z float64
}

func (v vector3) sub(other vector3) vector3 {
	return vector3{v.X - other.X, v.Y - other.Y, v.Z - other.Z}
}

func (v vector3) cross(other vector3) vector3 {
	return vector3{
		X: v.Y*other.Z - v.Z*other.Y,
		Y: v.Z*other.X - v.X*other.Z,
		Z: v.X*other.Y - v.Y*other.X,
	}
}

func (v vector3) normalize() vector3 {
	length := math.Sqrt(v.X*v.X + v.Y*v.Y + v.Z*v.Z)
	if length == 0 {
		return vector3{0, 0, 0}
	}
	return vector3{v.X / length, v.Y / length, v.Z / length}
}

func writeFacet(sb *strings.Builder, v1, v2, v3 vector3) {
	normal := v2.sub(v1).cross(v3.sub(v1)).normalize()
	sb.WriteString(fmt.Sprintf("  facet normal %e %e %e\n", normal.X, normal.Y, normal.Z))
	sb.WriteString("    outer loop\n")
	sb.WriteString(fmt.Sprintf("      vertex %e %e %e\n", v1.X, v1.Y, v1.Z))
	sb.WriteString(fmt.Sprintf("      vertex %e %e %e\n", v2.X, v2.Y, v2.Z))
	sb.WriteString(fmt.Sprintf("      vertex %e %e %e\n", v3.X, v3.Y, v3.Z))
	sb.WriteString("    endloop\n")
	sb.WriteString("  endfacet\n")
}

func unwrapAnglesSTL(pts []vector3) (angles []float64, points []vector3) {
	if len(pts) == 0 {
		return nil, nil
	}
	angleToPoint := make(map[float64]vector3)

	firstP := pts[0]
	lastTheta := math.Atan2(firstP.Z, firstP.X)

	accumulated := lastTheta
	for accumulated < 0 {
		accumulated += 2 * math.Pi
	}
	for accumulated >= 2*math.Pi {
		accumulated -= 2 * math.Pi
	}

	angleToPoint[accumulated] = firstP
	lastTheta = math.Atan2(firstP.Z, firstP.X)

	for i := 1; i < len(pts); i++ {
		p := pts[i]
		theta := math.Atan2(p.Z, p.X)
		diff := theta - lastTheta

		for diff < -math.Pi {
			diff += 2 * math.Pi
		}
		for diff > math.Pi {
			diff -= 2 * math.Pi
		}

		if diff < -1e-7 {
			diff = 0
		}

		accumulated += diff
		angleToPoint[accumulated] = p
		lastTheta = theta
	}

	for a := range angleToPoint {
		angles = append(angles, a)
	}
	sort.Float64s(angles)

	for _, a := range angles {
		points = append(points, angleToPoint[a])
	}

	return angles, points
}

func getTargetAnglesSTL(
	originalBottom []vector3,
	originalTop []vector3,
	degreeInterval float64,
	radialRepetitions int,
) (targetAngles []float64, bottomAngles []float64, bottomPoints []vector3, topAngles []float64, topPoints []vector3) {
	if len(originalBottom) == 0 || len(originalTop) == 0 {
		return nil, nil, nil, nil, nil
	}

	bottomAngles, bottomPoints = unwrapAnglesSTL(originalBottom)
	topAngles, topPoints = unwrapAnglesSTL(originalTop)

	radInterval := degreeInterval * math.Pi / 180.0

	if radialRepetitions < 1 {
		radialRepetitions = 1
	}
	expectedDegrees := 360.0 / float64(radialRepetitions)

	nbPoints := int(math.Round(expectedDegrees / degreeInterval))
	for i := 0; i <= nbPoints; i++ {
		targetAngles = append(targetAngles, float64(i)*radInterval)
	}

	return targetAngles, bottomAngles, bottomPoints, topAngles, topPoints
}

func resampleCurveAtAnglesSTL(
	sortedAngles []float64,
	sortedPoints []vector3,
	targetAngles []float64,
	expectedDegrees float64,
) []vector3 {
	var resampled []vector3
	if len(sortedAngles) == 0 {
		return resampled
	}

	for _, target := range targetAngles {
		evalTarget := target
		if len(sortedAngles) > 0 && expectedDegrees > 0 {
			minA := sortedAngles[0]
			maxA := sortedAngles[len(sortedAngles)-1]
			expectedRad := expectedDegrees * math.Pi / 180.0

			for evalTarget < minA {
				evalTarget += expectedRad
			}
			for evalTarget > maxA {
				evalTarget -= expectedRad
			}
			if evalTarget < minA {
				evalTarget = minA
			}
			if evalTarget > maxA {
				evalTarget = maxA
			}
		}

		searchIdx := sort.SearchFloat64s(sortedAngles, evalTarget)
		idx := -1
		if searchIdx > 0 && searchIdx < len(sortedAngles) {
			idx = searchIdx - 1
		} else if searchIdx == 0 && sortedAngles[0] == evalTarget {
			idx = 0
		}

		isExtrapolating := false
		if idx == -1 {
			isExtrapolating = true
			if searchIdx == 0 {
				idx = 0
			} else {
				idx = len(sortedAngles) - 2
			}
		}

		a1 := sortedAngles[idx]
		a2 := sortedAngles[idx+1]
		p1 := sortedPoints[idx]
		p2 := sortedPoints[idx+1]

		t := 0.0
		if a1 != a2 {
			t = (evalTarget - a1) / (a2 - a1)
		}
		if t < 0 {
			t = 0
		}
		if t > 1 {
			t = 1
		}

		var x, y, z float64
		if isExtrapolating {
			var r float64
			if t == 0 {
				r = math.Hypot(p1.X, p1.Z)
				y = p1.Y
			} else {
				r = math.Hypot(p2.X, p2.Z)
				y = p2.Y
			}
			x = r * math.Cos(target)
			z = r * math.Sin(target)
		} else {
			r1 := math.Hypot(p1.X, p1.Z)
			r2 := math.Hypot(p2.X, p2.Z)
			r := r1 + t*(r2-r1)
			y = p1.Y + t*(p2.Y-p1.Y)
			x = r * math.Cos(target)
			z = r * math.Sin(target)
		}

		resampled = append(resampled, vector3{X: x, Y: y, Z: z})
	}

	return resampled
}

func rotateCurveSTL(source []vector3, thetaOffset float64) []vector3 {
	rotated := make([]vector3, len(source))
	for i, p := range source {
		thetaBase := math.Atan2(p.Z, p.X)
		r := math.Hypot(p.X, p.Z)
		newTheta := thetaBase + thetaOffset
		rotated[i] = vector3{
			X: r * math.Cos(newTheta),
			Y: p.Y,
			Z: r * math.Sin(newTheta),
		}
	}
	return rotated
}

func writeRibbonLayerSTL(
	sb *strings.Builder,
	massiveBottom []vector3,
	massiveTop []vector3,
	dy float64,
	thickness float64,
	radialRepetitions int,
) {
	if len(massiveBottom) == 0 || len(massiveBottom) != len(massiveTop) {
		return
	}

	numPointsPerRep := len(massiveBottom) / radialRepetitions
	if numPointsPerRep == 0 {
		numPointsPerRep = 1
	}

	for i := 0; i < len(massiveBottom)-1; i++ {
		// Skip the bridging quad between separate radial repetitions
		if (i+1)%numPointsPerRep == 0 {
			continue
		}

		pB := massiveBottom[i]
		pB_next := massiveBottom[i+1]
		pT := massiveTop[i]
		pT_next := massiveTop[i+1]

		th_i := math.Atan2(pB.Z, pB.X)
		th_next := math.Atan2(pB_next.Z, pB_next.X)

		thTop_i := math.Atan2(pT.Z, pT.X)
		thTop_next := math.Atan2(pT_next.Z, pT_next.X)

		yB := pB.Y + dy
		yB_next := pB_next.Y + dy
		yT := pT.Y + dy
		yT_next := pT_next.Y + dy

		rB := math.Hypot(pB.X, pB.Z)
		rB_outer := rB + thickness
		rB_next := math.Hypot(pB_next.X, pB_next.Z)
		rB_next_outer := rB_next + thickness

		rT := math.Hypot(pT.X, pT.Z)
		rT_outer := rT + thickness
		rT_next := math.Hypot(pT_next.X, pT_next.Z)
		rT_next_outer := rT_next + thickness

		vIn_bottom := vector3{X: rB * math.Cos(th_i), Y: yB, Z: rB * math.Sin(th_i)}
		vOut_bottom := vector3{X: rB_outer * math.Cos(th_i), Y: yB, Z: rB_outer * math.Sin(th_i)}
		vIn_top := vector3{X: rT * math.Cos(thTop_i), Y: yT, Z: rT * math.Sin(thTop_i)}
		vOut_top := vector3{X: rT_outer * math.Cos(thTop_i), Y: yT, Z: rT_outer * math.Sin(thTop_i)}

		vIn_bottom_next := vector3{X: rB_next * math.Cos(th_next), Y: yB_next, Z: rB_next * math.Sin(th_next)}
		vOut_bottom_next := vector3{X: rB_next_outer * math.Cos(th_next), Y: yB_next, Z: rB_next_outer * math.Sin(th_next)}
		vIn_top_next := vector3{X: rT_next * math.Cos(thTop_next), Y: yT_next, Z: rT_next * math.Sin(thTop_next)}
		vOut_top_next := vector3{X: rT_next_outer * math.Cos(thTop_next), Y: yT_next, Z: rT_next_outer * math.Sin(thTop_next)}

		// 1. Outer Surface (facing outward +R)
		writeFacet(sb, vOut_bottom, vOut_top, vOut_bottom_next)
		writeFacet(sb, vOut_bottom_next, vOut_top, vOut_top_next)

		// 2. Inner Surface (facing inward -R)
		writeFacet(sb, vIn_bottom, vIn_bottom_next, vIn_top)
		writeFacet(sb, vIn_top, vIn_bottom_next, vIn_top_next)

		// 3. Bottom Face (facing downward -Y)
		writeFacet(sb, vIn_bottom, vOut_bottom, vIn_bottom_next)
		writeFacet(sb, vOut_bottom, vOut_bottom_next, vIn_bottom_next)

		// 4. Top Face (facing upward +Y)
		writeFacet(sb, vIn_top, vIn_top_next, vOut_top)
		writeFacet(sb, vOut_top, vIn_top_next, vOut_top_next)
	}
}

type stlLayerConfig struct {
	dx, dy, thetaOffset float64
}

type STLExportPart int

const (
	STLExportAll STLExportPart = iota
	STLExportTopRing
	STLExportOneRing
	STLExportBottomRing
	STLExportVaseTrapezeBaseAndFirstRing
	STLExportSplitLink
)

func buildBaseRingSTL(resampledBaseBottom, resampledBaseTop []vector3, radialRepetitions int, thetaOffset float64) (massiveBottom, massiveTop []vector3) {
	massiveBottom = make([]vector3, 0, len(resampledBaseBottom)*radialRepetitions)
	massiveTop = make([]vector3, 0, len(resampledBaseTop)*radialRepetitions)

	for k := range radialRepetitions {
		baseThetaOffset := float64(k) * 2.0 * math.Pi / float64(radialRepetitions)
		totalThetaOffset := thetaOffset + baseThetaOffset

		localBottom := rotateCurveSTL(resampledBaseBottom, totalThetaOffset)
		localTop := rotateCurveSTL(resampledBaseTop, totalThetaOffset)

		massiveBottom = append(massiveBottom, localBottom...)
		massiveTop = append(massiveTop, localTop...)
	}
	return massiveBottom, massiveTop
}

func GenerateSTL(plant *PlantAbstract) string {
	return GenerateSTLWithPart(plant, STLExportAll)
}

func GenerateTopRingSTL(plant *PlantAbstract) string {
	return GenerateSTLWithPart(plant, STLExportTopRing)
}

func GenerateOneRingSTL(plant *PlantAbstract) string {
	return GenerateSTLWithPart(plant, STLExportOneRing)
}

func GenerateBottomRingSTL(plant *PlantAbstract) string {
	return GenerateSTLWithPart(plant, STLExportBottomRing)
}

func GenerateVaseTrapezeBaseAndFirstRingSTL(plant *PlantAbstract) string {
	return GenerateSTLWithPart(plant, STLExportVaseTrapezeBaseAndFirstRing)
}

func GenerateVaseTrapezeOneRingSTL(plant *PlantAbstract) string {
	return GenerateSTLWithPart(plant, STLExportOneRing)
}

func GenerateSTLWithPart(plant *PlantAbstract, part STLExportPart) string {
	if plant == nil {
		return ""
	}

	solidName := plant.Name
	switch part {
	case STLExportTopRing:
		solidName = plant.Name + "_top_ring"
	case STLExportOneRing:
		solidName = plant.Name + "_one_ring"
	case STLExportBottomRing:
		solidName = plant.Name + "_bottom_ring"
	case STLExportVaseTrapezeBaseAndFirstRing:
		solidName = plant.Name + "_base_first_ring"
	case STLExportSplitLink:
		solidName = plant.Name + "_split_link"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("solid %s\n", solidName))

	if part == STLExportSplitLink {
		writeTelescopicStoolSplitLinkSTL(&sb, plant)
		sb.WriteString(fmt.Sprintf("endsolid %s\n", solidName))
		return sb.String()
	}

	sideLength := 0.0
	relativeRadialThickness := 0.0
	relativeVerticalThickness := 0.0
	relativeRotatedTorusSeparation := 0.0
	relativeCuttedStackFloorHeight := 0.0
	rotationRatio := 0.0
	relativeHorizontalRingsHeight := 0.0
	radialRepetitions := 1
	thickness := 5.0

	if plant.PlantType.UsesTubeVaseAbstract() && plant.TubeVaseAbstract != nil {
		vase := plant.TubeVaseAbstract
		radialRepetitions = max(vase.RadialRepetitions, 1)
		sideLength = plant.RhombusSideLength
		relativeRadialThickness = vase.RelativeRadialThickness
		relativeVerticalThickness = vase.RelativeVerticalThickness
		relativeRotatedTorusSeparation = vase.RelativeRotatedTorusSeparation
		relativeCuttedStackFloorHeight = vase.RelativeCuttedStackFloorHeight
		rotationRatio = vase.RotationRatio
		relativeHorizontalRingsHeight = vase.RelativeHorizontalRingsHeight
		if relativeRadialThickness*sideLength > 0 {
			thickness = relativeRadialThickness * sideLength
		}
	}

	var globalR float64
	{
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
		threeDModulo := max(radialRepetitions, 1)
		globalR = circumference * float64(threeDModulo) / (2 * math.Pi)
	}

	if plant.GrowthCurve2D != nil && plant.TubeVaseAbstract != nil && plant.TubeVaseAbstract.TopGrowthCurve2D != nil &&
		plant.GrowthCurve2D.StartHalfwayArcShapeGrid != nil &&
		plant.TubeVaseAbstract.TopGrowthCurve2D.TopStartHalfwayArcShapeGrid != nil &&
		len(plant.GrowthCurve2D.StartHalfwayArcShapeGrid.StartHalfwayArcShapes) > 0 &&
		len(plant.TubeVaseAbstract.TopGrowthCurve2D.TopStartHalfwayArcShapeGrid.TopStartHalfwayArcShapes) > 0 {

		gc := plant.GrowthCurve2D
		tgc := plant.TubeVaseAbstract.TopGrowthCurve2D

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

		var curvePoints []vector3
		var topCurvePoints []vector3

		appendArcPointsSTL := func(targetCurve *[]vector3, x1, y1, x2, y2, r float64, sweepFlag bool, largeArcFlag bool) {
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

			steps := 50
			for i := 0; i <= steps; i++ {
				if i == 0 && len(*targetCurve) > 0 {
					continue
				}

				t := float64(i) / float64(steps)
				angle := startAngle + t*(endAngle-startAngle)
				x2d := cx + r*math.Cos(angle)
				y2d := cy + r*math.Sin(angle)

				theta := x2d / globalR
				x3d := globalR * math.Cos(theta)
				z3d := globalR * math.Sin(theta)
				y3d := y2d

				*targetCurve = append(*targetCurve, vector3{X: x3d, Y: y3d, Z: z3d})
			}
		}

		for i := range startArcs {
			sa := startArcs[i]
			appendArcPointsSTL(&curvePoints, sa.StartX, sa.StartY, sa.EndX, sa.EndY, sa.RadiusX, !sa.SweepFlag, sa.LargeArcFlag)

			if i < len(endArcs) {
				ea := endArcs[i]
				appendArcPointsSTL(&curvePoints, ea.StartX, ea.StartY, ea.EndX, ea.EndY, ea.RadiusX, !ea.SweepFlag, ea.LargeArcFlag)
			}
		}

		for i := range topStartArcs {
			tsa := topStartArcs[i]
			appendArcPointsSTL(&topCurvePoints, tsa.StartX, tsa.StartY, tsa.EndX, tsa.EndY, tsa.RadiusX, !tsa.SweepFlag, tsa.LargeArcFlag)

			if i < len(topEndArcs) {
				ea := topEndArcs[i]
				appendArcPointsSTL(&topCurvePoints, ea.StartX, ea.StartY, ea.EndX, ea.EndY, ea.RadiusX, !ea.SweepFlag, ea.LargeArcFlag)
			}
		}

		if plant.PlantType == VaseTrapeze && plant.TubeVaseAbstract != nil {
			zStart := plant.TubeVaseAbstract.Z_Ribbon * sideLength
			scaleY := plant.TubeVaseAbstract.RibbonVerticalScale
			if scaleY == 0 {
				scaleY = 1.0
			}
			if len(curvePoints) > 0 {
				y0 := curvePoints[0].Y
				for i := range curvePoints {
					curvePoints[i].Y = zStart + scaleY*(curvePoints[i].Y-y0)
				}
				for i := range topCurvePoints {
					topCurvePoints[i].Y = zStart + scaleY*(topCurvePoints[i].Y-y0)
				}
			}
		}

		if len(curvePoints) > 1 && len(topCurvePoints) > 1 {
			targetAngles, anglesBottom, bottomPoints, anglesTop, topPoints := getTargetAnglesSTL(curvePoints, topCurvePoints, 0.5, radialRepetitions)

			expectedDegrees := 360.0
			if radialRepetitions > 1 {
				expectedDegrees = 360.0 / float64(radialRepetitions)
			}

			resampledBaseBottom := resampleCurveAtAnglesSTL(anglesBottom, bottomPoints, targetAngles, expectedDegrees)
			resampledBaseTop := resampleCurveAtAnglesSTL(anglesTop, topPoints, targetAngles, expectedDegrees)

			var perRingBottoms, perRingTops [][]vector3
			if IsTubeVaseVariableVerticalThicknessActive(plant) {
				_, _, perRingBottoms, perRingTops, _ = ComputeTubeVaseResampledRingCurves(plant)
			}
			getRingCurvesSTL := func(ringIdx int) ([]vector3, []vector3) {
				if len(perRingBottoms) > 0 && len(perRingTops) > 0 {
					bi := min(max(ringIdx, 0), len(perRingBottoms)-1)
					ti := min(max(ringIdx, 0), len(perRingTops)-1)
					return perRingBottoms[bi], perRingTops[ti]
				}
				return resampledBaseBottom, resampledBaseTop
			}

			h_horiz := relativeHorizontalRingsHeight * sideLength

			if plant.PlantType == VaseTrapeze && plant.TubeVaseAbstract != nil {
				hasTrapezeConstantThickness := false
				if len(resampledBaseBottom) == len(targetAngles) && len(resampledBaseTop) == len(targetAngles) {
					baseBottomY := make([]float64, len(targetAngles))
					for i, pt := range resampledBaseBottom {
						baseBottomY[i] = pt.Y
					}
					if newBottomY, newTopY, _, _, _, ok := ComputeVaseTrapezeConstant3DThickness(plant, globalR, targetAngles, baseBottomY); ok {
						for i := range targetAngles {
							resampledBaseBottom[i].Y = newBottomY[i]
							resampledBaseTop[i].Y = newTopY[i]
						}
						hasTrapezeConstantThickness = true
					}
				}
				writeVaseTrapezeSTL(&sb, plant, resampledBaseBottom, resampledBaseTop, radialRepetitions, part, hasTrapezeConstantThickness)
			} else if plant.PlantType == TelescopicStool && part == STLExportBottomRing {
				writeTelescopicStoolRingSTL(&sb, plant, 0.0, 0.0, true, false, true, false)
			} else if plant.PlantType == TelescopicStool && part == STLExportOneRing {
				writeTelescopicStoolRingSTL(&sb, plant, 0.0, 0.0, false, false, true, true)
			} else if plant.PlantType == TelescopicStool && part == STLExportTopRing {
				writeTelescopicStoolRingSTL(&sb, plant, 0.0, 0.0, false, true, false, true)
			} else if part == STLExportBottomRing {
				massiveBottom, massiveTop := buildBaseRingSTL(resampledBaseBottom, resampledBaseTop, radialRepetitions, 0.0)
				writeRibbonLayerSTL(&sb, massiveBottom, massiveTop, 0.0, thickness, radialRepetitions)

				if h_horiz > 0 && len(massiveBottom) > 0 {
					minY_bottom := math.MaxFloat64
					for _, p := range massiveBottom {
						if p.Y < minY_bottom {
							minY_bottom = p.Y
						}
					}

					horizBottom := make([]vector3, len(massiveBottom))
					horizTop := make([]vector3, len(massiveBottom))
					for idx, p := range massiveBottom {
						horizBottom[idx] = vector3{X: p.X, Y: minY_bottom, Z: p.Z}
						horizTop[idx] = vector3{X: p.X, Y: minY_bottom + h_horiz, Z: p.Z}
					}
					writeRibbonLayerSTL(&sb, horizBottom, horizTop, 0.0, thickness, radialRepetitions)
				}
			} else if part == STLExportOneRing {
				massiveBottom, massiveTop := buildBaseRingSTL(resampledBaseBottom, resampledBaseTop, radialRepetitions, 0.0)
				writeRibbonLayerSTL(&sb, massiveBottom, massiveTop, 0.0, thickness, radialRepetitions)
			} else if part == STLExportTopRing {
				topBot, topTop := getRingCurvesSTL(max(plant.StackHeight-1, 0))
				massiveBottom, massiveTop := buildBaseRingSTL(topBot, topTop, radialRepetitions, 0.0)
				writeRibbonLayerSTL(&sb, massiveBottom, massiveTop, 0.0, thickness, radialRepetitions)

				if h_horiz > 0 && len(massiveTop) > 0 {
					maxY_top := -math.MaxFloat64
					for _, p := range massiveTop {
						if p.Y > maxY_top {
							maxY_top = p.Y
						}
					}

					horizBottom := make([]vector3, len(massiveTop))
					horizTop := make([]vector3, len(massiveTop))
					for idx, p := range massiveTop {
						horizBottom[idx] = vector3{X: p.X, Y: maxY_top - h_horiz, Z: p.Z}
						horizTop[idx] = vector3{X: p.X, Y: maxY_top, Z: p.Z}
					}
					writeRibbonLayerSTL(&sb, horizBottom, horizTop, 0.0, thickness, radialRepetitions)
				}
			} else {
				var checkedDiagram *TubeVase3DDiagram
				for _, diagram := range plant.TubeVase3DDiagrams {
					if diagram.IsChecked {
						checkedDiagram = diagram
						break
					}
				}

				stackHeight := plant.StackHeight

				var activeShapeRuns [][]stlLayerConfig

				if checkedDiagram != nil {
					if !checkedDiagram.IsHiddenTorusStackShape {
						var run []stlLayerConfig
						if IsTubeVaseVariableVerticalThicknessActive(plant) {
							var cumDX, cumDY float64
							run = append(run, stlLayerConfig{dx: 0, dy: 0, thetaOffset: 0})
							for h := 1; h < stackHeight; h++ {
								stepDX, stepDY, _ := ComputePartiallyGrowthCurveDYForStep(plant, h-1, h, 1.0)
								cumDX += stepDX
								cumDY += stepDY
								run = append(run, stlLayerConfig{dx: cumDX, dy: cumDY, thetaOffset: cumDX / globalR})
							}
						} else {
							var growthVectorX, growthVectorY float64
							if plant.GrowthVectorShape != nil {
								growthVectorX = plant.GrowthVectorShape.X
								growthVectorY = plant.GrowthVectorShape.Y
							}
							var vx, vy float64
							if plant.PerpendicularVectorGrid != nil && len(plant.PerpendicularVectorGrid.PerpendicularVectors) > 0 {
								pGrid := plant.PerpendicularVectorGrid
								vFirst := pGrid.PerpendicularVectors[0]
								vx = vFirst.EndX - vFirst.StartX
								vy = vFirst.EndY - vFirst.StartY
								vLen := math.Hypot(vx, vy)
								if vLen == 0 {
									vLen = 1
								}
								vx, vy = vx/vLen, vy/vLen
							}
							verticalThickness := relativeVerticalThickness * sideLength
							rotatedSeparation := relativeRotatedTorusSeparation * sideLength

							for h := range stackHeight {
								dx := float64(h)*growthVectorX + float64(h)*verticalThickness*vx
								dy := float64(h)*growthVectorY + float64(h)*verticalThickness*vy + float64(h)*rotatedSeparation
								thetaOffset := dx / globalR
								run = append(run, stlLayerConfig{dx: dx, dy: dy, thetaOffset: thetaOffset})
							}
						}
						activeShapeRuns = append(activeShapeRuns, run)
					}

					if !checkedDiagram.IsHiddenVerticalTorusStackShape {
						var run []stlLayerConfig
						for h := range stackHeight {
							dx := 0.0
							dy := float64(h) * relativeCuttedStackFloorHeight * sideLength
							thetaOffset := 0.0
							run = append(run, stlLayerConfig{dx: dx, dy: dy, thetaOffset: thetaOffset})
						}
						activeShapeRuns = append(activeShapeRuns, run)
					}

					if !checkedDiagram.IsHiddenPartiallyRotatedTorusShape {
						dx, dy, _ := ComputePartiallyGrowthCurveDY(plant)
						thetaOffset := dx / globalR
						var run []stlLayerConfig
						run = append(run, stlLayerConfig{dx: 0, dy: 0, thetaOffset: 0})
						run = append(run, stlLayerConfig{dx: dx, dy: dy, thetaOffset: thetaOffset})
						activeShapeRuns = append(activeShapeRuns, run)
					}

					if !checkedDiagram.IsHiddenStackOfPartiallyRotatedTorusShape && stackHeight > 0 {
						numSteps := stackHeight - 1
						dxs := make([]float64, stackHeight)
						dys := make([]float64, stackHeight)
						dxs[0] = 0.0
						dys[0] = 0.0

						if numSteps > 0 {
							totalProgress := rotationRatio * float64(numSteps)
							var cumDX, cumDY float64
							for k := 1; k <= numSteps; k++ {
								var r_k float64
								kFloat := float64(numSteps - k + 1)
								if totalProgress >= kFloat {
									r_k = 1.0
								} else if totalProgress <= kFloat-1.0 {
									r_k = 0.0
								} else {
									r_k = totalProgress - (kFloat - 1.0)
								}
								stepDX, stepDY, _ := ComputePartiallyGrowthCurveDYForStep(plant, k-1, k, r_k)
								cumDX += stepDX
								cumDY += stepDY
								dxs[k] = cumDX
								dys[k] = cumDY
							}
						}

						var run []stlLayerConfig
						for h := range stackHeight {
							dx := dxs[h]
							dy := dys[h]
							thetaOffset := dx / globalR
							run = append(run, stlLayerConfig{dx: dx, dy: dy, thetaOffset: thetaOffset})
						}
						activeShapeRuns = append(activeShapeRuns, run)
					}
				}

				if len(activeShapeRuns) == 0 {
					var run []stlLayerConfig
					for h := range stackHeight {
						dy := float64(h) * relativeCuttedStackFloorHeight * sideLength
						run = append(run, stlLayerConfig{dx: 0, dy: dy, thetaOffset: 0})
					}
					activeShapeRuns = append(activeShapeRuns, run)
				}

				for _, run := range activeShapeRuns {
					if plant.PlantType == TelescopicStool {
						for h, cfg := range run {
							isBot := h == 0
							isTop := h == len(run)-1
							hasJ0 := h < len(run)-1
							hasJ1 := h > 0
							if len(run) == 1 {
								hasJ0 = true
								hasJ1 = true
							}
							writeTelescopicStoolRingSTL(&sb, plant, cfg.thetaOffset, cfg.dy, isBot, isTop, hasJ0, hasJ1)
						}
						continue
					}
					for h, cfg := range run {
						ringBotH, ringTopH := getRingCurvesSTL(h)
						massiveBottom, massiveTop := buildBaseRingSTL(ringBotH, ringTopH, radialRepetitions, cfg.thetaOffset)
						writeRibbonLayerSTL(&sb, massiveBottom, massiveTop, cfg.dy, thickness, radialRepetitions)

						if h_horiz > 0 && h == 0 && len(massiveBottom) > 0 {
							minY_bottom := math.MaxFloat64
							for _, p := range massiveBottom {
								yVal := p.Y + cfg.dy
								if yVal < minY_bottom {
									minY_bottom = yVal
								}
							}

							horizBottom := make([]vector3, len(massiveBottom))
							horizTop := make([]vector3, len(massiveBottom))
							for idx, p := range massiveBottom {
								horizBottom[idx] = vector3{X: p.X, Y: minY_bottom - cfg.dy, Z: p.Z}
								horizTop[idx] = vector3{X: p.X, Y: (minY_bottom + h_horiz) - cfg.dy, Z: p.Z}
							}
							writeRibbonLayerSTL(&sb, horizBottom, horizTop, cfg.dy, thickness, radialRepetitions)
						}

						if h_horiz > 0 && h == len(run)-1 && len(massiveTop) > 0 {
							maxY_top := -math.MaxFloat64
							for _, p := range massiveTop {
								yVal := p.Y + cfg.dy
								if yVal > maxY_top {
									maxY_top = yVal
								}
							}

							horizBottom := make([]vector3, len(massiveTop))
							horizTop := make([]vector3, len(massiveTop))
							for idx, p := range massiveTop {
								horizBottom[idx] = vector3{X: p.X, Y: (maxY_top - h_horiz) - cfg.dy, Z: p.Z}
								horizTop[idx] = vector3{X: p.X, Y: maxY_top - cfg.dy, Z: p.Z}
							}
							writeRibbonLayerSTL(&sb, horizBottom, horizTop, cfg.dy, thickness, radialRepetitions)
						}
					}
				}
			}
		}
	}

	sb.WriteString(fmt.Sprintf("endsolid %s\n", solidName))

	return sb.String()
}

type facetSinkFunc func(v1, v2, v3 vector3)

func emitQuadStripFacets(emit facetSinkFunc, curveA, curveB []vector3) {
	M := min(len(curveA), len(curveB))
	if M < 3 {
		return
	}
	for i := range M {
		nextI := (i + 1) % M
		a0 := curveA[i]
		a1 := curveA[nextI]
		b0 := curveB[i]
		b1 := curveB[nextI]

		emit(a0, b0, b1)
		emit(a0, b1, a1)
	}
}

func writeQuadStripSTL(sb *strings.Builder, curveA, curveB []vector3) {
	emitQuadStripFacets(func(v1, v2, v3 vector3) {
		writeFacet(sb, v1, v2, v3)
	}, curveA, curveB)
}

func writeVaseTrapezeSTL(
	sb *strings.Builder,
	plant *PlantAbstract,
	resampledBaseBottom, resampledBaseTop []vector3,
	radialRepetitions int,
	part STLExportPart,
	hasTrapezeConstantThickness bool,
) {
	emitVaseTrapezeFacets(func(v1, v2, v3 vector3) {
		writeFacet(sb, v1, v2, v3)
	}, plant, resampledBaseBottom, resampledBaseTop, radialRepetitions, part, hasTrapezeConstantThickness)
}

func emitVaseTrapezeFacets(
	emit facetSinkFunc,
	plant *PlantAbstract,
	resampledBaseBottom, resampledBaseTop []vector3,
	radialRepetitions int,
	part STLExportPart,
	hasTrapezeConstantThickness bool,
) {
	if plant.TubeVaseAbstract == nil {
		return
	}
	vase := plant.TubeVaseAbstract

	trapezeBottomCurve, trapezeTopCurve := buildBaseRingSTL(resampledBaseBottom, resampledBaseTop, radialRepetitions, 0.0)
	if len(trapezeBottomCurve) < 3 || len(trapezeTopCurve) < 3 {
		return
	}

	sideLength := plant.RhombusSideLength
	scaleY := vase.RibbonVerticalScale
	if scaleY == 0 {
		scaleY = 1.0
	}

	zStart := vase.Z_Ribbon * sideLength
	p1H := zStart + vase.TopPlaneHeight*sideLength*scaleY
	p2HRegular := zStart + vase.BottomPlaneHeight*sideLength*scaleY
	bottomPlaneHeight := vase.BottomPlaneHeight
	if part == STLExportVaseTrapezeBaseAndFirstRing || part == STLExportAll {
		bottomPlaneHeight = vase.BaseRingBottomPlaneHeight
	}
	p2H := zStart + bottomPlaneHeight*sideLength*scaleY
	projAngleRad := -vase.ProjectionAngle * math.Pi / 180.0

	nResampled := min(len(resampledBaseBottom), len(resampledBaseTop))
	resampledBotYs := make([]float64, nResampled)
	resampledTopYs := make([]float64, nResampled)
	for i := range nResampled {
		resampledBotYs[i] = resampledBaseBottom[i].Y
		resampledTopYs[i] = resampledBaseTop[i].Y
	}

	deltaYContact := ComputeVaseTrapezeContactStepDYForCurves(plant, hasTrapezeConstantThickness, resampledBotYs, resampledTopYs)
	sWall := VaseTrapezeWallSubdivisions(plant)
	isCurvedWall := IsVaseTrapezeCurvedWallActive(plant)
	lipHeight, lipWidth, _, hasLip := VaseTrapezeLipDimensionsForMode(plant, hasTrapezeConstantThickness)
	isSteppedLip := IsVaseTrapezeSteppedLipActive(plant)
	stepShelfH := VaseTrapezeSteppedLipShelfHeight(plant, hasTrapezeConstantThickness)

	projectCurve := func(srcCurve []vector3, planeHeight float64, dy float64) []vector3 {
		var projCurve []vector3
		for _, pt := range srcCurve {
			origTheta := math.Atan2(pt.Z, pt.X)
			r := math.Hypot(pt.X, pt.Z)
			deltaY := (planeHeight - dy) - pt.Y
			rProj := r + deltaY*math.Tan(projAngleRad)
			newPt := vector3{
				X: rProj * math.Cos(origTheta),
				Y: planeHeight,
				Z: rProj * math.Sin(origTheta),
			}
			if len(projCurve) > 0 {
				prev := projCurve[len(projCurve)-1]
				if math.Hypot(newPt.X-prev.X, newPt.Z-prev.Z) < 1e-3 {
					continue
				}
			}
			projCurve = append(projCurve, newPt)
		}
		if len(projCurve) > 2 {
			first := projCurve[0]
			last := projCurve[len(projCurve)-1]
			if math.Hypot(last.X-first.X, last.Z-first.Z) < 1e-3 {
				projCurve = projCurve[:len(projCurve)-1]
			}
		}
		return projCurve
	}

	cTopP1 := projectCurve(trapezeTopCurve, p1H, 0)
	cBottomP1 := projectCurve(trapezeBottomCurve, p1H, 0)
	cTopP2 := projectCurve(trapezeTopCurve, p2H, 0)
	cBottomP2 := projectCurve(trapezeBottomCurve, p2H, 0)

	M := min(len(cTopP1), len(cBottomP1), len(cTopP2), len(cBottomP2))
	if M < 3 {
		return
	}
	cTopP1 = cTopP1[:M]
	cBottomP1 = cBottomP1[:M]
	cTopP2 = cTopP2[:M]
	cBottomP2 = cBottomP2[:M]

	var sumRTop, sumRBottom float64
	for i := range M {
		sumRTop += math.Hypot(cTopP2[i].X, cTopP2[i].Z)
		sumRBottom += math.Hypot(cBottomP2[i].X, cBottomP2[i].Z)
	}
	bottomIsOuter := sumRBottom > sumRTop

	cOuterUncarvedP1 := cTopP1
	cInnerUncarvedP1 := cBottomP1
	cOuterStraightP2 := cTopP2
	cInnerStraightP2 := cBottomP2
	if bottomIsOuter {
		cOuterUncarvedP1 = cBottomP1
		cInnerUncarvedP1 = cTopP1
		cOuterStraightP2 = cBottomP2
		cInnerStraightP2 = cTopP2
	}

	carvedParam := vase.CarvedOutTopRingsParameter
	if carvedParam < 0 {
		carvedParam = 0
	}
	if carvedParam > 1 {
		carvedParam = 1
	}

	offsetCurveSTL := func(src []vector3, deltaRAtLocalY func(float64) float64) []vector3 {
		if !isCurvedWall || deltaRAtLocalY == nil {
			return src
		}
		out := make([]vector3, len(src))
		for i, pt := range src {
			nx, ny, nz := OffsetRadialPoint(pt.X, pt.Y, pt.Z, deltaRAtLocalY(pt.Y))
			out[i] = vector3{X: nx, Y: ny, Z: nz}
		}
		return out
	}

	computeCarvedOutCurve := func(cTop, cBottom []vector3, param float64, deltaRAtLocalY func(float64) float64) []vector3 {
		n := min(len(cTop), len(cBottom))
		if n == 0 {
			return nil
		}

		rMin := math.MaxFloat64
		rMax := -math.MaxFloat64
		for i := range n {
			pt := cTop[i]
			r := math.Hypot(pt.X, pt.Z)
			if r < rMin {
				rMin = r
			}
			if r > rMax {
				rMax = r
			}
		}

		rRange := rMax - rMin
		carvedCurve := make([]vector3, 0, n)
		for i := range n {
			ptTop := cTop[i]
			ptBottom := cBottom[i]
			r := math.Hypot(ptTop.X, ptTop.Z)

			coeff := 0.0
			if rRange > 1e-6 {
				coeff = param * (rMax - r) / rRange
			}

			sx := (1.0-coeff)*ptTop.X + coeff*ptBottom.X
			sy := (1.0-coeff)*ptTop.Y + coeff*ptBottom.Y
			sz := (1.0-coeff)*ptTop.Z + coeff*ptBottom.Z
			if isCurvedWall && deltaRAtLocalY != nil {
				sx, sy, sz = OffsetRadialPoint(sx, sy, sz, deltaRAtLocalY(sy))
			}

			carvedCurve = append(carvedCurve, vector3{
				X: sx,
				Y: sy,
				Z: sz,
			})
		}
		return carvedCurve
	}

	writeSubdividedWallSTL := func(
		cBotCurved, cTopCurved, cStraightP2, cStraightP1 []vector3,
		spanH, yBotRef float64,
		deltaRAtLocalY func(float64) float64,
		useContactSample bool,
		inward bool,
	) {
		if sWall <= 1 {
			if inward {
				emitQuadStripFacets(emit, cTopCurved, cBotCurved)
			} else {
				emitQuadStripFacets(emit, cBotCurved, cTopCurved)
			}
			return
		}
		yContact := p1H - deltaYContact
		rows := make([][]vector3, sWall+1)
		rows[0] = cBotCurved
		rows[sWall] = cTopCurved
		for s := 1; s < sWall; s++ {
			rows[s] = make([]vector3, M)
			for i := range M {
				yBot := cBotCurved[i].Y
				yTop := cTopCurved[i].Y
				var y float64
				if useContactSample {
					y = RingWallSampleY(s, sWall, yBot, yTop, yContact)
				} else {
					y = yBot + (float64(s)/float64(sWall))*(yTop-yBot)
				}
				u := 0.0
				if math.Abs(spanH) > 1e-9 {
					u = (y - yBotRef) / spanH
				}
				sx := (1.0-u)*cStraightP2[i].X + u*cStraightP1[i].X
				sz := (1.0-u)*cStraightP2[i].Z + u*cStraightP1[i].Z
				vx, vy, vz := OffsetRadialPoint(sx, y, sz, deltaRAtLocalY(y))
				rows[s][i] = vector3{X: vx, Y: vy, Z: vz}
			}
		}
		for s := range sWall {
			if inward {
				emitQuadStripFacets(emit, rows[s+1], rows[s])
			} else {
				emitQuadStripFacets(emit, rows[s], rows[s+1])
			}
		}
	}

	pBottomH := p2H
	floorY := 0.0

	includeBasePlate := (part == STLExportVaseTrapezeBaseAndFirstRing || part == STLExportAll) && pBottomH > floorY
	basePlateHeight := vase.BasePlateHeight * sideLength
	ringHeight := p1H - p2H
	hasRingBottom := !includeBasePlate && vase.HasRingBottom && basePlateHeight > 0 && ringHeight > 0
	hRingBottom := 0.0
	if hasRingBottom {
		hRingBottom = min(basePlateHeight, ringHeight)
	}

	interpolatePlancherCurve := func(cP2, cUncarvedP1 []vector3, u float64) []vector3 {
		n := min(len(cP2), len(cUncarvedP1))
		plancher := make([]vector3, 0, n)
		for i := range n {
			p2 := cP2[i]
			p1 := cUncarvedP1[i]
			plancher = append(plancher, vector3{
				X: (1.0-u)*p2.X + u*p1.X,
				Y: (1.0-u)*p2.Y + u*p1.Y,
				Z: (1.0-u)*p2.Z + u*p1.Z,
			})
		}
		return plancher
	}

	if !includeBasePlate {
		ringDeltaR := func(localY float64) float64 {
			return EvalVaseTrapezeRingWallDeltaR(plant, localY, p1H, p2HRegular, deltaYContact)
		}

		cOuterFloorStraight, cInnerFloorStraight := cOuterStraightP2, cInnerStraightP2
		var cInnerPlancher []vector3
		if hasRingBottom {
			u := hRingBottom / ringHeight
			cOuterFloorStraight = interpolatePlancherCurve(cOuterStraightP2, cOuterUncarvedP1, u)
			cInnerFloorStraight = interpolatePlancherCurve(cInnerStraightP2, cInnerUncarvedP1, u)
			cInnerPlancher = offsetCurveSTL(cInnerFloorStraight, ringDeltaR)
		}

		cOuterP1 := computeCarvedOutCurve(cOuterUncarvedP1, cOuterFloorStraight, carvedParam, ringDeltaR)
		cInnerP1 := computeCarvedOutCurve(cInnerUncarvedP1, cInnerFloorStraight, carvedParam, ringDeltaR)
		cOuterP2 := offsetCurveSTL(cOuterStraightP2, ringDeltaR)
		cInnerP2 := offsetCurveSTL(cInnerStraightP2, ringDeltaR)

		var apparatus ringBottomApparatusVec3
		cOuterWallBot := cOuterP2
		if hasRingBottom {
			apparatus = computeRingBottomApparatusVec3(
				plant, cOuterStraightP2, cOuterUncarvedP1, cInnerPlancher,
				p2H, ringHeight, hRingBottom, 0.0, isCurvedWall, ringDeltaR,
			)
			if apparatus.activeFootRim {
				cOuterWallBot = apparatus.cOuterWallBot
			}
		}

		cInnerBot := cInnerP2
		if hasRingBottom {
			cInnerBot = cInnerPlancher
		}

		var cInnerWallStepBot []vector3
		var innerCollarRows [][]vector3
		var innerStepOffs, topOffs []float64
		if hasLip && isSteppedLip {
			var cWallLipBot []vector3
			var collarRows [][]vector3
			cWallLipBot, collarRows, cInnerWallStepBot, innerCollarRows, innerStepOffs, topOffs = computeVaseTrapezeSteppedLipGridVec3(
				cOuterWallBot, cOuterP1, cOuterStraightP2, cOuterUncarvedP1,
				cInnerBot, cInnerP1, cInnerStraightP2, cInnerUncarvedP1,
				p2H, ringHeight, 0.0, lipHeight, lipWidth, stepShelfH, sWall, isCurvedWall, ringDeltaR, ringDeltaR,
			)
			cLipBot := collarRows[0]
			cLipTop := collarRows[len(collarRows)-1]
			cInnerLipTop := innerCollarRows[len(innerCollarRows)-1]
			// 1. Plane 1 annular face (top of constant-thickness stepped wall, normal +Y)
			emitQuadStripFacets(emit, cLipTop, cInnerLipTop)
			// 2a. Outer lip collar band (normal +r)
			for s := range len(collarRows) - 1 {
				emitQuadStripFacets(emit, collarRows[s], collarRows[s+1])
			}
			// 2b. Lip horizontal underside step (normal -Y)
			emitQuadStripFacets(emit, cWallLipBot, cLipBot)
			// 2c. Lower outer wall of ring (normal +r)
			writeSubdividedWallSTL(cOuterWallBot, cWallLipBot, cOuterStraightP2, cOuterUncarvedP1, ringHeight, p2H, ringDeltaR, true, false)
		} else if hasLip {
			cWallLipBot, collarRows := computeVaseTrapezeLipGridVec3(
				cOuterWallBot, cOuterP1, cOuterStraightP2, cOuterUncarvedP1,
				p2H, ringHeight, 0.0, lipHeight, lipWidth, sWall, isCurvedWall, ringDeltaR,
			)
			cLipBot := collarRows[0]
			cLipTop := collarRows[len(collarRows)-1]
			// 1. Plane 1 annular face (top of ring + lip, normal +Y)
			emitQuadStripFacets(emit, cLipTop, cInnerP1)
			// 2a. Outer lip collar band (normal +r)
			for s := range len(collarRows) - 1 {
				emitQuadStripFacets(emit, collarRows[s], collarRows[s+1])
			}
			// 2b. Lip horizontal underside step (normal -Y)
			emitQuadStripFacets(emit, cWallLipBot, cLipBot)
			// 2c. Lower outer wall of ring (normal +r)
			writeSubdividedWallSTL(cOuterWallBot, cWallLipBot, cOuterStraightP2, cOuterUncarvedP1, ringHeight, p2H, ringDeltaR, true, false)
		} else {
			// 1. Plane 1 annular face (top of ring, normal +Y)
			emitQuadStripFacets(emit, cOuterP1, cInnerP1)
			// 2. Outer wall of ring (normal +r)
			writeSubdividedWallSTL(cOuterWallBot, cOuterP1, cOuterStraightP2, cOuterUncarvedP1, ringHeight, p2H, ringDeltaR, true, false)
		}

		if hasRingBottom {
			// 3. Inner wall of ring down to plancher (normal -r), with optional stepped collar & recessed fill-level V-groove
			if hasLip && isSteppedLip && len(innerCollarRows) >= 2 {
				cInnerStepOut := innerCollarRows[0]
				cInnerLipTop := innerCollarRows[len(innerCollarRows)-1]
				yFillLocal, grooveDepth, grooveHalfH, hasFillLine := ComputeVaseTrapezeFillLevelLineParams(
					plant, p1H, p2H, hRingBottom, hasTrapezeConstantThickness,
				)
				grooveBand := 0
				if hasFillLine {
					_, ibY, _ := unpackVec3Coords(cInnerPlancher)
					_, iwsY, _ := unpackVec3Coords(cInnerWallStepBot)
					_, isoY, _ := unpackVec3Coords(cInnerStepOut)
					_, iltY, _ := unpackVec3Coords(cInnerLipTop)
					grooveBand = ClassifyVaseTrapezeSteppedInnerFillGrooveBand(ibY, iwsY, isoY, iltY, yFillLocal, grooveHalfH)
				}
				yContact := p1H - deltaYContact
				if grooveBand == 2 {
					lowerRows, grooveRows, upperRows, _ := computeInnerFillGrooveGridWithStepOffsetsVec3(
						plant,
						cInnerStepOut, cInnerLipTop, cInnerStraightP2, cInnerUncarvedP1, cOuterStraightP2, cOuterUncarvedP1,
						innerStepOffs, topOffs,
						p2H, ringHeight, 0.0, yContact, yFillLocal, grooveDepth, grooveHalfH, sWall, isCurvedWall, hasTrapezeConstantThickness, ringDeltaR,
					)
					for s := range len(lowerRows) - 1 {
						emitQuadStripFacets(emit, lowerRows[s+1], lowerRows[s])
					}
					emitQuadStripFacets(emit, grooveRows[1], grooveRows[0])
					emitQuadStripFacets(emit, grooveRows[2], grooveRows[1])
					for s := range len(upperRows) - 1 {
						emitQuadStripFacets(emit, upperRows[s+1], upperRows[s])
					}
				} else {
					for s := range len(innerCollarRows) - 1 {
						emitQuadStripFacets(emit, innerCollarRows[s+1], innerCollarRows[s])
					}
				}
				// Inner horizontal step shelf (normal +Y)
				emitQuadStripFacets(emit, cInnerStepOut, cInnerWallStepBot)
				if grooveBand == 1 {
					lowerRows, grooveRows, upperRows, _ := computeInnerFillGrooveGridVec3(
						plant,
						cInnerPlancher, cInnerWallStepBot, cInnerStraightP2, cInnerUncarvedP1, cOuterStraightP2, cOuterUncarvedP1,
						p2H, ringHeight, 0.0, yContact, yFillLocal, grooveDepth, grooveHalfH, sWall, isCurvedWall, hasTrapezeConstantThickness, ringDeltaR,
					)
					for s := range len(lowerRows) - 1 {
						emitQuadStripFacets(emit, lowerRows[s+1], lowerRows[s])
					}
					emitQuadStripFacets(emit, grooveRows[1], grooveRows[0])
					emitQuadStripFacets(emit, grooveRows[2], grooveRows[1])
					for s := range len(upperRows) - 1 {
						emitQuadStripFacets(emit, upperRows[s+1], upperRows[s])
					}
				} else {
					writeSubdividedWallSTL(cInnerPlancher, cInnerWallStepBot, cInnerStraightP2, cInnerUncarvedP1, ringHeight, p2H, ringDeltaR, true, true)
				}
			} else if yFillLocal, grooveDepth, grooveHalfH, hasFillLine := ComputeVaseTrapezeFillLevelLineParams(
				plant, p1H, p2H, hRingBottom, hasTrapezeConstantThickness,
			); hasFillLine {
				yContact := p1H - deltaYContact
				lowerRows, grooveRows, upperRows, _ := computeInnerFillGrooveGridVec3(
					plant,
					cInnerPlancher, cInnerP1, cInnerStraightP2, cInnerUncarvedP1, cOuterStraightP2, cOuterUncarvedP1,
					p2H, ringHeight, 0.0, yContact, yFillLocal, grooveDepth, grooveHalfH, sWall, isCurvedWall, hasTrapezeConstantThickness, ringDeltaR,
				)
				for s := range len(lowerRows) - 1 {
					emitQuadStripFacets(emit, lowerRows[s+1], lowerRows[s])
				}
				emitQuadStripFacets(emit, grooveRows[1], grooveRows[0])
				emitQuadStripFacets(emit, grooveRows[2], grooveRows[1])
				for s := range len(upperRows) - 1 {
					emitQuadStripFacets(emit, upperRows[s+1], upperRows[s])
				}
			} else {
				writeSubdividedWallSTL(cInnerPlancher, cInnerP1, cInnerStraightP2, cInnerUncarvedP1, ringHeight, p2H, ringDeltaR, true, true)
			}

			// 4. Foot rim bevels & notched standing band (if active)
			if apparatus.activeFootRim {
				emitQuadStripFacets(emit, apparatus.cFootOut, cOuterWallBot)
				emitQuadStripFacets(emit, apparatus.cFootIn, apparatus.cFootOut)
				emitQuadStripFacets(emit, apparatus.cRecessOut, apparatus.cFootIn)
			}

			undersideOuter := cOuterWallBot
			if apparatus.activeFootRim {
				undersideOuter = apparatus.cRecessOut
			}

			if apparatus.activeHole {
				// 5a. Gently sloped (2°) interior plancher annular face (normal +Y)
				emitQuadStripFacets(emit, cInnerPlancher, apparatus.cHoleChamfer)
				// 5b. 45° countersink chamfer at interior hole lip
				emitQuadStripFacets(emit, apparatus.cHoleChamfer, apparatus.cHoleTop)
				// 5c. Vertical cylindrical drainage bore wall
				emitQuadStripFacets(emit, apparatus.cHoleTop, apparatus.cHoleBot)
				// 5d. Exterior floor / recessed underside annular face (normal -Y)
				emitQuadStripFacets(emit, apparatus.cHoleBot, undersideOuter)
			} else {
				var sumOuterX, sumOuterY, sumOuterZ float64
				var sumInnerX, sumInnerY, sumInnerZ float64
				for i := range M {
					sumInnerX += cInnerPlancher[i].X
					sumInnerY += cInnerPlancher[i].Y
					sumInnerZ += cInnerPlancher[i].Z
					sumOuterX += undersideOuter[i].X
					sumOuterY += undersideOuter[i].Y
					sumOuterZ += undersideOuter[i].Z
				}
				plancherCenter := vector3{X: sumInnerX / float64(M), Y: sumInnerY / float64(M), Z: sumInnerZ / float64(M)}
				floorCenter := vector3{X: sumOuterX / float64(M), Y: sumOuterY / float64(M), Z: sumOuterZ / float64(M)}
				if apparatus.activeFootRim {
					plancherCenter = vector3{X: apparatus.centerX, Y: sumInnerY / float64(M), Z: apparatus.centerZ}
					floorCenter = vector3{X: apparatus.centerX, Y: apparatus.yRecess, Z: apparatus.centerZ}
				}
				for i := range M {
					nextI := (i + 1) % M
					// Interior plancher top disk (normal +Y)
					emit(plancherCenter, cInnerPlancher[nextI], cInnerPlancher[i])
					// Exterior bottom floor / recessed underside disk (normal -Y)
					emit(floorCenter, undersideOuter[i], undersideOuter[nextI])
				}
			}
		} else {
			// 3. Inner wall of ring (normal -r)
			if hasLip && isSteppedLip && len(innerCollarRows) >= 2 {
				for s := range len(innerCollarRows) - 1 {
					emitQuadStripFacets(emit, innerCollarRows[s+1], innerCollarRows[s])
				}
				emitQuadStripFacets(emit, innerCollarRows[0], cInnerWallStepBot)
				writeSubdividedWallSTL(cInnerP2, cInnerWallStepBot, cInnerStraightP2, cInnerUncarvedP1, ringHeight, p2H, ringDeltaR, true, true)
			} else {
				writeSubdividedWallSTL(cInnerP2, cInnerP1, cInnerStraightP2, cInnerUncarvedP1, ringHeight, p2H, ringDeltaR, true, true)
			}
			// 4. Close Plane 2 annular face (bottom of ring, normal -Y)
			emitQuadStripFacets(emit, cInnerP2, cOuterP2)
		}
		return
	}

	baseOuterDeltaR := func(localY float64) float64 {
		dr, _ := EvalVaseTrapezeBaseRingOuterDeltaRAndSlope(plant, localY, p1H, pBottomH, deltaYContact)
		return dr
	}
	baseInnerDeltaR := func(localY float64) float64 {
		return EvalVaseTrapezeBaseRingInnerDeltaR(plant, localY, p1H, pBottomH, p2HRegular, deltaYContact, bottomIsOuter)
	}

	cOuterP2 := cOuterStraightP2
	cInnerP2 := cInnerStraightP2
	cOuterP1 := computeCarvedOutCurve(cOuterUncarvedP1, cOuterStraightP2, carvedParam, baseOuterDeltaR)
	cInnerP1 := computeCarvedOutCurve(cInnerUncarvedP1, cInnerStraightP2, carvedParam, baseInnerDeltaR)

	if hasLip && isSteppedLip {
		cWallLipBot, collarRows, cInnerWallStepBot, innerCollarRows, _, _ := computeVaseTrapezeSteppedLipGridVec3(
			cOuterP2, cOuterP1, cOuterStraightP2, cOuterUncarvedP1,
			cInnerP2, cInnerP1, cInnerStraightP2, cInnerUncarvedP1,
			pBottomH, ringHeight, 0.0, lipHeight, lipWidth, stepShelfH, sWall, isCurvedWall, baseOuterDeltaR, baseInnerDeltaR,
		)
		cLipBot := collarRows[0]
		cLipTop := collarRows[len(collarRows)-1]
		cInnerStepOut := innerCollarRows[0]
		cInnerLipTop := innerCollarRows[len(innerCollarRows)-1]
		// 1. Plane 1 annular face (top of constant-thickness stepped wall, normal +Y)
		emitQuadStripFacets(emit, cLipTop, cInnerLipTop)
		// 2a. Outer lip collar band of Ring 0 (normal +r)
		for s := range len(collarRows) - 1 {
			emitQuadStripFacets(emit, collarRows[s], collarRows[s+1])
		}
		// 2b. Lip horizontal underside step of Ring 0 (normal -Y)
		emitQuadStripFacets(emit, cWallLipBot, cLipBot)
		// 2c. Lower outer wall of Ring 0 (normal +r)
		writeSubdividedWallSTL(cOuterP2, cWallLipBot, cOuterStraightP2, cOuterUncarvedP1, ringHeight, pBottomH, baseOuterDeltaR, false, false)
		// 3. Stepped inner wall of Ring 0 (normal -r and +Y on shelf)
		for s := range len(innerCollarRows) - 1 {
			emitQuadStripFacets(emit, innerCollarRows[s+1], innerCollarRows[s])
		}
		emitQuadStripFacets(emit, cInnerStepOut, cInnerWallStepBot)
		writeSubdividedWallSTL(cInnerP2, cInnerWallStepBot, cInnerStraightP2, cInnerUncarvedP1, ringHeight, pBottomH, baseInnerDeltaR, false, true)
	} else if hasLip {
		cWallLipBot, collarRows := computeVaseTrapezeLipGridVec3(
			cOuterP2, cOuterP1, cOuterStraightP2, cOuterUncarvedP1,
			pBottomH, ringHeight, 0.0, lipHeight, lipWidth, sWall, isCurvedWall, baseOuterDeltaR,
		)
		cLipBot := collarRows[0]
		cLipTop := collarRows[len(collarRows)-1]
		// 1. Plane 1 annular face (top of ring + lip, normal +Y)
		emitQuadStripFacets(emit, cLipTop, cInnerP1)
		// 2a. Outer lip collar band of Ring 0 (normal +r)
		for s := range len(collarRows) - 1 {
			emitQuadStripFacets(emit, collarRows[s], collarRows[s+1])
		}
		// 2b. Lip horizontal underside step of Ring 0 (normal -Y)
		emitQuadStripFacets(emit, cWallLipBot, cLipBot)
		// 2c. Lower outer wall of Ring 0 (normal +r)
		writeSubdividedWallSTL(cOuterP2, cWallLipBot, cOuterStraightP2, cOuterUncarvedP1, ringHeight, pBottomH, baseOuterDeltaR, false, false)
		// 3. Inner wall of Ring 0 (normal -r)
		writeSubdividedWallSTL(cInnerP2, cInnerP1, cInnerStraightP2, cInnerUncarvedP1, ringHeight, pBottomH, baseInnerDeltaR, false, true)
	} else {
		// 1. Plane 1 annular face (top of ring, normal +Y)
		emitQuadStripFacets(emit, cOuterP1, cInnerP1)
		// 2. Outer wall of Ring 0 (normal +r)
		writeSubdividedWallSTL(cOuterP2, cOuterP1, cOuterStraightP2, cOuterUncarvedP1, ringHeight, pBottomH, baseOuterDeltaR, false, false)
		// 3. Inner wall of Ring 0 (normal -r)
		writeSubdividedWallSTL(cInnerP2, cInnerP1, cInnerStraightP2, cInnerUncarvedP1, ringHeight, pBottomH, baseInnerDeltaR, false, true)
	}

	// Base plate connected seamlessly at Plane 2 (cOuterP2 and cInnerP2)
	hPlancher := basePlateHeight
	if hPlancher < 0 {
		hPlancher = 0
	}
	if hPlancher > (pBottomH - floorY) {
		hPlancher = pBottomH - floorY
	}

	startMag := vase.BulbousStartTangentMagnitude * sideLength
	endAngleDeg := 30.0
	if vase.BulbousEndAngle != 0.0 {
		endAngleDeg = vase.BulbousEndAngle
	}
	endMag := vase.BulbousEndTangentMagnitude * sideLength

	S := 24
	if startMag == 0 && endMag == 0 {
		S = 1
	}

	outerPts := make([][]vector3, S+1)
	innerPts := make([][]vector3, S+1)
	for s := range S + 1 {
		outerPts[s] = make([]vector3, M)
		innerPts[s] = make([]vector3, M)
	}

	var sumOuterX, sumOuterZ float64
	var sumInnerX, sumInnerZ float64

	plancherY := floorY + hPlancher
	verticalScale := 0.0
	if pBottomH > floorY {
		verticalScale = (pBottomH - plancherY) / (pBottomH - floorY)
	}

	beta := endAngleDeg * math.Pi / 180.0
	tEndR := -math.Sin(beta)
	tEndY := -math.Cos(beta)
	v1R := endMag * tEndR
	v1Y := endMag * tEndY

	_, dBaseOutDyAtBottom := EvalVaseTrapezeBaseRingOuterDeltaRAndSlope(plant, pBottomH, p1H, pBottomH, deltaYContact)

	for i := range M {
		ptOut := cOuterP2[i]
		ptOutP1 := cOuterUncarvedP1[i]
		ptIn := cInnerP2[i]

		sumOuterX += ptOut.X
		sumOuterZ += ptOut.Z
		sumInnerX += ptIn.X
		sumInnerZ += ptIn.Z

		r0 := math.Hypot(ptOut.X, ptOut.Z)
		rTop := math.Hypot(ptOutP1.X, ptOutP1.Z)
		theta := math.Atan2(ptOut.Z, ptOut.X)
		cosTheta := math.Cos(theta)
		sinTheta := math.Sin(theta)

		rIn0 := math.Hypot(ptIn.X, ptIn.Z)
		thetaIn := math.Atan2(ptIn.Z, ptIn.X)
		cosThetaIn := math.Cos(thetaIn)
		sinThetaIn := math.Sin(thetaIn)
		radialScale := 1.0
		if r0 > 1e-6 {
			radialScale = rIn0 / r0
		}

		// Downward tangent vector at pBottomH in (r, y), C1-continuous with Ring 0 outer wall
		deltaR := r0 - rTop
		deltaY := pBottomH - p1H
		if math.Abs(deltaY) > 1e-6 {
			deltaR += dBaseOutDyAtBottom * deltaY
		}
		lRing := math.Hypot(deltaR, deltaY)
		t0R := 0.0
		t0Y := -1.0
		if lRing > 1e-6 {
			t0R = deltaR / lRing
			t0Y = deltaY / lRing
		}

		v0R := startMag * t0R
		v0Y := startMag * t0Y

		// Cubic Bezier control points in (r, y)
		p0R, p0Y := r0, pBottomH
		p1R, p1Y := r0+v0R/3.0, pBottomH+v0Y/3.0
		p2R, p2Y := r0-v1R/3.0, floorY-v1Y/3.0
		p3R, p3Y := r0, floorY

		for s := 0; s <= S; s++ {
			t := float64(s) / float64(S)
			omt := 1.0 - t
			b0 := omt * omt * omt
			b1 := 3.0 * omt * omt * t
			b2 := 3.0 * omt * t * t
			b3 := t * t * t

			rs := b0*p0R + b1*p1R + b2*p2R + b3*p3R
			ys := b0*p0Y + b1*p1Y + b2*p2Y + b3*p3R*0 + b3*p3Y

			if s == 0 {
				rs = r0
				ys = pBottomH
				outerPts[s][i] = ptOut
			} else if s == S {
				rs = r0
				ys = floorY
				outerPts[s][i] = vector3{X: r0 * cosTheta, Y: floorY, Z: r0 * sinTheta}
			} else {
				outerPts[s][i] = vector3{X: rs * cosTheta, Y: ys, Z: rs * sinTheta}
			}

			rsIn := rs * radialScale
			ysIn := plancherY + (ys-floorY)*verticalScale

			if s == 0 {
				innerPts[s][i] = vector3{X: ptIn.X, Y: pBottomH, Z: ptIn.Z}
			} else if s == S {
				innerPts[s][i] = vector3{X: ptIn.X, Y: plancherY, Z: ptIn.Z}
			} else {
				innerPts[s][i] = vector3{X: rsIn * cosThetaIn, Y: ysIn, Z: rsIn * sinThetaIn}
			}
		}
	}

	plancherCenter := vector3{X: sumInnerX / float64(M), Y: plancherY, Z: sumInnerZ / float64(M)}
	floorCenter := vector3{X: sumOuterX / float64(M), Y: floorY, Z: sumOuterZ / float64(M)}

	for s := range S {
		for i := range M {
			nextI := (i + 1) % M
			// 1. Outer bulbous wall of base plate (normal +r)
			emit(outerPts[s][i], outerPts[s][nextI], outerPts[s+1][nextI])
			emit(outerPts[s][i], outerPts[s+1][nextI], outerPts[s+1][i])

			// 2. Inner curved wall of base plate (normal -r)
			emit(innerPts[s][i], innerPts[s+1][nextI], innerPts[s][nextI])
			emit(innerPts[s][i], innerPts[s+1][i], innerPts[s+1][nextI])
		}
	}

	for i := range M {
		nextI := (i + 1) % M

		// 3. Plancher top disk (normal +Y)
		emit(plancherCenter, innerPts[S][nextI], innerPts[S][i])

		// 4. Floor bottom disk (normal -Y)
		emit(floorCenter, outerPts[S][i], outerPts[S][nextI])
	}
}
