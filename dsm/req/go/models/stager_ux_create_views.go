package models

import (
	split "github.com/fullstack-lang/gong/lib/split/go/models"
)

func (stager *Stager) buildReqMainSidebarAreas() []*split.AsSplitArea {
	treeStackName := getPrimaryTreeStackName(stager)
	if stager.IsEmbedded() {
		return []*split.AsSplitArea{
			{
				Name:             "Req Tree",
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
			Name:             "Req Tree",
			Size:             72,
			ShowNameInHeader: false,
			Tree: &split.Tree{
				StackName: treeStackName,
			},
		},
		{
			Size: 9,
			Button: &split.Button{
				StackName: stager.exportButtonStage.GetName(),
			},
		},
		{
			Size: 10,
			Load: &split.Load{
				StackName: stager.loadStage.GetName(),
			},
		},
		{
			Size: 9,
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
			Name:          "req diagram root split",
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
								Size: 480,
								AsSplit: &split.AsSplit{
									Direction:    split.Vertical,
									AsSplitAreas: stager.buildReqMainSidebarAreas(),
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
					Size:    500,
					AsSplit: stager.buildFormsAsSplit(),
				},
			},
		},
	}
}

func (stager *Stager) BuildMarkdownMainSplitArea() *split.AsSplitArea {
	return &split.AsSplitArea{
		Name:             stager.SubStackName("markdown-main"),
		ShowNameInHeader: false,
		Size:             100,
		AsSplit: &split.AsSplit{
			Name:          "req markdown root split",
			Direction:     split.Horizontal,
			IsSizeInPixel: true,
			AsSplitAreas: []*split.AsSplitArea{
				{
					Name:             "Sidebar and Specification Markdown",
					ShowNameInHeader: false,
					IsAny:            true,
					AsSplit: &split.AsSplit{
						Name:          "markdown main split",
						IsSizeInPixel: true,
						Direction:     split.Horizontal,
						AsSplitAreas: []*split.AsSplitArea{
							{
								Size: 480,
								AsSplit: &split.AsSplit{
									Direction:    split.Vertical,
									AsSplitAreas: stager.buildReqMainSidebarAreas(),
								},
							},
							{
								IsAny: true,
								Markdown: &split.Markdown{
									StackName: stager.markdownStage.GetName(),
								},
							},
						},
					},
				},
				{
					Size:    500,
					AsSplit: stager.buildFormsAsSplit(),
				},
			},
		},
	}
}

func (stager *Stager) BuildDiagramAndTreeSplitArea() *split.AsSplitArea {
	return stager.buildStandardDiagramAndTreeSplitArea(stager.svgStage.GetName(), 32)
}

func (stager *Stager) BuildMarkdownSplitArea() *split.AsSplitArea {
	return &split.AsSplitArea{
		Name:             stager.SubStackName("markdown-preview"),
		ShowNameInHeader: false,
		Size:             100,
		Markdown: &split.Markdown{
			StackName: stager.markdownStage.GetName(),
		},
	}
}

func (stager *Stager) BuildMarkdownAndTreeSplitArea() *split.AsSplitArea {
	sidebarPct := 32.0
	mdPct := 100.0 - sidebarPct
	treeStackName := getPrimaryTreeStackName(stager)
	return &split.AsSplitArea{
		Name:             stager.SubStackName("markdown-and-tree"),
		ShowNameInHeader: false,
		Size:             100,
		AsSplit: &split.AsSplit{
			Name:      "markdown and tree split",
			Direction: split.Horizontal,
			AsSplitAreas: []*split.AsSplitArea{
				{
					Size: sidebarPct,
					AsSplit: &split.AsSplit{
						Direction:    split.Vertical,
						AsSplitAreas: stager.buildSidebarAreas(treeStackName, 84, 8, 8),
					},
				},
				{
					Size: mdPct,
					Markdown: &split.Markdown{
						StackName: stager.markdownStage.GetName(),
					},
				},
			},
		},
	}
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

	stager.StageTabTitle("Req DSM")

	stager.splitStage.StageBranch(&split.View{
		Name:           "Req Specifications & Diagram",
		Direction:      split.Horizontal,
		IsSelectedView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			stager.BuildMainEditSplitArea(),
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:      "Specification Markdown",
		Direction: split.Horizontal,
		RootAsSplitAreas: []*split.AsSplitArea{
			stager.BuildMarkdownMainSplitArea(),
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
		Name:            "Markdown Probe",
		IsSecondaryView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.markdownStage.GetProbeSplitStageName(),
				},
			},
		},
	})

	stager.splitStage.Commit()
}
