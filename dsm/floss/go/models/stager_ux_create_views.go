package models

import (
	split "github.com/fullstack-lang/gong/lib/split/go/models"
)

func (stager *Stager) BuildMainEditSplitArea() *split.AsSplitArea {
	return &split.AsSplitArea{
		Name:             stager.SubStackName("main-edit"),
		ShowNameInHeader: false,
		Size:             100,
		AsSplit: &split.AsSplit{
			Name:      "main edit split",
			Direction: split.Horizontal,
			AsSplitAreas: []*split.AsSplitArea{
				{
					Name:             "Sidebar with tree and SVG",
					ShowNameInHeader: false,
					Size:             75,
					AsSplit: &split.AsSplit{
						Name:      "as split",
						Direction: split.Horizontal,
						AsSplitAreas: []*split.AsSplitArea{
							{
								Size: 32,
								AsSplit: &split.AsSplit{
									Direction:    split.Vertical,
									AsSplitAreas: stager.buildSidebarAreas(stager.treeStage.GetName(), 86, 7, 7),
								},
							},
							{
								Size: 68,
								Svg: &split.Svg{
									StackName: stager.systemDiagramSvgStage.GetName(),
								},
							},
						},
					},
				},
				{
					Size: 25,
					AsSplit: &split.AsSplit{
						Direction: split.Vertical,
						AsSplitAreas: []*split.AsSplitArea{
							{
								Size: 55,
								Form: &split.Form{
									StackName: stager.sliderStage.GetName(),
								},
							},
							{
								Size:    45,
								AsSplit: stager.buildFormsAsSplit(),
							},
						},
					},
				},
			},
		},
	}
}

func (stager *Stager) BuildDiagramAndTreeSplitArea() *split.AsSplitArea {
	return stager.buildStandardDiagramAndTreeSplitArea(stager.systemDiagramSvgStage.GetName(), 32)
}

func (stager *Stager) createViews() {
	stager.splitStage.Reset()

	stager.StageTabTitle("Floss")

	var equationChecked bool
	for d := range *stager.stage.GetInstancesSet[*DiagramFlossEquation]() {
		if d.IsChecked {
			equationChecked = true
			break
		}
	}

	// View 1: System Diagram
	stager.splitStage.StageBranch(&split.View{
		Name:           "System Diagram",
		Direction:      split.Horizontal,
		IsSelectedView: !equationChecked,
		RootAsSplitAreas: []*split.AsSplitArea{
			stager.BuildMainEditSplitArea(),
		},
	})

	// View 4: Probe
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
		Name:            "Tree probe",
		IsSecondaryView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			(&split.AsSplitArea{
				Split: (&split.Split{
					StackName: stager.treeStage.GetProbeSplitStageName(),
				}),
			}),
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:            "SVG probe",
		IsSecondaryView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			(&split.AsSplitArea{
				Split: (&split.Split{
					StackName: stager.flossDiagramSvgStage.GetProbeSplitStageName(),
				}),
			}),
		},
	})

	stager.splitStage.Commit()
}
