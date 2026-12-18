package models

import (
	"fmt"

	abstract_stool "github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/stool"
)

// enforceDefaultValues enforce defaut values when there are not suitable
func (stager *Stager) enforceDefaultValues() (needCommit bool) {
	const (
		defaultBoxWidth  = 250.0
		defaultBoxHeigth = 70.0
	)

	root := stager.getRootLibrary()
	if root.NbPixPerCharacter == 0 {
		root.NbPixPerCharacter = 8
		needCommit = true

		stager.logAndNotify(
			fmt.Sprintf("Root: setting nbPixPerCharacter to %f", root.NbPixPerCharacter))
	}

	for _, lib := range stager.stage.GetInstancesSorted[*Library]() {
		normalized := NormalizeRenderingPrecision(lib.RenderingPrecision)
		if lib.RenderingPrecision != normalized {
			lib.RenderingPrecision = normalized
			needCommit = true
			stager.logAndNotify(fmt.Sprintf("Library %s: default RenderingPrecision set to %s", lib.Name, normalized))
		}
		for _, sub := range lib.SubLibraries {
			if sub != nil {
				sub.SetOwningLibrary(lib)
			}
		}
		for _, p := range lib.Plants {
			if p != nil {
				p.SetOwningLibrary(lib)
			}
		}
	}

	for _, plant := range stager.stage.GetInstancesSorted[*PlantAbstract]() {
		if plant.N == 0 {
			needCommit = true
			plant.N = 1
			stager.logAndNotify(fmt.Sprintf("Plant %s: default N set to 1", plant.Name))
		}
		if plant.M == 0 {
			needCommit = true
			plant.M = 1
			stager.logAndNotify(fmt.Sprintf("Plant %s: default M set to 1", plant.Name))
		}
		if plant.RhombusInsideAngle == 0.0 {
			needCommit = true
			plant.RhombusInsideAngle = 65.0
			stager.logAndNotify(fmt.Sprintf("Plant %s: default RhombusInsideAngle set to 65.0", plant.Name))
		}
		if plant.PlantType == "" {
			needCommit = true
			plant.PlantType = Plant
			stager.logAndNotify(fmt.Sprintf("Plant %s: default PlantType set to Plant", plant.Name))
		}
		if plant.RhombusSideLength == 0.0 {
			needCommit = true
			plant.RhombusSideLength = 100.0
			stager.logAndNotify(fmt.Sprintf("Plant %s: default RhombusSideLength set to 100.0", plant.Name))
		}
		if plant.StackHeight == 0 {
			needCommit = true
			plant.StackHeight = 1
			stager.logAndNotify(fmt.Sprintf("Plant %s: default StackHeight set to 1", plant.Name))
		}
		if plant.Name == "" {
			needCommit = true
			plant.Name = "New Plant"
			stager.logAndNotify("Plant: empty name set to 'New Plant'")
		}
		if vase := plant.TubeVaseAbstract; vase != nil {
			if vase.RelativeVerticalThickness == 0.0 {
				needCommit = true
				vase.RelativeVerticalThickness = 0.1
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default RelativeVerticalThickness set to 0.1", plant.Name))
			}
			if vase.VerticalThicknessRandomSeed <= 0 {
				needCommit = true
				vase.VerticalThicknessRandomSeed = DefaultTubeVaseVerticalThicknessRandomSeed
				if vase.VerticalThicknessVariation <= 0.0 {
					vase.VerticalThicknessVariation = DefaultTubeVaseVerticalThicknessVariation
				}
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default VerticalThicknessRandomSeed set to %d", plant.Name, DefaultTubeVaseVerticalThicknessRandomSeed))
			}
			if vase.VerticalThicknessVariation < 0.0 {
				needCommit = true
				vase.VerticalThicknessVariation = 0.0
			} else if vase.VerticalThicknessVariation > 1.0 {
				needCommit = true
				vase.VerticalThicknessVariation = 1.0
			}
			if vase.RadialRepetitions < 1 {
				needCommit = true
				vase.RadialRepetitions = 1
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default RadialRepetitions set to 1", plant.Name))
			}
			if vase.NbStepP1P2 <= 0 {
				needCommit = true
				vase.NbStepP1P2 = 10
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default NbStepP1P2 set to 10", plant.Name))
			}
			if vase.WidthKey == 0.0 {
				needCommit = true
				vase.WidthKey = 30.0
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default WidthKey set to 30.0", plant.Name))
			}
			if vase.HeightKey == 0.0 {
				needCommit = true
				vase.HeightKey = 50.0
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default HeightKey set to 50.0", plant.Name))
			}
			if vase.RelativeKeySize == 0.0 {
				needCommit = true
				vase.RelativeKeySize = 0.20
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default RelativeKeySize set to 0.20", plant.Name))
			}
			if vase.MovieNbFrames <= 0 {
				needCommit = true
				vase.MovieNbFrames = 1000
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default MovieNbFrames set to 1000", plant.Name))
			}
			if vase.BulbousEndAngle == 0.0 {
				needCommit = true
				vase.BulbousEndAngle = 30.0
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default BulbousEndAngle set to 30.0", plant.Name))
			}
			if vase.ColorCombination < 1 || vase.ColorCombination > 10 {
				needCommit = true
				vase.ColorCombination = 1
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default ColorCombination set to 1", plant.Name))
			}
			if vase.VoidLampIntensity <= 0.0 {
				needCommit = true
				vase.VoidLampIntensity = DefaultTubeVaseVoidLampIntensity
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default VoidLampIntensity set to %.2f", plant.Name, DefaultTubeVaseVoidLampIntensity))
			}
			if vase.VoidLampDiameter <= 0.0 {
				needCommit = true
				vase.VoidLampDiameter = DefaultTubeVaseVoidLampDiameter
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default VoidLampDiameter set to %.2f", plant.Name, DefaultTubeVaseVoidLampDiameter))
			}
			if vase.WallCurvature > 0.0 {
				needCommit = true
				vase.WallCurvature = 0.0
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: clamped WallCurvature to 0.0", plant.Name))
			}
			if vase.LipHeight <= 0.0 {
				needCommit = true
				vase.LipHeight = DefaultVaseTrapezeLipExtraRatio
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default LipHeight set to %.3f", plant.Name, DefaultVaseTrapezeLipExtraRatio))
			}
			if vase.LipWidth <= 0.0 {
				needCommit = true
				vase.LipWidth = 0.12
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default LipWidth set to 0.12", plant.Name))
			}
			if vase.DrainageHoleRadius <= 0.0 {
				needCommit = true
				vase.DrainageHoleRadius = DefaultVaseTrapezeDrainageHoleRadiusRatio
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default DrainageHoleRadius set to %.3f", plant.Name, DefaultVaseTrapezeDrainageHoleRadiusRatio))
			}
			if vase.FootRimHeight <= 0.0 {
				needCommit = true
				vase.FootRimHeight = DefaultVaseTrapezeFootRimHeightRatio
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default FootRimHeight set to %.3f", plant.Name, DefaultVaseTrapezeFootRimHeightRatio))
			}
			if vase.FootRimWidth <= 0.0 {
				needCommit = true
				vase.FootRimWidth = DefaultVaseTrapezeFootRimWidthRatio
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default FootRimWidth set to %.3f", plant.Name, DefaultVaseTrapezeFootRimWidthRatio))
			}
			// LinkCrossSectionDiameter is an absolute mm value (legacy relative strut diameters were < 0.2).
			if vase.LinkCrossSectionDiameter < 0.5 {
				needCommit = true
				if !vase.IsAutomaticStruts && vase.StrutBottomJointPos == 0.0 && vase.StrutTopJointPos == 0.0 {
					vase.IsAutomaticStruts = true
				}
				if !vase.IsTopBottomRingsVoidFilled {
					vase.IsTopBottomRingsVoidFilled = true
				}
				vase.LinkCrossSectionDiameter = DefaultTelescopicStoolLinkCrossSectionDiameter
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default LinkCrossSectionDiameter set to %.2f mm", plant.Name, DefaultTelescopicStoolLinkCrossSectionDiameter))
			}
			if vase.LinkHoleClearance <= 0.0 {
				needCommit = true
				if vase.LinkSnapTolerance == 0.0 {
					vase.LinkSnapTolerance = DefaultTelescopicStoolLinkSnapTolerance
				}
				vase.LinkHoleClearance = DefaultTelescopicStoolLinkHoleClearance
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default LinkHoleClearance set to %.2f mm", plant.Name, DefaultTelescopicStoolLinkHoleClearance))
			}
			if vase.LinkHoleChamfer <= 0.0 {
				needCommit = true
				vase.LinkHoleChamfer = DefaultTelescopicStoolLinkHoleChamfer
				vase.IsLinkExportLaidFlat = true
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default LinkHoleChamfer set to %.2f mm", plant.Name, DefaultTelescopicStoolLinkHoleChamfer))
			}
			if vase.LinkSnapTolerance < 0.0 {
				needCommit = true
				vase.LinkSnapTolerance = 0.0
			}
			if vase.CordDiameter <= 0.0 {
				needCommit = true
				vase.CordDiameter = DefaultTelescopicStoolCordDiameter
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default CordDiameter set to %.2f mm", plant.Name, DefaultTelescopicStoolCordDiameter))
			}
			if vase.CordHoleClearance <= 0.0 {
				needCommit = true
				vase.CordHoleClearance = DefaultTelescopicStoolCordHoleClearance
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default CordHoleClearance set to %.2f mm", plant.Name, DefaultTelescopicStoolCordHoleClearance))
			}
			if vase.CordHoleChamfer <= 0.0 {
				needCommit = true
				vase.CordHoleChamfer = DefaultTelescopicStoolCordHoleChamfer
				stager.logAndNotify(fmt.Sprintf("Plant %s TubeVase: default CordHoleChamfer set to %.2f mm", plant.Name, DefaultTelescopicStoolCordHoleChamfer))
			}
			if vase.CordPeakDimpleDepth < 0.0 {
				needCommit = true
				vase.CordPeakDimpleDepth = 0.0
			}
			if vase.StrutBottomJointPos < 0.0 {
				needCommit = true
				vase.StrutBottomJointPos = 0.0
			} else if vase.StrutBottomJointPos > 1.0 {
				needCommit = true
				vase.StrutBottomJointPos = 1.0
			}
			if vase.StrutTopJointPos < 0.0 {
				needCommit = true
				vase.StrutTopJointPos = 0.0
			} else if vase.StrutTopJointPos > 1.0 {
				needCommit = true
				vase.StrutTopJointPos = 1.0
			}
		}
		if stool := plant.StoolAbstract; stool != nil {
			if stool.RadialRepetitions < 1 {
				needCommit = true
				stool.RadialRepetitions = 1
				stager.logAndNotify(fmt.Sprintf("Plant %s Stool: default RadialRepetitions set to 1", plant.Name))
			}
			if stool.RelativeTubeDiameter == 0.0 {
				needCommit = true
				stool.RelativeTubeDiameter = 0.01
				stager.logAndNotify(fmt.Sprintf("Plant %s Stool: default RelativeTubeDiameter set to 0.01", plant.Name))
			}
			if stool.RelativeHeight3DTorus == 0.0 {
				needCommit = true
				stool.RelativeHeight3DTorus = 1.0
				stager.logAndNotify(fmt.Sprintf("Plant %s Stool: default RelativeHeight3DTorus set to 1.0", plant.Name))
			}
			if stool.RelativeHeight == 0.0 {
				needCommit = true
				stool.RelativeHeight = 1.28
				stager.logAndNotify(fmt.Sprintf("Plant %s Stool: default RelativeHeight set to 1.28", plant.Name))
			}
			if stool.RelativeSeatThickness == 0.0 {
				needCommit = true
				stool.RelativeSeatThickness = 0.15
				stager.logAndNotify(fmt.Sprintf("Plant %s Stool: default RelativeSeatThickness set to 0.15", plant.Name))
			}
			if stool.RelativeEyeSeparationCriteria == 0.0 {
				needCommit = true
				stool.RelativeEyeSeparationCriteria = 0.05
				stager.logAndNotify(fmt.Sprintf("Plant %s Stool: default RelativeEyeSeparationCriteria set to 0.05", plant.Name))
			}
			if stool.RelativeEyeCornerControlVectorStrength == 0.0 {
				needCommit = true
				stool.RelativeEyeCornerControlVectorStrength = 0.55
				stager.logAndNotify(fmt.Sprintf("Plant %s Stool: default RelativeEyeCornerControlVectorStrength set to 0.55", plant.Name))
			}
			if stool.StoolTorusVerticalScale == 0.0 {
				needCommit = true
				stool.StoolTorusVerticalScale = 1.0
				stager.logAndNotify(fmt.Sprintf("Plant %s Stool: default StoolTorusVerticalScale set to 1.0", plant.Name))
			}
			if stool.ProjectionAngle == 0.0 {
				needCommit = true
				stool.ProjectionAngle = 8.5
				stager.logAndNotify(fmt.Sprintf("Plant %s Stool: default ProjectionAngle set to 8.5", plant.Name))
			}
			if stool.InnerLegOffset == 0.0 {
				needCommit = true
				stool.InnerLegOffset = 0.1
				stager.logAndNotify(fmt.Sprintf("Plant %s Stool: default InnerLegOffset set to 0.1", plant.Name))
			}
			if stool.LegFilletRadius == 0.0 {
				needCommit = true
				stool.LegFilletRadius = 0.2
				stager.logAndNotify(fmt.Sprintf("Plant %s Stool: default LegFilletRadius set to 0.2", plant.Name))
			}
			if stool.SeatTopFilletRadius == 0.0 {
				needCommit = true
				stool.SeatTopFilletRadius = 0.5
				stager.logAndNotify(fmt.Sprintf("Plant %s Stool: default SeatTopFilletRadius set to 0.5", plant.Name))
			}
			if stool.TetonDiameterRatio <= 0.0 {
				needCommit = true
				stool.TetonDiameterRatio = abstract_stool.DefaultTetonDiameterRatio
				if stool.CarvingSeparationRatio == 0.0 {
					stool.CarvingSeparationRatio = abstract_stool.DefaultCarvingSeparationRatio
					stool.HasCarvingTetons = true
				}
				stager.logAndNotify(fmt.Sprintf("Plant %s Stool: default CNC carving separation %.2f and teton diameter %.2f", plant.Name, stool.CarvingSeparationRatio, stool.TetonDiameterRatio))
			}
			if stool.CarvingSeparationRatio < 0.0 {
				needCommit = true
				stool.CarvingSeparationRatio = 0.0
			}
		}

		if plant.ClockLegacyAbstract != nil {
			cla := plant.ClockLegacyAbstract
			if cla.RadialRepetitions < 1 {
				needCommit = true
				cla.RadialRepetitions = 1
			}
			if cla.RelativeTubeDiameter <= 0.0 {
				needCommit = true
				cla.RelativeTubeDiameter = 0.01
			}
			if cla.ClockTorusVerticalScale <= 0.0 {
				needCommit = true
				cla.ClockTorusVerticalScale = 1.0
			}
			if cla.RelativeHeight <= 0.0 {
				needCommit = true
				cla.RelativeHeight = 1.0
			}
		}

		if plant.ClockAbstract != nil {
			ca := plant.ClockAbstract
			if ca.RadialRepetitions < 1 {
				needCommit = true
				ca.RadialRepetitions = 1
			}
			if ca.Scale <= 0.0 {
				needCommit = true
				ca.Scale = 76.96
			}
			if ca.MinutePlateScale < 1.0 {
				needCommit = true
				ca.MinutePlateScale = 1.0
			} else if ca.MinutePlateScale > 1.4 {
				needCommit = true
				ca.MinutePlateScale = 1.4
			}
			if ca.ExtentExtraSpace <= 0.0 {
				needCommit = true
				ca.ExtentExtraSpace = 1.6788
			}
			if ca.PlateThickness <= 0.0 {
				needCommit = true
				ca.PlateThickness = 3.0
			}
			if ca.LayerSpacing < 0.0 {
				needCommit = true
				ca.LayerSpacing = 2.56
			}
			if ca.HangingBumpTipY <= 0.0 {
				needCommit = true
				ca.HangingBumpTipY = 60.0
			}
			if ca.HangingBumpDiamMM <= 0.0 {
				needCommit = true
				ca.HangingBumpDiamMM = 22.0
			}
			if ca.VCutoutHalfAngleDeg <= 0.0 {
				needCommit = true
				ca.VCutoutHalfAngleDeg = 9.0
				if ca.VCutoutConvexity == 0.0 {
					ca.VCutoutConvexity = 0.045
				}
			}
		}

		if plant.MirrorAbstract != nil {
			ma := plant.MirrorAbstract
			if ma.RadialRepetitions < 1 {
				needCommit = true
				ma.RadialRepetitions = 1
			}
			if ma.PetalCount < 1 {
				needCommit = true
				ma.PetalCount = 9
			}
			if ma.LogScaleA <= 0.0 {
				needCommit = true
				ma.LogScaleA = 2.0
			}
			if ma.LogScaleB <= 0.0 {
				needCommit = true
				ma.LogScaleB = 5.0
			}
			if ma.FirstCurveScale < 1.0 {
				needCommit = true
				ma.FirstCurveScale = 1.006
			}
			if ma.Thickness <= 0.0 {
				needCommit = true
				ma.Thickness = 0.085
			}
			if ma.Scale <= 0.0 {
				needCommit = true
				ma.Scale = 102.0
			}
		}

		if plant.TableAbstract != nil {
			ta := plant.TableAbstract
			if ta.RadialRepetitions < 1 {
				needCommit = true
				ta.RadialRepetitions = 1
			}
			if ta.ExtensionCount < 1 {
				needCommit = true
				ta.ExtensionCount = 4
			}
			if ta.FirstCurveScale < 1.0 {
				needCommit = true
				ta.FirstCurveScale = 1.002
			}
			if ta.TableThickness <= 0.0 {
				needCommit = true
				ta.TableThickness = 0.085
			}
			if ta.LegsHeight <= 0.0 {
				needCommit = true
				ta.LegsHeight = 1.248
			}
			if ta.LegRadius <= 0.0 {
				needCommit = true
				ta.LegRadius = 0.084
			}
			if ta.InnerLegInset <= 0.0 {
				needCommit = true
				ta.InnerLegInset = 0.2741
			}
			if ta.ExtLegInset <= 0.0 {
				needCommit = true
				ta.ExtLegInset = 0.1174
			}
			if ta.Scale <= 0.0 {
				needCommit = true
				ta.Scale = 422.0
			}
		}

		if plant.SofaAbstract != nil {
			sa := plant.SofaAbstract
			if sa.Width <= 0.0 {
				needCommit = true
				sa.Width = 1.84
			}
			if sa.Depth <= 0.0 {
				needCommit = true
				sa.Depth = 0.86
			}
			if sa.SeatHeight <= 0.0 {
				needCommit = true
				sa.SeatHeight = 0.40
			}
			if sa.ArmrestHeight <= 0.0 {
				needCommit = true
				sa.ArmrestHeight = 0.56
			}
			if sa.BackrestHeight <= 0.0 {
				needCommit = true
				sa.BackrestHeight = 0.74
			}
			if sa.ArmrestWidth <= 0.0 {
				needCommit = true
				sa.ArmrestWidth = 0.20
			}
			if sa.BackrestThickness <= 0.0 {
				needCommit = true
				sa.BackrestThickness = 0.22
			}
			if sa.SpectatorDistance <= 0.0 {
				needCommit = true
				sa.SpectatorDistance = 3.00
			}
			if sa.SpectatorHeight <= 0.0 {
				needCommit = true
				sa.SpectatorHeight = 1.72
			}
			if sa.Deformation < 0.0 {
				needCommit = true
				sa.Deformation = 0.0
			}
			if sa.RandomSeed <= 0 {
				needCommit = true
				sa.RandomSeed = 42
			}
		}
	}

	for _, plant2DDiagram := range stager.stage.GetInstancesSorted[*Plant2DDiagram]() {
		if plant2DDiagram.Name == "" {
			needCommit = true
			plant2DDiagram.Name = "New Plant Diagram"
			stager.logAndNotify("Plant2DDiagram: empty name set to 'New Plant Diagram'")
		}
		if plant2DDiagram.OriginX == 0.0 {
			needCommit = true
			plant2DDiagram.OriginX = 280.000000
			stager.logAndNotify(fmt.Sprintf("Plant2DDiagram %s: default OriginX set to 280.0", plant2DDiagram.Name))
		}
		if plant2DDiagram.OriginY == 0.0 {
			needCommit = true
			plant2DDiagram.OriginY = 950.000000
			stager.logAndNotify(fmt.Sprintf("Plant2DDiagram %s: default OriginY set to 950.0", plant2DDiagram.Name))
		}
		if plant2DDiagram.Zoom == 0.0 {
			needCommit = true
			plant2DDiagram.Zoom = 1.0
			stager.logAndNotify(fmt.Sprintf("Plant2DDiagram %s: default Zoom set to 1.0", plant2DDiagram.Name))
		}
	}
	for _, vase2DDiagram := range stager.stage.GetInstancesSorted[*Vase2DDiagram]() {
		if vase2DDiagram.Zoom == 0.0 {
			needCommit = true
			vase2DDiagram.Zoom = 1.0
			stager.logAndNotify(fmt.Sprintf("Vase2DDiagram %s: default Zoom set to 1.0", vase2DDiagram.Name))
		}
	}
	for _, tubeVase3DDiagram := range stager.stage.GetInstancesSorted[*TubeVase3DDiagram]() {
		if tubeVase3DDiagram.CutoffAxis == "" {
			needCommit = true
			tubeVase3DDiagram.CutoffAxis = CutoffAxisX
			stager.logAndNotify(fmt.Sprintf("TubeVase3DDiagram %s: default CutoffAxis set to X", tubeVase3DDiagram.Name))
		}
		if tubeVase3DDiagram.AmbientLightLevel <= 0.0 {
			needCommit = true
			tubeVase3DDiagram.AmbientLightLevel = DefaultTubeVase3DAmbientLightLevel
			stager.logAndNotify(fmt.Sprintf("TubeVase3DDiagram %s: default AmbientLightLevel set to %.2f", tubeVase3DDiagram.Name, DefaultTubeVase3DAmbientLightLevel))
		}
	}
	for _, stool2DDiagram := range stager.stage.GetInstancesSorted[*Stool2DDiagram]() {
		if stool2DDiagram.Zoom == 0.0 {
			needCommit = true
			stool2DDiagram.Zoom = 1.0
			stager.logAndNotify(fmt.Sprintf("Stool2DDiagram %s: default Zoom set to 1.0", stool2DDiagram.Name))
		}
	}
	for _, clock2DDiagram := range stager.stage.GetInstancesSorted[*Clock2DDiagram]() {
		if clock2DDiagram.Zoom == 0.0 {
			needCommit = true
			clock2DDiagram.Zoom = 1.0
			stager.logAndNotify(fmt.Sprintf("Clock2DDiagram %s: default Zoom set to 1.0", clock2DDiagram.Name))
		}
	}
	for _, axesShape := range stager.stage.GetInstancesSorted[*AxesShape]() {
		if axesShape.LengthX == 0.0 {
			needCommit = true
			axesShape.LengthX = 200.0
			stager.logAndNotify(fmt.Sprintf("AxesShape %s: default LengthX set to 200.0", axesShape.Name))
		}
		if axesShape.LengthY == 0.0 {
			needCommit = true
			axesShape.LengthY = 200.0
			stager.logAndNotify(fmt.Sprintf("AxesShape %s: default LengthY set to 200.0", axesShape.Name))
		}
	}

	return
}
