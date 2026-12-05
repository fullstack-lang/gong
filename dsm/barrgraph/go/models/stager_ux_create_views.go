package models

import (
	split "github.com/fullstack-lang/gong/lib/split/go/models"
)

func (stager *Stager) BuildMainEditSplitArea() *split.AsSplitArea {
	return stager.buildStandardMainEditSplitArea(stager.svgStage.GetName(), 25, 80, 20)
}

func (stager *Stager) BuildDiagramAndTreeSplitArea() *split.AsSplitArea {
	return stager.buildStandardDiagramAndTreeSplitArea(stager.svgStage.GetName(), 25)
}

func (stager *Stager) createViews() {
	stager.splitStage.Reset()

	stager.StageTabTitle("Barrgraph")

	stager.splitStage.StageBranch(&split.View{
		Name: "tree & diagram",

		RootAsSplitAreas: []*split.AsSplitArea{
			stager.BuildMainEditSplitArea(),
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name: "probe",
		RootAsSplitAreas: []*split.AsSplitArea{
			(&split.AsSplitArea{
				Split: (&split.Split{
					StackName: stager.stage.GetProbeSplitStageName(),
				}),
			}),
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name: "About",
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Name:             "Load  Buttons Download",
				ShowNameInHeader: false,
				AsSplit: &split.AsSplit{
					Name:      "as split",
					Direction: split.Horizontal,
					AsSplitAreas: []*split.AsSplitArea{
						{
							Size: 100,
							Markdown: &split.Markdown{
								StackName: stager.markdownStage.GetName(),
							},
						},
					},
				},
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:            "svg probe",
		IsSecondaryView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			(&split.AsSplitArea{
				Split: (&split.Split{
					StackName: stager.svgStage.GetProbeSplitStageName(),
				}),
			}),
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:            "markdown probe",
		IsSecondaryView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			(&split.AsSplitArea{
				Split: (&split.Split{
					StackName: stager.markdownStage.GetProbeSplitStageName(),
				}),
			}),
		},
	})

	stager.splitStage.Commit()
}
