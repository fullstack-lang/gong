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

	(&split.Title{
		Name: "Archi: Process <-> Structure Composed DSM",
	}).Stage(stager.splitStage)

	if !stager.IsEmbedded() && stager.structureStager != nil && stager.processStager != nil {
		structArea := stager.structureStager.BuildDiagramAndTreeSplitArea()
		structArea.Name = "Structure Viewpoint"
		structArea.ShowNameInHeader = true
		structArea.Size = 28

		corrArea := stager.BuildDiagramAndTreeSplitArea()
		corrArea.Name = "Pivot Correspondences"
		corrArea.ShowNameInHeader = true
		corrArea.Size = 28

		procArea := stager.processStager.BuildDiagramAndTreeSplitArea()
		procArea.Name = "Process Viewpoint"
		procArea.ShowNameInHeader = true
		procArea.Size = 28

		formsArea := &split.AsSplitArea{
			Name:    "Unified Probe & Appearance",
			Size:    16,
			AsSplit: stager.buildFormsAsSplit(),
		}

		stager.splitStage.StageBranch(&split.View{
			Name:           "Workbench: Structure | Correspondence | Process",
			Direction:      split.Horizontal,
			IsSelectedView: true,
			RootAsSplitAreas: []*split.AsSplitArea{
				structArea,
				corrArea,
				procArea,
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
			Name:      "Structure",
			Direction: split.Horizontal,
			RootAsSplitAreas: []*split.AsSplitArea{
				stager.structureStager.BuildMainEditSplitArea(),
			},
		})

		stager.splitStage.StageBranch(&split.View{
			Name:      "Process",
			Direction: split.Horizontal,
			RootAsSplitAreas: []*split.AsSplitArea{
				stager.processStager.BuildMainEditSplitArea(),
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

	stager.splitStage.Commit()
}
