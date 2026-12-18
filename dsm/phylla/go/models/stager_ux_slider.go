package models

import (
	form "github.com/fullstack-lang/gong/lib/form/go/models"
)

func appendPlantTypeSelect(stager *Stager, formGroup *form.FormGroup, plant *PlantAbstract) {
	codeValues := plant.PlantType.CodeValues()
	currentValue := plant.PlantType.ToString()

	form.AppendSelect(
		stager.sliderStage,
		formGroup,
		"PlantType",
		"Plant Type",
		codeValues,
		currentValue,
		func(selected string) {
			var newType PlantType
			err := (&newType).FromString(selected)
			if err != nil {
				err = (&newType).FromCodeString(selected)
			}
			if err == nil {
				if plant.PlantType != newType {
					plant.PlantType = newType
					if plant.CurrentView == VIEW_RAYTRACED_RENDER {
						// Preserve Raytraced Render view when switching PlantType
					} else if newType == Stool {
						if plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_STOOL_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
							plant.CurrentView = VIEW_PLANT_2D
						}
					} else if newType == ClockLegacy {
						if plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_CLOCK_LEGACY_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
							plant.CurrentView = VIEW_PLANT_2D
						}
					} else if newType == Clock {
						if plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_CLOCK_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
							plant.CurrentView = VIEW_PLANT_2D
						}
					} else if newType == Mirror {
						if plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_MIRROR_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
							plant.CurrentView = VIEW_PLANT_2D
						}
					} else if newType == Table {
						if plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_TABLE_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
							plant.CurrentView = VIEW_PLANT_2D
						}
					} else if newType == Sofa {
						plant.CurrentView = VIEW_SOFA_3D
					} else if newType == Suspension {
						switch plant.CurrentView {
						case VIEW_TELESCOPIC_STOOL_2D, VIEW_VASE_TRAPEZE_2D:
							plant.CurrentView = VIEW_SUSPENSION_2D
						case VIEW_TELESCOPIC_STOOL_3D, VIEW_VASE_TRAPEZE_3D:
							plant.CurrentView = VIEW_SUSPENSION_3D
						}
					} else if newType == TelescopicStool {
						switch plant.CurrentView {
						case VIEW_SUSPENSION_2D, VIEW_VASE_TRAPEZE_2D:
							plant.CurrentView = VIEW_TELESCOPIC_STOOL_2D
						case VIEW_SUSPENSION_3D, VIEW_VASE_TRAPEZE_3D:
							plant.CurrentView = VIEW_TELESCOPIC_STOOL_3D
						}
					} else if newType == VaseTrapeze {
						switch plant.CurrentView {
						case VIEW_SUSPENSION_2D, VIEW_TELESCOPIC_STOOL_2D:
							plant.CurrentView = VIEW_VASE_TRAPEZE_2D
						case VIEW_SUSPENSION_3D, VIEW_TELESCOPIC_STOOL_3D:
							plant.CurrentView = VIEW_VASE_TRAPEZE_3D
						}
					} else if !newType.UsesTubeVaseAbstract() {
						if plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
							plant.CurrentView = VIEW_PLANT_2D
						}
					}
					stager.stage.Commit()
				}
			}
		},
	)
}

func (stager *Stager) populateLibraryControlsForm(targetStage *form.Stage, library *Library) {
	if targetStage == nil {
		return
	}
	targetStage.Reset()

	if library == nil {
		targetStage.Commit()
		return
	}

	formGroup := form.NewLiveFormGroup(targetStage, "Library Controls")
	formGroup.Label = library.Name

	form.StartAccordion(targetStage, formGroup, "Rendering", true)

	precision := NormalizeRenderingPrecision(library.RenderingPrecision)
	form.AppendSelect(
		targetStage,
		formGroup,
		"RenderingPrecision",
		"Rendering Precision",
		precision.CodeValues(),
		precision.ToString(),
		func(selected string) {
			var newPrecision RenderingPrecision
			if err := (&newPrecision).FromString(selected); err == nil {
				if library.RenderingPrecision != newPrecision {
					library.RenderingPrecision = newPrecision
					stager.onAfterUpdateLibraryControls(targetStage)
				}
			}
		},
	)

	form.EndAccordion(targetStage, formGroup)
	targetStage.Commit()
}

func (stager *Stager) onAfterUpdateLibraryControls(sourceStage *form.Stage) {
	stager.enforceSemantic()
	stager.ux_tree()
	if stager.selectedLibrary != nil {
		for _, s := range []*form.Stage{
			stager.sliderStage,
			stager.sliderStoolStage,
			stager.sliderClockLegacyStage,
			stager.sliderClockStage,
			stager.sliderMirrorStage,
			stager.sliderTableStage,
			stager.sliderSofaStage,
			stager.sliderMusicStage,
		} {
			if s != nil && s != sourceStage {
				stager.populateLibraryControlsForm(s, stager.selectedLibrary)
			}
		}
	}
	stager.stage.CommitWithSuspendedCallbacks()
	if !stager.IsEmbedded() {
		stager.button()
	}
}

func (stager *Stager) ux_slider() {
	if stager.selectedLibrary != nil {
		stager.populateLibraryControlsForm(stager.sliderStage, stager.selectedLibrary)
		return
	}

	plant := stager.selectedPlant
	if plant == nil {
		plant = stager.GetCurrentPlant()
	}

	stager.sliderStage.Reset()

	if plant == nil {
		stager.sliderStage.Commit()
		return
	}

	formGroup := form.NewLiveFormGroup(stager.sliderStage, "Plant Controls")
	onUpdate := stager.OnAfterUpdateSliderElement

	if plant.CurrentView == VIEW_PLANT_2D {
		appendPlantTypeSelect(stager, formGroup, plant)
	}

	form.StartAccordion(stager.sliderStage, formGroup, "Plant Lattice", true)

	form.AppendSlider(stager.sliderStage, formGroup, "N", 1, 20, 1, &plant.N, onUpdate)
	form.AppendSlider(stager.sliderStage, formGroup, "M", 1, 20, 1, &plant.M, onUpdate)
	form.AppendSlider(stager.sliderStage, formGroup, "Side Length", 5, 600, 5, &plant.RhombusSideLength, onUpdate)

	if zoom := stager.getActive2DDiagramZoom(plant); zoom != nil {
		form.AppendSlider(stager.sliderStage, formGroup, "Zoom", 0.05, 5.0, 0.05, zoom, onUpdate)
	}

	form.AppendSlider(stager.sliderStage, formGroup, "Inside Angle", 0, 180, 1, &plant.RhombusInsideAngle, onUpdate)
	stackHeightMax := 20
	if plant.PlantType.IsCylindricalRingStack() {
		stackHeightMax = 80
	}
	form.AppendSlider(stager.sliderStage, formGroup, "Stack Height", 0, stackHeightMax, 1, &plant.StackHeight, onUpdate)

	if plant.CurrentView == VIEW_PLANT_3D {
		if transparency := stager.getActivePlant3DCylinderTransparency(plant); transparency != nil {
			form.AppendSlider(stager.sliderStage, formGroup, "Cylinder Transparency", 0.0, 1.0, 0.05, transparency, onUpdate)
		}
	}

	if plant.CurrentView != VIEW_PLANT_2D && plant.PlantType.UsesTubeVaseAbstract() && plant.TubeVaseAbstract != nil {
		form.StartAccordion(stager.sliderStage, formGroup, "Vase Core", true)

		form.AppendSlider(stager.sliderStage, formGroup, "Thickness", 0.01, 0.3, 0.01, &plant.TubeVaseAbstract.RelativeVerticalThickness, onUpdate)
		if plant.PlantType == Suspension {
			form.AppendCheckBox(stager.sliderStage, formGroup, "Variable Thickness", &plant.TubeVaseAbstract.HasVariableVerticalThickness, func() {
				stager.stage.Commit()
			})
			if plant.TubeVaseAbstract.HasVariableVerticalThickness {
				form.AppendSlider(stager.sliderStage, formGroup, "Thickness Variation", 0.0, 1.0, 0.01, &plant.TubeVaseAbstract.VerticalThicknessVariation, onUpdate)
				form.AppendSlider(stager.sliderStage, formGroup, "Random Seed", 1, 100, 1, &plant.TubeVaseAbstract.VerticalThicknessRandomSeed, onUpdate)
			}
		}

		if plant.PlantType.IsCylindricalRingStack() {
			form.AppendSlider(stager.sliderStage, formGroup, "2D Separation", 0.0, 0.1, 0.002, &plant.TubeVaseAbstract.RelativeCuttedStackFloorHeight, onUpdate)
		}

		form.AppendSlider(stager.sliderStage, formGroup, "3D Separation", 0.0, 1.0, 0.01, &plant.TubeVaseAbstract.RelativeRotatedTorusSeparation, onUpdate)
		form.AppendSlider(stager.sliderStage, formGroup, "Radial Thickness", 0.01, 0.5, 0.01, &plant.TubeVaseAbstract.RelativeRadialThickness, onUpdate)
		form.AppendSlider(stager.sliderStage, formGroup, "Rot Ratio", 0.0, 1.0, 0.005, &plant.TubeVaseAbstract.RotationRatio, onUpdate)
		form.AppendSlider(stager.sliderStage, formGroup, "Radial Repetition", 1, 4, 1, &plant.TubeVaseAbstract.RadialRepetitions, onUpdate)
		form.AppendSlider(stager.sliderStage, formGroup, "Transparency", 0.0, 1.0, 0.05, &plant.TubeVaseAbstract.Transparency, onUpdate)
		form.AppendSlider(stager.sliderStage, formGroup, "Color Combination", 1, 10, 1, &plant.TubeVaseAbstract.ColorCombination, onUpdate)
		if plant.PlantType == TelescopicStool {
			form.AppendCheckBox(stager.sliderStage, formGroup, "Fill Top & Bottom Rings Void", &plant.TubeVaseAbstract.IsTopBottomRingsVoidFilled, onUpdate)
		}

		if plant.PlantType == VaseTrapeze {
			form.StartAccordion(stager.sliderStage, formGroup, "Ribbon & Planes", true)
			form.AppendSlider(stager.sliderStage, formGroup, "Z Ribbon", -2.0, 10.0, 0.01, &plant.TubeVaseAbstract.Z_Ribbon, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Ribbon Vertical Scale", -5.0, 20.0, 0.01, &plant.TubeVaseAbstract.RibbonVerticalScale, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Top Plane", -2.0, 8.0, 0.01, &plant.TubeVaseAbstract.TopPlaneHeight, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Bottom Plane", -2.0, 8.0, 0.01, &plant.TubeVaseAbstract.BottomPlaneHeight, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Base Ring Bottom Plane", -2.0, 8.0, 0.01, &plant.TubeVaseAbstract.BaseRingBottomPlaneHeight, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Projection Angle", -90.0, 90.0, 0.1, &plant.TubeVaseAbstract.ProjectionAngle, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Base Plate Height", 0.0, 5.0, 0.01, &plant.TubeVaseAbstract.BasePlateHeight, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Carved Out Top Rings Parameter", 0.0, 1.0, 0.01, &plant.TubeVaseAbstract.CarvedOutTopRingsParameter, onUpdate)

			form.StartAccordion(stager.sliderStage, formGroup, "Bulbous, Wall & Lip", true)
			form.AppendSlider(stager.sliderStage, formGroup, "Bulbous Start Tangent Magnitude", 0.0, 10.0, 0.01, &plant.TubeVaseAbstract.BulbousStartTangentMagnitude, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Bulbous End Angle", -89.0, 89.0, 1.0, &plant.TubeVaseAbstract.BulbousEndAngle, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Bulbous End Tangent Magnitude", 0.0, 5.0, 0.01, &plant.TubeVaseAbstract.BulbousEndTangentMagnitude, onUpdate)
			form.AppendCheckBox(stager.sliderStage, formGroup, "Constant Thickness", &plant.TubeVaseAbstract.HasConstantThickness, onUpdate)
			form.AppendCheckBox(stager.sliderStage, formGroup, "Ring Bottom", &plant.TubeVaseAbstract.HasRingBottom, onUpdate)
			form.AppendCheckBox(stager.sliderStage, formGroup, "Curved Wall", &plant.TubeVaseAbstract.HasCurvedWall, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Wall Curvature", -1.0, 0.0, 0.01, &plant.TubeVaseAbstract.WallCurvature, onUpdate)
			form.AppendCheckBox(stager.sliderStage, formGroup, "Lip", &plant.TubeVaseAbstract.HasLip, onUpdate)
			form.AppendCheckBox(stager.sliderStage, formGroup, "Stepped Lip (Plastic)", &plant.TubeVaseAbstract.IsSteppedLip, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Lip Extra Height", 0.002, 0.50, 0.002, &plant.TubeVaseAbstract.LipHeight, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Lip Width", 0.01, 1.0, 0.01, &plant.TubeVaseAbstract.LipWidth, onUpdate)

			form.StartAccordion(stager.sliderStage, formGroup, "Fill Line & Drainage", true)
			form.AppendCheckBox(stager.sliderStage, formGroup, "Fill Level Line", &plant.TubeVaseAbstract.HasFillLevelLine, onUpdate)
			form.AppendCheckBox(stager.sliderStage, formGroup, "Drainage Hole", &plant.TubeVaseAbstract.HasDrainageHole, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Drainage Hole Radius", 0.02, 0.30, 0.005, &plant.TubeVaseAbstract.DrainageHoleRadius, onUpdate)
			form.AppendCheckBox(stager.sliderStage, formGroup, "Foot Rim", &plant.TubeVaseAbstract.HasFootRim, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Foot Rim Height", 0.005, 0.15, 0.005, &plant.TubeVaseAbstract.FootRimHeight, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Foot Rim Width", 0.01, 0.20, 0.005, &plant.TubeVaseAbstract.FootRimWidth, onUpdate)
		}

		if plant.PlantType == TelescopicStool {
			form.StartAccordion(stager.sliderStage, formGroup, "Holes & Split Links", true)
			form.AppendCheckBox(stager.sliderStage, formGroup, "Dyneema Cord Mode (Ø 2 mm)", &plant.TubeVaseAbstract.IsDyneemaCord, onUpdate)
			form.AppendCheckBox(stager.sliderStage, formGroup, "Automatic Hole Positions", &plant.TubeVaseAbstract.IsAutomaticStruts, onUpdate)
			if !plant.TubeVaseAbstract.IsAutomaticStruts {
				form.AppendSlider(stager.sliderStage, formGroup, "Bottom Hole Pos", 0.0, 1.0, 0.005, &plant.TubeVaseAbstract.StrutBottomJointPos, onUpdate)
				form.AppendSlider(stager.sliderStage, formGroup, "Top Hole Pos", 0.0, 1.0, 0.005, &plant.TubeVaseAbstract.StrutTopJointPos, onUpdate)
			}
			if plant.TubeVaseAbstract.IsDyneemaCord {
				form.AppendSlider(stager.sliderStage, formGroup, "Cord Diameter (mm)", 1.0, 4.0, 0.1, &plant.TubeVaseAbstract.CordDiameter, onUpdate)
				form.AppendSlider(stager.sliderStage, formGroup, "Cord Hole Clearance (mm)", 0.5, 2.0, 0.05, &plant.TubeVaseAbstract.CordHoleClearance, onUpdate)
				form.AppendSlider(stager.sliderStage, formGroup, "Cord Hole Chamfer (mm)", 0.5, 2.0, 0.05, &plant.TubeVaseAbstract.CordHoleChamfer, onUpdate)
				form.AppendSlider(stager.sliderStage, formGroup, "Peak Dimple Depth (mm)", 0.0, 2.0, 0.1, &plant.TubeVaseAbstract.CordPeakDimpleDepth, onUpdate)
			} else {
				form.AppendSlider(stager.sliderStage, formGroup, "Link Diameter (mm)", 2.0, 20.0, 0.1, &plant.TubeVaseAbstract.LinkCrossSectionDiameter, onUpdate)
				form.AppendSlider(stager.sliderStage, formGroup, "Hole Clearance (mm)", 0.2, 4.0, 0.05, &plant.TubeVaseAbstract.LinkHoleClearance, onUpdate)
				form.AppendSlider(stager.sliderStage, formGroup, "Snap Tolerance (mm)", 0.05, 1.2, 0.01, &plant.TubeVaseAbstract.LinkSnapTolerance, onUpdate)
				form.AppendSlider(stager.sliderStage, formGroup, "Hole Chamfer (mm)", 0.5, 1.6, 0.05, &plant.TubeVaseAbstract.LinkHoleChamfer, onUpdate)
				form.AppendCheckBox(stager.sliderStage, formGroup, "Export Link Laid Flat", &plant.TubeVaseAbstract.IsLinkExportLaidFlat, onUpdate)
			}
		}

		if plant.PlantType.IsCylindricalRingStack() {
			form.StartAccordion(stager.sliderStage, formGroup, "Trajectory, Key & Movie", true)
			form.AppendSlider(stager.sliderStage, formGroup, "Traj offset X", -0.15, 0.15, 0.001, &plant.TubeVaseAbstract.RelativeTrajectoryOffsetX, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Traj offset Y", -0.15, 0.15, 0.001, &plant.TubeVaseAbstract.RelativeTrajectoryOffsetY, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Nb Step P1 P2", 1, 30, 1, &plant.TubeVaseAbstract.NbStepP1P2, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Chosen Step", 1, plant.TubeVaseAbstract.NbStepP1P2, 1, &plant.TubeVaseAbstract.ChosenStep, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Horiz Ring Height", 0.0, 1.0, 0.005, &plant.TubeVaseAbstract.RelativeHorizontalRingsHeight, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Offset Key X", -500, 500, 1, &plant.TubeVaseAbstract.OffsetKeyX, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Offset Key Y", -500, 500, 1, &plant.TubeVaseAbstract.OffsetKeyY, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Width Key", 0, 500, 1, &plant.TubeVaseAbstract.WidthKey, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Height Key", 0, 500, 1, &plant.TubeVaseAbstract.HeightKey, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Key Size Reduction", 0.0, 1.0, 0.01, &plant.TubeVaseAbstract.RelativeKeySize, onUpdate)
			form.AppendSlider(stager.sliderStage, formGroup, "Movie Nb Frames", 0, 1000, 1, &plant.TubeVaseAbstract.MovieNbFrames, onUpdate)
			if plant.PlantType == Suspension && plant.CurrentView != VIEW_SUSPENSION_3D {
				form.StartAccordion(stager.sliderStage, formGroup, "Lighting", true)
				form.AppendSlider(stager.sliderStage, formGroup, "Void Lamp Intensity", 0.05, 5.0, 0.05, &plant.TubeVaseAbstract.VoidLampIntensity, onUpdate)
				form.AppendSlider(stager.sliderStage, formGroup, "Void Lamp Diameter", 0.60, 2.20, 0.02, &plant.TubeVaseAbstract.VoidLampDiameter, onUpdate)
			}
		}

		if plant.CurrentView == VIEW_SUSPENSION_3D || plant.CurrentView == VIEW_TELESCOPIC_STOOL_3D || plant.CurrentView == VIEW_VASE_TRAPEZE_3D {
			if diagram := getActiveTubeVase3DDiagram(plant); diagram != nil {
				onUpdateLighting := func() {
					stager.UpdateAmbientLight()
					stager.stage.CommitWithSuspendedCallbacks()
				}
				form.StartAccordion(stager.sliderStage, formGroup, "Lighting", true)
				form.AppendSlider(stager.sliderStage, formGroup, "Ambient Light", 0.05, 3.0, 0.05, &diagram.AmbientLightLevel, onUpdateLighting)
				if plant.PlantType == Suspension {
					form.AppendSlider(stager.sliderStage, formGroup, "Void Lamp Intensity", 0.05, 5.0, 0.05, &plant.TubeVaseAbstract.VoidLampIntensity, onUpdate)
					form.AppendSlider(stager.sliderStage, formGroup, "Void Lamp Diameter", 0.60, 2.20, 0.02, &plant.TubeVaseAbstract.VoidLampDiameter, onUpdate)
				}

				onUpdateCutoff := func() {
					stager.UpdateCutoffPlane()
					stager.stage.CommitWithSuspendedCallbacks()
				}
				axis := diagram.CutoffAxis
				if axis != CutoffAxisX && axis != CutoffAxisY && axis != CutoffAxisZ {
					axis = CutoffAxisX
				}

				form.StartAccordion(stager.sliderStage, formGroup, "Cutoff Plane", true)
				form.AppendCheckBox(stager.sliderStage, formGroup, "Enable Cutoff", &diagram.IsCutoffEnabled, onUpdateCutoff)
				form.AppendCheckBox(stager.sliderStage, formGroup, "Show Cutoff Plane", &diagram.IsCutoffHelperVisible, onUpdateCutoff)
				form.AppendCheckBox(stager.sliderStage, formGroup, "Flip Cutoff", &diagram.IsCutoffFlipped, onUpdateCutoff)
				form.AppendSelect(
					stager.sliderStage,
					formGroup,
					"Cutoff Axis",
					"Cutoff Axis",
					axis.CodeValues(),
					axis.ToString(),
					func(selected string) {
						var newAxis CutoffAxis
						if err := (&newAxis).FromString(selected); err == nil {
							if diagram.CutoffAxis != newAxis {
								diagram.CutoffAxis = newAxis
								onUpdateCutoff()
							}
						}
					},
				)
				form.AppendSlider(stager.sliderStage, formGroup, "Cutoff Offset", -1.0, 1.0, 0.01, &diagram.CutoffOffset, onUpdateCutoff)
			}
		}
	}

	form.EndAccordion(stager.sliderStage, formGroup)

	stager.sliderStage.Commit()
}

func appendCommonCylinderSliders(
	stage *form.Stage,
	formGroup *form.FormGroup,
	onUpdate func(),
	plant *PlantAbstract,
	radialReps *int,
	transparency *float64,
	relTubeDiam *float64,
	relHeight3DTorus *float64,
	torusVertScale *float64,
	relHeight *float64,
	projAngle *float64,
	projAngleMax float64,
) {
	form.AppendSlider(stage, formGroup, "N", 1, 20, 1, &plant.N, onUpdate)
	form.AppendSlider(stage, formGroup, "M", 1, 20, 1, &plant.M, onUpdate)
	form.AppendSlider(stage, formGroup, "Side Length", 5, 600, 5, &plant.RhombusSideLength, onUpdate)
	form.AppendSlider(stage, formGroup, "Inside Angle", 0, 180, 1, &plant.RhombusInsideAngle, onUpdate)
	form.AppendSlider(stage, formGroup, "Stack Height", 0, 20, 1, &plant.StackHeight, onUpdate)
	form.AppendSlider(stage, formGroup, "Radial Repetition", 1, 10, 1, radialReps, onUpdate)
	form.AppendSlider(stage, formGroup, "Transparency", 0.0, 1.0, 0.05, transparency, onUpdate)
	form.AppendSlider(stage, formGroup, "Tube Rel Diameter", 0.005, 0.1, 0.001, relTubeDiam, onUpdate)
	form.AppendSlider(stage, formGroup, "Rel Height 3D Torus", 0.0, 6.0, 0.01, relHeight3DTorus, onUpdate)
	form.AppendSlider(stage, formGroup, "Torus Vert Scale", 0.0, 5.0, 0.01, torusVertScale, onUpdate)
	form.AppendSlider(stage, formGroup, "Rel Height", 0.0, 6.0, 0.01, relHeight, onUpdate)
	form.AppendSlider(stage, formGroup, "Projection Angle", 0.0, projAngleMax, 0.1, projAngle, onUpdate)
}

func (stager *Stager) ux_slider_stool() {
	if stager.selectedLibrary != nil {
		stager.populateLibraryControlsForm(stager.sliderStoolStage, stager.selectedLibrary)
		return
	}
	plant := stager.selectedPlant
	if plant == nil {
		plant = stager.GetCurrentPlant()
	}

	stager.sliderStoolStage.Reset()

	if plant == nil || plant.PlantType != Stool || plant.StoolAbstract == nil {
		stager.sliderStoolStage.Commit()
		return
	}

	formGroup := form.NewLiveFormGroup(stager.sliderStoolStage, "Stool Controls")
	onUpdate := stager.OnAfterUpdateSliderElement

	form.StartAccordion(stager.sliderStoolStage, formGroup, "Plant Lattice & Cylinder", true)
	appendCommonCylinderSliders(
		stager.sliderStoolStage,
		formGroup,
		onUpdate,
		plant,
		&plant.StoolAbstract.RadialRepetitions,
		&plant.StoolAbstract.Transparency,
		&plant.StoolAbstract.RelativeTubeDiameter,
		&plant.StoolAbstract.RelativeHeight3DTorus,
		&plant.StoolAbstract.StoolTorusVerticalScale,
		&plant.StoolAbstract.RelativeHeight,
		&plant.StoolAbstract.ProjectionAngle,
		20.0,
	)

	form.StartAccordion(stager.sliderStoolStage, formGroup, "Seat & Eye", true)
	form.AppendCheckBox(stager.sliderStoolStage, formGroup, "Grasshopper Mode", &plant.StoolAbstract.IsGrasshopperMode, onUpdate)
	if plant.StoolAbstract.IsGrasshopperMode {
		form.AppendSlider(stager.sliderStoolStage, formGroup, "Leg Fillet", 0.0, 1.5, 0.01, &plant.StoolAbstract.LegFilletRadius, onUpdate)
		form.AppendSlider(stager.sliderStoolStage, formGroup, "Inner Leg Offset", 0.0, 1.0, 0.01, &plant.StoolAbstract.InnerLegOffset, onUpdate)
		form.AppendSlider(stager.sliderStoolStage, formGroup, "Seat Top Fillet", 0.0, 2.0, 0.02, &plant.StoolAbstract.SeatTopFilletRadius, onUpdate)
		form.AppendCheckBox(stager.sliderStoolStage, formGroup, "Legs Reach Top", &plant.StoolAbstract.IsLegsReachTop, onUpdate)
	} else {
		form.AppendSlider(stager.sliderStoolStage, formGroup, "Rel Seat Thickness", 0.01, 1.0, 0.01, &plant.StoolAbstract.RelativeSeatThickness, onUpdate)
		form.AppendSlider(stager.sliderStoolStage, formGroup, "Rel Eye Separation", 0.0, 0.5, 0.005, &plant.StoolAbstract.RelativeEyeSeparationCriteria, onUpdate)
		form.AppendSlider(stager.sliderStoolStage, formGroup, "Rel Eye Corner Strength", 0.0, 2.0, 0.01, &plant.StoolAbstract.RelativeEyeCornerControlVectorStrength, onUpdate)
	}

	form.StartAccordion(stager.sliderStoolStage, formGroup, "CNC Trunk Carving", true)
	form.AppendSlider(stager.sliderStoolStage, formGroup, "Carving Separation", 0.0, 1.0, 0.01, &plant.StoolAbstract.CarvingSeparationRatio, onUpdate)
	form.AppendCheckBox(stager.sliderStoolStage, formGroup, "Carving Tétons", &plant.StoolAbstract.HasCarvingTetons, onUpdate)
	if plant.StoolAbstract.HasCarvingTetons {
		form.AppendSlider(stager.sliderStoolStage, formGroup, "Téton Rel Diameter", 0.05, 0.60, 0.01, &plant.StoolAbstract.TetonDiameterRatio, onUpdate)
	}
	form.EndAccordion(stager.sliderStoolStage, formGroup)

	stager.sliderStoolStage.Commit()
}

func appendPlantLatticeSliders(stage *form.Stage, formGroup *form.FormGroup, plant *PlantAbstract, onUpdate func()) {
	form.AppendSlider(stage, formGroup, "N", 1, 20, 1, &plant.N, onUpdate)
	form.AppendSlider(stage, formGroup, "M", 1, 20, 1, &plant.M, onUpdate)
	form.AppendSlider(stage, formGroup, "Side Length", 5, 600, 5, &plant.RhombusSideLength, onUpdate)
	form.AppendSlider(stage, formGroup, "Inside Angle", 0, 180, 1, &plant.RhombusInsideAngle, onUpdate)
	form.AppendSlider(stage, formGroup, "Stack Height", 0, 20, 1, &plant.StackHeight, onUpdate)
}

func (stager *Stager) ux_slider_clock_legacy() {
	if stager.selectedLibrary != nil {
		stager.populateLibraryControlsForm(stager.sliderClockLegacyStage, stager.selectedLibrary)
		return
	}
	plant := stager.selectedPlant
	if plant == nil {
		plant = stager.GetCurrentPlant()
	}

	stager.sliderClockLegacyStage.Reset()

	if plant == nil || plant.PlantType != ClockLegacy || plant.ClockLegacyAbstract == nil {
		stager.sliderClockLegacyStage.Commit()
		return
	}

	formGroup := form.NewLiveFormGroup(stager.sliderClockLegacyStage, "Clock Legacy Controls")
	form.StartAccordion(stager.sliderClockLegacyStage, formGroup, "Plant Lattice & Cylinder", true)
	appendCommonCylinderSliders(
		stager.sliderClockLegacyStage,
		formGroup,
		stager.OnAfterUpdateSliderElement,
		plant,
		&plant.ClockLegacyAbstract.RadialRepetitions,
		&plant.ClockLegacyAbstract.Transparency,
		&plant.ClockLegacyAbstract.RelativeTubeDiameter,
		&plant.ClockLegacyAbstract.RelativeHeight3DTorus,
		&plant.ClockLegacyAbstract.ClockTorusVerticalScale,
		&plant.ClockLegacyAbstract.RelativeHeight,
		&plant.ClockLegacyAbstract.ProjectionAngle,
		45.0,
	)
	form.EndAccordion(stager.sliderClockLegacyStage, formGroup)

	stager.sliderClockLegacyStage.Commit()
}

func (stager *Stager) ux_slider_clock() {
	if stager.selectedLibrary != nil {
		stager.populateLibraryControlsForm(stager.sliderClockStage, stager.selectedLibrary)
		return
	}
	plant := stager.selectedPlant
	if plant == nil {
		plant = stager.GetCurrentPlant()
	}

	stager.sliderClockStage.Reset()

	if plant == nil || plant.PlantType != Clock || plant.ClockAbstract == nil {
		stager.sliderClockStage.Commit()
		return
	}

	ca := plant.ClockAbstract
	onUpdate := stager.OnAfterUpdateSliderElement
	formGroup := form.NewLiveFormGroup(stager.sliderClockStage, "Clock Controls")

	form.StartAccordion(stager.sliderClockStage, formGroup, "Plant Lattice", true)
	appendPlantLatticeSliders(stager.sliderClockStage, formGroup, plant, onUpdate)
	form.AppendSlider(stager.sliderClockStage, formGroup, "Radial Repetition", 1, 6, 1, &ca.RadialRepetitions, onUpdate)
	form.AppendCheckBox(stager.sliderClockStage, formGroup, "Reverse Chirality (expo.ghx)", &ca.IsReverseChirality, onUpdate)
	form.AppendSlider(stager.sliderClockStage, formGroup, "Transparency", 0.0, 1.0, 0.05, &ca.Transparency, onUpdate)

	form.StartAccordion(stager.sliderClockStage, formGroup, "Time & Alignment", true)
	form.AppendSlider(stager.sliderClockStage, formGroup, "Hour", 0.0, 12.0, 0.05, &ca.Hour, onUpdate)
	form.AppendSlider(stager.sliderClockStage, formGroup, "Minute", 0.0, 60.0, 0.25, &ca.Minute, onUpdate)
	form.AppendSlider(stager.sliderClockStage, formGroup, "00h00 Angle (*Pi)", 0.0, 2.0, 0.005, &ca.ZeroHourAngle, onUpdate)

	form.StartAccordion(stager.sliderClockStage, formGroup, "Discs & Indicator Cutouts", true)
	form.AppendSlider(stager.sliderClockStage, formGroup, "Scale", 10.0, 150.0, 0.5, &ca.Scale, onUpdate)
	form.AppendSlider(stager.sliderClockStage, formGroup, "Minute Handle Plate Scale", 1.0, 1.4, 0.01, &ca.MinutePlateScale, onUpdate)
	form.AppendSlider(stager.sliderClockStage, formGroup, "Outer Extra Space", 1.0, 3.5, 0.01, &ca.ExtentExtraSpace, onUpdate)
	form.AppendCheckBox(stager.sliderClockStage, formGroup, "Curved V Handles (Cutout)", &ca.HasCurvedVCutout, onUpdate)
	if ca.HasCurvedVCutout {
		form.AppendSlider(stager.sliderClockStage, formGroup, "V Opening Half-Angle (°)", 2.0, 40.0, 0.5, &ca.VCutoutHalfAngleDeg, onUpdate)
		form.AppendSlider(stager.sliderClockStage, formGroup, "V Outward Convexity", 0.00, 0.20, 0.005, &ca.VCutoutConvexity, onUpdate)
	} else {
		form.AppendSlider(stager.sliderClockStage, formGroup, "Hour Hole Pos", 0.2, 1.6, 0.01, &ca.HourHoleRadialPos, onUpdate)
		form.AppendSlider(stager.sliderClockStage, formGroup, "Hour Hole Radius", 0.00, 0.5, 0.005, &ca.HourHoleRadius, onUpdate)
		form.AppendSlider(stager.sliderClockStage, formGroup, "Minute Hole Pos", 0.4, 2.0, 0.01, &ca.MinuteHoleRadialPos, onUpdate)
		form.AppendSlider(stager.sliderClockStage, formGroup, "Minute Hole Radius", 0.00, 0.4, 0.005, &ca.MinuteHoleRadius, onUpdate)
	}
	form.AppendSlider(stager.sliderClockStage, formGroup, "Shaft Radius (mm)", 0.0, 15.0, 0.5, &ca.ShaftRadius, onUpdate)
	form.AppendSlider(stager.sliderClockStage, formGroup, "Plate Thickness (mm)", 0.5, 15.0, 0.5, &ca.PlateThickness, onUpdate)
	form.AppendSlider(stager.sliderClockStage, formGroup, "Layer Spacing (mm)", 0.5, 20.0, 0.25, &ca.LayerSpacing, onUpdate)
	form.AppendCheckBox(stager.sliderClockStage, formGroup, "Hanging Keyhole", &ca.HasHangingKeyhole, onUpdate)
	if ca.HasHangingKeyhole {
		form.AppendSlider(stager.sliderClockStage, formGroup, "Keyhole Tip Y (mm)", 20.0, 150.0, 1.0, &ca.HangingBumpTipY, onUpdate)
		form.AppendSlider(stager.sliderClockStage, formGroup, "Keyhole Diam (mm)", 8.0, 40.0, 1.0, &ca.HangingBumpDiamMM, onUpdate)
	}
	form.EndAccordion(stager.sliderClockStage, formGroup)

	stager.sliderClockStage.Commit()
}

func (stager *Stager) ux_slider_mirror() {
	if stager.selectedLibrary != nil {
		stager.populateLibraryControlsForm(stager.sliderMirrorStage, stager.selectedLibrary)
		return
	}
	plant := stager.selectedPlant
	if plant == nil {
		plant = stager.GetCurrentPlant()
	}

	stager.sliderMirrorStage.Reset()

	if plant == nil || plant.PlantType != Mirror || plant.MirrorAbstract == nil {
		stager.sliderMirrorStage.Commit()
		return
	}

	ma := plant.MirrorAbstract
	onUpdate := stager.OnAfterUpdateSliderElement
	formGroup := form.NewLiveFormGroup(stager.sliderMirrorStage, "Mirror Controls")

	form.StartAccordion(stager.sliderMirrorStage, formGroup, "Plant Lattice", true)
	appendPlantLatticeSliders(stager.sliderMirrorStage, formGroup, plant, onUpdate)
	form.AppendSlider(stager.sliderMirrorStage, formGroup, "Radial Repetition", 1, 6, 1, &ma.RadialRepetitions, onUpdate)
	form.AppendCheckBox(stager.sliderMirrorStage, formGroup, "Reverse Chirality (expo.ghx)", &ma.IsReverseChirality, onUpdate)
	form.AppendSlider(stager.sliderMirrorStage, formGroup, "Transparency", 0.0, 1.0, 0.05, &ma.Transparency, onUpdate)

	form.StartAccordion(stager.sliderMirrorStage, formGroup, "Mirror Core & Petals", true)
	form.AppendSlider(stager.sliderMirrorStage, formGroup, "Petal Count", 1, 18, 1, &ma.PetalCount, onUpdate)
	form.AppendSlider(stager.sliderMirrorStage, formGroup, "Log Scale A", 0.5, 5.0, 0.05, &ma.LogScaleA, onUpdate)
	form.AppendSlider(stager.sliderMirrorStage, formGroup, "Log Scale B", 0.5, 12.0, 0.1, &ma.LogScaleB, onUpdate)
	form.AppendSlider(stager.sliderMirrorStage, formGroup, "Tip Fillet Radius", 0.0, 0.5, 0.005, &ma.TipFilletRadius, onUpdate)
	form.AppendSlider(stager.sliderMirrorStage, formGroup, "Gap Offset", 0.0, 0.2, 0.002, &ma.GapOffset, onUpdate)
	form.AppendSlider(stager.sliderMirrorStage, formGroup, "Thickness", 0.01, 0.4, 0.005, &ma.Thickness, onUpdate)
	form.AppendSlider(stager.sliderMirrorStage, formGroup, "Scale", 20.0, 250.0, 1.0, &ma.Scale, onUpdate)
	form.AppendCheckBox(stager.sliderMirrorStage, formGroup, "Distinct Petal Frame Material", &ma.UseDistinctPetalColor, onUpdate)

	form.StartAccordion(stager.sliderMirrorStage, formGroup, "Glazed Ceramic Support", true)
	form.AppendSlider(stager.sliderMirrorStage, formGroup, "Support Altitude", 0.0, 0.5, 0.005, &ma.SupportAltitude, onUpdate)
	form.AppendSlider(stager.sliderMirrorStage, formGroup, "Support Border Width", 0.02, 0.6, 0.005, &ma.SupportBorderWidth, onUpdate)
	form.AppendSlider(stager.sliderMirrorStage, formGroup, "Support Back Thickness", 0.02, 0.4, 0.005, &ma.SupportBackThickness, onUpdate)
	form.EndAccordion(stager.sliderMirrorStage, formGroup)

	stager.sliderMirrorStage.Commit()
}

func (stager *Stager) ux_slider_table() {
	if stager.selectedLibrary != nil {
		stager.populateLibraryControlsForm(stager.sliderTableStage, stager.selectedLibrary)
		return
	}
	plant := stager.selectedPlant
	if plant == nil {
		plant = stager.GetCurrentPlant()
	}

	stager.sliderTableStage.Reset()

	if plant == nil || plant.PlantType != Table || plant.TableAbstract == nil {
		stager.sliderTableStage.Commit()
		return
	}

	ta := plant.TableAbstract
	onUpdate := stager.OnAfterUpdateSliderElement
	formGroup := form.NewLiveFormGroup(stager.sliderTableStage, "Table Controls")

	form.StartAccordion(stager.sliderTableStage, formGroup, "Plant Lattice", true)
	appendPlantLatticeSliders(stager.sliderTableStage, formGroup, plant, onUpdate)
	form.AppendSlider(stager.sliderTableStage, formGroup, "Radial Repetition", 1, 6, 1, &ta.RadialRepetitions, onUpdate)
	form.AppendCheckBox(stager.sliderTableStage, formGroup, "Reverse Chirality (expo.ghx)", &ta.IsReverseChirality, onUpdate)
	form.AppendSlider(stager.sliderTableStage, formGroup, "Transparency", 0.0, 1.0, 0.05, &ta.Transparency, onUpdate)

	form.StartAccordion(stager.sliderTableStage, formGroup, "Modular Extensions & Legs", true)
	form.AppendSlider(stager.sliderTableStage, formGroup, "Extension Count", 1, 8, 1, &ta.ExtensionCount, onUpdate)
	form.AppendCheckBox(stager.sliderTableStage, formGroup, "Stacked Mode", &ta.IsStackedMode, onUpdate)
	if !ta.IsStackedMode {
		form.AppendSlider(stager.sliderTableStage, formGroup, "Explosion Separation", 0.0, 1.0, 0.01, &ta.ExplosionOffset, onUpdate)
	}
	form.AppendSlider(stager.sliderTableStage, formGroup, "Tip Fillet Radius", 0.0, 0.25, 0.005, &ta.TipFilletRadius, onUpdate)
	form.AppendSlider(stager.sliderTableStage, formGroup, "Gap Offset", 0.0, 0.1, 0.002, &ta.GapOffset, onUpdate)
	form.AppendSlider(stager.sliderTableStage, formGroup, "Tabletop Thickness", 0.02, 3.0, 0.005, &ta.TableThickness, onUpdate)
	form.AppendSlider(stager.sliderTableStage, formGroup, "Legs Height", 0.001, 3.0, 0.001, &ta.LegsHeight, onUpdate)
	form.AppendSlider(stager.sliderTableStage, formGroup, "Leg Radius", 0.00, 0.25, 0.005, &ta.LegRadius, onUpdate)
	form.AppendSlider(stager.sliderTableStage, formGroup, "Inner Leg Inset", 0.05, 0.6, 0.01, &ta.InnerLegInset, onUpdate)
	form.AppendSlider(stager.sliderTableStage, formGroup, "Ext Leg Inset", 0.02, 0.4, 0.005, &ta.ExtLegInset, onUpdate)
	form.AppendSlider(stager.sliderTableStage, formGroup, "Scale", 100.0, 800.0, 5.0, &ta.Scale, onUpdate)
	form.EndAccordion(stager.sliderTableStage, formGroup)

	stager.sliderTableStage.Commit()
}

func (stager *Stager) ux_slider_sofa() {
	if stager.selectedLibrary != nil {
		stager.populateLibraryControlsForm(stager.sliderSofaStage, stager.selectedLibrary)
		return
	}
	plant := stager.selectedPlant
	if plant == nil {
		plant = stager.GetCurrentPlant()
	}

	stager.sliderSofaStage.Reset()

	if plant == nil || plant.PlantType != Sofa || plant.SofaAbstract == nil {
		stager.sliderSofaStage.Commit()
		return
	}

	sa := plant.SofaAbstract
	onUpdate := stager.OnAfterUpdateSliderElement
	formGroup := form.NewLiveFormGroup(stager.sliderSofaStage, "Sofa Controls")

	form.StartAccordion(stager.sliderSofaStage, formGroup, "Anamorphic Perspective Illusion", true)
	form.AppendSlider(stager.sliderSofaStage, formGroup, "Deformation", 0.0, 1.0, 0.01, &sa.Deformation, onUpdate)
	form.AppendCheckBox(stager.sliderSofaStage, formGroup, "View From Spectator Right Eye", &sa.IsViewFromRightEye, onUpdate)
	form.AppendSlider(stager.sliderSofaStage, formGroup, "Spectator Distance (m)", 1.0, 8.0, 0.05, &sa.SpectatorDistance, onUpdate)
	form.AppendSlider(stager.sliderSofaStage, formGroup, "Spectator Height (m)", 1.00, 2.20, 0.01, &sa.SpectatorHeight, onUpdate)
	form.AppendSlider(stager.sliderSofaStage, formGroup, "Random Seed", 1, 100, 1, &sa.RandomSeed, onUpdate)
	form.AppendSlider(stager.sliderSofaStage, formGroup, "Transparency", 0.0, 1.0, 0.05, &sa.Transparency, onUpdate)

	form.StartAccordion(stager.sliderSofaStage, formGroup, "2-Seater Sofa Geometry (m)", true)
	form.AppendSlider(stager.sliderSofaStage, formGroup, "Width (m)", 1.10, 2.80, 0.02, &sa.Width, onUpdate)
	form.AppendSlider(stager.sliderSofaStage, formGroup, "Depth (m)", 0.55, 1.40, 0.02, &sa.Depth, onUpdate)
	form.AppendSlider(stager.sliderSofaStage, formGroup, "Seat Height (m)", 0.25, 0.55, 0.01, &sa.SeatHeight, onUpdate)
	form.AppendSlider(stager.sliderSofaStage, formGroup, "Armrest Height (m)", 0.40, 0.80, 0.01, &sa.ArmrestHeight, onUpdate)
	form.AppendSlider(stager.sliderSofaStage, formGroup, "Backrest Height (m)", 0.55, 1.15, 0.01, &sa.BackrestHeight, onUpdate)
	form.AppendSlider(stager.sliderSofaStage, formGroup, "Armrest Width (m)", 0.08, 0.40, 0.01, &sa.ArmrestWidth, onUpdate)
	form.AppendSlider(stager.sliderSofaStage, formGroup, "Backrest Thickness (m)", 0.10, 0.40, 0.01, &sa.BackrestThickness, onUpdate)
	form.EndAccordion(stager.sliderSofaStage, formGroup)

	stager.sliderSofaStage.Commit()
}

func (stager *Stager) OnAfterUpdateSliderElement() {

	stager.enforceSemantic()
	stager.ux_tree()
	stager.ux_svg_plant_diagram()
	stager.ux_svg_music()
	stager.ux_tone_music()
	stager.ux_cursor_music()
	stager.UpdateThreeJSStage()
	stager.UpdateStool3DStage()
	stager.UpdateClockLegacy3DStage()
	stager.UpdateClock3DStage()
	stager.UpdateMirror3DStage()
	stager.UpdateTable3DStage()
	stager.UpdateSofa3DStage()
	stager.UpdatePlant3DStage()

	stager.stage.CommitWithSuspendedCallbacks()
	stager.button()
}

func getActive2DDiagramZoom(plant *PlantAbstract) *float64 {
	if plant == nil {
		return nil
	}

	if plant.CurrentView == VIEW_VASE_2D || plant.CurrentView == VIEW_SUSPENSION_2D || plant.CurrentView == VIEW_TELESCOPIC_STOOL_2D || plant.CurrentView == VIEW_VASE_TRAPEZE_2D {
		for _, d := range plant.Vase2DDiagrams {
			if d.IsChecked {
				return &d.Zoom
			}
		}
		if len(plant.Vase2DDiagrams) > 0 {
			return &plant.Vase2DDiagrams[0].Zoom
		}
	}

	if plant.PlantType == Stool {
		for _, d := range plant.Stool2DDiagrams {
			if d.IsChecked {
				return &d.Zoom
			}
		}
	}

	if plant.PlantType == Clock {
		for _, d := range plant.Clock2DDiagrams {
			if d.IsChecked {
				return &d.Zoom
			}
		}
	}

	for _, d := range plant.Plant2DDiagrams {
		if d.IsChecked {
			return &d.Zoom
		}
	}
	if len(plant.Plant2DDiagrams) > 0 {
		return &plant.Plant2DDiagrams[0].Zoom
	}
	if len(plant.Vase2DDiagrams) > 0 {
		return &plant.Vase2DDiagrams[0].Zoom
	}
	if len(plant.Stool2DDiagrams) > 0 {
		return &plant.Stool2DDiagrams[0].Zoom
	}
	if len(plant.Clock2DDiagrams) > 0 {
		return &plant.Clock2DDiagrams[0].Zoom
	}

	return nil
}

func (stager *Stager) getActive2DDiagramZoom(plant *PlantAbstract) *float64 {
	return getActive2DDiagramZoom(plant)
}

func GetPlant2DZoom(plant *PlantAbstract) float64 {
	if plant == nil {
		return 1.0
	}
	zPtr := getActive2DDiagramZoom(plant)
	if zPtr != nil && *zPtr > 0 {
		return *zPtr
	}
	return 1.0
}

func (stager *Stager) GetPlant2DZoom(plant *PlantAbstract) float64 {
	return GetPlant2DZoom(plant)
}

func getActivePlant3DCylinderTransparency(plant *PlantAbstract) *float64 {
	if plant == nil {
		return nil
	}
	for _, d := range plant.Plant3DDiagrams {
		if d.IsChecked && d.StemCylinder3DShape != nil {
			return &d.StemCylinder3DShape.Transparency
		}
	}
	if len(plant.Plant3DDiagrams) > 0 && plant.Plant3DDiagrams[0].StemCylinder3DShape != nil {
		return &plant.Plant3DDiagrams[0].StemCylinder3DShape.Transparency
	}
	return nil
}

func (stager *Stager) getActivePlant3DCylinderTransparency(plant *PlantAbstract) *float64 {
	return getActivePlant3DCylinderTransparency(plant)
}

func getActiveTubeVase3DDiagram(plant *PlantAbstract) *TubeVase3DDiagram {
	if plant == nil {
		return nil
	}
	for _, d := range plant.TubeVase3DDiagrams {
		if d.IsChecked {
			return d
		}
	}
	if len(plant.TubeVase3DDiagrams) > 0 {
		return plant.TubeVase3DDiagrams[0]
	}
	return nil
}
