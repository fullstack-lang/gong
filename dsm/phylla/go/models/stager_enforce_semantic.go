package models

import (
	"fmt"
	"log"
	"time"
)

func (stager *Stager) logAndNotify(message string) {
	log.Println(message)
	if stager.probeForm != nil {
		stager.probeForm.AddNotification(time.Now(), message)
	}
}

func (stager *Stager) enforceSemantic() (needCommit bool) {
	stage := stager.stage
	if stager.selectedLibrary != nil {
		if _, ok := stage.Librarys[stager.selectedLibrary]; !ok {
			stager.selectedLibrary = nil
		}
	}
	needCommit = stager.enforceThereIsARootLibrary() || needCommit

	// computes fields that are not persisted
	stager.enforceOwningLibraryAndObjects()
	stager.enforceDiagramMaps()

	pass := 0
	for {
		if pass > 10 {
			stager.logAndNotify("Semantic enforcement reached maximum number of passes (10). Breaking loop.")
			break
		}
		if stager.enforceSemanticOnePass(false, stage) {
			needCommit = true
			stager.logAndNotify(fmt.Sprint("Stage was modified to enforce semantic, pass ", pass))
			pass++
		} else {
			break
		}
	}

	// computes fields that are not persisted
	stager.enforceOwningLibraryAndObjects()
	stager.enforceDiagramMaps()

	notifiedVaseTrapeze := stager.logVaseTrapezeUnoccupiedInteriorSurfaceProportion()

	if needCommit || notifiedVaseTrapeze {
		if stager.probeForm != nil {
			stager.probeForm.CommitNotificationTable()
		}
	}
	if needCommit {
		stage.CommitWithSuspendedCallbacks()
	}

	return
}

func (stager *Stager) logVaseTrapezeUnoccupiedInteriorSurfaceProportion() bool {
	plant := stager.selectedPlant
	if plant == nil {
		plant = stager.GetCurrentPlant()
	}
	if plant == nil || plant.PlantType != VaseTrapeze || plant.TubeVaseAbstract == nil {
		return false
	}
	notified := false
	if unoccupiedSurface, interiorSurface, proportion, ok := ComputeVaseTrapezeUnoccupiedInteriorSurfaceProportion(plant); ok {
		stager.logAndNotify(fmt.Sprintf(
			"Plant %s: unoccupied : %.4f (%.2f%%) [unoccupied: %.2f mm², interior: %.2f mm²]",
			plant.Name, proportion, proportion*100.0, unoccupiedSurface, interiorSurface,
		))
		notified = true
	}
	if m, ok := computeVaseTrapezePotMetrics(plant); ok {
		potNote := ""
		if !m.hasRingBottom {
			potNote = ", open ring (no bottom)"
		}
		matLabel := "terracotta"
		if m.isSteppedLip {
			matLabel = "moulded plastic"
		}
		stager.logAndNotify(fmt.Sprintf(
			"Plant %s: pot weight (%s %.2f g/cm³) : %.2f kg [solid: %.2f cm³ (%.2f L), Øout: %.1f mm, H: %.1f mm%s]",
			plant.Name, matLabel, m.densityGPerCm3, m.weightKg,
			m.solidVolumeCm3, m.solidVolumeCm3/1000.0, m.outerRimDiamMM, m.potHeightMM, potNote,
		))

		lipDetail := fmt.Sprintf("wall only: %.2f mm (std wall: %.2f mm), HasLip=false", m.wallThickMM, m.stdWallThickMM)
		if m.hasLip {
			if m.isSteppedLip {
				lipDetail = fmt.Sprintf("stepped uniform wall: %.2f mm, step: +%.2f mm (std wall: %.2f mm), collarH: %.1f mm",
					m.wallThickMM, m.lipOverhangMM, m.stdWallThickMM, m.lipCollarHeightMM)
			} else {
				lipDetail = fmt.Sprintf("wall: %.2f + lip: %.2f mm (std wall: %.2f mm), collarH: %.1f mm",
					m.wallThickMM, m.lipOverhangMM, m.stdWallThickMM, m.lipCollarHeightMM)
			}
		}
		stager.logAndNotify(fmt.Sprintf(
			"Plant %s: lip thickness : %.2f mm vs %.2f mm std (%+.2f mm, %+.1f%%) [%s]",
			plant.Name, m.lipThickMM, m.stdLipThickMM, m.lipDiffMM, m.lipDiffPct, lipDetail,
		))

		bottomDetail := "no floor (enable Ring Bottom for a working pot)"
		if m.hasRingBottom {
			bottomDetail = fmt.Sprintf("net slab: %.2f mm, at drain: %.2f mm, gross: %.2f mm",
				m.bottomSlabMM, m.bottomDrainMM, m.bottomGrossMM)
		}
		stager.logAndNotify(fmt.Sprintf(
			"Plant %s: bottom thickness : %.2f mm vs %.2f mm std (%+.2f mm, %+.1f%%) [%s]",
			plant.Name, m.bottomSlabMM, m.stdBottomThickMM, m.bottomDiffMM, m.bottomDiffPct, bottomDetail,
		))
		notified = true
	}
	return notified
}

func (stager *Stager) enforceSemanticOnePass(needCommit bool, stage *Stage) bool {
	methods := []struct {
		name   string
		fn     func() bool
		notify bool
	}{
		// abstract semantic checks
		{"Clean the stage", func() bool { return stage.Clean() }, true},
		{"Enforce orphans abstract element", stager.enforceOrphansAbstractElement, true},
		{"Enforce orphan shape remove", stager.enforceOrphanShapeRemove, true},
		{"Enforce default values", stager.enforceDefaultValues, true},
		{"Enforce N <= M", stager.enforcePlantNM, true},
		{"Enforce duplicate remove", stager.enforceDuplicateRemove, true},
		{"Enforce single selected plant", stager.enforceSingleSelectedPlant, true},
		{"Enforce plant has diagram", stager.enforcePlantHasDiagram, true},

		// concrete semantic checks
		{"Enforce plant has axes", stager.enforcePlantHasAxes, true},
		{"Enforce axes shape name", stager.enforceAxesShapeName, true},
		{"Enforce plant has rhombus stuff", stager.enforcePlantHasRhombusStuff, true},
		{"Enforce rhombus stuff name", stager.enforceRhombusStuffName, true},
		{"Enforce plant has tube vase abstract", stager.enforcePlantHasTubeVaseAbstract, true},
		{"Enforce tube vase abstract name", stager.enforceTubeVaseAbstractName, true},
		{"Enforce plant has stool abstract", stager.enforcePlantHasStoolAbstract, true},
		{"Enforce stool abstract name", stager.enforceStoolAbstractName, true},
		{"Enforce plant has clock legacy abstract", stager.enforcePlantHasClockLegacyAbstract, true},
		{"Enforce clock legacy abstract name", stager.enforceClockLegacyAbstractName, true},
		{"Enforce plant has clock abstract", stager.enforcePlantHasClockAbstract, true},
		{"Enforce clock abstract name", stager.enforceClockAbstractName, true},
		{"Enforce plant has mirror abstract", stager.enforcePlantHasMirrorAbstract, true},
		{"Enforce mirror abstract name", stager.enforceMirrorAbstractName, true},
		{"Enforce plant has table abstract", stager.enforcePlantHasTableAbstract, true},
		{"Enforce table abstract name", stager.enforceTableAbstractName, true},
		{"Enforce plant has sofa abstract", stager.enforcePlantHasSofaAbstract, true},
		{"Enforce sofa abstract name", stager.enforceSofaAbstractName, true},
		{"Enforce plant has music abstract", stager.enforcePlantHasMusicAbstract, true},
		{"Enforce music abstract name", stager.enforceMusicAbstractName, true},
		{"Enforce plant has reference rhombus", stager.enforcePlantHasReferenceRhombus, true},
		{"Enforce reference rhombus name", stager.enforceReferenceRhombusName, true},
		{"Enforce plant has grid path shape", stager.enforcePlantHasGridPathShape, true},
		{"Enforce grid path shape name", stager.enforceGridPathShapeName, true},
		{"Enforce plant has initial rhombus grid shape", stager.enforcePlantHasInitialRhombusGridShape, true},
		{"Enforce initial rhombus grid shape name", stager.enforceInitialRhombusGridShapeName, true},
		{"Enforce plant has explanation text shape", stager.enforcePlantHasExplanationTextShape, true},
		{"Enforce explanation text shape name", stager.enforceExplanationTextShapeName, true},
		{"Enforce plant has rotated shapes", stager.enforcePlantHasRotatedShapes, true},
		{"Enforce rotated shapes names", stager.enforceRotatedShapesNames, true},
		{"Enforce tube vase has shapes", stager.enforceTubeVaseHasShapes, true},
		{"Enforce tube vase shape names", stager.enforceTubeVaseShapeNames, true},
		{"Enforce plant has growth vector shape", stager.enforcePlantHasPlantCircumferenceShape, true},
		{"Enforce growth vector shape name", stager.enforcePlantCircumferenceShapeName, true},
		{"Enforce diagram shapes", stager.enforceDiagramShapes, true},

		// continuous shape geometry recalculations (normal runtime behavior, not notified)
		{"Enforce compute growth vector shape", stager.enforceComputePlantCircumferenceShape, false},
		{"Enforce rhombus grid shape has rhombuses", stager.enforcePlantRhombusGridShapeHasRhombuses, false},
		{"Enforce plant rotation ratio heights", stager.enforcePlantRotationRatioHeights, false},
	}

	for _, method := range methods {
		modified := method.fn()
		if modified {
			if method.notify {
				stager.logAndNotify(fmt.Sprintf("Semantic check '%s' generated a stage modification", method.name))
			}
			needCommit = true
		}
	}

	return needCommit
}

func (stager *Stager) enforceSingleSelectedPlant() bool {
	modified := false

	hasChecked := func(p *PlantAbstract) bool {
		if p == nil {
			return false
		}
		for _, d := range p.Plant2DDiagrams {
			if d.IsChecked {
				return true
			}
		}
		for _, d := range p.Plant3DDiagrams {
			if d.IsChecked {
				return true
			}
		}
		for _, d := range p.Vase2DDiagrams {
			if d.IsChecked {
				return true
			}
		}
		for _, d := range p.TubeVase3DDiagrams {
			if d.IsChecked {
				return true
			}
		}
		for _, d := range p.Stool2DDiagrams {
			if d.IsChecked {
				return true
			}
		}
		for _, d := range p.Stool3DDiagrams {
			if d.IsChecked {
				return true
			}
		}
		for _, d := range p.ClockLegacy3DDiagrams {
			if d.IsChecked {
				return true
			}
		}
		for _, d := range p.Clock2DDiagrams {
			if d.IsChecked {
				return true
			}
		}
		for _, d := range p.Clock3DDiagrams {
			if d.IsChecked {
				return true
			}
		}
		for _, d := range p.Mirror3DDiagrams {
			if d.IsChecked {
				return true
			}
		}
		for _, d := range p.Table3DDiagrams {
			if d.IsChecked {
				return true
			}
		}
		for _, d := range p.Sofa3DDiagrams {
			if d.IsChecked {
				return true
			}
		}
		if p.MusicAbstract != nil && p.MusicAbstract.IsChecked {
			return true
		}
		return false
	}

	// Try to find if any diagram across all plants is checked, prioritizing selectedPlant or IsSelected
	var plantWithCheckedDiagram *PlantAbstract
	if hasChecked(stager.selectedPlant) {
		plantWithCheckedDiagram = stager.selectedPlant
	} else {
		for plant := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
			if plant.IsSelected && hasChecked(plant) {
				plantWithCheckedDiagram = plant
				break
			}
		}
		if plantWithCheckedDiagram == nil {
			for plant := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
				if hasChecked(plant) {
					plantWithCheckedDiagram = plant
					break
				}
			}
		}
	}

	if plantWithCheckedDiagram != nil {
		for plant := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
			shouldBeSelected := (plant == plantWithCheckedDiagram)
			if plant.IsSelected != shouldBeSelected {
				plant.IsSelected = shouldBeSelected
				modified = true
				if shouldBeSelected {
					stager.logAndNotify(fmt.Sprintf("Selected plant set to %s", plant.Name))
				}
			}
			if !shouldBeSelected {
				for _, d := range plant.Plant2DDiagrams {
					if d.IsChecked {
						d.IsChecked = false
						modified = true
					}
				}
				for _, d := range plant.Plant3DDiagrams {
					if d.IsChecked {
						d.IsChecked = false
						modified = true
					}
				}
				for _, d := range plant.Vase2DDiagrams {
					if d.IsChecked {
						d.IsChecked = false
						modified = true
					}
				}
				for _, d := range plant.TubeVase3DDiagrams {
					if d.IsChecked {
						d.IsChecked = false
						modified = true
					}
				}
				for _, d := range plant.Stool2DDiagrams {
					if d.IsChecked {
						d.IsChecked = false
						modified = true
					}
				}
				for _, d := range plant.Stool3DDiagrams {
					if d.IsChecked {
						d.IsChecked = false
						modified = true
					}
				}
				for _, d := range plant.ClockLegacy3DDiagrams {
					if d.IsChecked {
						d.IsChecked = false
						modified = true
					}
				}
				for _, d := range plant.Clock2DDiagrams {
					if d.IsChecked {
						d.IsChecked = false
						modified = true
					}
				}
				for _, d := range plant.Clock3DDiagrams {
					if d.IsChecked {
						d.IsChecked = false
						modified = true
					}
				}
				for _, d := range plant.Mirror3DDiagrams {
					if d.IsChecked {
						d.IsChecked = false
						modified = true
					}
				}
				for _, d := range plant.Table3DDiagrams {
					if d.IsChecked {
						d.IsChecked = false
						modified = true
					}
				}
				for _, d := range plant.Sofa3DDiagrams {
					if d.IsChecked {
						d.IsChecked = false
						modified = true
					}
				}
				if plant.MusicAbstract != nil && plant.MusicAbstract.IsChecked {
					plant.MusicAbstract.IsChecked = false
					modified = true
				}
			}
		}
		if stager.selectedPlant != plantWithCheckedDiagram {
			stager.selectedPlant = plantWithCheckedDiagram
		}
	} else {
		var selectedPlant *PlantAbstract
		plants := *stager.stage.GetInstancesSet[*PlantAbstract]()
		for plant := range plants {
			if plant.IsSelected {
				if selectedPlant == nil {
					selectedPlant = plant
				} else {
					plant.IsSelected = false
					modified = true
					stager.logAndNotify(fmt.Sprintf("Deselected plant %s (only single selected plant allowed)", plant.Name))
				}
			}
		}

		checkDefaultDiagramForPlant := func(p *PlantAbstract) {
			if p.PlantType.IsCylindricalRingStack() {
				if len(p.TubeVase3DDiagrams) > 0 {
					p.TubeVase3DDiagrams[0].IsChecked = true
					p.TubeVase3DDiagrams[0].IsExpanded = true
					p.IsTubeVase3DDiagramsNodeExpanded = true
				} else if len(p.Vase2DDiagrams) > 0 {
					p.Vase2DDiagrams[0].IsChecked = true
				}
			} else if p.PlantType == VaseTrapeze {
				if len(p.TubeVase3DDiagrams) > 0 {
					p.TubeVase3DDiagrams[0].IsChecked = true
					p.TubeVase3DDiagrams[0].IsExpanded = true
					p.IsTubeVase3DDiagramsNodeExpanded = true
				} else if len(p.Vase2DDiagrams) > 0 {
					p.Vase2DDiagrams[0].IsChecked = true
				}
			} else if p.PlantType == Stool {
				if len(p.Stool3DDiagrams) > 0 {
					p.Stool3DDiagrams[0].IsChecked = true
					p.Stool3DDiagrams[0].IsExpanded = true
					p.IsStool3DDiagramsNodeExpanded = true
				} else if len(p.Stool2DDiagrams) > 0 {
					p.Stool2DDiagrams[0].IsChecked = true
				}
			} else if p.PlantType == ClockLegacy {
				if len(p.ClockLegacy3DDiagrams) > 0 {
					p.ClockLegacy3DDiagrams[0].IsChecked = true
					p.ClockLegacy3DDiagrams[0].IsExpanded = true
					p.IsClockLegacy3DDiagramsNodeExpanded = true
				}
			} else if p.PlantType == Clock {
				if len(p.Clock3DDiagrams) > 0 {
					p.Clock3DDiagrams[0].IsChecked = true
					p.Clock3DDiagrams[0].IsExpanded = true
					p.IsClock3DDiagramsNodeExpanded = true
				} else if len(p.Clock2DDiagrams) > 0 {
					p.Clock2DDiagrams[0].IsChecked = true
				}
			} else if p.PlantType == Mirror {
				if len(p.Mirror3DDiagrams) > 0 {
					p.Mirror3DDiagrams[0].IsChecked = true
					p.Mirror3DDiagrams[0].IsExpanded = true
					p.IsMirror3DDiagramsNodeExpanded = true
				}
			} else if p.PlantType == Table {
				if len(p.Table3DDiagrams) > 0 {
					p.Table3DDiagrams[0].IsChecked = true
					p.Table3DDiagrams[0].IsExpanded = true
					p.IsTable3DDiagramsNodeExpanded = true
				}
			} else if p.PlantType == Sofa {
				if len(p.Sofa3DDiagrams) > 0 {
					p.Sofa3DDiagrams[0].IsChecked = true
					p.Sofa3DDiagrams[0].IsExpanded = true
					p.IsSofa3DDiagramsNodeExpanded = true
				}
			} else {
				if len(p.Plant2DDiagrams) > 0 {
					p.Plant2DDiagrams[0].IsChecked = true
				}
			}
		}

		if selectedPlant != nil {
			if stager.selectedPlant != selectedPlant {
				stager.selectedPlant = selectedPlant
			}
			checkDefaultDiagramForPlant(selectedPlant)
			modified = true
			stager.logAndNotify(fmt.Sprintf("Plant %s: checked default diagram", selectedPlant.Name))
		} else if len(plants) > 0 {
			for plant := range plants {
				plant.IsSelected = true
				stager.selectedPlant = plant
				checkDefaultDiagramForPlant(plant)
				modified = true
				stager.logAndNotify(fmt.Sprintf("Selected default plant %s and checked default diagram", plant.Name))
				break
			}
		} else {
			if stager.selectedPlant != nil {
				stager.selectedPlant = nil
			}
		}
	}

	if stager.selectedPlant != nil && stager.selectedPlant.CurrentView != VIEW_RAYTRACED_RENDER {
		if stager.selectedPlant.PlantType == Plant && stager.selectedPlant.CurrentView != VIEW_PLANT_2D && stager.selectedPlant.CurrentView != VIEW_PLANT_3D && stager.selectedPlant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			stager.selectedPlant.CurrentView = VIEW_PLANT_2D
			modified = true
			stager.logAndNotify(fmt.Sprintf("Plant %s: reset invalid CurrentView to VIEW_PLANT_2D", stager.selectedPlant.Name))
		} else if stager.selectedPlant.PlantType == Stool && stager.selectedPlant.CurrentView != VIEW_PLANT_2D && stager.selectedPlant.CurrentView != VIEW_PLANT_3D && stager.selectedPlant.CurrentView != VIEW_STOOL_3D && stager.selectedPlant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			stager.selectedPlant.CurrentView = VIEW_PLANT_2D
			modified = true
			stager.logAndNotify(fmt.Sprintf("Plant %s: reset invalid CurrentView to VIEW_PLANT_2D", stager.selectedPlant.Name))
		} else if stager.selectedPlant.PlantType == ClockLegacy && stager.selectedPlant.CurrentView != VIEW_PLANT_2D && stager.selectedPlant.CurrentView != VIEW_PLANT_3D && stager.selectedPlant.CurrentView != VIEW_CLOCK_LEGACY_3D && stager.selectedPlant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			stager.selectedPlant.CurrentView = VIEW_PLANT_2D
			modified = true
			stager.logAndNotify(fmt.Sprintf("Plant %s: reset invalid CurrentView to VIEW_PLANT_2D", stager.selectedPlant.Name))
		} else if stager.selectedPlant.PlantType == Clock && stager.selectedPlant.CurrentView != VIEW_PLANT_2D && stager.selectedPlant.CurrentView != VIEW_PLANT_3D && stager.selectedPlant.CurrentView != VIEW_CLOCK_3D && stager.selectedPlant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			stager.selectedPlant.CurrentView = VIEW_PLANT_2D
			modified = true
			stager.logAndNotify(fmt.Sprintf("Plant %s: reset invalid CurrentView to VIEW_PLANT_2D", stager.selectedPlant.Name))
		} else if stager.selectedPlant.PlantType == Mirror && stager.selectedPlant.CurrentView != VIEW_PLANT_2D && stager.selectedPlant.CurrentView != VIEW_PLANT_3D && stager.selectedPlant.CurrentView != VIEW_MIRROR_3D && stager.selectedPlant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			stager.selectedPlant.CurrentView = VIEW_PLANT_2D
			modified = true
			stager.logAndNotify(fmt.Sprintf("Plant %s: reset invalid CurrentView to VIEW_PLANT_2D", stager.selectedPlant.Name))
		} else if stager.selectedPlant.PlantType == Table && stager.selectedPlant.CurrentView != VIEW_PLANT_2D && stager.selectedPlant.CurrentView != VIEW_PLANT_3D && stager.selectedPlant.CurrentView != VIEW_TABLE_3D && stager.selectedPlant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			stager.selectedPlant.CurrentView = VIEW_PLANT_2D
			modified = true
			stager.logAndNotify(fmt.Sprintf("Plant %s: reset invalid CurrentView to VIEW_PLANT_2D", stager.selectedPlant.Name))
		} else if stager.selectedPlant.PlantType == Sofa && stager.selectedPlant.CurrentView != VIEW_PLANT_2D && stager.selectedPlant.CurrentView != VIEW_PLANT_3D && stager.selectedPlant.CurrentView != VIEW_SOFA_3D && stager.selectedPlant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			stager.selectedPlant.CurrentView = VIEW_SOFA_3D
			modified = true
			stager.logAndNotify(fmt.Sprintf("Plant %s: reset invalid CurrentView to VIEW_SOFA_3D", stager.selectedPlant.Name))
		} else if stager.selectedPlant.PlantType == Suspension && stager.selectedPlant.CurrentView != VIEW_PLANT_2D && stager.selectedPlant.CurrentView != VIEW_PLANT_3D && stager.selectedPlant.CurrentView != VIEW_VASE_FORM && stager.selectedPlant.CurrentView != VIEW_VASE_2D && stager.selectedPlant.CurrentView != VIEW_SUSPENSION_2D && stager.selectedPlant.CurrentView != VIEW_SUSPENSION_3D && stager.selectedPlant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			stager.selectedPlant.CurrentView = VIEW_PLANT_2D
			modified = true
			stager.logAndNotify(fmt.Sprintf("Plant %s: reset invalid CurrentView to VIEW_PLANT_2D", stager.selectedPlant.Name))
		} else if stager.selectedPlant.PlantType == TelescopicStool && stager.selectedPlant.CurrentView != VIEW_PLANT_2D && stager.selectedPlant.CurrentView != VIEW_PLANT_3D && stager.selectedPlant.CurrentView != VIEW_VASE_FORM && stager.selectedPlant.CurrentView != VIEW_VASE_2D && stager.selectedPlant.CurrentView != VIEW_TELESCOPIC_STOOL_2D && stager.selectedPlant.CurrentView != VIEW_TELESCOPIC_STOOL_3D && stager.selectedPlant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			stager.selectedPlant.CurrentView = VIEW_PLANT_2D
			modified = true
			stager.logAndNotify(fmt.Sprintf("Plant %s: reset invalid CurrentView to VIEW_PLANT_2D", stager.selectedPlant.Name))
		} else if stager.selectedPlant.PlantType == VaseTrapeze && stager.selectedPlant.CurrentView != VIEW_PLANT_2D && stager.selectedPlant.CurrentView != VIEW_PLANT_3D && stager.selectedPlant.CurrentView != VIEW_VASE_FORM && stager.selectedPlant.CurrentView != VIEW_VASE_TRAPEZE_2D && stager.selectedPlant.CurrentView != VIEW_VASE_TRAPEZE_3D && stager.selectedPlant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			stager.selectedPlant.CurrentView = VIEW_PLANT_2D
			modified = true
			stager.logAndNotify(fmt.Sprintf("Plant %s: reset invalid CurrentView to VIEW_PLANT_2D", stager.selectedPlant.Name))
		}
	}

	return modified
}
func (stager *Stager) enforcePlantRotationRatioHeights() bool {
	modified := false
	for plant := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
		if !plant.PlantType.IsCylindricalRingStack() || plant.TubeVaseAbstract == nil {
			continue
		}
		h0 := ComputeStackHeightForRotationRatio(plant, 0.0)
		if plant.TubeVaseAbstract.heightAtRotRatio0 != h0 {
			plant.TubeVaseAbstract.heightAtRotRatio0 = h0
			modified = true
		}
		h1 := ComputeStackHeightForRotationRatio(plant, 1.0)
		if plant.TubeVaseAbstract.heightAtRotRatio1 != h1 {
			plant.TubeVaseAbstract.heightAtRotRatio1 = h1
			modified = true
		}
	}
	return modified
}
