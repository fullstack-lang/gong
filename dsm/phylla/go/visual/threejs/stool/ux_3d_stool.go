package stool

import (
	"fmt"
	"math"
	"sort"

	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/cylinder"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
)

func (u *Stool3DStageUpdater) ux_3d_stool(stager *models.Stager) {
	stool3dStage := stager.GetStool3dStage()
	if stool3dStage == nil {
		return
	}

	plant := stager.GetCurrentPlant()
	if plant == nil || plant.PlantType != models.Stool || plant.StoolAbstract == nil {
		stool3dStage.Reset()
		stool3dStage.Commit()
		return
	}

	var checkedDiagram *models.Stool3DDiagram
	for _, d := range plant.Stool3DDiagrams {
		if d.IsChecked {
			checkedDiagram = d
			break
		}
	}
	if checkedDiagram == nil && len(plant.Stool3DDiagrams) > 0 {
		checkedDiagram = plant.Stool3DDiagrams[0]
	}

	params := cylinder.Cylinder3DParams{
		NamePrefix:            "Stool",
		CanvasName:            "Stool 3D Canvas",
		RadialRepetitions:     plant.StoolAbstract.RadialRepetitions,
		Transparency:          plant.StoolAbstract.Transparency,
		RelativeTubeDiameter:  plant.StoolAbstract.RelativeTubeDiameter,
		RelativeHeight3DTorus: plant.StoolAbstract.RelativeHeight3DTorus,
		VerticalScale:         plant.StoolAbstract.StoolTorusVerticalScale,
		RelativeHeight:        plant.StoolAbstract.RelativeHeight,
		ProjectionAngle:       plant.StoolAbstract.ProjectionAngle,
		HasRotatedShapes:      true,
	}

	if checkedDiagram != nil {
		params.Rendered3DShape = checkedDiagram.Rendered3DShape
		params.IsHiddenTorus3DShape = checkedDiagram.IsHiddenTorus3DShape
		params.IsHiddenRotatedTorusShape = checkedDiagram.IsHiddenRotatedTorusShape
		params.IsHiddenTopCurveShape = checkedDiagram.IsHiddenSeatTopCurveShape
		params.IsHiddenRotatedTopCurveShape = checkedDiagram.IsHiddenRotatedSeatTopCurveShape
		params.IsHiddenSampledPoints3DShape = checkedDiagram.IsHiddenSampledPoints3DShape
		params.IsHiddenRotatedSampledPoints3DShape = checkedDiagram.IsHiddenRotatedSampledPoints3DShape
	}

	base := cylinder.RenderCylinder3DBase(stool3dStage, stager, plant, params)
	if base == nil || base.ResampledBaseCurve == nil {
		stool3dStage.Commit()
		return
	}

	canvas := base.Canvas
	resampledBaseCurve := base.ResampledBaseCurve
	radialRepetitions := base.RadialRepetitions
	globalR := base.GlobalR
	tubeRadius := base.TubeRadius
	opacity := base.Opacity
	stoolTopHeight := base.TopHeight
	torusHeight := base.TorusHeight
	growthVectorX := base.GrowthVectorX
	growthVectorY := base.GrowthVectorY
	projAngleRad := base.ProjAngleRad
	vertScale := base.VertScale
	floorMinY := base.FloorMinY
	expectedDegrees := base.ExpectedDegrees
	targetAngles := base.TargetAngles
	rotSeatTopPoints := base.RotTopPoints
	_ = vertScale
	_ = floorMinY

	if plant.StartArcShapeGrid != nil && len(plant.StartArcShapeGrid.StartArcShapes) > 0 && plant.StoolAbstract.IsGrasshopperMode {
		ghRes := computeGrasshopperContours(
			stool3dStage,
			plant,
			resampledBaseCurve,
			radialRepetitions,
			globalR,
			stoolTopHeight,
			torusHeight,
			growthVectorX,
			growthVectorY,
			projAngleRad,
			expectedDegrees,
		)
		if ghRes != nil {
			seatBottomHeight := ghRes.SeatBottomY

			if checkedDiagram != nil && !checkedDiagram.IsHiddenRotatedSeatBottomCurveShape && len(ghRes.SeatBottomRing) > 1 {
				rotSbCurve := (&threejs.Curve{Name: "Stool Rotated Seat Bottom Curve"}).Stage(stool3dStage)
				for i, p := range ghRes.SeatBottomRing {
					rotSbCurve.Points = append(rotSbCurve.Points, (&threejs.Vector3{
						Name: fmt.Sprintf("GH Seat Bottom Pt %d", i),
						X:    p.X, Y: seatBottomHeight, Z: p.Z,
					}).Stage(stool3dStage))
				}
				rotSbGeom := (&threejs.TubeGeometry{
					Name:            "Stool Rotated Seat Bottom TubeGeom",
					Path:            rotSbCurve,
					TubularSegments: max(len(rotSbCurve.Points), 2),
					Radius:          tubeRadius,
					RadialSegments:  16,
					Closed:          true,
				}).Stage(stool3dStage)
				canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
					Name:         "Stool Rotated Seat Bottom Mesh",
					TubeGeometry: rotSbGeom,
					MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
						Name: "Stool Rotated Seat Bottom Material", Color: "coral", Transparent: true, Opacity: opacity,
					}).Stage(stool3dStage),
				}).Stage(stool3dStage))
			}

			if checkedDiagram == nil || !checkedDiagram.IsHiddenEye3DShape {
				if len(ghRes.Eye3DPoints) > 1 {
					eyeLoopCurve := (&threejs.Curve{
						Name:   "Stool Eye Continuous Loop Curve",
						Points: ghRes.Eye3DPoints,
					}).Stage(stool3dStage)
					eyeGeom := (&threejs.TubeGeometry{
						Name:            "Stool Eye TubeGeom",
						Path:            eyeLoopCurve,
						TubularSegments: max(len(eyeLoopCurve.Points), 2),
						Radius:          tubeRadius,
						RadialSegments:  16,
						Closed:          true,
					}).Stage(stool3dStage)
					canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
						Name:         "Stool Eye Mesh",
						TubeGeometry: eyeGeom,
						MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
							Name: "Stool Eye Material", Color: "deeppink", Transparent: true, Opacity: opacity,
						}).Stage(stool3dStage),
					}).Stage(stool3dStage))
				}
			}

			addContourTubes := func(contour *grasshopperLegContour, curvePrefix, color string) {
				if contour == nil || len(contour.Loop) < 3 {
					return
				}
				for k := range radialRepetitions {
					rotAngle := float64(k) * 2.0 * math.Pi / float64(radialRepetitions)
					cosRot, sinRot := math.Cos(rotAngle), math.Sin(rotAngle)
					crv := (&threejs.Curve{Name: fmt.Sprintf("%s k%d", curvePrefix, k)}).Stage(stool3dStage)
					for _, p := range contour.Loop {
						crv.Points = append(crv.Points, (&threejs.Vector3{
							Name: fmt.Sprintf("%s Pt k%d", curvePrefix, k),
							X:    p.X*cosRot - p.Z*sinRot,
							Y:    contour.Y,
							Z:    p.X*sinRot + p.Z*cosRot,
						}).Stage(stool3dStage))
					}
					tg := (&threejs.TubeGeometry{
						Name:            fmt.Sprintf("%s TubeGeom k%d", curvePrefix, k),
						Path:            crv,
						TubularSegments: len(crv.Points),
						Radius:          tubeRadius,
						RadialSegments:  16,
						Closed:          true,
					}).Stage(stool3dStage)
					canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
						Name:         fmt.Sprintf("%s Mesh k%d", curvePrefix, k),
						TubeGeometry: tg,
						MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
							Name: fmt.Sprintf("%s Material k%d", curvePrefix, k), Color: color, Transparent: true, Opacity: opacity,
						}).Stage(stool3dStage),
					}).Stage(stool3dStage))
				}
			}

			if checkedDiagram != nil && !checkedDiagram.IsHiddenEyeSeatBottomCurveShape {
				addContourTubes(ghRes.LegTopContour, "Stool Seat Bottom Eye Curve", "mediumvioletred")
			}
			if checkedDiagram != nil && !checkedDiagram.IsHiddenEyeStoolBottomCurveShape {
				addContourTubes(ghRes.LegBotContour, "Stool Bottom Eye Curve", "darkviolet")
			}

			if checkedDiagram == nil || !checkedDiagram.IsHiddenSeat3DShape {
				seatGeom := buildGrasshopperSeatGeom(stool3dStage, "Stool Seat BufferGeometry", ghRes, 0.0, 0.0)
				if len(seatGeom.Faces) > 0 {
					canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
						Name:           "Stool Seat 3D Mesh",
						BufferGeometry: seatGeom,
						MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
							Name: "Stool Seat Material", Color: "peru", Transparent: true, Opacity: opacity,
						}).Stage(stool3dStage),
					}).Stage(stool3dStage))
				}
			}

			if checkedDiagram == nil || !checkedDiagram.IsHiddenEyeVolume3DShape {
				legsGeom := buildGrasshopperLegsGeom(stool3dStage, "Stool Eye Volume BufferGeometry", ghRes, 0.0, 0.0)
				if len(legsGeom.Faces) > 0 {
					canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
						Name:           "Stool Eye Volume 3D Mesh",
						BufferGeometry: legsGeom,
						MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
							Name: "Stool Eye Volume Material", Color: "mediumorchid", Transparent: true, Opacity: opacity,
						}).Stage(stool3dStage),
					}).Stage(stool3dStage))
				}
			}

			if checkedDiagram == nil || !checkedDiagram.IsHiddenSeatAndLegs3DShape {
				seatAndLegsGeom := buildGrasshopperSeatAndLegsGeom(stool3dStage, "Stool Seat and Legs", ghRes, 0.0, 0.0)
				if len(seatAndLegsGeom.Faces) > 0 {
					canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
						Name:           "Stool Seat and Legs Mesh",
						BufferGeometry: seatAndLegsGeom,
						MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
							Name:                 "Stool Seat and Legs Material",
							MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#dfd8c8"},
							Transparent:          opacity < 1.0,
							Opacity:              opacity,
						}).Stage(stool3dStage),
					}).Stage(stool3dStage))
				}
			}

			stoolCount := max(plant.StackHeight, 1)
			seatHeight := ghRes.StoolTopHeight - ghRes.SeatBottomY
			carvingGapY := math.Max(0.0, plant.StoolAbstract.CarvingSeparationRatio) * seatHeight
			dryPitchY := math.Max(ghRes.GrowthYStep, seatHeight)
			carvingPitchY := dryPitchY + carvingGapY

			if checkedDiagram != nil && !checkedDiagram.IsHiddenRotatedSeatAndLegs3DShape {
				for s := 1; s < stoolCount; s++ {
					dTheta := float64(s) * ghRes.GrowthThetaStep
					dY := float64(s) * carvingPitchY
					rotSeatAndLegsGeom := buildGrasshopperSeatAndLegsGeom(
						stool3dStage,
						fmt.Sprintf("Stool Rotated Seat and Legs %d", s),
						ghRes, dTheta, dY,
					)
					if len(rotSeatAndLegsGeom.Faces) > 0 {
						col := "#c4b9a3"
						if s%2 == 0 {
							col = "#d6ccb8"
						}
						canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
							Name:           fmt.Sprintf("Stool Rotated Seat and Legs Mesh %d", s),
							BufferGeometry: rotSeatAndLegsGeom,
							MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
								Name:                 fmt.Sprintf("Stool Rotated Seat and Legs Material %d", s),
								MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: col},
								Transparent:          opacity < 1.0,
								Opacity:              opacity,
							}).Stage(stool3dStage),
						}).Stage(stool3dStage))
					}
				}
			}

			if (checkedDiagram == nil || !checkedDiagram.IsHiddenCarvingTetons3DShape) &&
				stoolCount >= 2 && plant.StoolAbstract.HasCarvingTetons && carvingGapY > 1e-4 {
				rows0, _ := buildGrasshopperSeatSmoothRows(ghRes, 0, 0)
				if len(rows0) >= 2 {
					var legLoop0 []pt2D
					if ghRes.LegTopContour != nil {
						legLoop0 = ghRes.LegTopContour.Loop
					}
					if ctr0, rad, ok := computeTetonBaseCenterAndRadius(
						rows0[0], rows0[len(rows0)-1], legLoop0,
						radialRepetitions, ghRes.GrowthThetaStep, seatHeight,
						plant.StoolAbstract.TetonDiameterRatio, plant.StoolAbstract.IsLegsReachTop,
					); ok {
						tetonsGeom := (&threejs.BufferGeometry{Name: "Stool CNC Carving Tetons Geom"}).Stage(stool3dStage)
						for s := range stoolCount - 1 {
							yBot := ghRes.StoolTopHeight + float64(s)*carvingPitchY
							yTop := ghRes.SeatBottomY + float64(s+1)*carvingPitchY
							for k := range radialRepetitions {
								ang := float64(k)*2.0*math.Pi/float64(radialRepetitions) + float64(s)*ghRes.GrowthThetaStep
								holeCCW := makeTetonCircleCCWUV(rotPt2D(ctr0, ang), rad, cncTetonCircleSegments)
								appendTetonCylinder(
									stool3dStage, tetonsGeom,
									fmt.Sprintf("Stool Teton s%d k%d", s, k),
									holeCCW, yBot, yTop, true,
								)
							}
						}
						if len(tetonsGeom.Faces) > 0 {
							canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
								Name:           "Stool CNC Carving Tetons Mesh",
								BufferGeometry: tetonsGeom,
								MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
									Name:                 "Stool CNC Carving Tetons Material",
									MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#b86b35"},
									Transparent:          opacity < 1.0,
									Opacity:              opacity,
								}).Stage(stool3dStage),
							}).Stage(stool3dStage))
						}
					}
				}
			}

			if checkedDiagram != nil && !checkedDiagram.IsHiddenCarvingTrunk3DShape {
				maxR := 0.0
				for _, p := range ghRes.SeatTopRing {
					if r := math.Hypot(p.X, p.Z); r > maxR {
						maxR = r
					}
				}
				for _, p := range ghRes.SeatBottomRing {
					if r := math.Hypot(p.X, p.Z); r > maxR {
						maxR = r
					}
				}
				if ghRes.LegBotContour != nil {
					for _, p := range ghRes.LegBotContour.Loop {
						if r := math.Hypot(p.X, p.Z); r > maxR {
							maxR = r
						}
					}
				}
				totalCarvedH := ghRes.StoolTopHeight + float64(stoolCount-1)*carvingPitchY
				addCNCTrunkEnvelopeWireframe(
					stool3dStage, canvas,
					maxR+roughBlankAllowanceMM,
					-roughBlankAllowanceMM,
					totalCarvedH+roughBlankAllowanceMM,
					stoolCount, ghRes.StoolTopHeight, carvingPitchY,
					math.Max(tubeRadius*0.55, 1.0), opacity,
				)
			}
		}
	} else if plant.StartArcShapeGrid != nil && len(plant.StartArcShapeGrid.StartArcShapes) > 0 {
		seatThickness := plant.StoolAbstract.RelativeSeatThickness * plant.RhombusSideLength
		seatBottomHeight := stoolTopHeight - seatThickness

		var rotSeatBottomPoints []*threejs.Vector3
		thetaOffset := growthVectorX / globalR

		for k := range radialRepetitions {
			baseThetaOffset := float64(k) * 2.0 * math.Pi / float64(radialRepetitions)
			totalThetaOffset := baseThetaOffset + thetaOffset

			for _, pt := range resampledBaseCurve.Points {
				origTheta := math.Atan2(pt.Z, pt.X)
				r := math.Hypot(pt.X, pt.Z)
				newTheta := origTheta + totalThetaOffset

				ptY := pt.Y + growthVectorY + torusHeight

				deltaYBottom := seatBottomHeight - ptY
				rProjBottom := r + deltaYBottom*math.Tan(projAngleRad)

				rotSeatBottomPoints = append(rotSeatBottomPoints, (&threejs.Vector3{
					Name: fmt.Sprintf("Rotated Seat Bottom Point k%d %.1f", k, newTheta*180.0/math.Pi),
					X:    rProjBottom * math.Cos(newTheta),
					Y:    seatBottomHeight,
					Z:    rProjBottom * math.Sin(newTheta),
				}).Stage(stool3dStage))
			}
		}

		// 10. Seat Bottom 2D Projected Curve on the horizontal stool seat bottom plane (from Base Torus)
		if checkedDiagram != nil && !checkedDiagram.IsHiddenSeatBottomCurveShape {
			seatBottomCurve := (&threejs.Curve{
				Name: "Stool Seat Bottom Curve",
			}).Stage(stool3dStage)

			for k := range radialRepetitions {
				baseThetaOffset := float64(k) * 2.0 * math.Pi / float64(radialRepetitions)

				for _, pt := range resampledBaseCurve.Points {
					origTheta := math.Atan2(pt.Z, pt.X)
					r := math.Hypot(pt.X, pt.Z)
					newTheta := origTheta + baseThetaOffset

					ptY := pt.Y + torusHeight
					deltaY := seatBottomHeight - ptY
					rProj := r + deltaY*math.Tan(projAngleRad)

					seatBottomCurve.Points = append(seatBottomCurve.Points, (&threejs.Vector3{
						Name: fmt.Sprintf("Seat Bottom Point k%d %.1f", k, newTheta*180.0/math.Pi),
						X:    rProj * math.Cos(newTheta),
						Y:    seatBottomHeight,
						Z:    rProj * math.Sin(newTheta),
					}).Stage(stool3dStage))
				}
			}

			numSegments := max(len(seatBottomCurve.Points), 2)

			sbGeom := (&threejs.TubeGeometry{
				Name:            "Stool Seat Bottom TubeGeom",
				Path:            seatBottomCurve,
				TubularSegments: numSegments,
				Radius:          tubeRadius,
				RadialSegments:  16,
				Closed:          true,
			}).Stage(stool3dStage)

			sbMesh := (&threejs.Mesh{
				Name: "Stool Seat Bottom Mesh",
				X:    0, Y: 0, Z: 0,
				TubeGeometry: sbGeom,
				MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
					Name:        "Stool Seat Bottom Material",
					Color:       "dodgerblue",
					Transparent: true,
					Opacity:     opacity,
				}).Stage(stool3dStage),
			}).Stage(stool3dStage)

			canvas.Meshs = append(canvas.Meshs, sbMesh)
		}

		// 11. Rotated Seat Bottom 2D Projected Curve (from Partially Rotated Torus)
		if checkedDiagram != nil && !checkedDiagram.IsHiddenRotatedSeatBottomCurveShape {
			rotSeatBottomCurve := (&threejs.Curve{
				Name:   "Stool Rotated Seat Bottom Curve",
				Points: rotSeatBottomPoints,
			}).Stage(stool3dStage)

			numSegments := max(len(rotSeatBottomCurve.Points), 2)

			rotSbGeom := (&threejs.TubeGeometry{
				Name:            "Stool Rotated Seat Bottom TubeGeom",
				Path:            rotSeatBottomCurve,
				TubularSegments: numSegments,
				Radius:          tubeRadius,
				RadialSegments:  16,
				Closed:          true,
			}).Stage(stool3dStage)

			rotSbMesh := (&threejs.Mesh{
				Name: "Stool Rotated Seat Bottom Mesh",
				X:    0, Y: 0, Z: 0,
				TubeGeometry: rotSbGeom,
				MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
					Name:        "Stool Rotated Seat Bottom Material",
					Color:       "coral",
					Transparent: true,
					Opacity:     opacity,
				}).Stage(stool3dStage),
			}).Stage(stool3dStage)

			canvas.Meshs = append(canvas.Meshs, rotSbMesh)
		}

		// 11b. 3D Seat Volume Mesh between Rotated Seat Top and Rotated Seat Bottom
		if checkedDiagram == nil || !checkedDiagram.IsHiddenSeat3DShape {
			seatGeom := buildSeatGeom(stool3dStage, "Stool Seat BufferGeometry", 0.0, 0.0, rotSeatTopPoints, rotSeatBottomPoints, stoolTopHeight, seatBottomHeight)
			if len(seatGeom.Faces) > 0 {
				seatMesh := (&threejs.Mesh{
					Name: "Stool Seat 3D Mesh",
					X:    0, Y: 0, Z: 0,
					BufferGeometry: seatGeom,
					MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
						Name:        "Stool Seat Material",
						Color:       "peru",
						Transparent: true,
						Opacity:     opacity,
					}).Stage(stool3dStage),
				}).Stage(stool3dStage)

				canvas.Meshs = append(canvas.Meshs, seatMesh)
			}
		}

		// Compute Eye geometry, transitions, and Bézier corners for first repetition (k=0)
		thetaOffset = growthVectorX / globalR
		eyeCriteria := plant.StoolAbstract.RelativeEyeSeparationCriteria * plant.RhombusSideLength * vertScale
		expectedRad := expectedDegrees * math.Pi / 180.0
		radInterval := 0.5 * math.Pi / 180.0
		dStep := globalR * radInterval
		if dStep <= 0 {
			dStep = 1.0
		}

		getYAtAngle := func(evalAngle float64) float64 {
			if len(resampledBaseCurve.Points) == 0 {
				return 0
			}
			for evalAngle < 0 {
				evalAngle += expectedRad
			}
			for evalAngle > expectedRad {
				evalAngle -= expectedRad
			}
			idx := max(int(math.Floor(evalAngle/radInterval)), 0)
			if idx >= len(resampledBaseCurve.Points)-1 {
				return resampledBaseCurve.Points[len(resampledBaseCurve.Points)-1].Y
			}
			t := (evalAngle - float64(idx)*radInterval) / radInterval
			y0 := resampledBaseCurve.Points[idx].Y
			y1 := resampledBaseCurve.Points[idx+1].Y
			return y0 + t*(y1-y0)
		}

		// Identify transitions into and out of eye regions
		numPts := len(resampledBaseCurve.Points)
		inEye := make([]bool, numPts)
		yBaseList := make([]float64, numPts)
		yRotList := make([]float64, numPts)

		for i, pt := range resampledBaseCurve.Points {
			alpha := targetAngles[i]
			yBaseList[i] = pt.Y + torusHeight
			yRotList[i] = getYAtAngle(alpha-thetaOffset) + growthVectorY + torusHeight
			dist := math.Abs(yBaseList[i] - yRotList[i])
			inEye[i] = (dist > eyeCriteria)
		}

		type point2D struct {
			U, Y float64
		}

		evalBezier := func(c0, c1, c2, c3 point2D, t float64) point2D {
			omt := 1.0 - t
			omt2 := omt * omt
			omt3 := omt2 * omt
			t2 := t * t
			t3 := t2 * t
			return point2D{
				U: omt3*c0.U + 3*omt2*t*c1.U + 3*omt*t2*c2.U + t3*c3.U,
				Y: omt3*c0.Y + 3*omt2*t*c1.Y + 3*omt*t2*c2.Y + t3*c3.Y,
			}
		}

		getBezierPoints := func(c0, c1, c2, c3 point2D, cornerName string) []*threejs.Vector3 {
			const numSub = 200
			pts := make([]point2D, numSub+1)
			cumLen := make([]float64, numSub+1)
			totalLen := 0.0
			pts[0] = c0
			cumLen[0] = 0.0

			for k := 1; k <= numSub; k++ {
				t := float64(k) / float64(numSub)
				pts[k] = evalBezier(c0, c1, c2, c3, t)
				du := pts[k].U - pts[k-1].U
				dy := pts[k].Y - pts[k-1].Y
				totalLen += math.Hypot(du, dy)
				cumLen[k] = totalLen
			}

			n := max(int(math.Round(totalLen/dStep)), 2)

			var result []*threejs.Vector3
			for j := 1; j < n; j++ {
				targetDist := float64(j) * (totalLen / float64(n))
				searchIdx := sort.SearchFloat64s(cumLen, targetDist)
				if searchIdx <= 0 {
					searchIdx = 1
				}
				if searchIdx > numSub {
					searchIdx = numSub
				}
				segL := cumLen[searchIdx] - cumLen[searchIdx-1]
				segT := 0.0
				if segL > 0 {
					segT = (targetDist - cumLen[searchIdx-1]) / segL
				}
				uVal := pts[searchIdx-1].U + segT*(pts[searchIdx].U-pts[searchIdx-1].U)
				yVal := pts[searchIdx-1].Y + segT*(pts[searchIdx].Y-pts[searchIdx-1].Y)

				theta := uVal / globalR
				x := globalR * math.Cos(theta)
				z := globalR * math.Sin(theta)

				result = append(result, (&threejs.Vector3{
					Name: fmt.Sprintf("%s Bezier Point %d/%.1f", cornerName, j, theta*180.0/math.Pi),
					X:    x,
					Y:    yVal,
					Z:    z,
				}).Stage(stool3dStage))
			}
			return result
		}

		normalize2D := func(du, dy float64, defU, defY float64) (float64, float64) {
			lenV := math.Hypot(du, dy)
			if lenV > 1e-7 {
				return du / lenV, dy / lenV
			}
			return defU, defY
		}

		controlStrength := plant.StoolAbstract.RelativeEyeCornerControlVectorStrength
		if controlStrength <= 0.0 {
			controlStrength = 0.55
		}

		// Find eye segment endpoints
		iStart := -1
		iEnd := -1
		for i := range numPts {
			if inEye[i] {
				if iStart == -1 {
					iStart = i
				}
				iEnd = i
			}
		}

		var leftCornerPts []*threejs.Vector3
		var rightCornerPts []*threejs.Vector3

		if iStart != -1 && iEnd != -1 {
			// Left corner (connects Top -> Bottom at iStart)
			{
				i0 := iStart
				i1 := iStart + 1
				if i1 >= numPts {
					i1 = i0
				}

				pTop0 := point2D{U: targetAngles[i0] * globalR, Y: yRotList[i0]}
				pTop1 := point2D{U: targetAngles[i1] * globalR, Y: yRotList[i1]}
				tTopExitU, tTopExitY := normalize2D(pTop0.U-pTop1.U, pTop0.Y-pTop1.Y, -1.0, 0.0)

				pBottom0 := point2D{U: targetAngles[i0] * globalR, Y: yBaseList[i0]}
				pBottom1 := point2D{U: targetAngles[i1] * globalR, Y: yBaseList[i1]}
				tBottomEnterU, tBottomEnterY := normalize2D(pBottom1.U-pBottom0.U, pBottom1.Y-pBottom0.Y, 1.0, 0.0)

				c0 := pTop0
				c3 := pBottom0
				chord := math.Abs(c3.Y - c0.Y)
				handleLen := controlStrength * chord

				c1 := point2D{U: c0.U + handleLen*tTopExitU, Y: c0.Y + handleLen*tTopExitY}
				c2 := point2D{U: c3.U - handleLen*tBottomEnterU, Y: c3.Y - handleLen*tBottomEnterY}

				leftCornerPts = getBezierPoints(c0, c1, c2, c3, "Left Corner")
			}

			// Right corner (connects Bottom -> Top at iEnd)
			{
				i0 := iEnd
				i1 := max(iEnd-1, 0)

				pBottom0 := point2D{U: targetAngles[i0] * globalR, Y: yBaseList[i0]}
				pBottom1 := point2D{U: targetAngles[i1] * globalR, Y: yBaseList[i1]}
				tBottomExitU, tBottomExitY := normalize2D(pBottom0.U-pBottom1.U, pBottom0.Y-pBottom1.Y, 1.0, 0.0)

				pTop0 := point2D{U: targetAngles[i0] * globalR, Y: yRotList[i0]}
				pTop1 := point2D{U: targetAngles[i1] * globalR, Y: yRotList[i1]}
				tTopEnterU, tTopEnterY := normalize2D(pTop1.U-pTop0.U, pTop1.Y-pTop0.Y, -1.0, 0.0)

				c0 := pBottom0
				c3 := pTop0
				chord := math.Abs(c3.Y - c0.Y)
				handleLen := controlStrength * chord

				c1 := point2D{U: c0.U + handleLen*tBottomExitU, Y: c0.Y + handleLen*tBottomExitY}
				c2 := point2D{U: c3.U - handleLen*tTopEnterU, Y: c3.Y - handleLen*tTopEnterY}

				rightCornerPts = getBezierPoints(c0, c1, c2, c3, "Right Corner")
			}
		}

		// 14. Add 3D Eye Sampled Points visualization for first repetition if toggled on
		if checkedDiagram != nil && !checkedDiagram.IsHiddenEyeSampledPoints3DShape {
			var eyePoints []*threejs.Vector3
			for i, inE := range inEye {
				if inE {
					alpha := targetAngles[i]
					x := globalR * math.Cos(alpha)
					z := globalR * math.Sin(alpha)

					eyePoints = append(eyePoints, (&threejs.Vector3{
						Name: fmt.Sprintf("Eye Base Point %.1f", alpha*180.0/math.Pi),
						X:    x,
						Y:    yBaseList[i],
						Z:    z,
					}).Stage(stool3dStage))

					eyePoints = append(eyePoints, (&threejs.Vector3{
						Name: fmt.Sprintf("Eye Rotated Point %.1f", alpha*180.0/math.Pi),
						X:    x,
						Y:    yRotList[i],
						Z:    z,
					}).Stage(stool3dStage))
				}
			}
			cylinder.AddPointSpheres(stool3dStage, eyePoints, "magenta", canvas, "Stool Eye Sampled", 0, 0)
		}

		// 15. Render 3D Eye Corners Sampled Points
		if checkedDiagram != nil && !checkedDiagram.IsHiddenEyeCornersSampledPoints3DShape {
			var cornerPoints []*threejs.Vector3
			cornerPoints = append(cornerPoints, leftCornerPts...)
			cornerPoints = append(cornerPoints, rightCornerPts...)
			cylinder.AddPointSpheres(stool3dStage, cornerPoints, "cyan", canvas, "Stool Eye Corners Sampled", 0, 0)
		}

		var eye3DPoints []*threejs.Vector3
		if iStart != -1 && iEnd != -1 {
			// A. Bottom curve: from iStart to iEnd
			for i := iStart; i <= iEnd; i++ {
				alpha := targetAngles[i]
				x := globalR * math.Cos(alpha)
				z := globalR * math.Sin(alpha)
				eye3DPoints = append(eye3DPoints, (&threejs.Vector3{
					Name: fmt.Sprintf("Eye Loop Bottom %.1f", alpha*180.0/math.Pi),
					X:    x,
					Y:    yBaseList[i],
					Z:    z,
				}).Stage(stool3dStage))
			}

			// B. Right corner Bézier: Bottom -> Top
			eye3DPoints = append(eye3DPoints, rightCornerPts...)

			// C. Top curve: from iEnd down to iStart (reversed)
			for i := iEnd; i >= iStart; i-- {
				alpha := targetAngles[i]
				x := globalR * math.Cos(alpha)
				z := globalR * math.Sin(alpha)
				eye3DPoints = append(eye3DPoints, (&threejs.Vector3{
					Name: fmt.Sprintf("Eye Loop Top %.1f", alpha*180.0/math.Pi),
					X:    x,
					Y:    yRotList[i],
					Z:    z,
				}).Stage(stool3dStage))
			}

			// D. Left corner Bézier: Top -> Bottom
			eye3DPoints = append(eye3DPoints, leftCornerPts...)
		}

		// 16. Add 3D Eye (Continuous interpolated closed tube)
		if checkedDiagram == nil || !checkedDiagram.IsHiddenEye3DShape {
			if len(eye3DPoints) > 0 {
				eyeLoopCurve := (&threejs.Curve{
					Name:   "Stool Eye Continuous Loop Curve",
					Points: eye3DPoints,
				}).Stage(stool3dStage)

				numSegments := max(len(eyeLoopCurve.Points), 2)

				eyeGeom := (&threejs.TubeGeometry{
					Name:            "Stool Eye TubeGeom",
					Path:            eyeLoopCurve,
					TubularSegments: numSegments,
					Radius:          tubeRadius,
					RadialSegments:  16,
					Closed:          true,
				}).Stage(stool3dStage)

				eyeMesh := (&threejs.Mesh{
					Name: "Stool Eye Mesh",
					X:    0, Y: 0, Z: 0,
					TubeGeometry: eyeGeom,
					MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
						Name:        "Stool Eye Material",
						Color:       "deeppink",
						Transparent: true,
						Opacity:     opacity,
					}).Stage(stool3dStage),
				}).Stage(stool3dStage)

				canvas.Meshs = append(canvas.Meshs, eyeMesh)
			}
		}

		var projSeatBottomEyePoints []*threejs.Vector3
		var projStoolBottomEyePoints []*threejs.Vector3

		if len(eye3DPoints) > 0 {
			stoolBottomHeight := 0.0
			for _, pt := range eye3DPoints {
				origTheta := math.Atan2(pt.Z, pt.X)
				r := math.Hypot(pt.X, pt.Z)

				// Seat Bottom projection
				deltaYSB := seatBottomHeight - pt.Y
				rProjSB := r + deltaYSB*math.Tan(projAngleRad)
				projSeatBottomEyePoints = append(projSeatBottomEyePoints, (&threejs.Vector3{
					Name: fmt.Sprintf("Seat Bottom Eye Point %.1f", origTheta*180.0/math.Pi),
					X:    rProjSB * math.Cos(origTheta),
					Y:    seatBottomHeight,
					Z:    rProjSB * math.Sin(origTheta),
				}).Stage(stool3dStage))

				// Stool Bottom projection
				deltaYStool := stoolBottomHeight - pt.Y
				rProjStool := r + deltaYStool*math.Tan(projAngleRad)
				projStoolBottomEyePoints = append(projStoolBottomEyePoints, (&threejs.Vector3{
					Name: fmt.Sprintf("Stool Bottom Eye Point %.1f", origTheta*180.0/math.Pi),
					X:    rProjStool * math.Cos(origTheta),
					Y:    stoolBottomHeight,
					Z:    rProjStool * math.Sin(origTheta),
				}).Stage(stool3dStage))
			}
		}

		// 17. Seat Bottom Eye 2D Projected Curve on horizontal seat bottom plane
		if checkedDiagram != nil && !checkedDiagram.IsHiddenEyeSeatBottomCurveShape {
			if len(projSeatBottomEyePoints) > 0 {
				numSegments := max(len(projSeatBottomEyePoints), 2)

				for k := range radialRepetitions {
					rotAngle := float64(k) * 2.0 * math.Pi / float64(radialRepetitions)
					cosRot := math.Cos(rotAngle)
					sinRot := math.Sin(rotAngle)

					projSeatBottomCurve := (&threejs.Curve{
						Name: fmt.Sprintf("Stool Seat Bottom Eye Curve k%d", k),
					}).Stage(stool3dStage)

					for _, pt := range projSeatBottomEyePoints {
						rx := pt.X*cosRot - pt.Z*sinRot
						rz := pt.X*sinRot + pt.Z*cosRot
						projSeatBottomCurve.Points = append(projSeatBottomCurve.Points, (&threejs.Vector3{
							Name: fmt.Sprintf("Seat Bottom Eye Point k%d", k),
							X:    rx,
							Y:    pt.Y,
							Z:    rz,
						}).Stage(stool3dStage))
					}

					sbEyeGeom := (&threejs.TubeGeometry{
						Name:            fmt.Sprintf("Stool Seat Bottom Eye TubeGeom k%d", k),
						Path:            projSeatBottomCurve,
						TubularSegments: numSegments,
						Radius:          tubeRadius,
						RadialSegments:  16,
						Closed:          true,
					}).Stage(stool3dStage)

					sbEyeMesh := (&threejs.Mesh{
						Name: fmt.Sprintf("Stool Seat Bottom Eye Mesh k%d", k),
						X:    0, Y: 0, Z: 0,
						TubeGeometry: sbEyeGeom,
						MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
							Name:        fmt.Sprintf("Stool Seat Bottom Eye Material k%d", k),
							Color:       "mediumvioletred",
							Transparent: true,
							Opacity:     opacity,
						}).Stage(stool3dStage),
					}).Stage(stool3dStage)

					canvas.Meshs = append(canvas.Meshs, sbEyeMesh)
				}
			}
		}

		// 18. Stool Bottom Eye 2D Projected Curve on horizontal stool bottom / floor plane (Y = 0)
		if checkedDiagram != nil && !checkedDiagram.IsHiddenEyeStoolBottomCurveShape {
			if len(projStoolBottomEyePoints) > 0 {
				numSegments := max(len(projStoolBottomEyePoints), 2)

				for k := range radialRepetitions {
					rotAngle := float64(k) * 2.0 * math.Pi / float64(radialRepetitions)
					cosRot := math.Cos(rotAngle)
					sinRot := math.Sin(rotAngle)

					projStoolBottomCurve := (&threejs.Curve{
						Name: fmt.Sprintf("Stool Bottom Eye Curve k%d", k),
					}).Stage(stool3dStage)

					for _, pt := range projStoolBottomEyePoints {
						rx := pt.X*cosRot - pt.Z*sinRot
						rz := pt.X*sinRot + pt.Z*cosRot
						projStoolBottomCurve.Points = append(projStoolBottomCurve.Points, (&threejs.Vector3{
							Name: fmt.Sprintf("Stool Bottom Eye Point k%d", k),
							X:    rx,
							Y:    pt.Y,
							Z:    rz,
						}).Stage(stool3dStage))
					}

					stoolBottomEyeGeom := (&threejs.TubeGeometry{
						Name:            fmt.Sprintf("Stool Bottom Eye TubeGeom k%d", k),
						Path:            projStoolBottomCurve,
						TubularSegments: numSegments,
						Radius:          tubeRadius,
						RadialSegments:  16,
						Closed:          true,
					}).Stage(stool3dStage)

					stoolBottomEyeMesh := (&threejs.Mesh{
						Name: fmt.Sprintf("Stool Bottom Eye Mesh k%d", k),
						X:    0, Y: 0, Z: 0,
						TubeGeometry: stoolBottomEyeGeom,
						MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
							Name:        fmt.Sprintf("Stool Bottom Eye Material k%d", k),
							Color:       "darkviolet",
							Transparent: true,
							Opacity:     opacity,
						}).Stage(stool3dStage),
					}).Stage(stool3dStage)

					canvas.Meshs = append(canvas.Meshs, stoolBottomEyeMesh)
				}
			}
		}

		// 19. 3D Eye Volume Mesh between Seat Bottom Eye Curve and Stool Bottom Eye Curve (repeated across radialRepetitions)
		if checkedDiagram == nil || !checkedDiagram.IsHiddenEyeVolume3DShape {
			if len(projSeatBottomEyePoints) >= 3 && len(projSeatBottomEyePoints) == len(projStoolBottomEyePoints) {
				M := len(projSeatBottomEyePoints)

				for k := range radialRepetitions {
					rotAngle := float64(k) * 2.0 * math.Pi / float64(radialRepetitions)
					cosRot := math.Cos(rotAngle)
					sinRot := math.Sin(rotAngle)

					eyeVolGeom := (&threejs.BufferGeometry{
						Name: fmt.Sprintf("Stool Eye Volume BufferGeometry k%d", k),
					}).Stage(stool3dStage)

					var sumTopX, sumTopZ, sumBottomX, sumBottomZ float64
					for i := range M {
						origTop := projSeatBottomEyePoints[i]
						rx := origTop.X*cosRot - origTop.Z*sinRot
						rz := origTop.X*sinRot + origTop.Z*cosRot
						topV := (&threejs.Vector3{
							Name: fmt.Sprintf("Eye Top V k%d %d", k, i),
							X:    rx,
							Y:    origTop.Y,
							Z:    rz,
						}).Stage(stool3dStage)
						eyeVolGeom.Vertices = append(eyeVolGeom.Vertices, topV)
						sumTopX += topV.X
						sumTopZ += topV.Z
					}

					for i := range M {
						origBot := projStoolBottomEyePoints[i]
						rx := origBot.X*cosRot - origBot.Z*sinRot
						rz := origBot.X*sinRot + origBot.Z*cosRot
						botV := (&threejs.Vector3{
							Name: fmt.Sprintf("Eye Bottom V k%d %d", k, i),
							X:    rx,
							Y:    origBot.Y,
							Z:    rz,
						}).Stage(stool3dStage)
						eyeVolGeom.Vertices = append(eyeVolGeom.Vertices, botV)
						sumBottomX += botV.X
						sumBottomZ += botV.Z
					}

					topCenterIdx := len(eyeVolGeom.Vertices)
					topCenterV := (&threejs.Vector3{
						Name: fmt.Sprintf("Eye Top Center k%d", k),
						X:    sumTopX / float64(M),
						Y:    seatBottomHeight,
						Z:    sumTopZ / float64(M),
					}).Stage(stool3dStage)
					eyeVolGeom.Vertices = append(eyeVolGeom.Vertices, topCenterV)

					botCenterIdx := len(eyeVolGeom.Vertices)
					botCenterV := (&threejs.Vector3{
						Name: fmt.Sprintf("Eye Bottom Center k%d", k),
						X:    sumBottomX / float64(M),
						Y:    0.0,
						Z:    sumBottomZ / float64(M),
					}).Stage(stool3dStage)
					eyeVolGeom.Vertices = append(eyeVolGeom.Vertices, botCenterV)

					// 1. Top face (facing +Y): (topCenter, nextI, i)
					for i := range M {
						nextI := (i + 1) % M
						eyeVolGeom.Faces = append(eyeVolGeom.Faces, (&threejs.Triangle{
							Name: fmt.Sprintf("Eye Top Face k%d %d", k, i),
							V1:   topCenterIdx,
							V2:   nextI,
							V3:   i,
						}).Stage(stool3dStage))
					}

					// 2. Bottom face (facing -Y): (botCenter, botI, botNextI)
					for i := range M {
						nextI := (i + 1) % M
						botI := M + i
						botNextI := M + nextI
						eyeVolGeom.Faces = append(eyeVolGeom.Faces, (&threejs.Triangle{
							Name: fmt.Sprintf("Eye Bottom Face k%d %d", k, i),
							V1:   botCenterIdx,
							V2:   botI,
							V3:   botNextI,
						}).Stage(stool3dStage))
					}

					// 3. Side wall quads between Top and Bottom:
					for i := range M {
						nextI := (i + 1) % M
						topI := i
						topNextI := nextI
						botI := M + i
						botNextI := M + nextI

						// Triangle 1: (botI, topI, topNextI)
						eyeVolGeom.Faces = append(eyeVolGeom.Faces, (&threejs.Triangle{
							Name: fmt.Sprintf("Eye Wall T1 k%d %d", k, i),
							V1:   botI,
							V2:   topI,
							V3:   topNextI,
						}).Stage(stool3dStage))

						// Triangle 2: (botI, topNextI, botNextI)
						eyeVolGeom.Faces = append(eyeVolGeom.Faces, (&threejs.Triangle{
							Name: fmt.Sprintf("Eye Wall T2 k%d %d", k, i),
							V1:   botI,
							V2:   topNextI,
							V3:   botNextI,
						}).Stage(stool3dStage))
					}

					eyeVolMesh := (&threejs.Mesh{
						Name: fmt.Sprintf("Stool Eye Volume 3D Mesh k%d", k),
						X:    0, Y: 0, Z: 0,
						BufferGeometry: eyeVolGeom,
						MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
							Name:        fmt.Sprintf("Stool Eye Volume Material k%d", k),
							Color:       "mediumorchid",
							Transparent: true,
							Opacity:     opacity,
						}).Stage(stool3dStage),
					}).Stage(stool3dStage)

					canvas.Meshs = append(canvas.Meshs, eyeVolMesh)
				}
			}
		}

		buildSeatAndLegsGeomLocal := func(geomName string, deltaTheta float64, deltaY float64) *threejs.BufferGeometry {
			return buildSeatAndLegsGeom(stool3dStage, geomName, deltaTheta, deltaY, rotSeatTopPoints, rotSeatBottomPoints, stoolTopHeight, seatBottomHeight, projSeatBottomEyePoints, projStoolBottomEyePoints, radialRepetitions)
		}

		// 20. 3D Seat and Legs (Union of seat and all legs)
		if checkedDiagram == nil || !checkedDiagram.IsHiddenSeatAndLegs3DShape {
			seatAndLegsGeom := buildSeatAndLegsGeomLocal("Stool Seat and Legs", 0.0, 0.0)
			if len(seatAndLegsGeom.Faces) > 0 {
				seatAndLegsMesh := (&threejs.Mesh{
					Name: "Stool Seat and Legs Mesh",
					X:    0, Y: 0, Z: 0,
					BufferGeometry: seatAndLegsGeom,
					MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
						Name:        "Stool Seat and Legs Material",
						Color:       "saddlebrown",
						Transparent: true,
						Opacity:     opacity,
					}).Stage(stool3dStage),
				}).Stage(stool3dStage)

				canvas.Meshs = append(canvas.Meshs, seatAndLegsMesh)
			}
		}

		// 21. 3D Rotated Seat and Legs (Stacked across StackHeight with CNC carving separation)
		stoolCount := max(plant.StackHeight, 1)
		carvingGapY := math.Max(0.0, plant.StoolAbstract.CarvingSeparationRatio) * seatThickness
		dryPitchY := math.Max(growthVectorY, seatThickness)
		carvingPitchY := dryPitchY + carvingGapY
		dThetaStep := growthVectorX / globalR

		if checkedDiagram != nil && !checkedDiagram.IsHiddenRotatedSeatAndLegs3DShape {
			for s := 1; s < stoolCount; s++ {
				rotSeatAndLegsGeom := buildSeatAndLegsGeomLocal(
					fmt.Sprintf("Stool Rotated Seat and Legs %d", s),
					float64(s)*dThetaStep,
					float64(s)*carvingPitchY,
				)
				if len(rotSeatAndLegsGeom.Faces) > 0 {
					col := "darkgoldenrod"
					if s%2 == 0 {
						col = "peru"
					}
					rotSeatAndLegsMesh := (&threejs.Mesh{
						Name:           fmt.Sprintf("Stool Rotated Seat and Legs Mesh %d", s),
						X:              0,
						Y:              0,
						Z:              0,
						BufferGeometry: rotSeatAndLegsGeom,
						MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
							Name:        fmt.Sprintf("Stool Rotated Seat and Legs Material %d", s),
							Color:       col,
							Transparent: true,
							Opacity:     opacity,
						}).Stage(stool3dStage),
					}).Stage(stool3dStage)

					canvas.Meshs = append(canvas.Meshs, rotSeatAndLegsMesh)
				}
			}
		}

		if (checkedDiagram == nil || !checkedDiagram.IsHiddenCarvingTetons3DShape) &&
			stoolCount >= 2 && plant.StoolAbstract.HasCarvingTetons && carvingGapY > 1e-4 {
			vecsToDedup := func(vs []*threejs.Vector3) []pt2D {
				raw := make([]pt2D, len(vs))
				for i, v := range vs {
					raw[i] = pt2D{X: v.X, Z: v.Z}
				}
				return dedupClosedLoopXZ(raw)
			}
			topR0 := vecsToDedup(rotSeatTopPoints)
			botR0 := vecsToDedup(rotSeatBottomPoints)
			legR0 := vecsToDedup(projSeatBottomEyePoints)
			if ctr0, rad, ok := computeTetonBaseCenterAndRadius(
				topR0, botR0, legR0,
				radialRepetitions, dThetaStep, seatThickness,
				plant.StoolAbstract.TetonDiameterRatio, false,
			); ok {
				tetonsGeom := (&threejs.BufferGeometry{Name: "Stool CNC Carving Tetons Geom"}).Stage(stool3dStage)
				for s := range stoolCount - 1 {
					yBot := stoolTopHeight + float64(s)*carvingPitchY
					yTop := seatBottomHeight + float64(s+1)*carvingPitchY
					for k := range radialRepetitions {
						ang := float64(k)*2.0*math.Pi/float64(radialRepetitions) + float64(s)*dThetaStep
						holeCCW := makeTetonCircleCCWUV(rotPt2D(ctr0, ang), rad, cncTetonCircleSegments)
						appendTetonCylinder(
							stool3dStage, tetonsGeom,
							fmt.Sprintf("Stool Teton s%d k%d", s, k),
							holeCCW, yBot, yTop, true,
						)
					}
				}
				if len(tetonsGeom.Faces) > 0 {
					canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
						Name:           "Stool CNC Carving Tetons Mesh",
						BufferGeometry: tetonsGeom,
						MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
							Name:        "Stool CNC Carving Tetons Material",
							Color:       "#b86b35",
							Transparent: true,
							Opacity:     opacity,
						}).Stage(stool3dStage),
					}).Stage(stool3dStage))
				}
			}
		}

		if checkedDiagram != nil && !checkedDiagram.IsHiddenCarvingTrunk3DShape {
			maxR := globalR
			for _, v := range rotSeatTopPoints {
				if r := math.Hypot(v.X, v.Z); r > maxR {
					maxR = r
				}
			}
			for _, v := range projStoolBottomEyePoints {
				if r := math.Hypot(v.X, v.Z); r > maxR {
					maxR = r
				}
			}
			totalCarvedH := stoolTopHeight + float64(stoolCount-1)*carvingPitchY
			addCNCTrunkEnvelopeWireframe(
				stool3dStage, canvas,
				maxR+roughBlankAllowanceMM,
				-roughBlankAllowanceMM,
				totalCarvedH+roughBlankAllowanceMM,
				stoolCount, stoolTopHeight, carvingPitchY,
				math.Max(tubeRadius*0.55, 1.0), opacity,
			)
		}
	}

	if checkedDiagram == nil || !checkedDiagram.IsHiddenTiledFloor3DShape {
		cylinder.AddFloorTiles(stool3dStage, canvas, globalR, floorMinY)
	}

	stool3dStage.Commit()
}

func addCNCTrunkEnvelopeWireframe(
	stage *threejs.Stage,
	canvas *threejs.Canvas,
	trunkRadius float64,
	yMin float64,
	yMax float64,
	stoolCount int,
	stoolTopH float64,
	carvingPitchY float64,
	wireRadius float64,
	opacity float64,
) {
	if trunkRadius <= 1.0 || yMax <= yMin+1.0 {
		return
	}
	mat := (&threejs.MeshPhysicalMaterial{
		Name:                 "Stool CNC Raw Trunk Wire Material",
		MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#8b5a2b"},
		Transparent:          true,
		Opacity:              math.Min(opacity, 0.72),
	}).Stage(stage)

	addCircleRing := func(yLevel float64, tag string, rTube float64) {
		const ringSegs = 64
		crv := (&threejs.Curve{Name: fmt.Sprintf("Stool CNC Trunk Ring %s", tag)}).Stage(stage)
		for i := range ringSegs {
			ang := float64(i) * 2.0 * math.Pi / float64(ringSegs)
			crv.Points = append(crv.Points, (&threejs.Vector3{
				Name: fmt.Sprintf("Stool CNC Trunk Ring %s Pt %d", tag, i),
				X:    trunkRadius * math.Cos(ang),
				Y:    yLevel,
				Z:    trunkRadius * math.Sin(ang),
			}).Stage(stage))
		}
		tg := (&threejs.TubeGeometry{
			Name:            fmt.Sprintf("Stool CNC Trunk Ring %s TubeGeom", tag),
			Path:            crv,
			TubularSegments: ringSegs,
			Radius:          rTube,
			RadialSegments:  8,
			Closed:          true,
		}).Stage(stage)
		canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
			Name:                 fmt.Sprintf("Stool CNC Trunk Ring %s Mesh", tag),
			TubeGeometry:         tg,
			MeshPhysicalMaterial: mat,
		}).Stage(stage))
	}

	addCircleRing(yMin, "Bottom", wireRadius)
	addCircleRing(yMax, "Top", wireRadius)
	for s := range stoolCount - 1 {
		yCut := stoolTopH + float64(s)*carvingPitchY
		if yCut > yMin+2.0 && yCut < yMax-2.0 {
			addCircleRing(yCut, fmt.Sprintf("Cut_%d", s+1), wireRadius*0.65)
		}
	}

	const meridians = 12
	for m := range meridians {
		ang := float64(m) * 2.0 * math.Pi / float64(meridians)
		px := trunkRadius * math.Cos(ang)
		pz := trunkRadius * math.Sin(ang)
		crv := (&threejs.Curve{
			Name: fmt.Sprintf("Stool CNC Trunk Meridian %d", m),
			Points: []*threejs.Vector3{
				(&threejs.Vector3{Name: fmt.Sprintf("Stool CNC Trunk Meridian Bot %d", m), X: px, Y: yMin, Z: pz}).Stage(stage),
				(&threejs.Vector3{Name: fmt.Sprintf("Stool CNC Trunk Meridian Top %d", m), X: px, Y: yMax, Z: pz}).Stage(stage),
			},
		}).Stage(stage)
		tg := (&threejs.TubeGeometry{
			Name:            fmt.Sprintf("Stool CNC Trunk Meridian %d TubeGeom", m),
			Path:            crv,
			TubularSegments: 2,
			Radius:          wireRadius * 0.7,
			RadialSegments:  8,
			Closed:          false,
		}).Stage(stage)
		canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
			Name:                 fmt.Sprintf("Stool CNC Trunk Meridian %d Mesh", m),
			TubeGeometry:         tg,
			MeshPhysicalMaterial: mat,
		}).Stage(stage))
	}
}
