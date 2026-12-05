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

	stager.StageTabTitle("MMP: Capture <-> Book Composed DSM (Modelling Management Plan)")

	if !stager.IsEmbedded() && stager.captureStager != nil && stager.bookStager != nil {
		captureArea := stager.captureStager.BuildDiagramAndTreeSplitArea()
		captureArea.Name = "Capture Needs Viewpoint"
		captureArea.ShowNameInHeader = true
		captureArea.Size = 28

		corrArea := stager.BuildDiagramAndTreeSplitArea()
		corrArea.Name = "MMP Correspondences"
		corrArea.ShowNameInHeader = true
		corrArea.Size = 28

		bookArea := stager.bookStager.BuildDiagramAndTreeSplitArea()
		bookArea.Name = "Book Publication Viewpoint"
		bookArea.ShowNameInHeader = true
		bookArea.Size = 28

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
				stager.captureStager.BuildMainEditSplitArea(),
			},
		})

		stager.splitStage.StageBranch(&split.View{
			Name:      "Book",
			Direction: split.Horizontal,
			RootAsSplitAreas: []*split.AsSplitArea{
				stager.bookStager.BuildMainEditSplitArea(),
			},
		})

		stager.splitStage.StageBranch(&split.View{
			Name:      "Book Markdown",
			Direction: split.Horizontal,
			RootAsSplitAreas: []*split.AsSplitArea{
				stager.bookStager.BuildMarkdownMainSplitArea(),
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
