package models

import (
	split "github.com/fullstack-lang/gong/lib/split/go/models"
	gongprobe "github.com/fullstack-lang/gong/pkg/runtime/probe"
)

func getPersistanceFile(stager *Stager) string {
	if stager.stage.OnInitCommitCallback != nil && stager.persistanceFile != "" {
		return stager.persistanceFile
	}
	return stager.GetPersistenceLabel()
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
									AsSplitAreas: stager.buildSidebarAreas(stager.treeStage.GetName(), 78, 11, 11),
								},
							},
							{
								IsAny: true,
								Svg: &split.Svg{
									StackName: stager.svgStage.GetName(),
								},
							},
						},
					},
				},
				{
					Size:    525,
					AsSplit: stager.buildFormsAsSplit(),
				},
			},
		},
	}
}

func (stager *Stager) BuildDiagramAndTreeSplitArea() *split.AsSplitArea {
	return stager.buildStandardDiagramAndTreeSplitArea(stager.svgStage.GetName(), 30)
}

func (stager *Stager) createViews() {
	stage := stager.stage
	stager.splitStage.Reset()

	if !stager.IsEmbedded() {
		tabTitle := &split.Title{
			Name: "Project (" + getPersistanceFile(stager) + ")",
		}
		tabTitle.Stage(stager.splitStage)
	}

	stager.splitStage.StageBranch(&split.View{
		Name:           "Edit PBS/WBS (" + getPersistanceFile(stager) + ")",
		Direction:      split.Horizontal,
		IsSizeInPixel:  true,
		IsSelectedView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			stager.BuildMainEditSplitArea(),
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:      "Edit PBS/WBS with Probe",
		Direction: split.Horizontal,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Name:             "Sidebar with both trees",
				ShowNameInHeader: false,
				Size:             62,
				AsSplit: &split.AsSplit{
					Name:      "as split",
					Direction: split.Horizontal,
					AsSplitAreas: []*split.AsSplitArea{
						{
							Size: 38,
							AsSplit: &split.AsSplit{
								Direction: split.Vertical,
								AsSplitAreas: []*split.AsSplitArea{
									{
										Name:             "Libraries",
										Size:             100,
										ShowNameInHeader: false,
										Tree: &split.Tree{
											StackName: stager.treeStage.GetName(),
										},
									},
								},
							},
						},
						{
							Size: 62,
							AsSplit: gongprobe.CreateFormsLayout(
								stager.probeForm.GetFormStage().GetName(),
								stager.shapeFormStage.GetName(),
							),
						},
					},
				},
			},
			{
				Size: 38,
				Split: &split.Split{
					StackName: stage.GetProbeSplitStageName(),
				},
			},
		},
	})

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
		Name:      "All",
		Direction: split.Horizontal,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Name:             "Sidebar with both trees",
				ShowNameInHeader: false,
				Size:             35,
				AsSplit: &split.AsSplit{
					Name:      "as split",
					Direction: split.Horizontal,
					AsSplitAreas: []*split.AsSplitArea{
						{
							Size: 50,
							AsSplit: &split.AsSplit{
								Direction: split.Vertical,
								AsSplitAreas: []*split.AsSplitArea{
									{
										Name:             "Bottom",
										Size:             100,
										ShowNameInHeader: false,
										Tree: &split.Tree{
											StackName: stager.treeStage.GetName(),
										},
									},
								},
							},
						},
						{
							Size: 50,
							Svg: &split.Svg{
								StackName: stager.svgStage.GetName(),
							},
						},
					},
				},
			},
			{
				Size: 65,
				Split: &split.Split{
					StackName: stage.GetProbeSplitStageName(),
				},
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name: "Load / Download / Buttons",
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Name:             "Load  Buttons Download",
				ShowNameInHeader: false,
				Size:             35,
				AsSplit: &split.AsSplit{
					Name:      "as split",
					Direction: split.Horizontal,
					AsSplitAreas: []*split.AsSplitArea{
						{
							Size: 50,
							Load: &split.Load{
								StackName: stager.loadStage.GetName(),
							},
						},
						{
							Size: 50,
							Button: &split.Button{
								StackName: stager.buttonStage.GetName(),
							},
						},
					},
				},
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:            "Tree Product Probe",
		IsSecondaryView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.treeStage.GetProbeSplitStageName(),
				},
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:            "Svg Probe",
		IsSecondaryView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.svgStage.GetProbeSplitStageName(),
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

	stager.splitStage.Commit()
}
