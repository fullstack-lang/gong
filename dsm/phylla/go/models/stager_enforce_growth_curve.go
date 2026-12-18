package models

import (
	"fmt"
	"math"
)

func enforceStackOfGrowthCurveV2HasShapes(stage *Stage, stack *StackOfRotatedGrowthCurve2D, startGrid *StartHalfwayArcShapeGrid, endGrid *EndHalfwayArcShapeGrid, pGrid *PerpendicularVectorGrid, vector *GrowthVectorShape, stackHeight int, circLen float64, thickness float64) (needCommit bool) {
	if stack == nil || startGrid == nil || endGrid == nil || pGrid == nil || vector == nil || stackHeight < 1 || circLen <= 0 || len(pGrid.PerpendicularVectors) < 2 {
		if len(stack.StackRotatedGrowthCurve2DStartArcShapes) > 0 || len(stack.StackRotatedGrowthCurve2DEndArcShapes) > 0 {
			stack.StackRotatedGrowthCurve2DStartArcShapes = nil
			stack.StackRotatedGrowthCurve2DEndArcShapes = nil
			return true
		}
		return false
	}

	expectedLen := len(pGrid.PerpendicularVectors) - 1
	if len(startGrid.StartHalfwayArcShapes) != expectedLen || len(endGrid.EndHalfwayArcShapes) != expectedLen {
		return false
	}

	type expectedStartShape struct {
		name                       string
		startX, startY, endX, endY float64
		radiusX, radiusY           float64
		xAxisRotation              float64
		largeArcFlag, sweepFlag    bool
	}
	var expectedStart []expectedStartShape
	var expectedEnd []expectedStartShape

	vFirst := pGrid.PerpendicularVectors[0]
	vx := vFirst.EndX - vFirst.StartX
	vy := vFirst.EndY - vFirst.StartY
	vLen := math.Hypot(vx, vy)
	if vLen == 0 {
		vLen = 1
	}
	vx, vy = vx/vLen, vy/vLen

	for h := range stackHeight {
		dx := float64(h)*vector.X + float64(h)*thickness*vx
		dy := float64(h)*vector.Y + float64(h)*thickness*vy

		for i := range expectedLen {
			currentDX := math.Mod(dx, circLen)
			if currentDX < 0 {
				currentDX += circLen
			}

			sStart := startGrid.StartHalfwayArcShapes[i]
			expectedStart = append(expectedStart, expectedStartShape{
				name:   fmt.Sprintf("%s-layer-start-%d-%d", stack.Name, h, i),
				startX: sStart.StartX + currentDX, startY: sStart.StartY + dy,
				endX: sStart.EndX + currentDX, endY: sStart.EndY + dy,
				radiusX: sStart.RadiusX, radiusY: sStart.RadiusY,
				xAxisRotation: sStart.XAxisRotation, largeArcFlag: sStart.LargeArcFlag, sweepFlag: sStart.SweepFlag,
			})

			sEnd := endGrid.EndHalfwayArcShapes[i]
			expectedEnd = append(expectedEnd, expectedStartShape{
				name:   fmt.Sprintf("%s-layer-end-%d-%d", stack.Name, h, i),
				startX: sEnd.StartX + currentDX, startY: sEnd.StartY + dy,
				endX: sEnd.EndX + currentDX, endY: sEnd.EndY + dy,
				radiusX: sEnd.RadiusX, radiusY: sEnd.RadiusY,
				xAxisRotation: sEnd.XAxisRotation, largeArcFlag: sEnd.LargeArcFlag, sweepFlag: sEnd.SweepFlag,
			})
		}
	}

	valid := true
	if len(stack.StackRotatedGrowthCurve2DStartArcShapes) != len(expectedStart) || len(stack.StackRotatedGrowthCurve2DEndArcShapes) != len(expectedEnd) {
		valid = false
	} else {
		for i, exp := range expectedStart {
			b := stack.StackRotatedGrowthCurve2DStartArcShapes[i]
			if b == nil || b.Name != exp.name {
				valid = false
				break
			}
			if math.Abs(b.StartX-exp.startX) > 1e-4 || math.Abs(b.StartY-exp.startY) > 1e-4 ||
				math.Abs(b.EndX-exp.endX) > 1e-4 || math.Abs(b.EndY-exp.endY) > 1e-4 ||
				math.Abs(b.RadiusX-exp.radiusX) > 1e-4 || b.SweepFlag != exp.sweepFlag {
				valid = false
				break
			}
		}
		for i, exp := range expectedEnd {
			b := stack.StackRotatedGrowthCurve2DEndArcShapes[i]
			if b == nil || b.Name != exp.name {
				valid = false
				break
			}
			if math.Abs(b.StartX-exp.startX) > 1e-4 || math.Abs(b.StartY-exp.startY) > 1e-4 ||
				math.Abs(b.EndX-exp.endX) > 1e-4 || math.Abs(b.EndY-exp.endY) > 1e-4 ||
				math.Abs(b.RadiusX-exp.radiusX) > 1e-4 || b.SweepFlag != exp.sweepFlag {
				valid = false
				break
			}
		}
	}

	if !valid {
		stack.StackRotatedGrowthCurve2DStartArcShapes = make([]*StackRotatedGrowthCurve2DStartArcShape, len(expectedStart))
		for i, exp := range expectedStart {
			b := new(StackRotatedGrowthCurve2DStartArcShape).Stage(stage)
			b.Name = exp.name
			b.StartX = exp.startX
			b.StartY = exp.startY
			b.EndX = exp.endX
			b.EndY = exp.endY
			b.RadiusX = exp.radiusX
			b.RadiusY = exp.radiusY
			b.XAxisRotation = exp.xAxisRotation
			b.LargeArcFlag = exp.largeArcFlag
			b.SweepFlag = exp.sweepFlag
			stack.StackRotatedGrowthCurve2DStartArcShapes[i] = b
		}
		stack.StackRotatedGrowthCurve2DEndArcShapes = make([]*StackRotatedGrowthCurve2DEndArcShape, len(expectedEnd))
		for i, exp := range expectedEnd {
			b := new(StackRotatedGrowthCurve2DEndArcShape).Stage(stage)
			b.Name = exp.name
			b.StartX = exp.startX
			b.StartY = exp.startY
			b.EndX = exp.endX
			b.EndY = exp.endY
			b.RadiusX = exp.radiusX
			b.RadiusY = exp.radiusY
			b.XAxisRotation = exp.xAxisRotation
			b.LargeArcFlag = exp.largeArcFlag
			b.SweepFlag = exp.sweepFlag
			stack.StackRotatedGrowthCurve2DEndArcShapes[i] = b
		}
		needCommit = true
	}

	return needCommit
}

func enforceTopStackOfGrowthCurveV2HasShapes(stage *Stage, stack *TopStackOfRotatedGrowthCurve2D, startGrid *TopStartHalfwayArcShapeGrid, endGrid *TopEndHalfwayArcShapeGrid, pGrid *PerpendicularVectorGrid, vector *GrowthVectorShape, stackHeight int, circLen float64, thickness float64) (needCommit bool) {
	if stack == nil || startGrid == nil || endGrid == nil || pGrid == nil || vector == nil || stackHeight < 1 || circLen <= 0 || len(pGrid.PerpendicularVectors) < 2 {
		if len(stack.TopStackOfRotatedGrowthCurve2DStartArcShapes) > 0 || len(stack.TopStackOfRotatedGrowthCurve2DEndArcShapes) > 0 {
			stack.TopStackOfRotatedGrowthCurve2DStartArcShapes = nil
			stack.TopStackOfRotatedGrowthCurve2DEndArcShapes = nil
			return true
		}
		return false
	}

	expectedLen := len(pGrid.PerpendicularVectors) - 1
	if len(startGrid.TopStartHalfwayArcShapes) != expectedLen || len(endGrid.TopEndHalfwayArcShapes) != expectedLen {
		return false
	}

	type expectedStartShape struct {
		name                       string
		startX, startY, endX, endY float64
		radiusX, radiusY           float64
		xAxisRotation              float64
		largeArcFlag, sweepFlag    bool
	}
	var expectedStart []expectedStartShape
	var expectedEnd []expectedStartShape

	vFirst := pGrid.PerpendicularVectors[0]
	vx := vFirst.EndX - vFirst.StartX
	vy := vFirst.EndY - vFirst.StartY
	vLen := math.Hypot(vx, vy)
	if vLen == 0 {
		vLen = 1
	}
	vx, vy = vx/vLen, vy/vLen

	for h := range stackHeight {
		dx := float64(h)*vector.X + float64(h)*thickness*vx
		dy := float64(h)*vector.Y + float64(h)*thickness*vy

		for i := range expectedLen {
			currentDX := math.Mod(dx, circLen)
			if currentDX < 0 {
				currentDX += circLen
			}

			sStart := startGrid.TopStartHalfwayArcShapes[i]
			expectedStart = append(expectedStart, expectedStartShape{
				name:   fmt.Sprintf("%s-layer-start-%d-%d", stack.Name, h, i),
				startX: sStart.StartX + currentDX, startY: sStart.StartY + dy,
				endX: sStart.EndX + currentDX, endY: sStart.EndY + dy,
				radiusX: sStart.RadiusX, radiusY: sStart.RadiusY,
				xAxisRotation: sStart.XAxisRotation, largeArcFlag: sStart.LargeArcFlag, sweepFlag: sStart.SweepFlag,
			})

			sEnd := endGrid.TopEndHalfwayArcShapes[i]
			expectedEnd = append(expectedEnd, expectedStartShape{
				name:   fmt.Sprintf("%s-layer-end-%d-%d", stack.Name, h, i),
				startX: sEnd.StartX + currentDX, startY: sEnd.StartY + dy,
				endX: sEnd.EndX + currentDX, endY: sEnd.EndY + dy,
				radiusX: sEnd.RadiusX, radiusY: sEnd.RadiusY,
				xAxisRotation: sEnd.XAxisRotation, largeArcFlag: sEnd.LargeArcFlag, sweepFlag: sEnd.SweepFlag,
			})
		}
	}

	valid := true
	if len(stack.TopStackOfRotatedGrowthCurve2DStartArcShapes) != len(expectedStart) || len(stack.TopStackOfRotatedGrowthCurve2DEndArcShapes) != len(expectedEnd) {
		valid = false
	} else {
		for i, exp := range expectedStart {
			b := stack.TopStackOfRotatedGrowthCurve2DStartArcShapes[i]
			if b == nil || b.Name != exp.name {
				valid = false
				break
			}
			if math.Abs(b.StartX-exp.startX) > 1e-4 || math.Abs(b.StartY-exp.startY) > 1e-4 ||
				math.Abs(b.EndX-exp.endX) > 1e-4 || math.Abs(b.EndY-exp.endY) > 1e-4 ||
				math.Abs(b.RadiusX-exp.radiusX) > 1e-4 || b.SweepFlag != exp.sweepFlag {
				valid = false
				break
			}
		}
		for i, exp := range expectedEnd {
			b := stack.TopStackOfRotatedGrowthCurve2DEndArcShapes[i]
			if b == nil || b.Name != exp.name {
				valid = false
				break
			}
			if math.Abs(b.StartX-exp.startX) > 1e-4 || math.Abs(b.StartY-exp.startY) > 1e-4 ||
				math.Abs(b.EndX-exp.endX) > 1e-4 || math.Abs(b.EndY-exp.endY) > 1e-4 ||
				math.Abs(b.RadiusX-exp.radiusX) > 1e-4 || b.SweepFlag != exp.sweepFlag {
				valid = false
				break
			}
		}
	}

	if !valid {
		stack.TopStackOfRotatedGrowthCurve2DStartArcShapes = make([]*TopStackOfRotatedGrowthCurve2DStartArcShape, len(expectedStart))
		for i, exp := range expectedStart {
			b := new(TopStackOfRotatedGrowthCurve2DStartArcShape).Stage(stage)
			b.Name = exp.name
			b.StartX = exp.startX
			b.StartY = exp.startY
			b.EndX = exp.endX
			b.EndY = exp.endY
			b.RadiusX = exp.radiusX
			b.RadiusY = exp.radiusY
			b.XAxisRotation = exp.xAxisRotation
			b.LargeArcFlag = exp.largeArcFlag
			b.SweepFlag = exp.sweepFlag
			stack.TopStackOfRotatedGrowthCurve2DStartArcShapes[i] = b
		}
		stack.TopStackOfRotatedGrowthCurve2DEndArcShapes = make([]*TopStackOfRotatedGrowthCurve2DEndArcShape, len(expectedEnd))
		for i, exp := range expectedEnd {
			b := new(TopStackOfRotatedGrowthCurve2DEndArcShape).Stage(stage)
			b.Name = exp.name
			b.StartX = exp.startX
			b.StartY = exp.startY
			b.EndX = exp.endX
			b.EndY = exp.endY
			b.RadiusX = exp.radiusX
			b.RadiusY = exp.radiusY
			b.XAxisRotation = exp.xAxisRotation
			b.LargeArcFlag = exp.largeArcFlag
			b.SweepFlag = exp.sweepFlag
			stack.TopStackOfRotatedGrowthCurve2DEndArcShapes[i] = b
		}
		needCommit = true
	}

	return needCommit
}

func enforceShiftedLeftStackOfGrowthCurveV2HasShapes(stage *Stage, stack *ShiftedLeftStackOfGrowthCurve, startGrid *StartHalfwayArcShapeGrid, endGrid *EndHalfwayArcShapeGrid, pGrid *PerpendicularVectorGrid, vector *GrowthVectorShape, stackHeight int, circLen float64, thickness float64) (needCommit bool) {
	if stack == nil || startGrid == nil || endGrid == nil || pGrid == nil || vector == nil || stackHeight < 1 || circLen <= 0 || len(pGrid.PerpendicularVectors) < 2 {
		if len(stack.ShiftedLeftStackGrowthCurveStartArcShapes) > 0 || len(stack.ShiftedLeftStackGrowthCurveEndArcShapes) > 0 {
			stack.ShiftedLeftStackGrowthCurveStartArcShapes = nil
			stack.ShiftedLeftStackGrowthCurveEndArcShapes = nil
			return true
		}
		return false
	}

	expectedLen := len(pGrid.PerpendicularVectors) - 1
	if len(startGrid.StartHalfwayArcShapes) != expectedLen || len(endGrid.EndHalfwayArcShapes) != expectedLen {
		return false
	}

	type expectedStartShape struct {
		name                       string
		startX, startY, endX, endY float64
		radiusX, radiusY           float64
		xAxisRotation              float64
		largeArcFlag, sweepFlag    bool
	}
	var expectedStart []expectedStartShape
	var expectedEnd []expectedStartShape

	vFirst := pGrid.PerpendicularVectors[0]
	vx := vFirst.EndX - vFirst.StartX
	vy := vFirst.EndY - vFirst.StartY
	vLen := math.Hypot(vx, vy)
	if vLen == 0 {
		vLen = 1
	}
	vx, vy = vx/vLen, vy/vLen

	for h := range stackHeight {
		dx := float64(h)*vector.X + float64(h)*thickness*vx
		dy := float64(h)*vector.Y + float64(h)*thickness*vy

		for i := range expectedLen {
			currentDX := math.Mod(dx, circLen)
			if currentDX < 0 {
				currentDX += circLen
			}

			sStart := startGrid.StartHalfwayArcShapes[i]
			expectedStart = append(expectedStart, expectedStartShape{
				name:   fmt.Sprintf("%s-layer-start-%d-%d", stack.Name, h, i),
				startX: sStart.StartX + currentDX - circLen, startY: sStart.StartY + dy,
				endX: sStart.EndX + currentDX - circLen, endY: sStart.EndY + dy,
				radiusX: sStart.RadiusX, radiusY: sStart.RadiusY,
				xAxisRotation: sStart.XAxisRotation, largeArcFlag: sStart.LargeArcFlag, sweepFlag: sStart.SweepFlag,
			})

			sEnd := endGrid.EndHalfwayArcShapes[i]
			expectedEnd = append(expectedEnd, expectedStartShape{
				name:   fmt.Sprintf("%s-layer-end-%d-%d", stack.Name, h, i),
				startX: sEnd.StartX + currentDX - circLen, startY: sEnd.StartY + dy,
				endX: sEnd.EndX + currentDX - circLen, endY: sEnd.EndY + dy,
				radiusX: sEnd.RadiusX, radiusY: sEnd.RadiusY,
				xAxisRotation: sEnd.XAxisRotation, largeArcFlag: sEnd.LargeArcFlag, sweepFlag: sEnd.SweepFlag,
			})
		}
	}

	valid := true
	if len(stack.ShiftedLeftStackGrowthCurveStartArcShapes) != len(expectedStart) || len(stack.ShiftedLeftStackGrowthCurveEndArcShapes) != len(expectedEnd) {
		valid = false
	} else {
		for i, exp := range expectedStart {
			b := stack.ShiftedLeftStackGrowthCurveStartArcShapes[i]
			if b == nil || b.Name != exp.name {
				valid = false
				break
			}
			if math.Abs(b.StartX-exp.startX) > 1e-4 || math.Abs(b.StartY-exp.startY) > 1e-4 ||
				math.Abs(b.EndX-exp.endX) > 1e-4 || math.Abs(b.EndY-exp.endY) > 1e-4 {
				valid = false
				break
			}
		}
		for i, exp := range expectedEnd {
			b := stack.ShiftedLeftStackGrowthCurveEndArcShapes[i]
			if b == nil || b.Name != exp.name {
				valid = false
				break
			}
			if math.Abs(b.StartX-exp.startX) > 1e-4 || math.Abs(b.StartY-exp.startY) > 1e-4 ||
				math.Abs(b.EndX-exp.endX) > 1e-4 || math.Abs(b.EndY-exp.endY) > 1e-4 {
				valid = false
				break
			}
		}
	}

	if !valid {
		stack.ShiftedLeftStackGrowthCurveStartArcShapes = make([]*ShiftedLeftStackGrowthCurveStartArcShape, len(expectedStart))
		for i, exp := range expectedStart {
			b := new(ShiftedLeftStackGrowthCurveStartArcShape).Stage(stage)
			b.Name = exp.name
			b.StartX = exp.startX
			b.StartY = exp.startY
			b.EndX = exp.endX
			b.EndY = exp.endY
			b.RadiusX = exp.radiusX
			b.RadiusY = exp.radiusY
			b.XAxisRotation = exp.xAxisRotation
			b.LargeArcFlag = exp.largeArcFlag
			b.SweepFlag = exp.sweepFlag
			stack.ShiftedLeftStackGrowthCurveStartArcShapes[i] = b
		}
		stack.ShiftedLeftStackGrowthCurveEndArcShapes = make([]*ShiftedLeftStackGrowthCurveEndArcShape, len(expectedEnd))
		for i, exp := range expectedEnd {
			b := new(ShiftedLeftStackGrowthCurveEndArcShape).Stage(stage)
			b.Name = exp.name
			b.StartX = exp.startX
			b.StartY = exp.startY
			b.EndX = exp.endX
			b.EndY = exp.endY
			b.RadiusX = exp.radiusX
			b.RadiusY = exp.radiusY
			b.XAxisRotation = exp.xAxisRotation
			b.LargeArcFlag = exp.largeArcFlag
			b.SweepFlag = exp.sweepFlag
			stack.ShiftedLeftStackGrowthCurveEndArcShapes[i] = b
		}
		needCommit = true
	}

	return needCommit
}

func enforceStackOfGrowthCurve2DHasShapes(stage *Stage, stack *StackOfGrowthCurve2D, startGrid *StartHalfwayArcShapeGrid, endGrid *EndHalfwayArcShapeGrid, pGrid *PerpendicularVectorGrid, stackHeight int, circLen float64, verticalThickness float64) (needCommit bool) {
	if stack == nil || startGrid == nil || endGrid == nil || pGrid == nil || stackHeight < 1 || circLen <= 0 || len(pGrid.PerpendicularVectors) < 2 {
		if len(stack.StackGrowthCurve2DStartHalfwayArcShapes) > 0 || len(stack.StackGrowthCurve2DEndHalfwayArcShapes) > 0 {
			stack.StackGrowthCurve2DStartHalfwayArcShapes = nil
			stack.StackGrowthCurve2DEndHalfwayArcShapes = nil
			return true
		}
		return false
	}

	expectedLen := len(pGrid.PerpendicularVectors) - 1
	if len(startGrid.StartHalfwayArcShapes) != expectedLen || len(endGrid.EndHalfwayArcShapes) != expectedLen {
		return false
	}

	type expectedStartShape struct {
		name                       string
		startX, startY, endX, endY float64
		radiusX, radiusY           float64
		xAxisRotation              float64
		largeArcFlag, sweepFlag    bool
	}
	var expectedStart []expectedStartShape
	var expectedEnd []expectedStartShape

	for h := range stackHeight {
		dy := float64(h) * verticalThickness

		for i := range expectedLen {
			sStart := startGrid.StartHalfwayArcShapes[i]
			expectedStart = append(expectedStart, expectedStartShape{
				name:   fmt.Sprintf("%s-layer-start-%d-%d", stack.Name, h, i),
				startX: sStart.StartX, startY: sStart.StartY + dy,
				endX: sStart.EndX, endY: sStart.EndY + dy,
				radiusX: sStart.RadiusX, radiusY: sStart.RadiusY,
				xAxisRotation: sStart.XAxisRotation, largeArcFlag: sStart.LargeArcFlag, sweepFlag: sStart.SweepFlag,
			})

			sEnd := endGrid.EndHalfwayArcShapes[i]
			expectedEnd = append(expectedEnd, expectedStartShape{
				name:   fmt.Sprintf("%s-layer-end-%d-%d", stack.Name, h, i),
				startX: sEnd.StartX, startY: sEnd.StartY + dy,
				endX: sEnd.EndX, endY: sEnd.EndY + dy,
				radiusX: sEnd.RadiusX, radiusY: sEnd.RadiusY,
				xAxisRotation: sEnd.XAxisRotation, largeArcFlag: sEnd.LargeArcFlag, sweepFlag: sEnd.SweepFlag,
			})
		}
	}

	valid := true
	if len(stack.StackGrowthCurve2DStartHalfwayArcShapes) != len(expectedStart) || len(stack.StackGrowthCurve2DEndHalfwayArcShapes) != len(expectedEnd) {
		valid = false
	} else {
		for i, exp := range expectedStart {
			b := stack.StackGrowthCurve2DStartHalfwayArcShapes[i]
			if b == nil || b.Name != exp.name {
				valid = false
				break
			}
			if math.Abs(b.StartX-exp.startX) > 1e-4 || math.Abs(b.StartY-exp.startY) > 1e-4 ||
				math.Abs(b.EndX-exp.endX) > 1e-4 || math.Abs(b.EndY-exp.endY) > 1e-4 {
				valid = false
				break
			}
		}
		for i, exp := range expectedEnd {
			b := stack.StackGrowthCurve2DEndHalfwayArcShapes[i]
			if b == nil || b.Name != exp.name {
				valid = false
				break
			}
			if math.Abs(b.StartX-exp.startX) > 1e-4 || math.Abs(b.StartY-exp.startY) > 1e-4 ||
				math.Abs(b.EndX-exp.endX) > 1e-4 || math.Abs(b.EndY-exp.endY) > 1e-4 {
				valid = false
				break
			}
		}
	}

	if !valid {
		stack.StackGrowthCurve2DStartHalfwayArcShapes = make([]*StackGrowthCurve2DStartHalfwayArcShape, len(expectedStart))
		for i, exp := range expectedStart {
			b := new(StackGrowthCurve2DStartHalfwayArcShape).Stage(stage)
			b.Name = exp.name
			b.StartX = exp.startX
			b.StartY = exp.startY
			b.EndX = exp.endX
			b.EndY = exp.endY
			b.RadiusX = exp.radiusX
			b.RadiusY = exp.radiusY
			b.XAxisRotation = exp.xAxisRotation
			b.LargeArcFlag = exp.largeArcFlag
			b.SweepFlag = exp.sweepFlag
			stack.StackGrowthCurve2DStartHalfwayArcShapes[i] = b
		}
		stack.StackGrowthCurve2DEndHalfwayArcShapes = make([]*StackGrowthCurve2DEndHalfwayArcShape, len(expectedEnd))
		for i, exp := range expectedEnd {
			b := new(StackGrowthCurve2DEndHalfwayArcShape).Stage(stage)
			b.Name = exp.name
			b.StartX = exp.startX
			b.StartY = exp.startY
			b.EndX = exp.endX
			b.EndY = exp.endY
			b.RadiusX = exp.radiusX
			b.RadiusY = exp.radiusY
			b.XAxisRotation = exp.xAxisRotation
			b.LargeArcFlag = exp.largeArcFlag
			b.SweepFlag = exp.sweepFlag
			stack.StackGrowthCurve2DEndHalfwayArcShapes[i] = b
		}
		needCommit = true
	}

	return needCommit
}

func enforceTopStackOfGrowthCurve2DHasShapes(stage *Stage, stack *TopStackOfGrowthCurve2D, startGrid *TopStartHalfwayArcShapeGrid, endGrid *TopEndHalfwayArcShapeGrid, pGrid *PerpendicularVectorGrid, stackHeight int, circLen float64, verticalThickness float64) (needCommit bool) {
	if stack == nil || startGrid == nil || endGrid == nil || pGrid == nil || stackHeight < 1 || circLen <= 0 || len(pGrid.PerpendicularVectors) < 2 {
		if len(stack.TopStackGrowthCurve2DStartHalfwayArcShapes) > 0 || len(stack.TopStackGrowthCurve2DEndHalfwayArcShapes) > 0 {
			stack.TopStackGrowthCurve2DStartHalfwayArcShapes = nil
			stack.TopStackGrowthCurve2DEndHalfwayArcShapes = nil
			return true
		}
		return false
	}

	expectedLen := len(pGrid.PerpendicularVectors) - 1
	if len(startGrid.TopStartHalfwayArcShapes) != expectedLen || len(endGrid.TopEndHalfwayArcShapes) != expectedLen {
		return false
	}

	type expectedStartShape struct {
		name                       string
		startX, startY, endX, endY float64
		radiusX, radiusY           float64
		xAxisRotation              float64
		largeArcFlag, sweepFlag    bool
	}
	var expectedStart []expectedStartShape
	var expectedEnd []expectedStartShape

	for h := range stackHeight {
		dy := float64(h) * verticalThickness

		for i := range expectedLen {
			sStart := startGrid.TopStartHalfwayArcShapes[i]
			expectedStart = append(expectedStart, expectedStartShape{
				name:   fmt.Sprintf("%s-layer-start-%d-%d", stack.Name, h, i),
				startX: sStart.StartX, startY: sStart.StartY + dy,
				endX: sStart.EndX, endY: sStart.EndY + dy,
				radiusX: sStart.RadiusX, radiusY: sStart.RadiusY,
				xAxisRotation: sStart.XAxisRotation, largeArcFlag: sStart.LargeArcFlag, sweepFlag: sStart.SweepFlag,
			})

			sEnd := endGrid.TopEndHalfwayArcShapes[i]
			expectedEnd = append(expectedEnd, expectedStartShape{
				name:   fmt.Sprintf("%s-layer-end-%d-%d", stack.Name, h, i),
				startX: sEnd.StartX, startY: sEnd.StartY + dy,
				endX: sEnd.EndX, endY: sEnd.EndY + dy,
				radiusX: sEnd.RadiusX, radiusY: sEnd.RadiusY,
				xAxisRotation: sEnd.XAxisRotation, largeArcFlag: sEnd.LargeArcFlag, sweepFlag: sEnd.SweepFlag,
			})
		}
	}

	valid := true
	if len(stack.TopStackGrowthCurve2DStartHalfwayArcShapes) != len(expectedStart) || len(stack.TopStackGrowthCurve2DEndHalfwayArcShapes) != len(expectedEnd) {
		valid = false
	} else {
		for i, exp := range expectedStart {
			b := stack.TopStackGrowthCurve2DStartHalfwayArcShapes[i]
			if b == nil || b.Name != exp.name {
				valid = false
				break
			}
			if math.Abs(b.StartX-exp.startX) > 1e-4 || math.Abs(b.StartY-exp.startY) > 1e-4 ||
				math.Abs(b.EndX-exp.endX) > 1e-4 || math.Abs(b.EndY-exp.endY) > 1e-4 {
				valid = false
				break
			}
		}
		for i, exp := range expectedEnd {
			b := stack.TopStackGrowthCurve2DEndHalfwayArcShapes[i]
			if b == nil || b.Name != exp.name {
				valid = false
				break
			}
			if math.Abs(b.StartX-exp.startX) > 1e-4 || math.Abs(b.StartY-exp.startY) > 1e-4 ||
				math.Abs(b.EndX-exp.endX) > 1e-4 || math.Abs(b.EndY-exp.endY) > 1e-4 {
				valid = false
				break
			}
		}
	}

	if !valid {
		stack.TopStackGrowthCurve2DStartHalfwayArcShapes = make([]*TopStackGrowthCurve2DStartHalfwayArcShape, len(expectedStart))
		for i, exp := range expectedStart {
			b := new(TopStackGrowthCurve2DStartHalfwayArcShape).Stage(stage)
			b.Name = exp.name
			b.StartX = exp.startX
			b.StartY = exp.startY
			b.EndX = exp.endX
			b.EndY = exp.endY
			b.RadiusX = exp.radiusX
			b.RadiusY = exp.radiusY
			b.XAxisRotation = exp.xAxisRotation
			b.LargeArcFlag = exp.largeArcFlag
			b.SweepFlag = exp.sweepFlag
			stack.TopStackGrowthCurve2DStartHalfwayArcShapes[i] = b
		}
		stack.TopStackGrowthCurve2DEndHalfwayArcShapes = make([]*TopStackGrowthCurve2DEndHalfwayArcShape, len(expectedEnd))
		for i, exp := range expectedEnd {
			b := new(TopStackGrowthCurve2DEndHalfwayArcShape).Stage(stage)
			b.Name = exp.name
			b.StartX = exp.startX
			b.StartY = exp.startY
			b.EndX = exp.endX
			b.EndY = exp.endY
			b.RadiusX = exp.radiusX
			b.RadiusY = exp.radiusY
			b.XAxisRotation = exp.xAxisRotation
			b.LargeArcFlag = exp.largeArcFlag
			b.SweepFlag = exp.sweepFlag
			stack.TopStackGrowthCurve2DEndHalfwayArcShapes[i] = b
		}
		needCommit = true
	}

	return needCommit
}

func enforceStackOfGrowthCurve2DRibbonHasShapes(
	stage *Stage,
	ribbonStack *StackOfGrowthCurve2DRibbon,
	bottomStack *StackOfGrowthCurve2D,
	topStack *TopStackOfGrowthCurve2D,
) (needCommit bool) {
	if bottomStack == nil || topStack == nil {
		return false
	}

	type expectedStartShape struct {
		name                         string
		bottomStartX, bottomStartY   float64
		bottomEndX, bottomEndY       float64
		bottomRadiusX, bottomRadiusY float64
		bottomXAxisRotation          float64
		bottomLargeArcFlag           bool
		bottomSweepFlag              bool

		topStartX, topStartY   float64
		topEndX, topEndY       float64
		topRadiusX, topRadiusY float64
		topXAxisRotation       float64
		topLargeArcFlag        bool
		topSweepFlag           bool
	}

	var expectedStart []expectedStartShape
	var expectedEnd []expectedStartShape

	if len(bottomStack.StackGrowthCurve2DStartHalfwayArcShapes) == len(topStack.TopStackGrowthCurve2DStartHalfwayArcShapes) &&
		len(bottomStack.StackGrowthCurve2DEndHalfwayArcShapes) == len(topStack.TopStackGrowthCurve2DEndHalfwayArcShapes) {

		for i := range bottomStack.StackGrowthCurve2DStartHalfwayArcShapes {
			b := bottomStack.StackGrowthCurve2DStartHalfwayArcShapes[i]
			t := topStack.TopStackGrowthCurve2DStartHalfwayArcShapes[i]
			expectedStart = append(expectedStart, expectedStartShape{
				name:         fmt.Sprintf("%s-layer-start-%d", ribbonStack.Name, i),
				bottomStartX: b.StartX, bottomStartY: b.StartY,
				bottomEndX: b.EndX, bottomEndY: b.EndY,
				bottomRadiusX: b.RadiusX, bottomRadiusY: b.RadiusY,
				bottomXAxisRotation: b.XAxisRotation, bottomLargeArcFlag: b.LargeArcFlag, bottomSweepFlag: b.SweepFlag,

				topStartX: t.StartX, topStartY: t.StartY,
				topEndX: t.EndX, topEndY: t.EndY,
				topRadiusX: t.RadiusX, topRadiusY: t.RadiusY,
				topXAxisRotation: t.XAxisRotation, topLargeArcFlag: t.LargeArcFlag, topSweepFlag: t.SweepFlag,
			})
		}

		for i := range bottomStack.StackGrowthCurve2DEndHalfwayArcShapes {
			b := bottomStack.StackGrowthCurve2DEndHalfwayArcShapes[i]
			t := topStack.TopStackGrowthCurve2DEndHalfwayArcShapes[i]
			expectedEnd = append(expectedEnd, expectedStartShape{
				name:         fmt.Sprintf("%s-layer-end-%d", ribbonStack.Name, i),
				bottomStartX: b.StartX, bottomStartY: b.StartY,
				bottomEndX: b.EndX, bottomEndY: b.EndY,
				bottomRadiusX: b.RadiusX, bottomRadiusY: b.RadiusY,
				bottomXAxisRotation: b.XAxisRotation, bottomLargeArcFlag: b.LargeArcFlag, bottomSweepFlag: b.SweepFlag,

				topStartX: t.StartX, topStartY: t.StartY,
				topEndX: t.EndX, topEndY: t.EndY,
				topRadiusX: t.RadiusX, topRadiusY: t.RadiusY,
				topXAxisRotation: t.XAxisRotation, topLargeArcFlag: t.LargeArcFlag, topSweepFlag: t.SweepFlag,
			})
		}
	}

	if len(ribbonStack.StackGrowthCurve2DRibbonStartShapes) != len(expectedStart) {
		for _, b := range ribbonStack.StackGrowthCurve2DRibbonStartShapes {
			b.Unstage(stage)
		}
		ribbonStack.StackGrowthCurve2DRibbonStartShapes = make([]*StackGrowthCurve2DRibbonStartShape, len(expectedStart))
		for i, exp := range expectedStart {
			b := new(StackGrowthCurve2DRibbonStartShape).Stage(stage)
			b.Name = exp.name
			b.BottomStartX = exp.bottomStartX
			b.BottomStartY = exp.bottomStartY
			b.BottomEndX = exp.bottomEndX
			b.BottomEndY = exp.bottomEndY
			b.BottomRadiusX = exp.bottomRadiusX
			b.BottomRadiusY = exp.bottomRadiusY
			b.BottomXAxisRotation = exp.bottomXAxisRotation
			b.BottomLargeArcFlag = exp.bottomLargeArcFlag
			b.BottomSweepFlag = exp.bottomSweepFlag

			b.TopStartX = exp.topStartX
			b.TopStartY = exp.topStartY
			b.TopEndX = exp.topEndX
			b.TopEndY = exp.topEndY
			b.TopRadiusX = exp.topRadiusX
			b.TopRadiusY = exp.topRadiusY
			b.TopXAxisRotation = exp.topXAxisRotation
			b.TopLargeArcFlag = exp.topLargeArcFlag
			b.TopSweepFlag = exp.topSweepFlag

			ribbonStack.StackGrowthCurve2DRibbonStartShapes[i] = b
		}
		needCommit = true
	} else {
		for i, exp := range expectedStart {
			b := ribbonStack.StackGrowthCurve2DRibbonStartShapes[i]
			if b.Name != exp.name ||
				b.BottomStartX != exp.bottomStartX ||
				b.BottomStartY != exp.bottomStartY ||
				b.BottomEndX != exp.bottomEndX ||
				b.BottomEndY != exp.bottomEndY ||
				b.BottomRadiusX != exp.bottomRadiusX ||
				b.BottomRadiusY != exp.bottomRadiusY ||
				b.BottomXAxisRotation != exp.bottomXAxisRotation ||
				b.BottomLargeArcFlag != exp.bottomLargeArcFlag ||
				b.BottomSweepFlag != exp.bottomSweepFlag ||
				b.TopStartX != exp.topStartX ||
				b.TopStartY != exp.topStartY ||
				b.TopEndX != exp.topEndX ||
				b.TopEndY != exp.topEndY ||
				b.TopRadiusX != exp.topRadiusX ||
				b.TopRadiusY != exp.topRadiusY ||
				b.TopXAxisRotation != exp.topXAxisRotation ||
				b.TopLargeArcFlag != exp.topLargeArcFlag ||
				b.TopSweepFlag != exp.topSweepFlag {

				b.Name = exp.name
				b.BottomStartX = exp.bottomStartX
				b.BottomStartY = exp.bottomStartY
				b.BottomEndX = exp.bottomEndX
				b.BottomEndY = exp.bottomEndY
				b.BottomRadiusX = exp.bottomRadiusX
				b.BottomRadiusY = exp.bottomRadiusY
				b.BottomXAxisRotation = exp.bottomXAxisRotation
				b.BottomLargeArcFlag = exp.bottomLargeArcFlag
				b.BottomSweepFlag = exp.bottomSweepFlag

				b.TopStartX = exp.topStartX
				b.TopStartY = exp.topStartY
				b.TopEndX = exp.topEndX
				b.TopEndY = exp.topEndY
				b.TopRadiusX = exp.topRadiusX
				b.TopRadiusY = exp.topRadiusY
				b.TopXAxisRotation = exp.topXAxisRotation
				b.TopLargeArcFlag = exp.topLargeArcFlag
				b.TopSweepFlag = exp.topSweepFlag
				needCommit = true
			}
		}
	}

	if len(ribbonStack.StackGrowthCurve2DRibbonEndShapes) != len(expectedEnd) {
		for _, b := range ribbonStack.StackGrowthCurve2DRibbonEndShapes {
			b.Unstage(stage)
		}
		ribbonStack.StackGrowthCurve2DRibbonEndShapes = make([]*StackGrowthCurve2DRibbonEndShape, len(expectedEnd))
		for i, exp := range expectedEnd {
			b := new(StackGrowthCurve2DRibbonEndShape).Stage(stage)
			b.Name = exp.name
			b.BottomStartX = exp.bottomStartX
			b.BottomStartY = exp.bottomStartY
			b.BottomEndX = exp.bottomEndX
			b.BottomEndY = exp.bottomEndY
			b.BottomRadiusX = exp.bottomRadiusX
			b.BottomRadiusY = exp.bottomRadiusY
			b.BottomXAxisRotation = exp.bottomXAxisRotation
			b.BottomLargeArcFlag = exp.bottomLargeArcFlag
			b.BottomSweepFlag = exp.bottomSweepFlag

			b.TopStartX = exp.topStartX
			b.TopStartY = exp.topStartY
			b.TopEndX = exp.topEndX
			b.TopEndY = exp.topEndY
			b.TopRadiusX = exp.topRadiusX
			b.TopRadiusY = exp.topRadiusY
			b.TopXAxisRotation = exp.topXAxisRotation
			b.TopLargeArcFlag = exp.topLargeArcFlag
			b.TopSweepFlag = exp.topSweepFlag

			ribbonStack.StackGrowthCurve2DRibbonEndShapes[i] = b
		}
		needCommit = true
	} else {
		for i, exp := range expectedEnd {
			b := ribbonStack.StackGrowthCurve2DRibbonEndShapes[i]
			if b.Name != exp.name ||
				b.BottomStartX != exp.bottomStartX ||
				b.BottomStartY != exp.bottomStartY ||
				b.BottomEndX != exp.bottomEndX ||
				b.BottomEndY != exp.bottomEndY ||
				b.BottomRadiusX != exp.bottomRadiusX ||
				b.BottomRadiusY != exp.bottomRadiusY ||
				b.BottomXAxisRotation != exp.bottomXAxisRotation ||
				b.BottomLargeArcFlag != exp.bottomLargeArcFlag ||
				b.BottomSweepFlag != exp.bottomSweepFlag ||
				b.TopStartX != exp.topStartX ||
				b.TopStartY != exp.topStartY ||
				b.TopEndX != exp.topEndX ||
				b.TopEndY != exp.topEndY ||
				b.TopRadiusX != exp.topRadiusX ||
				b.TopRadiusY != exp.topRadiusY ||
				b.TopXAxisRotation != exp.topXAxisRotation ||
				b.TopLargeArcFlag != exp.topLargeArcFlag ||
				b.TopSweepFlag != exp.topSweepFlag {

				b.Name = exp.name
				b.BottomStartX = exp.bottomStartX
				b.BottomStartY = exp.bottomStartY
				b.BottomEndX = exp.bottomEndX
				b.BottomEndY = exp.bottomEndY
				b.BottomRadiusX = exp.bottomRadiusX
				b.BottomRadiusY = exp.bottomRadiusY
				b.BottomXAxisRotation = exp.bottomXAxisRotation
				b.BottomLargeArcFlag = exp.bottomLargeArcFlag
				b.BottomSweepFlag = exp.bottomSweepFlag

				b.TopStartX = exp.topStartX
				b.TopStartY = exp.topStartY
				b.TopEndX = exp.topEndX
				b.TopEndY = exp.topEndY
				b.TopRadiusX = exp.topRadiusX
				b.TopRadiusY = exp.topRadiusY
				b.TopXAxisRotation = exp.topXAxisRotation
				b.TopLargeArcFlag = exp.topLargeArcFlag
				b.TopSweepFlag = exp.topSweepFlag
				needCommit = true
			}
		}
	}

	return needCommit
}

func enforceStackOfRotatedGrowthCurve2DRibbonHasShapes(
	stage *Stage,
	ribbonStack *StackOfRotatedGrowthCurve2DRibbon,
	bottomStack *StackOfRotatedGrowthCurve2D,
	topStack *TopStackOfRotatedGrowthCurve2D,
) (needCommit bool) {
	if bottomStack == nil || topStack == nil {
		return false
	}

	type expectedStartShape struct {
		name                         string
		bottomStartX, bottomStartY   float64
		bottomEndX, bottomEndY       float64
		bottomRadiusX, bottomRadiusY float64
		bottomXAxisRotation          float64
		bottomLargeArcFlag           bool
		bottomSweepFlag              bool

		topStartX, topStartY   float64
		topEndX, topEndY       float64
		topRadiusX, topRadiusY float64
		topXAxisRotation       float64
		topLargeArcFlag        bool
		topSweepFlag           bool
	}

	var expectedStart []expectedStartShape
	var expectedEnd []expectedStartShape

	if len(bottomStack.StackRotatedGrowthCurve2DStartArcShapes) == len(topStack.TopStackOfRotatedGrowthCurve2DStartArcShapes) &&
		len(bottomStack.StackRotatedGrowthCurve2DEndArcShapes) == len(topStack.TopStackOfRotatedGrowthCurve2DEndArcShapes) {

		for i := range bottomStack.StackRotatedGrowthCurve2DStartArcShapes {
			b := bottomStack.StackRotatedGrowthCurve2DStartArcShapes[i]
			t := topStack.TopStackOfRotatedGrowthCurve2DStartArcShapes[i]
			expectedStart = append(expectedStart, expectedStartShape{
				name:         fmt.Sprintf("%s-layer-start-%d", ribbonStack.Name, i),
				bottomStartX: b.StartX, bottomStartY: b.StartY,
				bottomEndX: b.EndX, bottomEndY: b.EndY,
				bottomRadiusX: b.RadiusX, bottomRadiusY: b.RadiusY,
				bottomXAxisRotation: b.XAxisRotation, bottomLargeArcFlag: b.LargeArcFlag, bottomSweepFlag: b.SweepFlag,

				topStartX: t.StartX, topStartY: t.StartY,
				topEndX: t.EndX, topEndY: t.EndY,
				topRadiusX: t.RadiusX, topRadiusY: t.RadiusY,
				topXAxisRotation: t.XAxisRotation, topLargeArcFlag: t.LargeArcFlag, topSweepFlag: t.SweepFlag,
			})
		}

		for i := range bottomStack.StackRotatedGrowthCurve2DEndArcShapes {
			b := bottomStack.StackRotatedGrowthCurve2DEndArcShapes[i]
			t := topStack.TopStackOfRotatedGrowthCurve2DEndArcShapes[i]
			expectedEnd = append(expectedEnd, expectedStartShape{
				name:         fmt.Sprintf("%s-layer-end-%d", ribbonStack.Name, i),
				bottomStartX: b.StartX, bottomStartY: b.StartY,
				bottomEndX: b.EndX, bottomEndY: b.EndY,
				bottomRadiusX: b.RadiusX, bottomRadiusY: b.RadiusY,
				bottomXAxisRotation: b.XAxisRotation, bottomLargeArcFlag: b.LargeArcFlag, bottomSweepFlag: b.SweepFlag,

				topStartX: t.StartX, topStartY: t.StartY,
				topEndX: t.EndX, topEndY: t.EndY,
				topRadiusX: t.RadiusX, topRadiusY: t.RadiusY,
				topXAxisRotation: t.XAxisRotation, topLargeArcFlag: t.LargeArcFlag, topSweepFlag: t.SweepFlag,
			})
		}
	}

	if len(ribbonStack.StackRotatedGrowthCurve2DRibbonStartShapes) != len(expectedStart) {
		for _, b := range ribbonStack.StackRotatedGrowthCurve2DRibbonStartShapes {
			b.Unstage(stage)
		}
		ribbonStack.StackRotatedGrowthCurve2DRibbonStartShapes = make([]*StackRotatedGrowthCurve2DRibbonStartShape, len(expectedStart))
		for i, exp := range expectedStart {
			b := new(StackRotatedGrowthCurve2DRibbonStartShape).Stage(stage)
			b.Name = exp.name
			b.BottomStartX = exp.bottomStartX
			b.BottomStartY = exp.bottomStartY
			b.BottomEndX = exp.bottomEndX
			b.BottomEndY = exp.bottomEndY
			b.BottomRadiusX = exp.bottomRadiusX
			b.BottomRadiusY = exp.bottomRadiusY
			b.BottomXAxisRotation = exp.bottomXAxisRotation
			b.BottomLargeArcFlag = exp.bottomLargeArcFlag
			b.BottomSweepFlag = exp.bottomSweepFlag

			b.TopStartX = exp.topStartX
			b.TopStartY = exp.topStartY
			b.TopEndX = exp.topEndX
			b.TopEndY = exp.topEndY
			b.TopRadiusX = exp.topRadiusX
			b.TopRadiusY = exp.topRadiusY
			b.TopXAxisRotation = exp.topXAxisRotation
			b.TopLargeArcFlag = exp.topLargeArcFlag
			b.TopSweepFlag = exp.topSweepFlag

			ribbonStack.StackRotatedGrowthCurve2DRibbonStartShapes[i] = b
		}
		needCommit = true
	} else {
		for i, exp := range expectedStart {
			b := ribbonStack.StackRotatedGrowthCurve2DRibbonStartShapes[i]
			if b.Name != exp.name ||
				b.BottomStartX != exp.bottomStartX ||
				b.BottomStartY != exp.bottomStartY ||
				b.BottomEndX != exp.bottomEndX ||
				b.BottomEndY != exp.bottomEndY ||
				b.BottomRadiusX != exp.bottomRadiusX ||
				b.BottomRadiusY != exp.bottomRadiusY ||
				b.BottomXAxisRotation != exp.bottomXAxisRotation ||
				b.BottomLargeArcFlag != exp.bottomLargeArcFlag ||
				b.BottomSweepFlag != exp.bottomSweepFlag ||
				b.TopStartX != exp.topStartX ||
				b.TopStartY != exp.topStartY ||
				b.TopEndX != exp.topEndX ||
				b.TopEndY != exp.topEndY ||
				b.TopRadiusX != exp.topRadiusX ||
				b.TopRadiusY != exp.topRadiusY ||
				b.TopXAxisRotation != exp.topXAxisRotation ||
				b.TopLargeArcFlag != exp.topLargeArcFlag ||
				b.TopSweepFlag != exp.topSweepFlag {

				b.Name = exp.name
				b.BottomStartX = exp.bottomStartX
				b.BottomStartY = exp.bottomStartY
				b.BottomEndX = exp.bottomEndX
				b.BottomEndY = exp.bottomEndY
				b.BottomRadiusX = exp.bottomRadiusX
				b.BottomRadiusY = exp.bottomRadiusY
				b.BottomXAxisRotation = exp.bottomXAxisRotation
				b.BottomLargeArcFlag = exp.bottomLargeArcFlag
				b.BottomSweepFlag = exp.bottomSweepFlag

				b.TopStartX = exp.topStartX
				b.TopStartY = exp.topStartY
				b.TopEndX = exp.topEndX
				b.TopEndY = exp.topEndY
				b.TopRadiusX = exp.topRadiusX
				b.TopRadiusY = exp.topRadiusY
				b.TopXAxisRotation = exp.topXAxisRotation
				b.TopLargeArcFlag = exp.topLargeArcFlag
				b.TopSweepFlag = exp.topSweepFlag
				needCommit = true
			}
		}
	}

	if len(ribbonStack.StackRotatedGrowthCurve2DRibbonEndShapes) != len(expectedEnd) {
		for _, b := range ribbonStack.StackRotatedGrowthCurve2DRibbonEndShapes {
			b.Unstage(stage)
		}
		ribbonStack.StackRotatedGrowthCurve2DRibbonEndShapes = make([]*StackRotatedGrowthCurve2DRibbonEndShape, len(expectedEnd))
		for i, exp := range expectedEnd {
			b := new(StackRotatedGrowthCurve2DRibbonEndShape).Stage(stage)
			b.Name = exp.name
			b.BottomStartX = exp.bottomStartX
			b.BottomStartY = exp.bottomStartY
			b.BottomEndX = exp.bottomEndX
			b.BottomEndY = exp.bottomEndY
			b.BottomRadiusX = exp.bottomRadiusX
			b.BottomRadiusY = exp.bottomRadiusY
			b.BottomXAxisRotation = exp.bottomXAxisRotation
			b.BottomLargeArcFlag = exp.bottomLargeArcFlag
			b.BottomSweepFlag = exp.bottomSweepFlag

			b.TopStartX = exp.topStartX
			b.TopStartY = exp.topStartY
			b.TopEndX = exp.topEndX
			b.TopEndY = exp.topEndY
			b.TopRadiusX = exp.topRadiusX
			b.TopRadiusY = exp.topRadiusY
			b.TopXAxisRotation = exp.topXAxisRotation
			b.TopLargeArcFlag = exp.topLargeArcFlag
			b.TopSweepFlag = exp.topSweepFlag

			ribbonStack.StackRotatedGrowthCurve2DRibbonEndShapes[i] = b
		}
		needCommit = true
	} else {
		for i, exp := range expectedEnd {
			b := ribbonStack.StackRotatedGrowthCurve2DRibbonEndShapes[i]
			if b.Name != exp.name ||
				b.BottomStartX != exp.bottomStartX ||
				b.BottomStartY != exp.bottomStartY ||
				b.BottomEndX != exp.bottomEndX ||
				b.BottomEndY != exp.bottomEndY ||
				b.BottomRadiusX != exp.bottomRadiusX ||
				b.BottomRadiusY != exp.bottomRadiusY ||
				b.BottomXAxisRotation != exp.bottomXAxisRotation ||
				b.BottomLargeArcFlag != exp.bottomLargeArcFlag ||
				b.BottomSweepFlag != exp.bottomSweepFlag ||
				b.TopStartX != exp.topStartX ||
				b.TopStartY != exp.topStartY ||
				b.TopEndX != exp.topEndX ||
				b.TopEndY != exp.topEndY ||
				b.TopRadiusX != exp.topRadiusX ||
				b.TopRadiusY != exp.topRadiusY ||
				b.TopXAxisRotation != exp.topXAxisRotation ||
				b.TopLargeArcFlag != exp.topLargeArcFlag ||
				b.TopSweepFlag != exp.topSweepFlag {

				b.Name = exp.name
				b.BottomStartX = exp.bottomStartX
				b.BottomStartY = exp.bottomStartY
				b.BottomEndX = exp.bottomEndX
				b.BottomEndY = exp.bottomEndY
				b.BottomRadiusX = exp.bottomRadiusX
				b.BottomRadiusY = exp.bottomRadiusY
				b.BottomXAxisRotation = exp.bottomXAxisRotation
				b.BottomLargeArcFlag = exp.bottomLargeArcFlag
				b.BottomSweepFlag = exp.bottomSweepFlag

				b.TopStartX = exp.topStartX
				b.TopStartY = exp.topStartY
				b.TopEndX = exp.topEndX
				b.TopEndY = exp.topEndY
				b.TopRadiusX = exp.topRadiusX
				b.TopRadiusY = exp.topRadiusY
				b.TopXAxisRotation = exp.topXAxisRotation
				b.TopLargeArcFlag = exp.topLargeArcFlag
				b.TopSweepFlag = exp.topSweepFlag
				needCommit = true
			}
		}
	}

	return needCommit
}

type expectedVarArcShape struct {
	name                       string
	startX, startY, endX, endY float64
	radiusX, radiusY           float64
	xAxisRotation              float64
	largeArcFlag, sweepFlag    bool
}

func enforceVariableStackOfRotatedGrowthCurve2DHasShapes(stage *Stage, plant *PlantAbstract, circLen float64) (needCommit bool) {
	if plant == nil || plant.TubeVaseAbstract == nil {
		return false
	}
	vase := plant.TubeVaseAbstract
	bottomStack := vase.StackOfRotatedGrowthCurve2D
	topStack := vase.TopStackOfRotatedGrowthCurve2D
	pGrid := plant.PerpendicularVectorGrid
	vector := plant.GrowthVectorShape
	stackHeight := plant.StackHeight

	if bottomStack == nil || pGrid == nil || vector == nil || stackHeight < 1 || circLen <= 0 || len(pGrid.PerpendicularVectors) < 2 {
		if bottomStack != nil && (len(bottomStack.StackRotatedGrowthCurve2DStartArcShapes) > 0 || len(bottomStack.StackRotatedGrowthCurve2DEndArcShapes) > 0) {
			bottomStack.StackRotatedGrowthCurve2DStartArcShapes = nil
			bottomStack.StackRotatedGrowthCurve2DEndArcShapes = nil
			needCommit = true
		}
		if topStack != nil && (len(topStack.TopStackOfRotatedGrowthCurve2DStartArcShapes) > 0 || len(topStack.TopStackOfRotatedGrowthCurve2DEndArcShapes) > 0) {
			topStack.TopStackOfRotatedGrowthCurve2DStartArcShapes = nil
			topStack.TopStackOfRotatedGrowthCurve2DEndArcShapes = nil
			needCommit = true
		}
		return needCommit
	}

	expectedLen := len(pGrid.PerpendicularVectors) - 1
	ringThicknesses := ComputeTubeVaseRingVerticalThicknesses(plant)

	dxs := make([]float64, stackHeight)
	dys := make([]float64, stackHeight)
	var cumDX, cumDY float64
	for h := 1; h < stackHeight; h++ {
		stepDX, stepDY, _ := ComputeContactGrowthCurveDYBetweenThicknesses(plant, ringThicknesses[h-1], ringThicknesses[h], 1.0, false)
		cumDX += stepDX
		cumDY += stepDY
		dxs[h] = cumDX
		dys[h] = cumDY
	}

	var expBotStart, expBotEnd, expTopStart, expTopEnd []expectedVarArcShape
	for h := range stackHeight {
		currentDX := math.Mod(dxs[h], circLen)
		if currentDX < 0 {
			currentDX += circLen
		}
		dy := dys[h]
		botStart, botEnd, topStart, topEnd := ComputeTubeVaseHalfwayArcsForThickness(pGrid, ringThicknesses[h])
		if len(botStart) != expectedLen || len(botEnd) != expectedLen || len(topStart) != expectedLen || len(topEnd) != expectedLen {
			return false
		}
		for i := range expectedLen {
			bs := botStart[i]
			expBotStart = append(expBotStart, expectedVarArcShape{
				name:   fmt.Sprintf("%s-layer-start-%d-%d", bottomStack.Name, h, i),
				startX: bs.StartX + currentDX, startY: bs.StartY + dy,
				endX: bs.EndX + currentDX, endY: bs.EndY + dy,
				radiusX: bs.RadiusX, radiusY: bs.RadiusY,
				xAxisRotation: bs.XAxisRotation, largeArcFlag: bs.LargeArcFlag, sweepFlag: bs.SweepFlag,
			})
			be := botEnd[i]
			expBotEnd = append(expBotEnd, expectedVarArcShape{
				name:   fmt.Sprintf("%s-layer-end-%d-%d", bottomStack.Name, h, i),
				startX: be.StartX + currentDX, startY: be.StartY + dy,
				endX: be.EndX + currentDX, endY: be.EndY + dy,
				radiusX: be.RadiusX, radiusY: be.RadiusY,
				xAxisRotation: be.XAxisRotation, largeArcFlag: be.LargeArcFlag, sweepFlag: be.SweepFlag,
			})
			if topStack != nil {
				ts := topStart[i]
				expTopStart = append(expTopStart, expectedVarArcShape{
					name:   fmt.Sprintf("%s-layer-start-%d-%d", topStack.Name, h, i),
					startX: ts.StartX + currentDX, startY: ts.StartY + dy,
					endX: ts.EndX + currentDX, endY: ts.EndY + dy,
					radiusX: ts.RadiusX, radiusY: ts.RadiusY,
					xAxisRotation: ts.XAxisRotation, largeArcFlag: ts.LargeArcFlag, sweepFlag: ts.SweepFlag,
				})
				te := topEnd[i]
				expTopEnd = append(expTopEnd, expectedVarArcShape{
					name:   fmt.Sprintf("%s-layer-end-%d-%d", topStack.Name, h, i),
					startX: te.StartX + currentDX, startY: te.StartY + dy,
					endX: te.EndX + currentDX, endY: te.EndY + dy,
					radiusX: te.RadiusX, radiusY: te.RadiusY,
					xAxisRotation: te.XAxisRotation, largeArcFlag: te.LargeArcFlag, sweepFlag: te.SweepFlag,
				})
			}
		}
	}

	validBot := len(bottomStack.StackRotatedGrowthCurve2DStartArcShapes) == len(expBotStart) &&
		len(bottomStack.StackRotatedGrowthCurve2DEndArcShapes) == len(expBotEnd)
	if validBot {
		for i, exp := range expBotStart {
			b := bottomStack.StackRotatedGrowthCurve2DStartArcShapes[i]
			if b == nil || b.Name != exp.name ||
				math.Abs(b.StartX-exp.startX) > 1e-4 || math.Abs(b.StartY-exp.startY) > 1e-4 ||
				math.Abs(b.EndX-exp.endX) > 1e-4 || math.Abs(b.EndY-exp.endY) > 1e-4 ||
				math.Abs(b.RadiusX-exp.radiusX) > 1e-4 || b.SweepFlag != exp.sweepFlag {
				validBot = false
				break
			}
		}
	}
	if validBot {
		for i, exp := range expBotEnd {
			b := bottomStack.StackRotatedGrowthCurve2DEndArcShapes[i]
			if b == nil || b.Name != exp.name ||
				math.Abs(b.StartX-exp.startX) > 1e-4 || math.Abs(b.StartY-exp.startY) > 1e-4 ||
				math.Abs(b.EndX-exp.endX) > 1e-4 || math.Abs(b.EndY-exp.endY) > 1e-4 ||
				math.Abs(b.RadiusX-exp.radiusX) > 1e-4 || b.SweepFlag != exp.sweepFlag {
				validBot = false
				break
			}
		}
	}
	if !validBot {
		for _, s := range bottomStack.StackRotatedGrowthCurve2DStartArcShapes {
			if s != nil {
				s.Unstage(stage)
			}
		}
		for _, s := range bottomStack.StackRotatedGrowthCurve2DEndArcShapes {
			if s != nil {
				s.Unstage(stage)
			}
		}
		bottomStack.StackRotatedGrowthCurve2DStartArcShapes = make([]*StackRotatedGrowthCurve2DStartArcShape, len(expBotStart))
		for i, exp := range expBotStart {
			b := new(StackRotatedGrowthCurve2DStartArcShape).Stage(stage)
			b.Name = exp.name
			b.StartX, b.StartY = exp.startX, exp.startY
			b.EndX, b.EndY = exp.endX, exp.endY
			b.RadiusX, b.RadiusY = exp.radiusX, exp.radiusY
			b.XAxisRotation, b.LargeArcFlag, b.SweepFlag = exp.xAxisRotation, exp.largeArcFlag, exp.sweepFlag
			bottomStack.StackRotatedGrowthCurve2DStartArcShapes[i] = b
		}
		bottomStack.StackRotatedGrowthCurve2DEndArcShapes = make([]*StackRotatedGrowthCurve2DEndArcShape, len(expBotEnd))
		for i, exp := range expBotEnd {
			b := new(StackRotatedGrowthCurve2DEndArcShape).Stage(stage)
			b.Name = exp.name
			b.StartX, b.StartY = exp.startX, exp.startY
			b.EndX, b.EndY = exp.endX, exp.endY
			b.RadiusX, b.RadiusY = exp.radiusX, exp.radiusY
			b.XAxisRotation, b.LargeArcFlag, b.SweepFlag = exp.xAxisRotation, exp.largeArcFlag, exp.sweepFlag
			bottomStack.StackRotatedGrowthCurve2DEndArcShapes[i] = b
		}
		needCommit = true
	}

	if topStack != nil {
		validTop := len(topStack.TopStackOfRotatedGrowthCurve2DStartArcShapes) == len(expTopStart) &&
			len(topStack.TopStackOfRotatedGrowthCurve2DEndArcShapes) == len(expTopEnd)
		if validTop {
			for i, exp := range expTopStart {
				b := topStack.TopStackOfRotatedGrowthCurve2DStartArcShapes[i]
				if b == nil || b.Name != exp.name ||
					math.Abs(b.StartX-exp.startX) > 1e-4 || math.Abs(b.StartY-exp.startY) > 1e-4 ||
					math.Abs(b.EndX-exp.endX) > 1e-4 || math.Abs(b.EndY-exp.endY) > 1e-4 ||
					math.Abs(b.RadiusX-exp.radiusX) > 1e-4 || b.SweepFlag != exp.sweepFlag {
					validTop = false
					break
				}
			}
		}
		if validTop {
			for i, exp := range expTopEnd {
				b := topStack.TopStackOfRotatedGrowthCurve2DEndArcShapes[i]
				if b == nil || b.Name != exp.name ||
					math.Abs(b.StartX-exp.startX) > 1e-4 || math.Abs(b.StartY-exp.startY) > 1e-4 ||
					math.Abs(b.EndX-exp.endX) > 1e-4 || math.Abs(b.EndY-exp.endY) > 1e-4 ||
					math.Abs(b.RadiusX-exp.radiusX) > 1e-4 || b.SweepFlag != exp.sweepFlag {
					validTop = false
					break
				}
			}
		}
		if !validTop {
			for _, s := range topStack.TopStackOfRotatedGrowthCurve2DStartArcShapes {
				if s != nil {
					s.Unstage(stage)
				}
			}
			for _, s := range topStack.TopStackOfRotatedGrowthCurve2DEndArcShapes {
				if s != nil {
					s.Unstage(stage)
				}
			}
			topStack.TopStackOfRotatedGrowthCurve2DStartArcShapes = make([]*TopStackOfRotatedGrowthCurve2DStartArcShape, len(expTopStart))
			for i, exp := range expTopStart {
				b := new(TopStackOfRotatedGrowthCurve2DStartArcShape).Stage(stage)
				b.Name = exp.name
				b.StartX, b.StartY = exp.startX, exp.startY
				b.EndX, b.EndY = exp.endX, exp.endY
				b.RadiusX, b.RadiusY = exp.radiusX, exp.radiusY
				b.XAxisRotation, b.LargeArcFlag, b.SweepFlag = exp.xAxisRotation, exp.largeArcFlag, exp.sweepFlag
				topStack.TopStackOfRotatedGrowthCurve2DStartArcShapes[i] = b
			}
			topStack.TopStackOfRotatedGrowthCurve2DEndArcShapes = make([]*TopStackOfRotatedGrowthCurve2DEndArcShape, len(expTopEnd))
			for i, exp := range expTopEnd {
				b := new(TopStackOfRotatedGrowthCurve2DEndArcShape).Stage(stage)
				b.Name = exp.name
				b.StartX, b.StartY = exp.startX, exp.startY
				b.EndX, b.EndY = exp.endX, exp.endY
				b.RadiusX, b.RadiusY = exp.radiusX, exp.radiusY
				b.XAxisRotation, b.LargeArcFlag, b.SweepFlag = exp.xAxisRotation, exp.largeArcFlag, exp.sweepFlag
				topStack.TopStackOfRotatedGrowthCurve2DEndArcShapes[i] = b
			}
			needCommit = true
		}
	}

	return needCommit
}

func enforceVariableStackOfGrowthCurve2DHasShapes(stage *Stage, plant *PlantAbstract, circLen, cHeight float64) (needCommit bool) {
	if plant == nil || plant.TubeVaseAbstract == nil {
		return false
	}
	vase := plant.TubeVaseAbstract
	bottomStack := vase.StackOfGrowthCurve2D
	topStack := vase.TopStackOfGrowthCurve2D
	pGrid := plant.PerpendicularVectorGrid
	stackHeight := plant.StackHeight

	if pGrid == nil || stackHeight < 1 || circLen <= 0 || len(pGrid.PerpendicularVectors) < 2 {
		if bottomStack != nil && (len(bottomStack.StackGrowthCurve2DStartHalfwayArcShapes) > 0 || len(bottomStack.StackGrowthCurve2DEndHalfwayArcShapes) > 0) {
			bottomStack.StackGrowthCurve2DStartHalfwayArcShapes = nil
			bottomStack.StackGrowthCurve2DEndHalfwayArcShapes = nil
			needCommit = true
		}
		if topStack != nil && (len(topStack.TopStackGrowthCurve2DStartHalfwayArcShapes) > 0 || len(topStack.TopStackGrowthCurve2DEndHalfwayArcShapes) > 0) {
			topStack.TopStackGrowthCurve2DStartHalfwayArcShapes = nil
			topStack.TopStackGrowthCurve2DEndHalfwayArcShapes = nil
			needCommit = true
		}
		return needCommit
	}

	expectedLen := len(pGrid.PerpendicularVectors) - 1
	ringThicknesses := ComputeTubeVaseRingVerticalThicknesses(plant)

	var expBotStart, expBotEnd, expTopStart, expTopEnd []expectedVarArcShape
	for h := range stackHeight {
		dy := float64(h) * cHeight
		botStart, botEnd, topStart, topEnd := ComputeTubeVaseHalfwayArcsForThickness(pGrid, ringThicknesses[h])
		if len(botStart) != expectedLen || len(botEnd) != expectedLen || len(topStart) != expectedLen || len(topEnd) != expectedLen {
			return false
		}
		for i := range expectedLen {
			if bottomStack != nil {
				bs := botStart[i]
				expBotStart = append(expBotStart, expectedVarArcShape{
					name:   fmt.Sprintf("%s-layer-start-%d-%d", bottomStack.Name, h, i),
					startX: bs.StartX, startY: bs.StartY + dy,
					endX: bs.EndX, endY: bs.EndY + dy,
					radiusX: bs.RadiusX, radiusY: bs.RadiusY,
					xAxisRotation: bs.XAxisRotation, largeArcFlag: bs.LargeArcFlag, sweepFlag: bs.SweepFlag,
				})
				be := botEnd[i]
				expBotEnd = append(expBotEnd, expectedVarArcShape{
					name:   fmt.Sprintf("%s-layer-end-%d-%d", bottomStack.Name, h, i),
					startX: be.StartX, startY: be.StartY + dy,
					endX: be.EndX, endY: be.EndY + dy,
					radiusX: be.RadiusX, radiusY: be.RadiusY,
					xAxisRotation: be.XAxisRotation, largeArcFlag: be.LargeArcFlag, sweepFlag: be.SweepFlag,
				})
			}
			if topStack != nil {
				ts := topStart[i]
				expTopStart = append(expTopStart, expectedVarArcShape{
					name:   fmt.Sprintf("%s-layer-start-%d-%d", topStack.Name, h, i),
					startX: ts.StartX, startY: ts.StartY + dy,
					endX: ts.EndX, endY: ts.EndY + dy,
					radiusX: ts.RadiusX, radiusY: ts.RadiusY,
					xAxisRotation: ts.XAxisRotation, largeArcFlag: ts.LargeArcFlag, sweepFlag: ts.SweepFlag,
				})
				te := topEnd[i]
				expTopEnd = append(expTopEnd, expectedVarArcShape{
					name:   fmt.Sprintf("%s-layer-end-%d-%d", topStack.Name, h, i),
					startX: te.StartX, startY: te.StartY + dy,
					endX: te.EndX, endY: te.EndY + dy,
					radiusX: te.RadiusX, radiusY: te.RadiusY,
					xAxisRotation: te.XAxisRotation, largeArcFlag: te.LargeArcFlag, sweepFlag: te.SweepFlag,
				})
			}
		}
	}

	if bottomStack != nil {
		validBot := len(bottomStack.StackGrowthCurve2DStartHalfwayArcShapes) == len(expBotStart) &&
			len(bottomStack.StackGrowthCurve2DEndHalfwayArcShapes) == len(expBotEnd)
		if validBot {
			for i, exp := range expBotStart {
				b := bottomStack.StackGrowthCurve2DStartHalfwayArcShapes[i]
				if b == nil || b.Name != exp.name ||
					math.Abs(b.StartX-exp.startX) > 1e-4 || math.Abs(b.StartY-exp.startY) > 1e-4 ||
					math.Abs(b.EndX-exp.endX) > 1e-4 || math.Abs(b.EndY-exp.endY) > 1e-4 ||
					math.Abs(b.RadiusX-exp.radiusX) > 1e-4 || b.SweepFlag != exp.sweepFlag {
					validBot = false
					break
				}
			}
		}
		if validBot {
			for i, exp := range expBotEnd {
				b := bottomStack.StackGrowthCurve2DEndHalfwayArcShapes[i]
				if b == nil || b.Name != exp.name ||
					math.Abs(b.StartX-exp.startX) > 1e-4 || math.Abs(b.StartY-exp.startY) > 1e-4 ||
					math.Abs(b.EndX-exp.endX) > 1e-4 || math.Abs(b.EndY-exp.endY) > 1e-4 ||
					math.Abs(b.RadiusX-exp.radiusX) > 1e-4 || b.SweepFlag != exp.sweepFlag {
					validBot = false
					break
				}
			}
		}
		if !validBot {
			for _, s := range bottomStack.StackGrowthCurve2DStartHalfwayArcShapes {
				if s != nil {
					s.Unstage(stage)
				}
			}
			for _, s := range bottomStack.StackGrowthCurve2DEndHalfwayArcShapes {
				if s != nil {
					s.Unstage(stage)
				}
			}
			bottomStack.StackGrowthCurve2DStartHalfwayArcShapes = make([]*StackGrowthCurve2DStartHalfwayArcShape, len(expBotStart))
			for i, exp := range expBotStart {
				b := new(StackGrowthCurve2DStartHalfwayArcShape).Stage(stage)
				b.Name = exp.name
				b.StartX, b.StartY = exp.startX, exp.startY
				b.EndX, b.EndY = exp.endX, exp.endY
				b.RadiusX, b.RadiusY = exp.radiusX, exp.radiusY
				b.XAxisRotation, b.LargeArcFlag, b.SweepFlag = exp.xAxisRotation, exp.largeArcFlag, exp.sweepFlag
				bottomStack.StackGrowthCurve2DStartHalfwayArcShapes[i] = b
			}
			bottomStack.StackGrowthCurve2DEndHalfwayArcShapes = make([]*StackGrowthCurve2DEndHalfwayArcShape, len(expBotEnd))
			for i, exp := range expBotEnd {
				b := new(StackGrowthCurve2DEndHalfwayArcShape).Stage(stage)
				b.Name = exp.name
				b.StartX, b.StartY = exp.startX, exp.startY
				b.EndX, b.EndY = exp.endX, exp.endY
				b.RadiusX, b.RadiusY = exp.radiusX, exp.radiusY
				b.XAxisRotation, b.LargeArcFlag, b.SweepFlag = exp.xAxisRotation, exp.largeArcFlag, exp.sweepFlag
				bottomStack.StackGrowthCurve2DEndHalfwayArcShapes[i] = b
			}
			needCommit = true
		}
	}

	if topStack != nil {
		validTop := len(topStack.TopStackGrowthCurve2DStartHalfwayArcShapes) == len(expTopStart) &&
			len(topStack.TopStackGrowthCurve2DEndHalfwayArcShapes) == len(expTopEnd)
		if validTop {
			for i, exp := range expTopStart {
				b := topStack.TopStackGrowthCurve2DStartHalfwayArcShapes[i]
				if b == nil || b.Name != exp.name ||
					math.Abs(b.StartX-exp.startX) > 1e-4 || math.Abs(b.StartY-exp.startY) > 1e-4 ||
					math.Abs(b.EndX-exp.endX) > 1e-4 || math.Abs(b.EndY-exp.endY) > 1e-4 ||
					math.Abs(b.RadiusX-exp.radiusX) > 1e-4 || b.SweepFlag != exp.sweepFlag {
					validTop = false
					break
				}
			}
		}
		if validTop {
			for i, exp := range expTopEnd {
				b := topStack.TopStackGrowthCurve2DEndHalfwayArcShapes[i]
				if b == nil || b.Name != exp.name ||
					math.Abs(b.StartX-exp.startX) > 1e-4 || math.Abs(b.StartY-exp.startY) > 1e-4 ||
					math.Abs(b.EndX-exp.endX) > 1e-4 || math.Abs(b.EndY-exp.endY) > 1e-4 ||
					math.Abs(b.RadiusX-exp.radiusX) > 1e-4 || b.SweepFlag != exp.sweepFlag {
					validTop = false
					break
				}
			}
		}
		if !validTop {
			for _, s := range topStack.TopStackGrowthCurve2DStartHalfwayArcShapes {
				if s != nil {
					s.Unstage(stage)
				}
			}
			for _, s := range topStack.TopStackGrowthCurve2DEndHalfwayArcShapes {
				if s != nil {
					s.Unstage(stage)
				}
			}
			topStack.TopStackGrowthCurve2DStartHalfwayArcShapes = make([]*TopStackGrowthCurve2DStartHalfwayArcShape, len(expTopStart))
			for i, exp := range expTopStart {
				b := new(TopStackGrowthCurve2DStartHalfwayArcShape).Stage(stage)
				b.Name = exp.name
				b.StartX, b.StartY = exp.startX, exp.startY
				b.EndX, b.EndY = exp.endX, exp.endY
				b.RadiusX, b.RadiusY = exp.radiusX, exp.radiusY
				b.XAxisRotation, b.LargeArcFlag, b.SweepFlag = exp.xAxisRotation, exp.largeArcFlag, exp.sweepFlag
				topStack.TopStackGrowthCurve2DStartHalfwayArcShapes[i] = b
			}
			topStack.TopStackGrowthCurve2DEndHalfwayArcShapes = make([]*TopStackGrowthCurve2DEndHalfwayArcShape, len(expTopEnd))
			for i, exp := range expTopEnd {
				b := new(TopStackGrowthCurve2DEndHalfwayArcShape).Stage(stage)
				b.Name = exp.name
				b.StartX, b.StartY = exp.startX, exp.startY
				b.EndX, b.EndY = exp.endX, exp.endY
				b.RadiusX, b.RadiusY = exp.radiusX, exp.radiusY
				b.XAxisRotation, b.LargeArcFlag, b.SweepFlag = exp.xAxisRotation, exp.largeArcFlag, exp.sweepFlag
				topStack.TopStackGrowthCurve2DEndHalfwayArcShapes[i] = b
			}
			needCommit = true
		}
	}

	return needCommit
}
