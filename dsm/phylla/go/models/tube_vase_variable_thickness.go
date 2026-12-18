package models

import (
	"math"
)

const (
	MinTubeVaseThicknessFactor     = 0.15
	MinTubeVaseVerticalThicknessMM = 0.25
)

// TubeVaseArc2D describes one 2D circular arc segment (StartHalfway, EndHalfway,
// TopStartHalfway, or TopEndHalfway) of a ring ribbon in 2D unrolled coordinates.
type TubeVaseArc2D struct {
	StartX, StartY   float64
	EndX, EndY       float64
	RadiusX, RadiusY float64
	XAxisRotation    float64
	LargeArcFlag     bool
	SweepFlag        bool
}

type preparedHalfwayArc struct {
	startX, startY float64
	endX, endY     float64
	cx, cy, r      float64
	minX, maxX     float64
}

// IsTubeVaseVariableVerticalThicknessActive reports whether per-ring random vertical
// thickness variation is enabled and active on the given plant (Suspension only).
func IsTubeVaseVariableVerticalThicknessActive(plant *PlantAbstract) bool {
	return plant != nil &&
		plant.PlantType == Suspension &&
		plant.TubeVaseAbstract != nil &&
		plant.TubeVaseAbstract.HasVariableVerticalThickness &&
		plant.TubeVaseAbstract.VerticalThicknessVariation > 0
}

// splitMix64UnitSigned returns a deterministic, platform-independent uniform float64
// in [-1.0, 1.0) for a given 1-based seed and 0-based ringIndex.
func splitMix64UnitSigned(seed int, ringIndex int) float64 {
	z := uint64(max(seed, 1))*0x9e3779b97f4a7c15 + uint64(max(ringIndex, 0)+1)*0xbf58476d1ce4e5b9
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	z = z ^ (z >> 31)
	u01 := float64(z>>11) / float64(uint64(1)<<53)
	return 2.0*u01 - 1.0
}

// TubeVaseRingRelativeVerticalThickness returns the effective RelativeVerticalThickness
// for ring ringIndex (0-based). When variable vertical thickness is inactive, it returns
// plant.TubeVaseAbstract.RelativeVerticalThickness for every ring.
func TubeVaseRingRelativeVerticalThickness(plant *PlantAbstract, ringIndex int) float64 {
	if plant == nil || plant.TubeVaseAbstract == nil {
		return 0.0
	}
	baseRel := plant.TubeVaseAbstract.RelativeVerticalThickness
	if baseRel <= 0 {
		return 0.0
	}
	if !IsTubeVaseVariableVerticalThicknessActive(plant) {
		return baseRel
	}
	variation := math.Max(0.0, math.Min(1.0, plant.TubeVaseAbstract.VerticalThicknessVariation))
	u := splitMix64UnitSigned(plant.TubeVaseAbstract.VerticalThicknessRandomSeed, ringIndex)
	factor := math.Max(MinTubeVaseThicknessFactor, 1.0+variation*u)
	return baseRel * factor
}

// TubeVaseRingVerticalThickness returns the effective vertical thickness in mm
// (RelativeVerticalThickness_h * RhombusSideLength) for ring ringIndex (0-based).
func TubeVaseRingVerticalThickness(plant *PlantAbstract, ringIndex int) float64 {
	if plant == nil || plant.TubeVaseAbstract == nil {
		return 0.0
	}
	sideLen := plant.RhombusSideLength
	if sideLen <= 0 {
		sideLen = 100.0
	}
	rel := TubeVaseRingRelativeVerticalThickness(plant, ringIndex)
	if rel <= 0 {
		return 0.0
	}
	t := rel * sideLen
	if IsTubeVaseVariableVerticalThicknessActive(plant) && t < MinTubeVaseVerticalThicknessMM {
		t = MinTubeVaseVerticalThicknessMM
	}
	return t
}

// ComputeTubeVaseRingVerticalThicknesses returns the per-ring vertical thicknesses (in mm)
// for rings h = 0 .. max(plant.StackHeight, 1)-1.
func ComputeTubeVaseRingVerticalThicknesses(plant *PlantAbstract) []float64 {
	if plant == nil {
		return nil
	}
	n := max(plant.StackHeight, 1)
	out := make([]float64, n)
	for h := range n {
		out[h] = TubeVaseRingVerticalThickness(plant, h)
	}
	return out
}

// ComputeTubeVaseHalfwayArcsForThickness computes the exact 2D bottom halfway arcs
// (botStart, botEnd) and top halfway arcs (topStart, topEnd) for a ring of vertical
// thickness `thickness` on `pGrid`, matching stager_enforce_arc_grid.go.
func ComputeTubeVaseHalfwayArcsForThickness(
	pGrid *PerpendicularVectorGrid,
	thickness float64,
) (botStart, botEnd, topStart, topEnd []TubeVaseArc2D) {
	if pGrid == nil || len(pGrid.PerpendicularVectors) < 2 {
		return nil, nil, nil, nil
	}

	expectedLen := len(pGrid.PerpendicularVectors) - 1
	botStart = make([]TubeVaseArc2D, expectedLen)
	botEnd = make([]TubeVaseArc2D, expectedLen)
	topStart = make([]TubeVaseArc2D, expectedLen)
	topEnd = make([]TubeVaseArc2D, expectedLen)

	vFirst := pGrid.PerpendicularVectors[0]
	vx := vFirst.EndX - vFirst.StartX
	vy := vFirst.EndY - vFirst.StartY
	vLen := math.Hypot(vx, vy)
	if vLen == 0 {
		vLen = 1
	}
	vx, vy = vx/vLen, vy/vLen

	dx := -thickness * vx
	dy := -thickness * vy

	for i := range expectedLen {
		v1 := pGrid.PerpendicularVectors[i]
		v2 := pGrid.PerpendicularVectors[i+1]

		v1DX := v1.EndX - v1.StartX
		v1DY := v1.EndY - v1.StartY
		length := math.Hypot(v1DX, v1DY)
		if length == 0 {
			length = 1
		}
		ux, uy := v1DX/length, v1DY/length

		midX := (v1.StartX + v2.StartX) / 2.0
		midY := (v1.StartY + v2.StartY) / 2.0

		Vx := v1.StartX - midX
		Vy := v1.StartY - midY
		vSq := Vx*Vx + Vy*Vy
		vDotU := Vx*ux + Vy*uy
		if math.Abs(vDotU) < 1e-6 {
			if vDotU >= 0 {
				vDotU = 1e-6
			} else {
				vDotU = -1e-6
			}
		}
		rVal := -vSq / (2.0 * vDotU)
		cx := v1.StartX + rVal*ux
		cy := v1.StartY + rVal*uy

		cxEndArc := 2*midX - cx
		cyEndArc := 2*midY - cy

		_, _, mX, mY, _, _, xAxisRot0, _, _ := computeArcV2Geometry(v1, v2, thickness, false)
		mX += dx
		mY += dy
		_, _, mX2, mY2, _, _, _, _, _ := computeArcV2Geometry(v1, v2, 0.0, true)

		// 1. Bottom StartHalfwayArc
		{
			sX, sY, _, _, _, _, _, _, _ := computeArcV2Geometry(v1, v2, 0.0, false)
			endX := (mX + mX2) / 2.0
			endY := (mY + mY2) / 2.0

			nx, ny := cx-sX, cy-sY
			nLen := math.Hypot(nx, ny)
			if nLen == 0 {
				nLen = 1
			}
			nx, ny = nx/nLen, ny/nLen

			vecX, vecY := sX-endX, sY-endY
			distSq := vecX*vecX + vecY*vecY
			dot := vecX*nx + vecY*ny
			t := 0.0
			if dot != 0 {
				t = -distSq / (2.0 * dot)
			}
			rNew := math.Abs(t)
			cxNew, cyNew := sX+t*nx, sY+t*ny
			cross := (endX-sX)*(cyNew-sY) - (endY-sY)*(cxNew-sX)

			botStart[i] = TubeVaseArc2D{
				StartX: sX, StartY: sY,
				EndX: endX, EndY: endY,
				RadiusX: rNew, RadiusY: rNew,
				XAxisRotation: xAxisRot0,
				LargeArcFlag:  false,
				SweepFlag:     cross < 0,
			}
		}

		// 2. Bottom EndHalfwayArc
		{
			sX := (mX + mX2) / 2.0
			sY := (mY + mY2) / 2.0
			endX := 2*midX - v1.StartX
			endY := 2*midY - v1.StartY

			nx, ny := cxEndArc-endX, cyEndArc-endY
			nLen := math.Hypot(nx, ny)
			if nLen == 0 {
				nLen = 1
			}
			nx, ny = nx/nLen, ny/nLen

			vecX, vecY := endX-sX, endY-sY
			distSq := vecX*vecX + vecY*vecY
			dot := vecX*nx + vecY*ny
			t := 0.0
			if dot != 0 {
				t = -distSq / (2.0 * dot)
			}
			rNew := math.Abs(t)
			cxNew, cyNew := endX+t*nx, endY+t*ny
			cross := (endX-sX)*(cyNew-sY) - (endY-sY)*(cxNew-sX)

			botEnd[i] = TubeVaseArc2D{
				StartX: sX, StartY: sY,
				EndX: endX, EndY: endY,
				RadiusX: rNew, RadiusY: rNew,
				XAxisRotation: xAxisRot0,
				LargeArcFlag:  false,
				SweepFlag:     cross < 0,
			}
		}

		vx2 := v2.EndX - v2.StartX
		vy2 := v2.EndY - v2.StartY
		v2Len := math.Hypot(vx2, vy2)
		if v2Len == 0 {
			v2Len = 1
		}
		vx2, vy2 = vx2/v2Len, vy2/v2Len

		eX := mX + thickness*vx2
		eY := mY + thickness*vy2
		eX2 := mX2 + thickness*vx2
		eY2 := mY2 + thickness*vy2

		// 3. Top TopStartHalfwayArc
		{
			sX, sY, _, _, _, _, xAxisRotTop, _, _ := computeArcV2Geometry(v1, v2, thickness, false)
			endX := (eX + eX2) / 2.0
			endY := (eY + eY2) / 2.0

			nx, ny := cx-sX, cy-sY
			nLen := math.Hypot(nx, ny)
			if nLen == 0 {
				nLen = 1
			}
			nx, ny = nx/nLen, ny/nLen

			vecX, vecY := sX-endX, sY-endY
			distSq := vecX*vecX + vecY*vecY
			dot := vecX*nx + vecY*ny
			t := 0.0
			if dot != 0 {
				t = -distSq / (2.0 * dot)
			}
			rNew := math.Abs(t)
			cxNew, cyNew := sX+t*nx, sY+t*ny
			cross := (endX-sX)*(cyNew-sY) - (endY-sY)*(cxNew-sX)

			topStart[i] = TubeVaseArc2D{
				StartX: sX, StartY: sY,
				EndX: endX, EndY: endY,
				RadiusX: rNew, RadiusY: rNew,
				XAxisRotation: xAxisRotTop,
				LargeArcFlag:  false,
				SweepFlag:     cross < 0,
			}
		}

		// 4. Top TopEndHalfwayArc
		{
			sX := (eX + eX2) / 2.0
			sY := (eY + eY2) / 2.0
			endX, endY, _, _, _, _, _, _, _ := computeArcV2Geometry(v1, v2, thickness, true)

			nx, ny := cxEndArc-endX, cyEndArc-endY
			nLen := math.Hypot(nx, ny)
			if nLen == 0 {
				nLen = 1
			}
			nx, ny = nx/nLen, ny/nLen

			vecX, vecY := endX-sX, endY-sY
			distSq := vecX*vecX + vecY*vecY
			dot := vecX*nx + vecY*ny
			t := 0.0
			if dot != 0 {
				t = -distSq / (2.0 * dot)
			}
			rNew := math.Abs(t)
			cxNew, cyNew := endX+t*nx, endY+t*ny
			cross := (endX-sX)*(cyNew-sY) - (endY-sY)*(cxNew-sX)

			topEnd[i] = TubeVaseArc2D{
				StartX: sX, StartY: sY,
				EndX: endX, EndY: endY,
				RadiusX: rNew, RadiusY: rNew,
				XAxisRotation: xAxisRot0,
				LargeArcFlag:  false,
				SweepFlag:     cross < 0,
			}
		}
	}

	return botStart, botEnd, topStart, topEnd
}

func prepareHalfwayArcs(startArcs, endArcs []TubeVaseArc2D) []preparedHalfwayArc {
	out := make([]preparedHalfwayArc, 0, len(startArcs)+len(endArcs))
	for _, a := range startArcs {
		cx, cy, r := computeArcCenterFromEndpoints(a.StartX, a.StartY, a.EndX, a.EndY, a.RadiusX, !a.SweepFlag, a.LargeArcFlag)
		out = append(out, preparedHalfwayArc{
			startX: a.StartX, startY: a.StartY,
			endX: a.EndX, endY: a.EndY,
			cx: cx, cy: cy, r: r,
			minX: math.Min(a.StartX, a.EndX),
			maxX: math.Max(a.StartX, a.EndX),
		})
	}
	for _, a := range endArcs {
		cx, cy, r := computeArcCenterFromEndpoints(a.StartX, a.StartY, a.EndX, a.EndY, a.RadiusX, !a.SweepFlag, a.LargeArcFlag)
		out = append(out, preparedHalfwayArc{
			startX: a.StartX, startY: a.StartY,
			endX: a.EndX, endY: a.EndY,
			cx: cx, cy: cy, r: r,
			minX: math.Min(a.StartX, a.EndX),
			maxX: math.Max(a.StartX, a.EndX),
		})
	}
	return out
}

func evalPreparedHalfwayArcsY(arcs []preparedHalfwayArc, x float64) float64 {
	bestY := -1e9
	for i := range arcs {
		a := &arcs[i]
		if x >= a.minX && x <= a.maxX {
			y := evalArcY(a.startX, a.startY, a.endX, a.endY, a.cx, a.cy, a.r, x)
			if y > bestY {
				bestY = y
			}
		}
	}
	return bestY
}

// ComputeContactGrowthCurveDYBetweenThicknesses computes the exact horizontal shift dx,
// tangential contact vertical shift dy (optionally including RelativeRotatedTorusSeparation),
// and modulo-wrapped currentDX when an upper ring of vertical thickness `upperThickness`
// rests on a lower ring of vertical thickness `lowerThickness` at `rotationRatio` in [0, 1].
func ComputeContactGrowthCurveDYBetweenThicknesses(
	plant *PlantAbstract,
	lowerThickness float64,
	upperThickness float64,
	rotationRatio float64,
	includeSeparation bool,
) (dx float64, dy float64, currentDX float64) {
	if plant == nil || plant.RhombusStuff == nil || plant.RhombusStuff.PlantCircumferenceShape == nil ||
		plant.GrowthVectorShape == nil || plant.PerpendicularVectorGrid == nil ||
		len(plant.PerpendicularVectorGrid.PerpendicularVectors) == 0 {
		return 0, 0, 0
	}

	circLen := plant.RhombusStuff.PlantCircumferenceShape.Length
	if circLen <= 0 {
		return 0, 0, 0
	}

	rotatedSeparation := 0.0
	if includeSeparation && plant.PlantType.UsesTubeVaseAbstract() && plant.TubeVaseAbstract != nil {
		rotatedSeparation = plant.TubeVaseAbstract.RelativeRotatedTorusSeparation * plant.RhombusSideLength
	}

	var vx float64
	pGrid := plant.PerpendicularVectorGrid
	vFirst := pGrid.PerpendicularVectors[0]
	vx = vFirst.EndX - vFirst.StartX
	vy := vFirst.EndY - vFirst.StartY
	if vLen := math.Hypot(vx, vy); vLen > 0 {
		vx /= vLen
	} else {
		vx = 0
	}

	perpDX := lowerThickness * vx
	dx = rotationRatio*plant.GrowthVectorShape.X + perpDX

	currentDX = math.Mod(dx, circLen)
	if currentDX < 0 {
		currentDX += circLen
	}

	_, _, topStartLower, topEndLower := ComputeTubeVaseHalfwayArcsForThickness(pGrid, lowerThickness)
	botStartUpper, botEndUpper, _, _ := ComputeTubeVaseHalfwayArcsForThickness(pGrid, upperThickness)
	if len(topStartLower) == 0 || len(botStartUpper) == 0 {
		dy = lowerThickness + rotatedSeparation
		return dx, dy, currentDX
	}

	topLowerPrepared := prepareHalfwayArcs(topStartLower, topEndLower)
	botUpperPrepared := prepareHalfwayArcs(botStartUpper, botEndUpper)

	minX := pGrid.PerpendicularVectors[0].StartX
	n := len(pGrid.PerpendicularVectors)
	maxX := pGrid.PerpendicularVectors[n-1].StartX

	dy = -1e9
	const steps = 3600
	for step := 0; step <= steps; step++ {
		x := minX + (float64(step)/float64(steps))*(maxX-minX)
		yTop := evalPreparedHalfwayArcsY(topLowerPrepared, x)

		xBot := x - currentDX
		for xBot < minX {
			xBot += circLen
		}
		for xBot > maxX {
			xBot -= circLen
		}
		yBot := evalPreparedHalfwayArcsY(botUpperPrepared, xBot)

		if yTop != -1e9 && yBot != -1e9 {
			if yTop-yBot > dy {
				dy = yTop - yBot
			}
		}
	}

	if dy == -1e9 {
		dy = lowerThickness
	}
	dy += rotatedSeparation

	return dx, dy, currentDX
}

// ComputePartiallyGrowthCurveDYForStep computes the horizontal shift dx, vertical shift dy,
// and modulo-wrapped currentDX between consecutive rings `lowerRingIndex` and `upperRingIndex`
// at `rotationRatio` in [0, 1].
func ComputePartiallyGrowthCurveDYForStep(
	plant *PlantAbstract,
	lowerRingIndex int,
	upperRingIndex int,
	rotationRatio float64,
) (dx float64, dy float64, currentDX float64) {
	if !IsTubeVaseVariableVerticalThicknessActive(plant) {
		return ComputePartiallyGrowthCurveDYForRatio(plant, rotationRatio)
	}
	lowerT := TubeVaseRingVerticalThickness(plant, lowerRingIndex)
	upperT := TubeVaseRingVerticalThickness(plant, upperRingIndex)
	return ComputeContactGrowthCurveDYBetweenThicknesses(plant, lowerT, upperT, rotationRatio, true)
}

