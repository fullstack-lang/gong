package models

import (
	split "github.com/fullstack-lang/gong/lib/split/go/models"
)

func getPersistanceFile(stager *Stager) string {
	if stager.stage.OnInitCommitCallback != nil && stager.persistanceFile != "" {
		return stager.persistanceFile
	}
	return stager.GetPersistenceLabel()
}

func (stager *Stager) updateSelectedViewFromPlant(plant *PlantAbstract) {
	targetViewName := ""
	if stager.forceRaytracedView {
		targetViewName = string(VIEW_RAYTRACED_RENDER)
	} else if plant != nil && plant.CurrentView != "" {
		targetViewName = string(plant.CurrentView)
	}
	if targetViewName == "" {
		return
	}
	modified := false
	for view := range *stager.splitStage.GetInstancesSet[*split.View]() {
		isSelected := (view.Name == targetViewName)
		if view.IsSelectedView != isSelected {
			view.IsSelectedView = isSelected
			modified = true
		}
	}
	if modified {
		stager.splitStage.Commit()
	}
}

func (stager *Stager) BuildMainEditSplitArea() *split.AsSplitArea {
	return &split.AsSplitArea{
		Name:             stager.SubStackName("main-edit"),
		ShowNameInHeader: false,
		IsAny:            true,
		Size:             100,
		AsSplit: &split.AsSplit{
			Name:          "main edit split",
			Direction:     split.Horizontal,
			IsSizeInPixel: true,
			AsSplitAreas: []*split.AsSplitArea{
				{
					Name:             "Sidebar with both trees",
					ShowNameInHeader: false,
					IsAny:            true,
					AsSplit: &split.AsSplit{
						Name:          "as split",
						IsSizeInPixel: true,
						Direction:     split.Horizontal,
						AsSplitAreas: []*split.AsSplitArea{
							{
								Size: 525,
								AsSplit: &split.AsSplit{
									Direction:    split.Vertical,
									AsSplitAreas: stager.buildSidebarAreas(stager.treeStage2D.GetName(), 80, 10, 10),
								},
							},
							{
								IsAny: true,
								Svg: &split.Svg{
									StackName: stager.svgPlantStage.GetName(),
								},
							},
						},
					},
				},
				{
					Size: 525,
					Form: &split.Form{
						StackName: stager.sliderStage.GetName(),
					},
				},
			},
		},
	}
}

func (stager *Stager) BuildDiagramAndTreeSplitArea() *split.AsSplitArea {
	return stager.buildStandardDiagramAndTreeSplitArea(stager.svgPlantStage.GetName(), 30)
}

func (stager *Stager) createViews() {
	stager.splitStage.Reset()

	stager.splitStage.SetOrchestratorOnAfterUpdate[split.View]()

	if !stager.IsEmbedded() {
		tabTitle := &split.Title{
			Name: "Phylla (" + getPersistanceFile(stager) + ")",
		}
		tabTitle.Stage(stager.splitStage)
	}

	plant := stager.GetCurrentPlant()
	currentView := VIEW_PLANT_2D
	isSuspension := (plant != nil && plant.PlantType == Suspension)
	isTelescopicStool := (plant != nil && plant.PlantType == TelescopicStool)
	isTrapezeVase := (plant != nil && plant.PlantType == VaseTrapeze)
	isStool := (plant != nil && plant.PlantType == Stool)
	isClockLegacy := (plant != nil && plant.PlantType == ClockLegacy)
	isClock := (plant != nil && plant.PlantType == Clock)
	isMirror := (plant != nil && plant.PlantType == Mirror)
	isTable := (plant != nil && plant.PlantType == Table)
	isSofa := (plant != nil && plant.PlantType == Sofa)
	isMusic := (plant != nil && plant.PlantType == Music)

	var isPlant2DChecked, isPlant3DChecked, isVase2DChecked, isTubeVase3DChecked, isStool2DChecked, isStool3DChecked, isClockLegacy3DChecked, isClock2DChecked, isClock3DChecked, isMirror3DChecked, isTable3DChecked, isSofa3DChecked, isMusicScoreChecked bool
	if plant != nil {
		for _, d := range plant.Plant2DDiagrams {
			if d.IsChecked {
				isPlant2DChecked = true
			}
		}
		for _, d := range plant.Plant3DDiagrams {
			if d.IsChecked {
				isPlant3DChecked = true
			}
		}
		for _, d := range plant.Vase2DDiagrams {
			if d.IsChecked {
				isVase2DChecked = true
			}
		}
		for _, d := range plant.TubeVase3DDiagrams {
			if d.IsChecked {
				isTubeVase3DChecked = true
			}
		}
		for _, d := range plant.Stool2DDiagrams {
			if d.IsChecked {
				isStool2DChecked = true
			}
		}
		for _, d := range plant.Stool3DDiagrams {
			if d.IsChecked {
				isStool3DChecked = true
			}
		}
		for _, d := range plant.ClockLegacy3DDiagrams {
			if d.IsChecked {
				isClockLegacy3DChecked = true
			}
		}
		for _, d := range plant.Clock2DDiagrams {
			if d.IsChecked {
				isClock2DChecked = true
			}
		}
		for _, d := range plant.Clock3DDiagrams {
			if d.IsChecked {
				isClock3DChecked = true
			}
		}
		for _, d := range plant.Mirror3DDiagrams {
			if d.IsChecked {
				isMirror3DChecked = true
			}
		}
		for _, d := range plant.Table3DDiagrams {
			if d.IsChecked {
				isTable3DChecked = true
			}
		}
		for _, d := range plant.Sofa3DDiagrams {
			if d.IsChecked {
				isSofa3DChecked = true
			}
		}
		if plant.MusicAbstract != nil && plant.MusicAbstract.IsChecked {
			isMusicScoreChecked = true
		}
	}

	if plant != nil {
		if plant.CurrentView == VIEW_RAYTRACED_RENDER {
			// Preserve Raytraced Render view across all plant types
		} else if plant.PlantType == Plant && plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			plant.CurrentView = VIEW_PLANT_2D
		} else if plant.PlantType == Stool && plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_STOOL_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			plant.CurrentView = VIEW_PLANT_2D
		} else if plant.PlantType == ClockLegacy && plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_CLOCK_LEGACY_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			plant.CurrentView = VIEW_PLANT_2D
		} else if plant.PlantType == Clock && plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_CLOCK_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			plant.CurrentView = VIEW_PLANT_2D
		} else if plant.PlantType == Mirror && plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_MIRROR_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			plant.CurrentView = VIEW_PLANT_2D
		} else if plant.PlantType == Table && plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_TABLE_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			plant.CurrentView = VIEW_PLANT_2D
		} else if plant.PlantType == Sofa && plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_SOFA_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			plant.CurrentView = VIEW_SOFA_3D
		} else if plant.PlantType == Music && plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_MUSIC_SCORE && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			plant.CurrentView = VIEW_MUSIC_SCORE
		} else if plant.PlantType == Suspension && plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_VASE_FORM && plant.CurrentView != VIEW_VASE_2D && plant.CurrentView != VIEW_SUSPENSION_2D && plant.CurrentView != VIEW_SUSPENSION_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			plant.CurrentView = VIEW_PLANT_2D
		} else if plant.PlantType == TelescopicStool && plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_VASE_FORM && plant.CurrentView != VIEW_VASE_2D && plant.CurrentView != VIEW_TELESCOPIC_STOOL_2D && plant.CurrentView != VIEW_TELESCOPIC_STOOL_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			plant.CurrentView = VIEW_PLANT_2D
		} else if plant.PlantType == VaseTrapeze && plant.CurrentView != VIEW_PLANT_2D && plant.CurrentView != VIEW_PLANT_3D && plant.CurrentView != VIEW_VASE_FORM && plant.CurrentView != VIEW_VASE_TRAPEZE_2D && plant.CurrentView != VIEW_VASE_TRAPEZE_3D && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			plant.CurrentView = VIEW_PLANT_2D
		}
		if isMusicScoreChecked && plant.CurrentView != VIEW_RAYTRACED_RENDER {
			plant.CurrentView = VIEW_MUSIC_SCORE
		}
		if plant.CurrentView != "" {
			currentView = plant.CurrentView
		} else {
			plant.CurrentView = VIEW_PLANT_2D
		}
	}
	if stager.forceRaytracedView {
		currentView = VIEW_RAYTRACED_RENDER
	}

	view0Name := string(VIEW_PLANT_2D)
	viewPlant3DName := string(VIEW_PLANT_3D)
	view1Name := string(VIEW_VASE_FORM)
	view2Name := string(VIEW_SUSPENSION_2D)
	if isTelescopicStool {
		view2Name = string(VIEW_TELESCOPIC_STOOL_2D)
	} else if isTrapezeVase {
		view2Name = string(VIEW_VASE_TRAPEZE_2D)
	}
	view3Name := string(VIEW_SUSPENSION_3D)
	if isTelescopicStool {
		view3Name = string(VIEW_TELESCOPIC_STOOL_3D)
	} else if isTrapezeVase {
		view3Name = string(VIEW_VASE_TRAPEZE_3D)
	}
	viewStool3DName := string(VIEW_STOOL_3D)
	viewClockLegacy3DName := string(VIEW_CLOCK_LEGACY_3D)
	viewClock3DName := string(VIEW_CLOCK_3D)
	viewMirror3DName := string(VIEW_MIRROR_3D)
	viewTable3DName := string(VIEW_TABLE_3D)
	viewSofa3DName := string(VIEW_SOFA_3D)
	viewMusicScoreName := string(VIEW_MUSIC_SCORE)
	viewRaytracedRenderName := string(VIEW_RAYTRACED_RENDER)
	viewAboutSpiralPlantsName := string(VIEW_ABOUT_SPIRAL_PLANTS)

	isView0Selected := (currentView == VIEW_PLANT_2D)
	isViewPlant3DSelected := (currentView == VIEW_PLANT_3D)
	isView1Selected := (currentView == VIEW_VASE_FORM)
	isView2Selected := (currentView == VIEW_SUSPENSION_2D || currentView == VIEW_VASE_2D)
	if isTelescopicStool {
		isView2Selected = (currentView == VIEW_TELESCOPIC_STOOL_2D || currentView == VIEW_VASE_2D)
	} else if isTrapezeVase {
		isView2Selected = (currentView == VIEW_VASE_TRAPEZE_2D)
	}
	isView3Selected := (currentView == VIEW_SUSPENSION_3D)
	if isTelescopicStool {
		isView3Selected = (currentView == VIEW_TELESCOPIC_STOOL_3D)
	} else if isTrapezeVase {
		isView3Selected = (currentView == VIEW_VASE_TRAPEZE_3D)
	}
	isViewStool3DSelected := (currentView == VIEW_STOOL_3D)
	isViewClockLegacy3DSelected := (currentView == VIEW_CLOCK_LEGACY_3D)
	isViewClock3DSelected := (currentView == VIEW_CLOCK_3D)
	isViewMirror3DSelected := (currentView == VIEW_MIRROR_3D)
	isViewTable3DSelected := (currentView == VIEW_TABLE_3D)
	isViewSofa3DSelected := (currentView == VIEW_SOFA_3D)
	isViewMusicScoreSelected := (currentView == VIEW_MUSIC_SCORE)
	isViewRaytracedRenderSelected := (currentView == VIEW_RAYTRACED_RENDER)
	isViewAboutSpiralPlantsSelected := (currentView == VIEW_ABOUT_SPIRAL_PLANTS)

	if isMusicScoreChecked && !isViewRaytracedRenderSelected {
		isViewMusicScoreSelected = true
		isView0Selected = false
		isViewPlant3DSelected = false
	} else if !isView0Selected && !isViewPlant3DSelected && !isView1Selected && !isView2Selected && !isView3Selected && !isViewStool3DSelected && !isViewClockLegacy3DSelected && !isViewClock3DSelected && !isViewMirror3DSelected && !isViewTable3DSelected && !isViewSofa3DSelected && !isViewMusicScoreSelected && !isViewRaytracedRenderSelected && !isViewAboutSpiralPlantsSelected {
		if isMusic {
			isViewMusicScoreSelected = true
		} else if isSofa {
			isViewSofa3DSelected = true
		} else {
			isView0Selected = true
		}
	}

	v0 := &split.View{
		Name:           view0Name,
		Direction:      split.Horizontal,
		IsSizeInPixel:  true,
		IsSelectedView: isView0Selected,
		RootAsSplitAreas: []*split.AsSplitArea{
			stager.BuildMainEditSplitArea(),
		},
	}
	if isPlant2DChecked || isStool2DChecked || isClock2DChecked || isClockLegacy || isClock || isMirror || isTable || isSofa || (!isVase2DChecked && !isTubeVase3DChecked && !isStool3DChecked && !isClock3DChecked) {
		stager.splitStage.StageBranch(v0)
	}
	v0.OnClick = func() {
		wasForced := stager.forceRaytracedView
		stager.forceRaytracedView = false
		plant := stager.GetCurrentPlant()
		if plant != nil {
			if plant.CurrentView != VIEW_PLANT_2D {
				plant.CurrentView = VIEW_PLANT_2D
			}
			if !isPlant2DChecked && len(plant.Plant2DDiagrams) > 0 {
				uncheckAllDiagrams(stager)
				plant.Plant2DDiagrams[0].IsChecked = true
				plant.Plant2DDiagrams[0].IsExpanded = true
				plant.IsPlant2DDiagramsNodeExpanded = true
			}
			stager.stage.Commit()
		} else if wasForced {
			stager.createViews()
		}
	}

	vPlant3D := &split.View{
		Name:           viewPlant3DName,
		Direction:      split.Horizontal,
		IsSizeInPixel:  true,
		IsSelectedView: isViewPlant3DSelected,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Name:             "Sidebar with both trees",
				ShowNameInHeader: false,
				IsAny:            true,
				AsSplit: &split.AsSplit{
					Name:          "as split",
					IsSizeInPixel: true,
					Direction:     split.Horizontal,
					AsSplitAreas: []*split.AsSplitArea{
						{
							Size: 525,
							AsSplit: &split.AsSplit{
								Direction: split.Vertical,
								AsSplitAreas: []*split.AsSplitArea{
									{
										Name:             "Libraries",
										Size:             80,
										ShowNameInHeader: false,
										Tree: &split.Tree{
											StackName: stager.treeStage2D.GetName(),
										},
									},
									{
										Size: 10,
										Load: &split.Load{
											StackName: stager.loadStage.GetName(),
										},
									},
									{
										Size: 10,
										Button: &split.Button{
											StackName: stager.buttonStage.GetName(),
										},
									},
								},
							},
						},
						{
							IsAny: true,
							Threejs: &split.Threejs{
								StackName: stager.plant3dStage.GetName(),
							},
						},
					},
				},
			},
			{
				Size: 585,
				Form: &split.Form{
					StackName: stager.sliderStage.GetName(),
				},
			},
		},
	}
	stager.splitStage.StageBranch(vPlant3D)
	vPlant3D.OnClick = func() {
		wasForced := stager.forceRaytracedView
		stager.forceRaytracedView = false
		plant := stager.GetCurrentPlant()
		if plant != nil {
			if plant.CurrentView != VIEW_PLANT_3D {
				plant.CurrentView = VIEW_PLANT_3D
			}
			if !isPlant3DChecked && len(plant.Plant3DDiagrams) > 0 {
				uncheckAllDiagrams(stager)
				plant.Plant3DDiagrams[0].IsChecked = true
				plant.Plant3DDiagrams[0].IsExpanded = true
				plant.IsPlant3DDiagramsNodeExpanded = true
			}
			stager.stage.Commit()
		} else if wasForced {
			stager.createViews()
		}
		stager.UpdatePlant3DStage()
	}

	if isSuspension || isTelescopicStool || isTrapezeVase {
		vaseFormStackName := stager.probeForm.GetFormStage().GetName()
		if stager.selectedLibrary != nil {
			vaseFormStackName = stager.sliderStage.GetName()
		}
		v1 := &split.View{
			Name:           view1Name,
			Direction:      split.Horizontal,
			IsSizeInPixel:  true,
			IsSelectedView: isView1Selected,
			RootAsSplitAreas: []*split.AsSplitArea{
				{
					Name:             "Sidebar with both trees",
					ShowNameInHeader: false,
					IsAny:            true,
					AsSplit: &split.AsSplit{
						Name:          "as split",
						IsSizeInPixel: true,
						Direction:     split.Horizontal,
						AsSplitAreas: []*split.AsSplitArea{
							{
								Size: 525,
								AsSplit: &split.AsSplit{
									Direction: split.Vertical,
									AsSplitAreas: []*split.AsSplitArea{
										{
											Name:             "Libraries",
											Size:             80,
											ShowNameInHeader: false,
											Tree: &split.Tree{
												StackName: stager.treeStage2D.GetName(),
											},
										},
										{
											Size: 10,
											Load: &split.Load{
												StackName: stager.loadStage.GetName(),
											},
										},
										{
											Size: 10,
											Button: &split.Button{
												StackName: stager.buttonStage.GetName(),
											},
										},
									},
								},
							},
							{
								IsAny: true,
								Svg: &split.Svg{
									StackName: stager.svgVaseStage.GetName(),
								},
							},
						},
					},
				},
				{
					Size: 525,
					Form: &split.Form{
						StackName: vaseFormStackName,
					},
				},
			},
		}
		stager.splitStage.StageBranch(v1)
		v1.OnClick = func() {
			stager.forceRaytracedView = false
			plant := stager.GetCurrentPlant()
			if plant != nil && plant.CurrentView != VIEW_VASE_FORM {
				plant.CurrentView = VIEW_VASE_FORM
				stager.stage.Commit()
			}
		}

		v2 := &split.View{
			Name:           view2Name,
			Direction:      split.Horizontal,
			IsSizeInPixel:  true,
			IsSelectedView: isView2Selected,
			RootAsSplitAreas: []*split.AsSplitArea{
				{
					Name:             "Sidebar with both trees",
					ShowNameInHeader: false,
					IsAny:            true,
					AsSplit: &split.AsSplit{
						Name:          "as split",
						IsSizeInPixel: true,
						Direction:     split.Horizontal,
						AsSplitAreas: []*split.AsSplitArea{
							{
								Size: 525,
								AsSplit: &split.AsSplit{
									Direction: split.Vertical,
									AsSplitAreas: []*split.AsSplitArea{
										{
											Name:             "Libraries",
											Size:             80,
											ShowNameInHeader: false,
											Tree: &split.Tree{
												StackName: stager.treeStage2D.GetName(),
											},
										},
										{
											Size: 10,
											Load: &split.Load{
												StackName: stager.loadStage.GetName(),
											},
										},
										{
											Size: 10,
											Button: &split.Button{
												StackName: stager.buttonStage.GetName(),
											},
										},
									},
								},
							},
							{
								IsAny: true,
								Svg: &split.Svg{
									StackName: stager.svgVaseStage.GetName(),
								},
							},
						},
					},
				},
				{
					Size: 525,
					Form: &split.Form{
						StackName: stager.sliderStage.GetName(),
					},
				},
			},
		}
		stager.splitStage.StageBranch(v2)
		v2.OnClick = func() {
			stager.forceRaytracedView = false
			plant := stager.GetCurrentPlant()
			if plant != nil {
				targetView := VIEW_SUSPENSION_2D
				if plant.PlantType == TelescopicStool {
					targetView = VIEW_TELESCOPIC_STOOL_2D
				} else if plant.PlantType == VaseTrapeze {
					targetView = VIEW_VASE_TRAPEZE_2D
				}
				if plant.CurrentView != targetView {
					plant.CurrentView = targetView
				}
				if !isVase2DChecked && len(plant.Vase2DDiagrams) > 0 {
					uncheckAllDiagrams(stager)
					plant.Vase2DDiagrams[0].IsChecked = true
				}
				stager.stage.Commit()
			}
		}

	}

	if isSuspension || isTelescopicStool || isTrapezeVase {
		v3 := &split.View{
			Name:           view3Name,
			Direction:      split.Horizontal,
			IsSizeInPixel:  true,
			IsSelectedView: isView3Selected,
			RootAsSplitAreas: []*split.AsSplitArea{
				{
					Name:             "Sidebar with both trees",
					ShowNameInHeader: false,
					IsAny:            true,
					AsSplit: &split.AsSplit{
						Name:          "as split",
						IsSizeInPixel: true,
						Direction:     split.Horizontal,
						AsSplitAreas: []*split.AsSplitArea{
							{
								Size: 525,
								AsSplit: &split.AsSplit{
									Direction: split.Vertical,
									AsSplitAreas: []*split.AsSplitArea{
										{
											Name:             "Libraries",
											Size:             80,
											ShowNameInHeader: false,
											Tree: &split.Tree{
												StackName: stager.treeStage2D.GetName(),
											},
										},
										{
											Size: 10,
											Load: &split.Load{
												StackName: stager.loadStage.GetName(),
											},
										},
										{
											Size: 10,
											Button: &split.Button{
												StackName: stager.buttonStage.GetName(),
											},
										},
									},
								},
							},
							{
								IsAny: true,
								Threejs: &split.Threejs{
									StackName: stager.threejsStage.GetName(),
								},
							},
						},
					},
				},
				{
					Size: 585,
					Form: &split.Form{
						StackName: stager.sliderStage.GetName(),
					},
				},
			},
		}
		stager.splitStage.StageBranch(v3)
		v3.OnClick = func() {
			stager.forceRaytracedView = false
			plant := stager.GetCurrentPlant()
			if plant != nil {
				targetView := VIEW_SUSPENSION_3D
				if plant.PlantType == TelescopicStool {
					targetView = VIEW_TELESCOPIC_STOOL_3D
				} else if plant.PlantType == VaseTrapeze {
					targetView = VIEW_VASE_TRAPEZE_3D
				}
				if plant.CurrentView != targetView {
					plant.CurrentView = targetView
				}
				if !isTubeVase3DChecked && len(plant.TubeVase3DDiagrams) > 0 {
					uncheckAllDiagrams(stager)
					plant.TubeVase3DDiagrams[0].IsChecked = true
					plant.TubeVase3DDiagrams[0].IsExpanded = true
					plant.IsTubeVase3DDiagramsNodeExpanded = true
				}
				stager.stage.Commit()
			}
			stager.UpdateThreeJSStage()
		}
	}

	if isStool {
		vStool := &split.View{
			Name:           viewStool3DName,
			Direction:      split.Horizontal,
			IsSizeInPixel:  true,
			IsSelectedView: isViewStool3DSelected,
			RootAsSplitAreas: []*split.AsSplitArea{
				{
					Name:             "Sidebar with both trees",
					ShowNameInHeader: false,
					IsAny:            true,
					AsSplit: &split.AsSplit{
						Name:          "as split",
						IsSizeInPixel: true,
						Direction:     split.Horizontal,
						AsSplitAreas: []*split.AsSplitArea{
							{
								Size: 525,
								AsSplit: &split.AsSplit{
									Direction: split.Vertical,
									AsSplitAreas: []*split.AsSplitArea{
										{
											Name:             "Libraries",
											Size:             80,
											ShowNameInHeader: false,
											Tree: &split.Tree{
												StackName: stager.treeStage2D.GetName(),
											},
										},
										{
											Size: 10,
											Load: &split.Load{
												StackName: stager.loadStage.GetName(),
											},
										},
										{
											Size: 10,
											Button: &split.Button{
												StackName: stager.buttonStage.GetName(),
											},
										},
									},
								},
							},
							{
								IsAny: true,
								Threejs: &split.Threejs{
									StackName: stager.stool3dStage.GetName(),
								},
							},
						},
					},
				},
				{
					Size: 585,
					Form: &split.Form{
						StackName: stager.sliderStoolStage.GetName(),
					},
				},
			},
		}
		if isStool3DChecked {
			stager.splitStage.StageBranch(vStool)
		}
		vStool.OnClick = func() {
			stager.forceRaytracedView = false
			plant := stager.GetCurrentPlant()
			if plant != nil && plant.CurrentView != VIEW_STOOL_3D {
				plant.CurrentView = VIEW_STOOL_3D
				stager.stage.Commit()
			}
			stager.UpdateStool3DStage()
		}
	}

	addObject3DView := func(viewName string, isSelected bool, threeStageName string, sliderStageName string, onSelect func()) {
		vObj := &split.View{
			Name:           viewName,
			Direction:      split.Horizontal,
			IsSizeInPixel:  true,
			IsSelectedView: isSelected,
			RootAsSplitAreas: []*split.AsSplitArea{
				{
					Name:             "Sidebar with both trees",
					ShowNameInHeader: false,
					IsAny:            true,
					AsSplit: &split.AsSplit{
						Name:          "as split",
						IsSizeInPixel: true,
						Direction:     split.Horizontal,
						AsSplitAreas: []*split.AsSplitArea{
							{
								Size: 525,
								AsSplit: &split.AsSplit{
									Direction: split.Vertical,
									AsSplitAreas: []*split.AsSplitArea{
										{
											Name:             "Libraries",
											Size:             80,
											ShowNameInHeader: false,
											Tree: &split.Tree{
												StackName: stager.treeStage2D.GetName(),
											},
										},
										{
											Size: 10,
											Load: &split.Load{
												StackName: stager.loadStage.GetName(),
											},
										},
										{
											Size: 10,
											Button: &split.Button{
												StackName: stager.buttonStage.GetName(),
											},
										},
									},
								},
							},
							{
								IsAny: true,
								Threejs: &split.Threejs{
									StackName: threeStageName,
								},
							},
						},
					},
				},
				{
					Size: 585,
					Form: &split.Form{
						StackName: sliderStageName,
					},
				},
			},
		}
		stager.splitStage.StageBranch(vObj)
		vObj.OnClick = func() {
			stager.forceRaytracedView = false
			if onSelect != nil {
				onSelect()
			}
		}
	}

	if isClockLegacy {
		addObject3DView(viewClockLegacy3DName, isViewClockLegacy3DSelected, stager.clockLegacy3dStage.GetName(), stager.sliderClockLegacyStage.GetName(), func() {
			plant := stager.GetCurrentPlant()
			if plant != nil {
				plant.CurrentView = VIEW_CLOCK_LEGACY_3D
				if !isClockLegacy3DChecked && len(plant.ClockLegacy3DDiagrams) > 0 {
					uncheckAllDiagrams(stager)
					plant.ClockLegacy3DDiagrams[0].IsChecked = true
					plant.ClockLegacy3DDiagrams[0].IsExpanded = true
					plant.IsClockLegacy3DDiagramsNodeExpanded = true
				}
				stager.stage.Commit()
			}
			stager.UpdateClockLegacy3DStage()
		})
	}

	if isClock {
		addObject3DView(viewClock3DName, isViewClock3DSelected, stager.clock3dStage.GetName(), stager.sliderClockStage.GetName(), func() {
			plant := stager.GetCurrentPlant()
			if plant != nil {
				plant.CurrentView = VIEW_CLOCK_3D
				if !isClock3DChecked && len(plant.Clock3DDiagrams) > 0 {
					uncheckAllDiagrams(stager)
					plant.Clock3DDiagrams[0].IsChecked = true
					plant.Clock3DDiagrams[0].IsExpanded = true
					plant.IsClock3DDiagramsNodeExpanded = true
				}
				stager.stage.Commit()
			}
			stager.UpdateClock3DStage()
		})
	}

	if isMirror {
		addObject3DView(viewMirror3DName, isViewMirror3DSelected, stager.mirror3dStage.GetName(), stager.sliderMirrorStage.GetName(), func() {
			plant := stager.GetCurrentPlant()
			if plant != nil {
				plant.CurrentView = VIEW_MIRROR_3D
				if !isMirror3DChecked && len(plant.Mirror3DDiagrams) > 0 {
					uncheckAllDiagrams(stager)
					plant.Mirror3DDiagrams[0].IsChecked = true
					plant.Mirror3DDiagrams[0].IsExpanded = true
					plant.IsMirror3DDiagramsNodeExpanded = true
				}
				stager.stage.Commit()
			}
			stager.UpdateMirror3DStage()
		})
	}

	if isTable {
		addObject3DView(viewTable3DName, isViewTable3DSelected, stager.table3dStage.GetName(), stager.sliderTableStage.GetName(), func() {
			plant := stager.GetCurrentPlant()
			if plant != nil {
				plant.CurrentView = VIEW_TABLE_3D
				if !isTable3DChecked && len(plant.Table3DDiagrams) > 0 {
					uncheckAllDiagrams(stager)
					plant.Table3DDiagrams[0].IsChecked = true
					plant.Table3DDiagrams[0].IsExpanded = true
					plant.IsTable3DDiagramsNodeExpanded = true
				}
				stager.stage.Commit()
			}
			stager.UpdateTable3DStage()
		})
	}

	if isSofa {
		addObject3DView(viewSofa3DName, isViewSofa3DSelected, stager.sofa3dStage.GetName(), stager.sliderSofaStage.GetName(), func() {
			plant := stager.GetCurrentPlant()
			if plant != nil {
				plant.CurrentView = VIEW_SOFA_3D
				if !isSofa3DChecked && len(plant.Sofa3DDiagrams) > 0 {
					uncheckAllDiagrams(stager)
					plant.Sofa3DDiagrams[0].IsChecked = true
					plant.Sofa3DDiagrams[0].IsExpanded = true
					plant.IsSofa3DDiagramsNodeExpanded = true
				}
				stager.stage.Commit()
			}
			stager.UpdateSofa3DStage()
		})
	}

	if isMusic {
		vMusicScore := &split.View{
			Name:           viewMusicScoreName,
			Direction:      split.Horizontal,
			IsSizeInPixel:  true,
			IsSelectedView: isViewMusicScoreSelected,
			RootAsSplitAreas: []*split.AsSplitArea{
				{
					Name:             "Sidebar with both trees",
					ShowNameInHeader: false,
					IsAny:            true,
					AsSplit: &split.AsSplit{
						Name:          "as split",
						IsSizeInPixel: true,
						Direction:     split.Horizontal,
						AsSplitAreas: []*split.AsSplitArea{
							{
								Size: 525,
								AsSplit: &split.AsSplit{
									Direction: split.Vertical,
									AsSplitAreas: []*split.AsSplitArea{
										{
											Name:             "Libraries",
											Size:             80,
											ShowNameInHeader: false,
											Tree: &split.Tree{
												StackName: stager.treeStage2D.GetName(),
											},
										},
										{
											Size: 10,
											Load: &split.Load{
												StackName: stager.loadStage.GetName(),
											},
										},
										{
											Size: 10,
											Button: &split.Button{
												StackName: stager.buttonStage.GetName(),
											},
										},
									},
								},
							},
							{
								IsAny:    true,
								HasDiv:   true,
								DivStyle: "position: relative; width: 100%; height: 100%;",
								Svg: &split.Svg{
									StackName: stager.svgMusicStage.GetName(),
									Style:     "position: absolute;top: 0;left: 0;width: 100%;height: 100%;z-index: 1;",
								},
								Cursor: &split.Cursor{
									StackName: stager.cursorStage.GetName(),
									Style:     "position: absolute;top: 0;left: 0;width: 100%;height: 100%;z-index: 2;pointer-events: none;",
								},
							},
						},
					},
				},
				{
					Size: 585,
					AsSplit: &split.AsSplit{
						Direction: split.Vertical,
						AsSplitAreas: []*split.AsSplitArea{
							{
								Size: 82,
								Form: &split.Form{
									StackName: stager.sliderMusicStage.GetName(),
								},
							},
							{
								Size: 9,
								Button: &split.Button{
									StackName: stager.buttonMusicStage.GetName(),
								},
							},
							{
								Size: 9,
								Tone: &split.Tone{
									StackName: stager.toneStage.GetName(),
								},
							},
							{
								Size: 0,
								Load: &split.Load{
									StackName: stager.loadStage.GetName(),
								},
							},
						},
					},
				},
			},
		}
		stager.splitStage.StageBranch(vMusicScore)
		vMusicScore.OnClick = func() {
			stager.forceRaytracedView = false
			plant := stager.GetCurrentPlant()
			if plant != nil && plant.CurrentView != VIEW_MUSIC_SCORE {
				plant.CurrentView = VIEW_MUSIC_SCORE
				stager.stage.Commit()
			}
		}
	}

	raytracedAreas := []*split.AsSplitArea{
		{
			Name:             "Sidebar with both trees",
			ShowNameInHeader: false,
			Size:             525,
			AsSplit: &split.AsSplit{
				Name:          "as split",
				IsSizeInPixel: true,
				Direction:     split.Horizontal,
				AsSplitAreas: []*split.AsSplitArea{
					{
						Size: 525,
						AsSplit: &split.AsSplit{
							Direction: split.Vertical,
							AsSplitAreas: []*split.AsSplitArea{
								{
									Name:             "Libraries",
									Size:             80,
									ShowNameInHeader: false,
									Tree: &split.Tree{
										StackName: stager.treeStage2D.GetName(),
									},
								},
								{
									Size: 10,
									Load: &split.Load{
										StackName: stager.loadStage.GetName(),
									},
								},
								{
									Size: 10,
									Button: &split.Button{
										StackName: stager.buttonStage.GetName(),
									},
								},
							},
						},
					},
				},
			},
		},
		{
			IsAny: true,
			AsSplit: &split.AsSplit{
				Direction: split.Vertical,
				AsSplitAreas: []*split.AsSplitArea{
					{
						Size: 8,
						Button: &split.Button{
							StackName: stager.renderButtonStage.GetName(),
						},
					},
					{
						Size: 92,
						Markdown: &split.Markdown{
							StackName: stager.renderMarkdownStage.GetName(),
						},
					},
				},
			},
		},
	}
	if stager.selectedLibrary != nil || plant != nil {
		raytracedSliderStackName := stager.sliderStage.GetName()
		if stager.selectedLibrary == nil && plant != nil {
			switch plant.PlantType {
			case Stool:
				raytracedSliderStackName = stager.sliderStoolStage.GetName()
			case ClockLegacy:
				raytracedSliderStackName = stager.sliderClockLegacyStage.GetName()
			case Clock:
				raytracedSliderStackName = stager.sliderClockStage.GetName()
			case Mirror:
				raytracedSliderStackName = stager.sliderMirrorStage.GetName()
			case Table:
				raytracedSliderStackName = stager.sliderTableStage.GetName()
			case Sofa:
				raytracedSliderStackName = stager.sliderSofaStage.GetName()
			case Music:
				raytracedSliderStackName = stager.sliderMusicStage.GetName()
			}
		}
		raytracedAreas = append(raytracedAreas, &split.AsSplitArea{
			Size: 480,
			Form: &split.Form{
				StackName: raytracedSliderStackName,
			},
		})
	}
	vRaytraced := &split.View{
		Name:             viewRaytracedRenderName,
		Direction:        split.Horizontal,
		IsSizeInPixel:    true,
		IsSelectedView:   isViewRaytracedRenderSelected,
		RootAsSplitAreas: raytracedAreas,
	}
	stager.splitStage.StageBranch(vRaytraced)
	vRaytraced.OnClick = func() {
		stager.forceRaytracedView = true
		plant := stager.GetCurrentPlant()
		if plant != nil {
			if plant.CurrentView != VIEW_RAYTRACED_RENDER {
				plant.CurrentView = VIEW_RAYTRACED_RENDER
			}
			stager.stage.Commit()
		} else {
			stager.createViews()
		}
	}

	aboutAreas := []*split.AsSplitArea{
		{
			Name:             "Sidebar with both trees",
			ShowNameInHeader: false,
			Size:             525,
			AsSplit: &split.AsSplit{
				Name:          "as split",
				IsSizeInPixel: true,
				Direction:     split.Horizontal,
				AsSplitAreas: []*split.AsSplitArea{
					{
						Size: 525,
						AsSplit: &split.AsSplit{
							Direction: split.Vertical,
							AsSplitAreas: []*split.AsSplitArea{
								{
									Name:             "Libraries",
									Size:             80,
									ShowNameInHeader: false,
									Tree: &split.Tree{
										StackName: stager.treeStage2D.GetName(),
									},
								},
								{
									Size: 10,
									Load: &split.Load{
										StackName: stager.loadStage.GetName(),
									},
								},
								{
									Size: 10,
									Button: &split.Button{
										StackName: stager.buttonStage.GetName(),
									},
								},
							},
						},
					},
				},
			},
		},
		{
			IsAny: true,
			Markdown: &split.Markdown{
				StackName: stager.markdownStage.GetName(),
			},
		},
	}
	if stager.selectedLibrary != nil {
		aboutAreas = append(aboutAreas, &split.AsSplitArea{
			Size: 525,
			Form: &split.Form{
				StackName: stager.sliderStage.GetName(),
			},
		})
	}
	vAbout := &split.View{
		Name:             viewAboutSpiralPlantsName,
		Direction:        split.Horizontal,
		IsSizeInPixel:    true,
		IsSelectedView:   isViewAboutSpiralPlantsSelected,
		RootAsSplitAreas: aboutAreas,
	}
	stager.splitStage.StageBranch(vAbout)
	vAbout.OnClick = func() {
		wasForced := stager.forceRaytracedView
		stager.forceRaytracedView = false
		plant := stager.GetCurrentPlant()
		if plant != nil && plant.CurrentView != VIEW_ABOUT_SPIRAL_PLANTS {
			plant.CurrentView = VIEW_ABOUT_SPIRAL_PLANTS
			stager.stage.Commit()
		} else if wasForced {
			stager.createViews()
		}
	}

	stager.splitStage.StageBranch(&split.View{
		Name: "Probe",
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.stage.GetProbeSplitStageName(),
				},
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:            "Tree Probe",
		IsSecondaryView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.treeStage2D.GetProbeSplitStageName(),
				},
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:            "Svg Plant Probe",
		IsSecondaryView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.svgPlantStage.GetProbeSplitStageName(),
				},
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:            "Svg Vase Probe",
		IsSecondaryView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.svgVaseStage.GetProbeSplitStageName(),
				},
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:            "ssg Probe",
		IsSecondaryView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.ssgStage.GetProbeSplitStageName(),
				},
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:            "threejs Probe",
		IsSecondaryView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.threejsStage.GetProbeSplitStageName(),
				},
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:            "stool3d Probe",
		IsSecondaryView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.stool3dStage.GetProbeSplitStageName(),
				},
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:            "sliderStool Probe",
		IsSecondaryView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.sliderStoolStage.GetProbeSplitStageName(),
				},
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:            "clock3d Probe",
		IsSecondaryView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.clock3dStage.GetProbeSplitStageName(),
				},
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:            "sliderClock Probe",
		IsSecondaryView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.sliderClockStage.GetProbeSplitStageName(),
				},
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:            "plant3d Probe",
		IsSecondaryView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.plant3dStage.GetProbeSplitStageName(),
				},
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:            "markdown probe",
		IsSecondaryView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.markdownStage.GetProbeSplitStageName(),
				},
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:            "form stage probe",
		IsSecondaryView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.sliderStage.GetProbeSplitStageName(),
				},
			},
		},
	})
	stager.splitStage.Commit()
}
