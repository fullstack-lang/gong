package models

import (
	split "github.com/fullstack-lang/gong/lib/split/go/models"
)

func (stager *Stager) BuildMainEditSplitArea() *split.AsSplitArea {
	return stager.buildStandardMainEditSplitArea(stager.svgStage.GetName(), 30, 80, 20)
}

func (stager *Stager) BuildDiagramAndTreeSplitArea() *split.AsSplitArea {
	return stager.buildStandardDiagramAndTreeSplitArea(stager.svgStage.GetName(), 32)
}

func (stager *Stager) createViews() {
	stager.splitStage.Reset()

	if stager.wbCaptureSplitStage != nil && stager.captureStager != nil {
		stager.wbCaptureSplitStage.Reset()
		stager.wbCaptureSplitStage.StageBranch(&split.View{
			Name:           "Edit Capture",
			ShowViewName:   true,
			Direction:      split.Horizontal,
			IsSelectedView: true,
			RootAsSplitAreas: []*split.AsSplitArea{
				stager.captureStager.BuildDiagramAndTreeSplitArea(),
			},
		})
		stager.wbCaptureSplitStage.StageBranch(&split.View{
			Name:            "Tree Probe",
			IsSecondaryView: true,
			RootAsSplitAreas: []*split.AsSplitArea{
				{
					Split: &split.Split{
						StackName: stager.captureStager.GetTreeStage().GetProbeSplitStageName(),
					},
				},
			},
		})
		stager.wbCaptureSplitStage.StageBranch(&split.View{
			Name:            "Svg Probe",
			IsSecondaryView: true,
			RootAsSplitAreas: []*split.AsSplitArea{
				{
					Split: &split.Split{
						StackName: stager.captureStager.GetSvgStage().GetProbeSplitStageName(),
					},
				},
			},
		})
		stager.wbCaptureSplitStage.Commit()
	}

	if stager.corrSplitStage != nil {
		stager.corrSplitStage.Reset()
		stager.corrSplitStage.StageBranch(&split.View{
			Name:           "MMP Correspondences",
			ShowViewName:   true,
			Direction:      split.Horizontal,
			IsSelectedView: true,
			RootAsSplitAreas: []*split.AsSplitArea{
				stager.BuildDiagramAndTreeSplitArea(),
			},
		})
		stager.corrSplitStage.StageBranch(&split.View{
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
		stager.corrSplitStage.StageBranch(&split.View{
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
		stager.corrSplitStage.Commit()
	}

	if stager.wbBookSplitStage != nil && stager.bookStager != nil {
		stager.wbBookSplitStage.Reset()
		stager.wbBookSplitStage.StageBranch(&split.View{
			Name:           "Edit Book",
			ShowViewName:   true,
			Direction:      split.Horizontal,
			IsSelectedView: true,
			RootAsSplitAreas: []*split.AsSplitArea{
				stager.bookStager.BuildDiagramAndTreeSplitArea(),
			},
		})
		stager.wbBookSplitStage.StageBranch(&split.View{
			Name:      "Markdown",
			Direction: split.Horizontal,
			RootAsSplitAreas: []*split.AsSplitArea{
				stager.bookStager.BuildMarkdownAndTreeSplitArea(),
			},
		})
		stager.wbBookSplitStage.StageBranch(&split.View{
			Name:            "Tree Probe",
			IsSecondaryView: true,
			RootAsSplitAreas: []*split.AsSplitArea{
				{
					Split: &split.Split{
						StackName: stager.bookStager.GetTreeStage().GetProbeSplitStageName(),
					},
				},
			},
		})
		stager.wbBookSplitStage.StageBranch(&split.View{
			Name:            "Svg Probe",
			IsSecondaryView: true,
			RootAsSplitAreas: []*split.AsSplitArea{
				{
					Split: &split.Split{
						StackName: stager.bookStager.GetSvgStage().GetProbeSplitStageName(),
					},
				},
			},
		})
		stager.wbBookSplitStage.StageBranch(&split.View{
			Name:            "Markdown Probe",
			IsSecondaryView: true,
			RootAsSplitAreas: []*split.AsSplitArea{
				{
					Split: &split.Split{
						StackName: stager.bookStager.GetMarkdownStage().GetProbeSplitStageName(),
					},
				},
			},
		})
		stager.wbBookSplitStage.Commit()
	}

	stager.StageTabTitle("MMP: Capture <-> Book Composed DSM (Modelling Management Plan)")

	if !stager.IsEmbedded() && stager.captureStager != nil && stager.bookStager != nil {
		captureArea := &split.AsSplitArea{
			Name: "Capture Needs Viewpoint",
			Size: 28,
			Split: &split.Split{
				StackName: stager.wbCaptureSplitStage.GetName(),
			},
		}

		corrArea := &split.AsSplitArea{
			Name: "MMP Correspondences",
			Size: 28,
			Split: &split.Split{
				StackName: stager.corrSplitStage.GetName(),
			},
		}

		bookArea := &split.AsSplitArea{
			Name: "Book Publication Viewpoint",
			Size: 28,
			Split: &split.Split{
				StackName: stager.wbBookSplitStage.GetName(),
			},
		}

		formsArea := &split.AsSplitArea{
			Name:    "Unified Probe & Appearance",
			Size:    16,
			AsSplit: stager.buildFormsAsSplit(),
		}

		stager.splitStage.StageBranch(&split.View{
			Name:           "Workbench: Capture | Correspondence | Book",
			Direction:      split.Horizontal,
			IsSelectedView: true,
			RootAsSplitAreas: []*split.AsSplitArea{
				captureArea,
				corrArea,
				bookArea,
				formsArea,
			},
		})

		stager.splitStage.StageBranch(&split.View{
			Name:      "Correspondence",
			Direction: split.Horizontal,
			RootAsSplitAreas: []*split.AsSplitArea{
				stager.BuildMainEditSplitArea(),
			},
		})

		stager.splitStage.StageBranch(&split.View{
			Name:      "Capture",
			Direction: split.Horizontal,
			RootAsSplitAreas: []*split.AsSplitArea{
				{
					Size: 100,
					Split: &split.Split{
						StackName: stager.captureStager.GetSplitStage().GetName(),
					},
				},
			},
		})

		stager.splitStage.StageBranch(&split.View{
			Name:      "Book",
			Direction: split.Horizontal,
			RootAsSplitAreas: []*split.AsSplitArea{
				{
					Size: 100,
					Split: &split.Split{
						StackName: stager.bookStager.GetSplitStage().GetName(),
					},
				},
			},
		})
	} else {
		stager.splitStage.StageBranch(&split.View{
			Name:           "Correspondence",
			Direction:      split.Horizontal,
			IsSelectedView: true,
			RootAsSplitAreas: []*split.AsSplitArea{
				stager.BuildMainEditSplitArea(),
			},
		})
	}

	stager.splitStage.StageBranch(&split.View{
		Name: "Multi-DSM Probe",
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.stage.GetProbeSplitStageName(),
				},
			},
		},
	})

	if !stager.IsEmbedded() && stager.bookStager != nil && stager.bookStager.GetMarkdownStage() != nil {
		stager.splitStage.StageBranch(&split.View{
			Name:            "Book Markdown Probe",
			IsSecondaryView: true,
			RootAsSplitAreas: []*split.AsSplitArea{
				{
					Split: &split.Split{
						StackName: stager.bookStager.GetMarkdownStage().GetProbeSplitStageName(),
					},
				},
			},
		})
	}

	stager.splitStage.Commit()
}
