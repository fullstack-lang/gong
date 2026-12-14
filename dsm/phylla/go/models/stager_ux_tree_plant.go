package models

import (
	"encoding/base64"
	"fmt"
	"time"

	load "github.com/fullstack-lang/gong/lib/load/go/models"
	buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/music"
)

func (stager *Stager) treePlant(plant *PlantAbstract, parentNodes *[]*tree.Node, currentView ViewType) {
	nodeName := plant.Name
	if !plant.isInRenameMode && plant.PlantType.IsCylindricalRingStack() && plant.TubeVaseAbstract != nil {
		h0 := plant.TubeVaseAbstract.heightAtRotRatio0
		h1 := plant.TubeVaseAbstract.heightAtRotRatio1
		var ratio float64
		if h0 > 0 {
			ratio = h1 / h0
		}
		nodeName = fmt.Sprintf("%s (h(0): %.2f, h(1): %.2f, ratio: %.2f)", plant.Name, h0, h1, ratio)
	}

	plantNode := &tree.Node{
		Name:            nodeName,
		IsExpanded:      plant.IsExpanded,
		IsNodeClickable: true,
		IsInEditMode:    plant.isInRenameMode,
	}
	*parentNodes = append(*parentNodes, plantNode)

	plantNode.IsWithPreceedingIcon = true
	plantNode.HasToolTip = true
	plantNode.ToolTipPosition = tree.Right
	if plant.IsSelected {
		if stager.selectedLibrary == nil {
			plantNode.BackgroundColor = "lightgrey"
		} else {
			plantNode.BackgroundColor = ""
		}
		plantNode.PreceedingIcon = string(buttons.BUTTON_radio_button_checked)
		plantNode.ToolTipText = "Currently selected plant"
	} else {
		plantNode.BackgroundColor = ""
		plantNode.PreceedingIcon = string(buttons.BUTTON_radio_button_unchecked)
		plantNode.ToolTipText = "Click to select this plant"
	}

	addRenameButton(plant, plantNode, stager)

	plantNode.OnIsExpandedChange = stager.onIsExpandedChangeBool(&plant.IsExpanded)
	plantNode.OnNameChange = stager.onNameChange(plant)
	plantNode.OnClick = func(frontNode *tree.Node) {
		stager.probeForm.FillUpFormFromGongstruct(plant, GetPointerToGongstructName[*PlantAbstract]())

		for p := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
			p.IsSelected = (p == plant)
		}

		stager.selectedLibrary = nil
		stager.selectedPlant = plant
		plant.IsExpanded = true

		if stager.forceRaytracedView || currentView == VIEW_RAYTRACED_RENDER || plant.CurrentView == VIEW_RAYTRACED_RENDER {
			plant.CurrentView = VIEW_RAYTRACED_RENDER
		} else if plant.PlantType == Stool {
			if plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_STOOL_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
				plant.CurrentView = VIEW_STOOL_3D
			}
		} else if plant.PlantType == ClockLegacy {
			if plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_CLOCK_LEGACY_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
				plant.CurrentView = VIEW_CLOCK_LEGACY_3D
			}
		} else if plant.PlantType == Clock {
			if plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_CLOCK_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
				plant.CurrentView = VIEW_CLOCK_3D
			}
		} else if plant.PlantType == Mirror {
			if plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_MIRROR_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
				plant.CurrentView = VIEW_MIRROR_3D
			}
		} else if plant.PlantType == Table {
			if plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_TABLE_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
				plant.CurrentView = VIEW_TABLE_3D
			}
		} else if plant.PlantType == Sofa {
			if plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_SOFA_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
				plant.CurrentView = VIEW_SOFA_3D
			}
		} else if plant.PlantType == Suspension {
			if plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_VASE_FORM && plant.CurrentView != VIEW_VASE_2D && plant.CurrentView != VIEW_SUSPENSION_2D && plant.CurrentView != VIEW_SUSPENSION_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
				plant.CurrentView = VIEW_SUSPENSION_3D
			}
		} else if plant.PlantType == TelescopicStool {
			if plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_VASE_FORM && plant.CurrentView != VIEW_VASE_2D && plant.CurrentView != VIEW_TELESCOPIC_STOOL_2D && plant.CurrentView != VIEW_TELESCOPIC_STOOL_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
				plant.CurrentView = VIEW_TELESCOPIC_STOOL_3D
			}
		} else if plant.PlantType == VaseTrapeze {
			if plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_VASE_FORM && plant.CurrentView != VIEW_VASE_TRAPEZE_2D && plant.CurrentView != VIEW_VASE_TRAPEZE_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
				plant.CurrentView = VIEW_VASE_TRAPEZE_2D
			}
		} else if plant.PlantType == Music {
			if plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_MUSIC_SCORE && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
				plant.CurrentView = VIEW_MUSIC_SCORE
			}
		} else {
			if plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
				plant.CurrentView = VIEW_PLANT_2D
			}
		}

		// Uncheck all diagrams of other plants
		for otherPlant := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
			if otherPlant != plant {
				for _, d := range otherPlant.Plant2DDiagrams {
					d.IsChecked = false
				}
				for _, d := range otherPlant.Plant3DDiagrams {
					d.IsChecked = false
				}
				for _, d := range otherPlant.Vase2DDiagrams {
					d.IsChecked = false
				}
				for _, d := range otherPlant.TubeVase3DDiagrams {
					d.IsChecked = false
				}
				for _, d := range otherPlant.Stool2DDiagrams {
					d.IsChecked = false
				}
				for _, d := range otherPlant.Stool3DDiagrams {
					d.IsChecked = false
				}
				for _, d := range otherPlant.ClockLegacy3DDiagrams {
					d.IsChecked = false
				}
				for _, d := range otherPlant.Clock2DDiagrams {
					d.IsChecked = false
				}
				for _, d := range otherPlant.Clock3DDiagrams {
					d.IsChecked = false
				}
				for _, d := range otherPlant.Mirror3DDiagrams {
					d.IsChecked = false
				}
				for _, d := range otherPlant.Table3DDiagrams {
					d.IsChecked = false
				}
				for _, d := range otherPlant.Sofa3DDiagrams {
					d.IsChecked = false
				}
				if otherPlant.MusicAbstract != nil {
					otherPlant.MusicAbstract.IsChecked = false
				}
			}
		}

		// Ensure one diagram is checked for the current view
		hasCheckedDiagramForView := false
		switch plant.CurrentView {
		case VIEW_PLANT_3D:
			for _, d := range plant.Plant3DDiagrams {
				if d.IsChecked {
					hasCheckedDiagramForView = true
					break
				}
			}
			if !hasCheckedDiagramForView && len(plant.Plant3DDiagrams) > 0 {
				uncheckAllDiagrams(stager)
				plant.Plant3DDiagrams[0].IsChecked = true
				plant.Plant3DDiagrams[0].IsExpanded = true
			}
		case VIEW_PLANT_2D:
			for _, d := range plant.Plant2DDiagrams {
				if d.IsChecked {
					hasCheckedDiagramForView = true
					break
				}
			}
			if !hasCheckedDiagramForView && len(plant.Plant2DDiagrams) > 0 {
				uncheckAllDiagrams(stager)
				plant.Plant2DDiagrams[0].IsChecked = true
				plant.Plant2DDiagrams[0].IsExpanded = true
			}
		case VIEW_VASE_2D, VIEW_SUSPENSION_2D, VIEW_TELESCOPIC_STOOL_2D, VIEW_VASE_TRAPEZE_2D, VIEW_VASE_FORM:
			for _, d := range plant.Vase2DDiagrams {
				if d.IsChecked {
					hasCheckedDiagramForView = true
					break
				}
			}
			if !hasCheckedDiagramForView && len(plant.Vase2DDiagrams) > 0 {
				uncheckAllDiagrams(stager)
				plant.Vase2DDiagrams[0].IsChecked = true
				plant.Vase2DDiagrams[0].IsExpanded = true
			}
		case VIEW_SUSPENSION_3D, VIEW_TELESCOPIC_STOOL_3D, VIEW_VASE_TRAPEZE_3D:
			for _, d := range plant.TubeVase3DDiagrams {
				if d.IsChecked {
					hasCheckedDiagramForView = true
					break
				}
			}
			if !hasCheckedDiagramForView && len(plant.TubeVase3DDiagrams) > 0 {
				uncheckAllDiagrams(stager)
				plant.TubeVase3DDiagrams[0].IsChecked = true
				plant.TubeVase3DDiagrams[0].IsExpanded = true
			}
		case VIEW_STOOL_3D:
			for _, d := range plant.Stool3DDiagrams {
				if d.IsChecked {
					hasCheckedDiagramForView = true
					break
				}
			}
			if !hasCheckedDiagramForView && len(plant.Stool3DDiagrams) > 0 {
				uncheckAllDiagrams(stager)
				plant.Stool3DDiagrams[0].IsChecked = true
				plant.Stool3DDiagrams[0].IsExpanded = true
			}
		case VIEW_CLOCK_LEGACY_3D:
			for _, d := range plant.ClockLegacy3DDiagrams {
				if d.IsChecked {
					hasCheckedDiagramForView = true
					break
				}
			}
			if !hasCheckedDiagramForView && len(plant.ClockLegacy3DDiagrams) > 0 {
				uncheckAllDiagrams(stager)
				plant.ClockLegacy3DDiagrams[0].IsChecked = true
				plant.ClockLegacy3DDiagrams[0].IsExpanded = true
			}
		case VIEW_CLOCK_3D:
			for _, d := range plant.Clock3DDiagrams {
				if d.IsChecked {
					hasCheckedDiagramForView = true
					break
				}
			}
			if !hasCheckedDiagramForView && len(plant.Clock3DDiagrams) > 0 {
				uncheckAllDiagrams(stager)
				plant.Clock3DDiagrams[0].IsChecked = true
				plant.Clock3DDiagrams[0].IsExpanded = true
			}
		case VIEW_MIRROR_3D:
			for _, d := range plant.Mirror3DDiagrams {
				if d.IsChecked {
					hasCheckedDiagramForView = true
					break
				}
			}
			if !hasCheckedDiagramForView && len(plant.Mirror3DDiagrams) > 0 {
				uncheckAllDiagrams(stager)
				plant.Mirror3DDiagrams[0].IsChecked = true
				plant.Mirror3DDiagrams[0].IsExpanded = true
			}
		case VIEW_TABLE_3D:
			for _, d := range plant.Table3DDiagrams {
				if d.IsChecked {
					hasCheckedDiagramForView = true
					break
				}
			}
			if !hasCheckedDiagramForView && len(plant.Table3DDiagrams) > 0 {
				uncheckAllDiagrams(stager)
				plant.Table3DDiagrams[0].IsChecked = true
				plant.Table3DDiagrams[0].IsExpanded = true
			}
		case VIEW_SOFA_3D:
			for _, d := range plant.Sofa3DDiagrams {
				if d.IsChecked {
					hasCheckedDiagramForView = true
					break
				}
			}
			if !hasCheckedDiagramForView && len(plant.Sofa3DDiagrams) > 0 {
				uncheckAllDiagrams(stager)
				plant.Sofa3DDiagrams[0].IsChecked = true
				plant.Sofa3DDiagrams[0].IsExpanded = true
			}
		case VIEW_MUSIC_SCORE:
			if plant.MusicAbstract != nil {
				uncheckAllDiagrams(stager)
				plant.MusicAbstract.IsChecked = true
				plant.MusicAbstract.IsComposerNodeExpanded = true
			}
		}

		stager.stage.Commit()
	}

	if plant.PlantType.IsCylindricalRingStack() {
		topRingBtn := &tree.Button{
			Name:            "export Top ring STL",
			Icon:            string(buttons.BUTTON_vertical_align_top),
			ToolTipText:     "export Top ring STL",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.loadStage.Reset()
				fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)

				stlContent := GenerateTopRingSTL(plant)

				fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString([]byte(stlContent))
				fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-" + plant.Name + "-top-ring.stl"
				stager.loadStage.Commit()

				time.Sleep(1 * time.Second)
				stager.load()
			},
		}
		plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, topRingBtn)

		oneRingBtn := &tree.Button{
			Name:            "export one ring STL",
			Icon:            string(buttons.BUTTON_vertical_align_center),
			ToolTipText:     "export one ring STL",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.loadStage.Reset()
				fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)

				stlContent := GenerateOneRingSTL(plant)

				fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString([]byte(stlContent))
				fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-" + plant.Name + "-one-ring.stl"
				stager.loadStage.Commit()

				time.Sleep(1 * time.Second)
				stager.load()
			},
		}
		plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, oneRingBtn)

		bottomRingBtn := &tree.Button{
			Name:            "export bottom ring STL",
			Icon:            string(buttons.BUTTON_vertical_align_bottom),
			ToolTipText:     "export bottom ring STL",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.loadStage.Reset()
				fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)

				stlContent := GenerateBottomRingSTL(plant)

				fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString([]byte(stlContent))
				fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-" + plant.Name + "-bottom-ring.stl"
				stager.loadStage.Commit()

				time.Sleep(1 * time.Second)
				stager.load()
			},
		}
		plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, bottomRingBtn)

		if plant.PlantType == TelescopicStool {
			if plant.TubeVaseAbstract == nil || !plant.TubeVaseAbstract.IsDyneemaCord {
				strutBtn := &tree.Button{
					Name:            "export split link STL",
					Icon:            string(buttons.BUTTON_linear_scale),
					ToolTipText:     "export one snap-fit split link STL (laid flat if IsLinkExportLaidFlat)",
					HasToolTip:      true,
					ToolTipPosition: tree.Right,
					OnClick: func() {
						stager.loadStage.Reset()
						fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)

						stlContent := GenerateSplitLinkSTL(plant)

						fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString([]byte(stlContent))
						fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-" + plant.Name + "-split-link.stl"
						stager.loadStage.Commit()

						time.Sleep(1 * time.Second)
						stager.load()
					},
				}
				plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, strutBtn)
			}

			renderTelescopicInlineBtn := &tree.Button{
				Name:            "render Telescopic Stool (Cycles)",
				Icon:            string(buttons.BUTTON_photo_camera),
				ToolTipText:     "render telescopic stool in sleek architectural environment inside Phylla via headless Blender Cycles",
				HasToolTip:      true,
				ToolTipPosition: tree.Above,
				OnClick: func() {
					stager.StartRaytraceRender(RaytraceSceneTelescopicStool, plant)
				},
			}
			plantNode.Buttons = append([]*tree.Button{renderTelescopicInlineBtn}, plantNode.Buttons...)

			renderTelescopicMenuBtn := &tree.Button{
				Name:            "render Telescopic Stool (Cycles)",
				Icon:            string(buttons.BUTTON_photo_camera),
				ToolTipText:     "render telescopic stool in sleek architectural environment inside Phylla via headless Blender Cycles",
				HasToolTip:      true,
				ToolTipPosition: tree.Right,
				OnClick: func() {
					stager.StartRaytraceRender(RaytraceSceneTelescopicStool, plant)
				},
			}
			plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, renderTelescopicMenuBtn)

			blenderTelescopicBtn := &tree.Button{
				Name:            "export Telescopic Stool Blender (.py)",
				Icon:            string(buttons.BUTTON_blender),
				ToolTipText:     "export Blender Python script (.py) presenting the telescopic stool within a sleek architectural environment",
				HasToolTip:      true,
				ToolTipPosition: tree.Right,
				OnClick: func() {
					stager.loadStage.Reset()
					fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)

					pyContent := stager.GenerateTelescopicStoolBlenderPy(plant)

					fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString([]byte(pyContent))
					fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-" + plant.Name + "-telescopic-stool-blender.py"
					stager.loadStage.Commit()

					time.Sleep(1 * time.Second)
					stager.load()
				},
			}
			plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, blenderTelescopicBtn)
		}

		if plant.PlantType == Suspension {
			renderSuspensionInlineBtn := &tree.Button{
				Name:            "render Suspension (Cycles)",
				Icon:            string(buttons.BUTTON_photo_camera),
				ToolTipText:     "render room suspension (daylight & void lamps) inside Phylla via headless Blender Cycles",
				HasToolTip:      true,
				ToolTipPosition: tree.Above,
				OnClick: func() {
					stager.StartRaytraceRender(RaytraceSceneSuspension, plant)
				},
			}
			plantNode.Buttons = append([]*tree.Button{renderSuspensionInlineBtn}, plantNode.Buttons...)

			renderSuspensionMenuBtn := &tree.Button{
				Name:            "render Suspension (Cycles)",
				Icon:            string(buttons.BUTTON_photo_camera),
				ToolTipText:     "render room suspension (daylight & void lamps) inside Phylla via headless Blender Cycles",
				HasToolTip:      true,
				ToolTipPosition: tree.Right,
				OnClick: func() {
					stager.StartRaytraceRender(RaytraceSceneSuspension, plant)
				},
			}
			plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, renderSuspensionMenuBtn)

			blenderSuspensionBtn := &tree.Button{
				Name:            "export Suspension Blender (.py)",
				Icon:            string(buttons.BUTTON_blender),
				ToolTipText:     "export Blender Python script (.py) for room suspension rendering (pure & void lamps)",
				HasToolTip:      true,
				ToolTipPosition: tree.Right,
				OnClick: func() {
					stager.loadStage.Reset()
					fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)

					pyContent := GenerateTubeVaseSuspensionBlenderPy(plant)

					fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString([]byte(pyContent))
					fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-" + plant.Name + "-suspension-blender.py"
					stager.loadStage.Commit()

					time.Sleep(1 * time.Second)
					stager.load()
				},
			}
			plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, blenderSuspensionBtn)
		}
	} else if plant.PlantType == Stool {
		objBtn := &tree.Button{
			Name:            "export Stool OBJ",
			Icon:            string(buttons.BUTTON_blender),
			ToolTipText:     "export Stool OBJ (Wavefront for Blender)",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.loadStage.Reset()
				fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)

				objContent := stager.GenerateStoolOBJ(plant)

				fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString([]byte(objContent))
				fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-" + plant.Name + "-stool.obj"
				stager.loadStage.Commit()

				time.Sleep(1 * time.Second)
				stager.load()
			},
		}
		plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, objBtn)

		downloadBtn := &tree.Button{
			Name:            "export Stool STL",
			Icon:            string(buttons.BUTTON_download),
			ToolTipText:     "export Stool STL",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.loadStage.Reset()
				fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)

				stlContent := stager.GenerateStoolSTL(plant)

				fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString([]byte(stlContent))
				fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-" + plant.Name + "-stool.stl"
				stager.loadStage.Commit()

				time.Sleep(1 * time.Second)
				stager.load()
			},
		}
		plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, downloadBtn)

		cncStackStlBtn := &tree.Button{
			Name:            "export CNC Workshop Stack STL",
			Icon:            string(buttons.BUTTON_precision_manufacturing),
			ToolTipText:     "export watertight 3D STL of stacked rotated stools + solidarity tétons for CNC trunk carving",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.loadStage.Reset()
				fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)

				stlContent := stager.GenerateStoolCNCStackSTL(plant)

				fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString([]byte(stlContent))
				fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-" + plant.Name + "-cnc-stack.stl"
				stager.loadStage.Commit()

				time.Sleep(1 * time.Second)
				stager.load()
			},
		}
		plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, cncStackStlBtn)

		cncStackObjBtn := &tree.Button{
			Name:            "export CNC Workshop Stack OBJ",
			Icon:            string(buttons.BUTTON_carpenter),
			ToolTipText:     "export Wavefront OBJ of stacked rotated stools + solidarity tétons with CNC workshop setup & wood-utilization header",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.loadStage.Reset()
				fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)

				objContent := stager.GenerateStoolCNCStackOBJ(plant)

				fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString([]byte(objContent))
				fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-" + plant.Name + "-cnc-stack.obj"
				stager.loadStage.Commit()

				time.Sleep(1 * time.Second)
				stager.load()
			},
		}
		plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, cncStackObjBtn)

		dwg2DBtn := &tree.Button{
			Name:            "export Stool 2D DWG",
			Icon:            string(buttons.BUTTON_layers),
			ToolTipText:     "export Stool 2D machine-cutting contours at Z=0 (.dwg)",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.loadStage.Reset()
				fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)

				dwgBytes := stager.GenerateStool2DDWG(plant)

				fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString(dwgBytes)
				fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-" + plant.Name + "-contours-2d.dwg"
				stager.loadStage.Commit()

				time.Sleep(1 * time.Second)
				stager.load()
			},
		}
		plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, dwg2DBtn)

		dwg3DBtn := &tree.Button{
			Name:            "export Stool 3D DWG",
			Icon:            string(buttons.BUTTON_view_in_ar),
			ToolTipText:     "export Stool 3D mesh (.dwg for Rhino / AutoCAD)",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.loadStage.Reset()
				fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)

				dwgBytes := stager.GenerateStool3DDWG(plant)

				fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString(dwgBytes)
				fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-" + plant.Name + "-stool-3d.dwg"
				stager.loadStage.Commit()

				time.Sleep(1 * time.Second)
				stager.load()
			},
		}
		plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, dwg3DBtn)

		renderHaussmannInlineBtn := &tree.Button{
			Name:            "render Haussmannian Interior (Cycles)",
			Icon:            string(buttons.BUTTON_photo_camera),
			ToolTipText:     "render carved walnut stool in Haussmannian salon inside Phylla via headless Blender Cycles",
			HasToolTip:      true,
			ToolTipPosition: tree.Above,
			OnClick: func() {
				stager.StartRaytraceRender(RaytraceSceneStoolHaussmann, plant)
			},
		}
		plantNode.Buttons = append([]*tree.Button{renderHaussmannInlineBtn}, plantNode.Buttons...)

		renderHaussmannMenuBtn := &tree.Button{
			Name:            "render Haussmannian Interior (Cycles)",
			Icon:            string(buttons.BUTTON_photo_camera),
			ToolTipText:     "render carved walnut stool in Haussmannian salon inside Phylla via headless Blender Cycles",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.StartRaytraceRender(RaytraceSceneStoolHaussmann, plant)
			},
		}
		plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, renderHaussmannMenuBtn)

		blenderHaussmannBtn := &tree.Button{
			Name:            "export Haussmannian Interior Blender (.py)",
			Icon:            string(buttons.BUTTON_blender),
			ToolTipText:     "export Blender Python script (.py) presenting the monolithic carved walnut stool inside a cosy French Haussmannian apartment",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.loadStage.Reset()
				fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)

				pyContent := stager.GenerateStoolHaussmannBlenderPy(plant)

				fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString([]byte(pyContent))
				fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-" + plant.Name + "-haussmann-interior-blender.py"
				stager.loadStage.Commit()

				time.Sleep(1 * time.Second)
				stager.load()
			},
		}
		plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, blenderHaussmannBtn)

		pdfDossierBtn := &tree.Button{
			Name:            "export Manufacturing PDF Dossier",
			Icon:            string(buttons.BUTTON_picture_as_pdf),
			ToolTipText:     "export professional A3 technical & production cost-estimation PDF dossier (Valérie ROSTAING & Thomas PEUGOT)",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.loadStage.Reset()
				fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)

				pdfBytes := stager.GenerateStoolManufacturingPDF(plant)

				fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString(pdfBytes)
				fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-" + plant.Name + "-manufacturing-dossier.pdf"
				stager.loadStage.Commit()

				time.Sleep(1 * time.Second)
				stager.load()
			},
		}
		plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, pdfDossierBtn)
	} else if plant.PlantType == VaseTrapeze {
		baseFirstRingBtn := &tree.Button{
			Name:            "export base+first ring STL",
			Icon:            string(buttons.BUTTON_vertical_align_bottom),
			ToolTipText:     "export base+first ring STL",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.loadStage.Reset()
				fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)

				stlContent := GenerateVaseTrapezeBaseAndFirstRingSTL(plant)

				fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString([]byte(stlContent))
				fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-" + plant.Name + "-base-first-ring.stl"
				stager.loadStage.Commit()

				time.Sleep(1 * time.Second)
				stager.load()
			},
		}
		plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, baseFirstRingBtn)

		oneRingBtn := &tree.Button{
			Name:            "export one ring STL",
			Icon:            string(buttons.BUTTON_vertical_align_center),
			ToolTipText:     "export one ring STL",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.loadStage.Reset()
				fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)

				stlContent := GenerateVaseTrapezeOneRingSTL(plant)

				fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString([]byte(stlContent))
				fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-" + plant.Name + "-one-ring.stl"
				stager.loadStage.Commit()

				time.Sleep(1 * time.Second)
				stager.load()
			},
		}
		plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, oneRingBtn)

		glbBtn := &tree.Button{
			Name:            "export full vase glTF (.glb)",
			Icon:            string(buttons.BUTTON_view_in_ar),
			ToolTipText:     "export full vase glTF (.glb) for Blender",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.loadStage.Reset()
				fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)

				glbBytes := GenerateVaseTrapezeGLB(plant)

				fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString(glbBytes)
				fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-" + plant.Name + ".glb"
				stager.loadStage.Commit()

				time.Sleep(1 * time.Second)
				stager.load()
			},
		}
		plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, glbBtn)

		isPlanter := IsFlowerPotPlanter(plant)
		if isPlanter {
			generateBriefInlineBtn := &tree.Button{
				Name:            "generate Editor Brief (.pdf)",
				Icon:            string(buttons.BUTTON_picture_as_pdf),
				ToolTipText:     "generate Flower Pot Editor Brief PDF (Mediterranean garden render, empty pot studio views, and 2D dimensioned projections)",
				HasToolTip:      true,
				ToolTipPosition: tree.Above,
				OnClick: func() {
					stager.StartRaytraceRender(RaytraceSceneFlowerPotBrief, plant)
				},
			}
			renderTerraceInlineBtn := &tree.Button{
				Name:            "render Terrace Planter (Cycles)",
				Icon:            string(buttons.BUTTON_photo_camera),
				ToolTipText:     "render Mediterranean terrace terra cotta planter inside Phylla via headless Blender Cycles",
				HasToolTip:      true,
				ToolTipPosition: tree.Above,
				OnClick: func() {
					stager.StartRaytraceRender(RaytraceSceneTerracePlanter, plant)
				},
			}
			plantNode.Buttons = append([]*tree.Button{generateBriefInlineBtn, renderTerraceInlineBtn}, plantNode.Buttons...)
		} else {
			renderCrystalInlineBtn := &tree.Button{
				Name:            "render Crystal Vase (Cycles)",
				Icon:            string(buttons.BUTTON_photo_camera),
				ToolTipText:     "render East-of-France crystal vase & bouquet inside Phylla via headless Blender Cycles",
				HasToolTip:      true,
				ToolTipPosition: tree.Above,
				OnClick: func() {
					stager.StartRaytraceRender(RaytraceSceneCrystalVase, plant)
				},
			}
			plantNode.Buttons = append([]*tree.Button{renderCrystalInlineBtn}, plantNode.Buttons...)
		}

		renderCrystalMenuBtn := &tree.Button{
			Name:            "render Crystal Vase (Cycles)",
			Icon:            string(buttons.BUTTON_photo_camera),
			ToolTipText:     "render East-of-France crystal vase & bouquet inside Phylla via headless Blender Cycles",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.StartRaytraceRender(RaytraceSceneCrystalVase, plant)
			},
		}
		renderTerraceMenuBtn := &tree.Button{
			Name:            "render Terrace Planter (Cycles)",
			Icon:            string(buttons.BUTTON_photo_camera),
			ToolTipText:     "render Mediterranean terrace terra cotta planter inside Phylla via headless Blender Cycles",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.StartRaytraceRender(RaytraceSceneTerracePlanter, plant)
			},
		}
		if isPlanter {
			generateBriefMenuBtn := &tree.Button{
				Name:            "generate Editor Brief (.pdf)",
				Icon:            string(buttons.BUTTON_picture_as_pdf),
				ToolTipText:     "generate Flower Pot Editor Brief PDF (Mediterranean garden render, empty pot studio views, and 2D dimensioned projections)",
				HasToolTip:      true,
				ToolTipPosition: tree.Right,
				OnClick: func() {
					stager.StartRaytraceRender(RaytraceSceneFlowerPotBrief, plant)
				},
			}
			plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, generateBriefMenuBtn, renderTerraceMenuBtn, renderCrystalMenuBtn)
		} else {
			plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, renderCrystalMenuBtn, renderTerraceMenuBtn)
		}

		blenderTerraceBtn := &tree.Button{
			Name:            "export Terrace Planter Blender (.py)",
			Icon:            string(buttons.BUTTON_blender),
			ToolTipText:     "export Blender Python script (.py) for stacked upper rings in terra cotta on a terrace with earth, Mediterranean plants, and garden background",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.loadStage.Reset()
				fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)

				pyContent := GenerateVaseTrapezeTerraceBlenderPy(plant)

				fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString([]byte(pyContent))
				fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-" + plant.Name + "-terrace-blender.py"
				stager.loadStage.Commit()

				time.Sleep(1 * time.Second)
				stager.load()
			},
		}
		plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, blenderTerraceBtn)

		blenderCrystalVaseBtn := &tree.Button{
			Name:            "export Crystal Vase Blender (.py)",
			Icon:            string(buttons.BUTTON_blender),
			ToolTipText:     "export Blender Python script (.py) for Vase Trapeze (25 cm East-of-France crystal base + multi-colored crystal rings) on a table with flowers",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.loadStage.Reset()
				fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)

				pyContent := GenerateVaseTrapezeCrystalTableBlenderPy(plant)

				fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString([]byte(pyContent))
				fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-" + plant.Name + "-crystal-vase-blender.py"
				stager.loadStage.Commit()

				time.Sleep(1 * time.Second)
				stager.load()
			},
		}
		plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, blenderCrystalVaseBtn)
	} else if plant.PlantType == Clock || plant.PlantType == Mirror || plant.PlantType == Table || plant.PlantType == Sofa {
		addDownloadTextBtn := func(label, icon, tooltip, suffix string, genFn func() string) {
			btn := &tree.Button{
				Name:            label,
				Icon:            icon,
				ToolTipText:     tooltip,
				HasToolTip:      true,
				ToolTipPosition: tree.Right,
				OnClick: func() {
					stager.loadStage.Reset()
					fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)
					content := genFn()
					fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString([]byte(content))
					fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-" + plant.Name + suffix
					stager.loadStage.Commit()
					time.Sleep(1 * time.Second)
					stager.load()
				},
			}
			plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, btn)
		}
		switch plant.PlantType {
		case Clock:
			renderClockInlineBtn := &tree.Button{
				Name:            "render Clock Museum (Cycles)",
				Icon:            string(buttons.BUTTON_photo_camera),
				ToolTipText:     "render 3-view Wall Clock Museum presentation inside Phylla via headless Blender Cycles",
				HasToolTip:      true,
				ToolTipPosition: tree.Above,
				OnClick: func() {
					stager.StartRaytraceRender(RaytraceSceneClockMuseum, plant)
				},
			}
			plantNode.Buttons = append([]*tree.Button{renderClockInlineBtn}, plantNode.Buttons...)
			renderClockMenuBtn := &tree.Button{
				Name:            "render Clock Museum (Cycles)",
				Icon:            string(buttons.BUTTON_photo_camera),
				ToolTipText:     "render 3-view Wall Clock Museum presentation inside Phylla via headless Blender Cycles",
				HasToolTip:      true,
				ToolTipPosition: tree.Right,
				OnClick: func() {
					stager.StartRaytraceRender(RaytraceSceneClockMuseum, plant)
				},
			}
			plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, renderClockMenuBtn)
			addDownloadTextBtn("export Clock OBJ", string(buttons.BUTTON_blender), "export Clock OBJ (Wavefront for Blender)", "-clock.obj", func() string { return stager.GenerateClockOBJ(plant) })
			addDownloadTextBtn("export Clock STL", string(buttons.BUTTON_download), "export Clock STL", "-clock.stl", func() string { return stager.GenerateClockSTL(plant) })
			addDownloadTextBtn("export Clock 2D DXF", string(buttons.BUTTON_layers), "export Clock 2D laser/CNC contours (.dxf)", "-clock-2d.dxf", func() string { return stager.GenerateClock2DDXF(plant) })
			addDownloadTextBtn("export Clock Museum Blender (.py)", string(buttons.BUTTON_blender), "export Blender Python script (.py) rendering the Wall Clock in Museum Gold, Alabaster & Platinum across 3 standard wall-clock views", "-clock-museum-blender.py", func() string { return stager.GenerateClockMuseumBlenderPy(plant) })
		case Mirror:
			renderMirrorInlineBtn := &tree.Button{
				Name:            "render Mirror Museum (Cycles)",
				Icon:            string(buttons.BUTTON_photo_camera),
				ToolTipText:     "render 2-view Parisian Museum Wall Mirror inside Phylla via headless Blender Cycles",
				HasToolTip:      true,
				ToolTipPosition: tree.Above,
				OnClick: func() {
					stager.StartRaytraceRender(RaytraceSceneMirrorMuseum, plant)
				},
			}
			plantNode.Buttons = append([]*tree.Button{renderMirrorInlineBtn}, plantNode.Buttons...)
			renderMirrorMenuBtn := &tree.Button{
				Name:            "render Mirror Museum (Cycles)",
				Icon:            string(buttons.BUTTON_photo_camera),
				ToolTipText:     "render 2-view Parisian Museum Wall Mirror inside Phylla via headless Blender Cycles",
				HasToolTip:      true,
				ToolTipPosition: tree.Right,
				OnClick: func() {
					stager.StartRaytraceRender(RaytraceSceneMirrorMuseum, plant)
				},
			}
			plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, renderMirrorMenuBtn)
			addDownloadTextBtn("export Mirror OBJ", string(buttons.BUTTON_blender), "export Mirror OBJ (Wavefront for Blender)", "-mirror.obj", func() string { return stager.GenerateMirrorOBJ(plant) })
			addDownloadTextBtn("export Mirror STL", string(buttons.BUTTON_download), "export Mirror STL", "-mirror.stl", func() string { return stager.GenerateMirrorSTL(plant) })
			addDownloadTextBtn("export Mirror 2D DXF", string(buttons.BUTTON_layers), "export Mirror 2D laser/CNC contours (.dxf)", "-mirror-2d.dxf", func() string { return stager.GenerateMirror2DDXF(plant) })
			addDownloadTextBtn("export Mirror Museum Blender (.py)", string(buttons.BUTTON_blender), "export Blender Python script (.py) rendering the Wall Mirror in optical silver & Venetian rose across 2 museum views", "-mirror-museum-blender.py", func() string { return stager.GenerateMirrorMuseumBlenderPy(plant) })
		case Table:
			renderTableInlineBtn := &tree.Button{
				Name:            "render Salon Low Table (Cycles)",
				Icon:            string(buttons.BUTTON_photo_camera),
				ToolTipText:     "render Modular Phyllotactic Low Table in Parisian salon inside Phylla via headless Blender Cycles",
				HasToolTip:      true,
				ToolTipPosition: tree.Above,
				OnClick: func() {
					stager.StartRaytraceRender(RaytraceSceneTableSalon, plant)
				},
			}
			renderTableStoolsInlineBtn := &tree.Button{
				Name:            "render Table & Stools - Detached Ring (Cycles)",
				Icon:            string(buttons.BUTTON_chair_alt),
				ToolTipText:     "render Low Table beside carved Walnut Stools with one outer crescent ring detached via headless Blender Cycles",
				HasToolTip:      true,
				ToolTipPosition: tree.Above,
				OnClick: func() {
					stager.StartRaytraceRender(RaytraceSceneTableStoolsDetached, plant)
				},
			}
			plantNode.Buttons = append([]*tree.Button{renderTableInlineBtn, renderTableStoolsInlineBtn}, plantNode.Buttons...)
			renderTableMenuBtn := &tree.Button{
				Name:            "render Salon Low Table (Cycles)",
				Icon:            string(buttons.BUTTON_photo_camera),
				ToolTipText:     "render Modular Phyllotactic Low Table in Parisian salon inside Phylla via headless Blender Cycles",
				HasToolTip:      true,
				ToolTipPosition: tree.Right,
				OnClick: func() {
					stager.StartRaytraceRender(RaytraceSceneTableSalon, plant)
				},
			}
			renderTableStoolsMenuBtn := &tree.Button{
				Name:            "render Table & Stools - Detached Ring (Cycles)",
				Icon:            string(buttons.BUTTON_chair_alt),
				ToolTipText:     "render Low Table beside carved Walnut Stools with one outer crescent ring detached via headless Blender Cycles",
				HasToolTip:      true,
				ToolTipPosition: tree.Right,
				OnClick: func() {
					stager.StartRaytraceRender(RaytraceSceneTableStoolsDetached, plant)
				},
			}
			plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, renderTableMenuBtn, renderTableStoolsMenuBtn)
			addDownloadTextBtn("export Table OBJ", string(buttons.BUTTON_blender), "export Table OBJ (Wavefront for Blender)", "-table.obj", func() string { return stager.GenerateTableOBJ(plant) })
			addDownloadTextBtn("export Table STL", string(buttons.BUTTON_download), "export Table STL", "-table.stl", func() string { return stager.GenerateTableSTL(plant) })
			addDownloadTextBtn("export Table 2D DXF", string(buttons.BUTTON_layers), "export Table 2D CNC tabletop contours (.dxf)", "-table-2d.dxf", func() string { return stager.GenerateTable2DDXF(plant) })
			addDownloadTextBtn("export Salon Low Table Blender (.py)", string(buttons.BUTTON_blender), "export Blender Python script (.py) rendering the Modular Phyllotactic Low Table in Blonde & Golden Ash", "-low-table-salon-blender.py", func() string { return stager.GenerateTableMuseumBlenderPy(plant) })
			addDownloadTextBtn("export Table & Stools (Detached Ring) Blender (.py)", string(buttons.BUTTON_blender), "export Blender Python script (.py) rendering the Low Table beside carved Walnut Stools with one outer crescent ring detached", "-low-table-stools-detached-ring-blender.py", func() string { return stager.GenerateTableStoolsDetachedBlenderPy(plant) })
		case Sofa:
			renderSofaInlineBtn := &tree.Button{
				Name:            "render Sofa Museum (Cycles)",
				Icon:            string(buttons.BUTTON_photo_camera),
				ToolTipText:     "render 2-view Anamorphic Perspective Sofa (spectator right-eye & 3/4 sculptural) inside Phylla via headless Blender Cycles",
				HasToolTip:      true,
				ToolTipPosition: tree.Above,
				OnClick: func() {
					stager.StartRaytraceRender(RaytraceSceneSofaMuseum, plant)
				},
			}
			plantNode.Buttons = append([]*tree.Button{renderSofaInlineBtn}, plantNode.Buttons...)
			renderSofaMenuBtn := &tree.Button{
				Name:            "render Sofa Museum (Cycles)",
				Icon:            string(buttons.BUTTON_photo_camera),
				ToolTipText:     "render 2-view Anamorphic Perspective Sofa (spectator right-eye & 3/4 sculptural) inside Phylla via headless Blender Cycles",
				HasToolTip:      true,
				ToolTipPosition: tree.Right,
				OnClick: func() {
					stager.StartRaytraceRender(RaytraceSceneSofaMuseum, plant)
				},
			}
			plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, renderSofaMenuBtn)
			addDownloadTextBtn("export Sofa OBJ", string(buttons.BUTTON_blender), "export Sofa OBJ (Wavefront for Blender)", "-sofa.obj", func() string { return stager.GenerateSofaOBJ(plant) })
			addDownloadTextBtn("export Sofa STL", string(buttons.BUTTON_download), "export Sofa STL", "-sofa.stl", func() string { return stager.GenerateSofaSTL(plant) })
			addDownloadTextBtn("export Sofa 2D DXF", string(buttons.BUTTON_layers), "export Sofa 2D profiles (.dxf)", "-sofa-2d.dxf", func() string { return stager.GenerateSofa2DDXF(plant) })
			addDownloadTextBtn("export Sofa Museum Blender (.py)", string(buttons.BUTTON_blender), "export Blender Python script (.py) rendering the Anamorphic Sofa from Spectator Right-Eye & 3/4 Sculptural views", "-sofa-museum-blender.py", func() string { return stager.GenerateSofaMuseumBlenderPy(plant) })
		}
	} else {
		downloadBtn := &tree.Button{
			Name:            "Download STL",
			Icon:            string(buttons.BUTTON_download),
			ToolTipText:     "Download STL",
			HasToolTip:      true,
			ToolTipPosition: tree.Right,
			OnClick: func() {
				stager.loadStage.Reset()
				fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)

				// Generate the actual STL content
				stlContent := GenerateSTL(plant)

				fileToDownload.Base64EncodedContent = base64.StdEncoding.EncodeToString([]byte(stlContent))
				fileToDownload.Name = time.Now().Format("20060102 1504 ") + "phylla-" + stager.stage.GetName() + "-" + plant.Name + ".stl"
				stager.loadStage.Commit()

				time.Sleep(1 * time.Second) // Sleep to ensure the client has time to start the download before we reset the stage.
				stager.load()
			},
		}
		plantNode.Menu.Buttons = append(plantNode.Menu.Buttons, downloadBtn)
	}

	switch currentView {
	case VIEW_PLANT_2D:
		confPlant2D := ItemButtonConfiguration[Plant2DDiagram, *Plant2DDiagram, PlantAbstract, *PlantAbstract]{
			parentNode:                         plantNode,
			sliceForNewAddedItem:               &plant.Plant2DDiagrams,
			isParentNodeExpandedByAddOperation: true,
			parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
			parentNodeExpansionBooleanValue:    &plant.IsExpanded,
			IsButtonInMenu:                     true,
		}
		cb := addCreateItemButton(stager, confPlant2D)
		if cb != nil && cb.button != nil {
			cb.button.Name = "Add Plant 2D Diagram"
			cb.button.ToolTipText = "Add a Plant 2D Diagram"
		}
		for _, diag := range plant.Plant2DDiagrams {
			stager.treePlant2DDiagram(plant, diag, &plantNode.Children, false)
		}
	case VIEW_PLANT_3D:
		confPlant3D := ItemButtonConfiguration[Plant3DDiagram, *Plant3DDiagram, PlantAbstract, *PlantAbstract]{
			parentNode:                         plantNode,
			sliceForNewAddedItem:               &plant.Plant3DDiagrams,
			isParentNodeExpandedByAddOperation: true,
			parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
			parentNodeExpansionBooleanValue:    &plant.IsExpanded,
			IsButtonInMenu:                     true,
		}
		cb := addCreateItemButton(stager, confPlant3D)
		if cb != nil && cb.button != nil {
			cb.button.Name = "Add Plant 3D Diagram"
			cb.button.ToolTipText = "Add a Plant 3D Diagram"
		}
		for _, diag := range plant.Plant3DDiagrams {
			stager.treePlant3DDiagram(plant, diag, &plantNode.Children, true)
		}
	case VIEW_VASE_2D, VIEW_SUSPENSION_2D, VIEW_TELESCOPIC_STOOL_2D, VIEW_VASE_TRAPEZE_2D, VIEW_VASE_FORM:
		if plant.PlantType.UsesTubeVaseAbstract() {
			confVase2D := ItemButtonConfiguration[Vase2DDiagram, *Vase2DDiagram, PlantAbstract, *PlantAbstract]{
				parentNode:                         plantNode,
				sliceForNewAddedItem:               &plant.Vase2DDiagrams,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &plant.IsExpanded,
				IsButtonInMenu:                     true,
			}
			cb := addCreateItemButton(stager, confVase2D)
			if cb != nil && cb.button != nil {
				if plant.PlantType == VaseTrapeze {
					cb.button.Name = "Add Vase Trapeze 2D Diagram"
					cb.button.ToolTipText = "Add a Vase Trapeze 2D Diagram"
				} else if plant.PlantType == TelescopicStool {
					cb.button.Name = "Add Telescopic stool 2D Diagram"
					cb.button.ToolTipText = "Add a Telescopic stool 2D Diagram"
				} else {
					cb.button.Name = "Add Suspension 2D Diagram"
					cb.button.ToolTipText = "Add a Suspension 2D Diagram"
				}
			}
			for _, diag := range plant.Vase2DDiagrams {
				stager.treeVase2DDiagram(plant, diag, &plantNode.Children, false)
			}
		}
	case VIEW_SUSPENSION_3D, VIEW_TELESCOPIC_STOOL_3D, VIEW_VASE_TRAPEZE_3D:
		if plant.PlantType.UsesTubeVaseAbstract() {
			confTubeVase3D := ItemButtonConfiguration[TubeVase3DDiagram, *TubeVase3DDiagram, PlantAbstract, *PlantAbstract]{
				parentNode:                         plantNode,
				sliceForNewAddedItem:               &plant.TubeVase3DDiagrams,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &plant.IsExpanded,
				IsButtonInMenu:                     true,
			}
			cb := addCreateItemButton(stager, confTubeVase3D)
			if cb != nil && cb.button != nil {
				if plant.PlantType == VaseTrapeze {
					cb.button.Name = "Add Vase Trapeze 3D Diagram"
					cb.button.ToolTipText = "Add a Vase Trapeze 3D Diagram"
				} else if plant.PlantType == TelescopicStool {
					cb.button.Name = "Add Telescopic stool 3D Diagram"
					cb.button.ToolTipText = "Add a Telescopic stool 3D Diagram"
				} else {
					cb.button.Name = "Add Suspension 3D Diagram"
					cb.button.ToolTipText = "Add a Suspension 3D Diagram"
				}
			}
			for _, diag := range plant.TubeVase3DDiagrams {
				stager.treeTubeVase3DDiagram(plant, diag, &plantNode.Children, true)
			}
		}
	case VIEW_STOOL_3D:
		if plant.PlantType == Stool {
			confStool3D := ItemButtonConfiguration[Stool3DDiagram, *Stool3DDiagram, PlantAbstract, *PlantAbstract]{
				parentNode:                         plantNode,
				sliceForNewAddedItem:               &plant.Stool3DDiagrams,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &plant.IsExpanded,
				IsButtonInMenu:                     true,
			}
			cb := addCreateItemButton(stager, confStool3D)
			if cb != nil && cb.button != nil {
				cb.button.Name = "Add Stool 3D Diagram"
				cb.button.ToolTipText = "Add a Stool 3D Diagram"
			}
			for _, diag := range plant.Stool3DDiagrams {
				stager.treeStool3DDiagram(plant, diag, &plantNode.Children, true)
			}
		}
	case VIEW_CLOCK_LEGACY_3D:
		if plant.PlantType == ClockLegacy {
			confClockLegacy3D := ItemButtonConfiguration[ClockLegacy3DDiagram, *ClockLegacy3DDiagram, PlantAbstract, *PlantAbstract]{
				parentNode:                         plantNode,
				sliceForNewAddedItem:               &plant.ClockLegacy3DDiagrams,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &plant.IsExpanded,
				IsButtonInMenu:                     true,
			}
			cb := addCreateItemButton(stager, confClockLegacy3D)
			if cb != nil && cb.button != nil {
				cb.button.Name = "Add Clock Legacy 3D Diagram"
				cb.button.ToolTipText = "Add a Clock Legacy 3D Diagram"
			}
			for _, diag := range plant.ClockLegacy3DDiagrams {
				stager.treeClockLegacy3DDiagram(plant, diag, &plantNode.Children, true)
			}
		}
	case VIEW_CLOCK_3D:
		if plant.PlantType == Clock {
			confClock3D := ItemButtonConfiguration[Clock3DDiagram, *Clock3DDiagram, PlantAbstract, *PlantAbstract]{
				parentNode:                         plantNode,
				sliceForNewAddedItem:               &plant.Clock3DDiagrams,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &plant.IsExpanded,
				IsButtonInMenu:                     true,
			}
			cb := addCreateItemButton(stager, confClock3D)
			if cb != nil && cb.button != nil {
				cb.button.Name = "Add Clock 3D Diagram"
				cb.button.ToolTipText = "Add a Clock 3D Diagram"
			}
			for _, diag := range plant.Clock3DDiagrams {
				stager.treeClock3DDiagram(plant, diag, &plantNode.Children, true)
			}
		}
	case VIEW_MIRROR_3D:
		if plant.PlantType == Mirror {
			confMirror3D := ItemButtonConfiguration[Mirror3DDiagram, *Mirror3DDiagram, PlantAbstract, *PlantAbstract]{
				parentNode:                         plantNode,
				sliceForNewAddedItem:               &plant.Mirror3DDiagrams,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &plant.IsExpanded,
				IsButtonInMenu:                     true,
			}
			cb := addCreateItemButton(stager, confMirror3D)
			if cb != nil && cb.button != nil {
				cb.button.Name = "Add Mirror 3D Diagram"
				cb.button.ToolTipText = "Add a Mirror 3D Diagram"
			}
			for _, diag := range plant.Mirror3DDiagrams {
				stager.treeMirror3DDiagram(plant, diag, &plantNode.Children, true)
			}
		}
	case VIEW_TABLE_3D:
		if plant.PlantType == Table {
			confTable3D := ItemButtonConfiguration[Table3DDiagram, *Table3DDiagram, PlantAbstract, *PlantAbstract]{
				parentNode:                         plantNode,
				sliceForNewAddedItem:               &plant.Table3DDiagrams,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &plant.IsExpanded,
				IsButtonInMenu:                     true,
			}
			cb := addCreateItemButton(stager, confTable3D)
			if cb != nil && cb.button != nil {
				cb.button.Name = "Add Table 3D Diagram"
				cb.button.ToolTipText = "Add a Table 3D Diagram"
			}
			for _, diag := range plant.Table3DDiagrams {
				stager.treeTable3DDiagram(plant, diag, &plantNode.Children, true)
			}
		}
	case VIEW_SOFA_3D:
		if plant.PlantType == Sofa {
			confSofa3D := ItemButtonConfiguration[Sofa3DDiagram, *Sofa3DDiagram, PlantAbstract, *PlantAbstract]{
				parentNode:                         plantNode,
				sliceForNewAddedItem:               &plant.Sofa3DDiagrams,
				isParentNodeExpandedByAddOperation: true,
				parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
				parentNodeExpansionBooleanValue:    &plant.IsExpanded,
				IsButtonInMenu:                     true,
			}
			cb := addCreateItemButton(stager, confSofa3D)
			if cb != nil && cb.button != nil {
				cb.button.Name = "Add Sofa 3D Diagram"
				cb.button.ToolTipText = "Add a Sofa 3D Diagram"
			}
			for _, diag := range plant.Sofa3DDiagrams {
				stager.treeSofa3DDiagram(plant, diag, &plantNode.Children, true)
			}
		}
	case VIEW_MUSIC_SCORE:
		if plant.PlantType == Music && plant.MusicAbstract != nil {
			ma := plant.MusicAbstract
			composerNode := &tree.Node{
				Name:              "Composer",
				IsExpanded:        ma.IsComposerNodeExpanded,
				IsNodeClickable:   true,
				HasCheckboxButton: true,
				IsChecked:         ma.IsChecked,
				HasToolTip:        true,
				ToolTipPosition:   tree.Right,
				ToolTipText:       "Check to select the Music Score view",
			}
			plantNode.Children = append(plantNode.Children, composerNode)
			composerNode.OnIsExpandedChange = stager.onIsExpandedChangeBool(&ma.IsComposerNodeExpanded)
			composerNode.OnIsCheckedChanged = func(isChecked bool) {
				if isChecked {
					uncheckAllDiagrams(stager)
					for p := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
						p.IsSelected = (p == plant)
					}
					stager.selectedLibrary = nil
					stager.selectedPlant = plant
					plant.IsExpanded = true
					ma.IsChecked = true
					plant.CurrentView = VIEW_MUSIC_SCORE
					stager.stage.Commit()
				} else {
					ma.IsChecked = false
					stager.stage.Commit()
				}
			}
			composerNode.OnClick = func(frontNode *tree.Node) {
				stager.probeForm.FillUpFormFromGongstruct(ma, music.GetPointerToGongstructName[*music.MusicAbstract]())
				uncheckAllDiagrams(stager)
				for p := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
					p.IsSelected = (p == plant)
				}
				stager.selectedLibrary = nil
				stager.selectedPlant = plant
				plant.IsExpanded = true
				ma.IsChecked = true
				plant.CurrentView = VIEW_MUSIC_SCORE
				stager.stage.Commit()
			}

			addVoiceShowToggle := func(name string, showRef *bool) {
				childNode := &tree.Node{
					Name:              name,
					HasCheckboxButton: false,
					IsNodeClickable:   true,
				}
				btn := &tree.Button{
					Name:            "Hide",
					Icon:            string(buttons.BUTTON_visibility_off),
					ToolTipText:     "Hide from score",
					HasToolTip:      true,
					ToolTipPosition: tree.Right,
				}
				if !*showRef {
					btn.Icon = string(buttons.BUTTON_visibility)
					btn.Name = "Show"
					btn.ToolTipText = "Show on score"
				}
				btn.OnClick = func() {
					*showRef = !*showRef
					if *showRef {
						btn.Icon = string(buttons.BUTTON_visibility_off)
						btn.Name = "Hide"
						btn.ToolTipText = "Hide from score"
					} else {
						btn.Icon = string(buttons.BUTTON_visibility)
						btn.Name = "Show"
						btn.ToolTipText = "Show on score"
					}
					stager.stage.CommitWithSuspendedCallbacks()
					stager.treeStage2D.Commit()
					stager.treeStage3D.Commit()
					stager.ux_svg_music()
				}
				childNode.Buttons = append(childNode.Buttons, btn)
				composerNode.Children = append(composerNode.Children, childNode)
			}

			addVoiceShowToggle("First Voice", &ma.ShowFirstVoice)
			addVoiceShowToggle("First Voice Shift Right", &ma.ShowFirstVoiceShiftRight)
			addVoiceShowToggle("2nd Voice", &ma.ShowSecondVoice)
			addVoiceShowToggle("2nd voice shifted right", &ma.ShowSecondVoiceShiftRight)
			addVoiceShowToggle("First Voice notes", &ma.ShowFirstVoiceNotes)
			addVoiceShowToggle("First Voice note shifted right", &ma.ShowFirstVoiceNotesShiftRight)
			addVoiceShowToggle("Second Voice notes", &ma.ShowSecondVoiceNotes)
			addVoiceShowToggle("Second Voice Notes Shift Right", &ma.ShowSecondVoiceNotesShiftRight)
		}
	case VIEW_ABOUT_SPIRAL_PLANTS, VIEW_RAYTRACED_RENDER:
		// In about or raytraced render view, no diagram nodes are attached to plant
	}

	if plant.PlantType == Stool && currentView != VIEW_ABOUT_SPIRAL_PLANTS && currentView != VIEW_RAYTRACED_RENDER {
		if in, ok := stager.ComputeStoolCNCInsights(plant); ok {
			insightsNode := &tree.Node{
				Name:                 fmt.Sprintf("CNC Insights (%.0f%% axial wood | %d× trunk)", in.AxialSeatUtilizationPct, in.StoolCount),
				IsExpanded:           true,
				IsWithPreceedingIcon: true,
				PreceedingIcon:       string(buttons.BUTTON_insights),
				HasToolTip:           true,
				ToolTipPosition:      tree.Right,
				ToolTipText:          "Live single-trunk CNC carving wood utilization, trunk blank sizing, and sacrificial téton metrics",
			}
			addInfoLine := func(text, tip string) {
				insightsNode.Children = append(insightsNode.Children, &tree.Node{
					Name:            text,
					HasToolTip:      tip != "",
					ToolTipPosition: tree.Right,
					ToolTipText:     tip,
				})
			}
			addInfoLine(
				fmt.Sprintf("Separation: %.0f%% seat (%.1f mm) | Pitch +%.1f mm / %.1f°",
					in.CarvingSeparationRatio*100.0, in.CarvingSeparationMM, in.CarvingPitchMM, in.StackTwistDeg),
				"Vertical kerf slot between consecutive carved seats and helical stacking twist per stool",
			)
			if in.HasCarvingTetons {
				addInfoLine(
					fmt.Sprintf("Solidarity Tétons: %d × Ø %.1f × %.1f mm (%d/level @ R=%.0f mm)",
						in.TotalTetonCount, in.TetonDiameterMM, in.TetonHeightMM, in.TetonPerLevelCount, in.TetonRadialPosMM),
					"Vertical sacrificial bridges near each leg root aligned parallel to trunk wood grain",
				)
			} else {
				addInfoLine("Solidarity Tétons: none (0 bridges)", "Enable Carving Tétons or increase Stack Height >= 2 and Separation > 0")
			}
			addInfoLine(
				fmt.Sprintf("Raw Trunk Blank: Ø %.0f × %.0f mm (%.1f dm³, %.1f kg Oak)",
					in.RawTrunkDiamMM, in.RawTrunkLengthMM, in.RawTrunkVolumeDM3, in.RawTrunkOakMassKg),
				"Recommended minimum cylindrical wooden trunk (+6 mm allowance) enclosing the entire carved stack",
			)
			if in.StoolCount >= 2 {
				addInfoLine(
					fmt.Sprintf("Trunk Yield: %.1f%% net solid (vs %.1f%% 1×) | -%.0f%% trunk length",
						in.TrunkVolumetricYieldPct, in.SingleTrunkYieldPct, in.TrunkLengthSavedVsSinglePct),
					fmt.Sprintf("Axial seat-column wood utilization = %.1f%% (Seat / (Seat + Separation))", in.AxialSeatUtilizationPct),
				)
			} else {
				addInfoLine(
					fmt.Sprintf("Trunk Yield (1×): %.1f%% net solid (set Stack Height >= 2 to nest)", in.SingleTrunkYieldPct),
					"Increase Stack Height to carve multiple rotated stools from one trunk",
				)
			}
			addInfoLine(
				fmt.Sprintf("Leg Wall Clearance: %.1f mm radial / %.1f mm normal",
					in.RadialConicalClearanceMM, in.NormalConicalClearanceMM),
				"Minimum inter-leg conical clearance available for 5-axis CNC ball-nose cutter",
			)
			plantNode.Children = append(plantNode.Children, insightsNode)
		}
	}
}

func uncheckAllDiagrams(stager *Stager) {
	for d := range *stager.stage.GetInstancesSet[*Plant2DDiagram]() {
		d.IsChecked = false
	}
	for d := range *stager.stage.GetInstancesSet[*Plant3DDiagram]() {
		d.IsChecked = false
	}
	for d := range *stager.stage.GetInstancesSet[*Vase2DDiagram]() {
		d.IsChecked = false
	}
	for d := range *stager.stage.GetInstancesSet[*TubeVase3DDiagram]() {
		d.IsChecked = false
	}
	for d := range *stager.stage.GetInstancesSet[*Stool2DDiagram]() {
		d.IsChecked = false
	}
	for d := range *stager.stage.GetInstancesSet[*Stool3DDiagram]() {
		d.IsChecked = false
	}
	for d := range *stager.stage.GetInstancesSet[*ClockLegacy3DDiagram]() {
		d.IsChecked = false
	}
	for d := range *stager.stage.GetInstancesSet[*Clock2DDiagram]() {
		d.IsChecked = false
	}
	for d := range *stager.stage.GetInstancesSet[*Clock3DDiagram]() {
		d.IsChecked = false
	}
	for d := range *stager.stage.GetInstancesSet[*Mirror3DDiagram]() {
		d.IsChecked = false
	}
	for d := range *stager.stage.GetInstancesSet[*Table3DDiagram]() {
		d.IsChecked = false
	}
	for d := range *stager.stage.GetInstancesSet[*Sofa3DDiagram]() {
		d.IsChecked = false
	}
	if stager.stage != nil && stager.stage.MusicStage != nil {
		for ma := range *stager.stage.MusicStage.GetInstancesSet[*music.MusicAbstract]() {
			ma.IsChecked = false
		}
	}
}
