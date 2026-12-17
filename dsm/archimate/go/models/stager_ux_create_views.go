package models

import (
	split "github.com/fullstack-lang/gong/lib/split/go/models"
)

func (stager *Stager) buildArchimateSidebarAreas() []*split.AsSplitArea {
	treeStackName := getPrimaryTreeStackName(stager)
	if stager.IsEmbedded() {
		return []*split.AsSplitArea{
			{
				Name:             "ArchiMate Tree",
				Size:             100,
				ShowNameInHeader: false,
				Tree: &split.Tree{
					StackName: treeStackName,
				},
			},
		}
	}
	return []*split.AsSplitArea{
		{
			Name:             "ArchiMate Tree",
			Size:             68,
			ShowNameInHeader: false,
			Tree: &split.Tree{
				StackName: treeStackName,
			},
		},
		{
			Name:             "Archi XML Import",
			Size:             9,
			ShowNameInHeader: false,
			Load: &split.Load{
				StackName: stager.xmlLoadStage.GetName(),
			},
		},
		{
			Name:             "Archi XML Export",
			Size:             7,
			ShowNameInHeader: false,
			Button: &split.Button{
				StackName: stager.exportButtonStage.GetName(),
			},
		},
		{
			Size: 9,
			Load: &split.Load{
				StackName: stager.loadStage.GetName(),
			},
		},
		{
			Size: 7,
			Button: &split.Button{
				StackName: stager.buttonStage.GetName(),
			},
		},
	}
}

func (stager *Stager) BuildMainEditSplitArea() *split.AsSplitArea {
	return &split.AsSplitArea{
		Name:             stager.SubStackName("main-edit"),
		ShowNameInHeader: false,
		Size:             100,
		AsSplit: &split.AsSplit{
			Name:          "archimate diagram root split",
			Direction:     split.Horizontal,
			IsSizeInPixel: true,
			AsSplitAreas: []*split.AsSplitArea{
				{
					Name:             "Sidebar and Diagram",
					ShowNameInHeader: false,
					IsAny:            true,
					AsSplit: &split.AsSplit{
						Name:          "main split",
						IsSizeInPixel: true,
						Direction:     split.Horizontal,
						AsSplitAreas: []*split.AsSplitArea{
							{
								Size: 470,
								AsSplit: &split.AsSplit{
									Direction:    split.Vertical,
									AsSplitAreas: stager.buildArchimateSidebarAreas(),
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
					Size:    480,
					AsSplit: stager.buildFormsAsSplit(),
				},
			},
		},
	}
}

func (stager *Stager) BuildDiagramAndTreeSplitArea() *split.AsSplitArea {
	return stager.buildStandardDiagramAndTreeSplitArea(stager.svgStage.GetName(), 36)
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

	stager.StageTabTitle("Archimate")

	stager.splitStage.StageBranch(&split.View{
		Name:           "Edit ArchiMate",
		Direction:      split.Horizontal,
		IsSelectedView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			stager.BuildMainEditSplitArea(),
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:      "Edit ArchiMate with Probe",
		Direction: split.Horizontal,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Name:             "Workbench",
				ShowNameInHeader: false,
				Size:             65,
				AsSplit: &split.AsSplit{
					Name:      "workbench split",
					Direction: split.Horizontal,
					AsSplitAreas: []*split.AsSplitArea{
						{
							Size: 40,
							AsSplit: &split.AsSplit{
								Direction:    split.Vertical,
								AsSplitAreas: stager.buildArchimateSidebarAreas(),
							},
						},
						{
							Size: 60,
							Svg: &split.Svg{
								StackName: stager.svgStage.GetName(),
							},
						},
					},
				},
			},
			{
				Size: 35,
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

	stager.splitStage.Commit()
}
