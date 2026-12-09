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

	if stager.wbStructureSplitStage != nil && stager.structureStager != nil {
		stager.wbStructureSplitStage.Reset()
		stager.wbStructureSplitStage.StageBranch(&split.View{
			Name:           "Edit Structure",
			ShowViewName:   true,
			Direction:      split.Horizontal,
			IsSelectedView: true,
			RootAsSplitAreas: []*split.AsSplitArea{
				stager.structureStager.BuildDiagramAndTreeSplitArea(),
			},
		})
		stager.wbStructureSplitStage.StageBranch(&split.View{
			Name:            "Tree Probe",
			IsSecondaryView: true,
			RootAsSplitAreas: []*split.AsSplitArea{
				{
					Split: &split.Split{
						StackName: stager.structureStager.GetTreeStage().GetProbeSplitStageName(),
					},
				},
			},
		})
		stager.wbStructureSplitStage.StageBranch(&split.View{
			Name:            "Svg Probe",
			IsSecondaryView: true,
			RootAsSplitAreas: []*split.AsSplitArea{
				{
					Split: &split.Split{
						StackName: stager.structureStager.GetSvgStage().GetProbeSplitStageName(),
					},
				},
			},
		})
		stager.wbStructureSplitStage.Commit()
	}

	if stager.corrSplitStage != nil {
		stager.corrSplitStage.Reset()
		stager.corrSplitStage.StageBranch(&split.View{
			Name:           "Pivot Correspondences",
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

	if stager.wbProcessSplitStage != nil && stager.processStager != nil {
		stager.wbProcessSplitStage.Reset()
		stager.wbProcessSplitStage.StageBranch(&split.View{
			Name:           "Edit Process",
			ShowViewName:   true,
			Direction:      split.Horizontal,
			IsSelectedView: true,
			RootAsSplitAreas: []*split.AsSplitArea{
				stager.processStager.BuildDiagramAndTreeSplitArea(),
			},
		})
		stager.wbProcessSplitStage.StageBranch(&split.View{
			Name:            "Tree Probe",
			IsSecondaryView: true,
			RootAsSplitAreas: []*split.AsSplitArea{
				{
					Split: &split.Split{
						StackName: stager.processStager.GetTreeStage().GetProbeSplitStageName(),
					},
				},
			},
		})
		stager.wbProcessSplitStage.StageBranch(&split.View{
			Name:            "Svg Probe",
			IsSecondaryView: true,
			RootAsSplitAreas: []*split.AsSplitArea{
				{
					Split: &split.Split{
						StackName: stager.processStager.GetSvgStage().GetProbeSplitStageName(),
					},
				},
			},
		})
		stager.wbProcessSplitStage.Commit()
	}

	stager.StageTabTitle("Archi: Process <-> Structure Composed DSM")

	if !stager.IsEmbedded() && stager.structureStager != nil && stager.processStager != nil {
		structArea := &split.AsSplitArea{
			Name: "Structure Viewpoint",
			Size: 28,
			Split: &split.Split{
				StackName: stager.wbStructureSplitStage.GetName(),
			},
		}

		corrArea := &split.AsSplitArea{
			Name: "Pivot Correspondences",
			Size: 28,
			Split: &split.Split{
				StackName: stager.corrSplitStage.GetName(),
			},
		}

		procArea := &split.AsSplitArea{
			Name: "Process Viewpoint",
			Size: 28,
			Split: &split.Split{
				StackName: stager.wbProcessSplitStage.GetName(),
			},
		}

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
				{
					Size: 100,
					Split: &split.Split{
						StackName: stager.structureStager.GetSplitStage().GetName(),
					},
				},
			},
		})

		stager.splitStage.StageBranch(&split.View{
			Name:      "Process",
			Direction: split.Horizontal,
			RootAsSplitAreas: []*split.AsSplitArea{
				{
					Size: 100,
					Split: &split.Split{
						StackName: stager.processStager.GetSplitStage().GetName(),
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
					StackName: stager.getProbeSplitStackName(),
				},
			},
		},
	})

	stager.splitStage.Commit()
}
