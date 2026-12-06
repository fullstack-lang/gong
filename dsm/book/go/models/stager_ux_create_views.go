package models

import (
	split "github.com/fullstack-lang/gong/lib/split/go/models"
)

func (stager *Stager) buildBookMainSidebarAreas() []*split.AsSplitArea {
	treeStackName := getPrimaryTreeStackName(stager)
	if !stager.IsEmbedded() {
		return stager.buildSidebarAreas(treeStackName, 84, 8, 8)
	}
	if stager.loadStage != nil {
		return []*split.AsSplitArea{
			{
				Name:             "Libraries",
				Size:             99,
				ShowNameInHeader: false,
				Tree: &split.Tree{
					StackName: treeStackName,
				},
			},
			{
				Size: 1,
				Load: &split.Load{
					StackName: stager.loadStage.GetName(),
				},
			},
		}
	}
	return stager.buildSidebarAreas(treeStackName, 84, 8, 8)
}

func (stager *Stager) BuildMainEditSplitArea() *split.AsSplitArea {
	sidebarPct := 28.0
	svgPct := 100.0 - sidebarPct
	return &split.AsSplitArea{
		Name:             stager.SubStackName("main-edit"),
		ShowNameInHeader: false,
		Size:             100,
		AsSplit: &split.AsSplit{
			Name:      "main edit split",
			Direction: split.Horizontal,
			AsSplitAreas: []*split.AsSplitArea{
				{
					Name:             "Sidebar with tree and diagram",
					ShowNameInHeader: false,
					Size:             80,
					AsSplit: &split.AsSplit{
						Name:      "as split",
						Direction: split.Horizontal,
						AsSplitAreas: []*split.AsSplitArea{
							{
								Size: sidebarPct,
								AsSplit: &split.AsSplit{
									Direction:    split.Vertical,
									AsSplitAreas: stager.buildBookMainSidebarAreas(),
								},
							},
							{
								Size: svgPct,
								Svg: &split.Svg{
									StackName: stager.svgStage.GetName(),
								},
							},
						},
					},
				},
				{
					Size:    20,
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

func (stager *Stager) BuildMarkdownMainSplitArea() *split.AsSplitArea {
	sidebarPct := 28.0
	mdPct := 100.0 - sidebarPct
	return &split.AsSplitArea{
		Name:             stager.SubStackName("markdown-main"),
		ShowNameInHeader: false,
		Size:             100,
		AsSplit: &split.AsSplit{
			Name:      "markdown main split",
			Direction: split.Horizontal,
			AsSplitAreas: []*split.AsSplitArea{
				{
					Name:             "Sidebar with tree and markdown preview",
					ShowNameInHeader: false,
					Size:             80,
					AsSplit: &split.AsSplit{
						Name:      "as split",
						Direction: split.Horizontal,
						AsSplitAreas: []*split.AsSplitArea{
							{
								Size: sidebarPct,
								AsSplit: &split.AsSplit{
									Direction:    split.Vertical,
									AsSplitAreas: stager.buildBookMainSidebarAreas(),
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
				},
				{
					Size:    20,
					AsSplit: stager.buildFormsAsSplit(),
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

	stager.StageTabTitle("Book DSM: Chapters, Paragraphs, Images & Static Website Publishing")

	stager.splitStage.StageBranch(&split.View{
		Name:           "Edit Book",
		Direction:      split.Horizontal,
		IsSelectedView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			stager.BuildMainEditSplitArea(),
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:      "Markdown",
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
		Name:            "Ssg Probe",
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
