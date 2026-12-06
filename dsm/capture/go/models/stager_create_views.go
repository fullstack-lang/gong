package models

import (
	split "github.com/fullstack-lang/gong/lib/split/go/models"
)

func (stager *Stager) BuildMainEditSplitArea() *split.AsSplitArea {
	return stager.buildStandardMainEditSplitArea(stager.svgStage.GetName(), 26, 82, 18)
}

func (stager *Stager) BuildDiagramAndTreeSplitArea() *split.AsSplitArea {
	return stager.buildStandardDiagramAndTreeSplitArea(stager.svgStage.GetName(), 26)
}

func (stager *Stager) getProbeSplitStackName() string {
	if stager.probeForm != nil {
		probe := stager.probeForm
		if ew, ok := probe.(*embeddedProbeWrapper); ok && ew.GongProbeIF != nil {
			probe = ew.GongProbeIF
		}
		if sp, ok := any(probe).(interface{ GetSplitStage() *split.Stage }); ok && sp.GetSplitStage() != nil {
			return sp.GetSplitStage().GetName()
		}
	}
	return stager.stage.GetProbeSplitStageName()
}

func (stager *Stager) createViews() {
	stager.splitStage.Reset()

	stager.StageTabTitle("Capture")

	stager.splitStage.StageBranch(&split.View{
		Name:           "Edit Capture",
		Direction:      split.Horizontal,
		IsSelectedView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			stager.BuildMainEditSplitArea(),
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:      "Edit Capture with Probe",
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
							Size:    62,
							AsSplit: stager.buildFormsAsSplit(),
						},
					},
				},
			},
			{
				Size: 38,
				Split: &split.Split{
					StackName: stager.getProbeSplitStackName(),
				},
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name: "Probe",
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.getProbeSplitStackName(),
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
					StackName: stager.getProbeSplitStackName(),
				},
			},
		},
	})

	if !stager.IsEmbedded() {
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
	}

	stager.splitStage.StageBranch(&split.View{
		Name:            "Tree Probe",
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
		IsSecondaryView: false,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.svgStage.GetProbeSplitStageName(),
				},
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:            "Ssg Probe",
		IsSecondaryView: false,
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
