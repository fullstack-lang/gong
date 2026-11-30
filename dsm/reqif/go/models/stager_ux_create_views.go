package models

import (
	split "github.com/fullstack-lang/gong/lib/split/go/models"
	gongprobe "github.com/fullstack-lang/gong/pkg/runtime/probe"
)

func (stager *Stager) createViews() {
	stage := stager.stage
	stager.splitStage.Reset()

	(&split.Title{
		Name: "ReqIF DSM",
	}).Stage(stager.splitStage)

	var rightPane *split.AsSplit
	if stager.probeForm != nil && stager.probeForm.GetFormStage() != nil {
		rightPane = gongprobe.CreateFormsLayout(
			stager.probeForm.GetFormStage().GetName(),
			stager.shapeFormStage.GetName(),
		)
	}

	stager.splitStage.StageBranch(&split.View{
		Name:           "ReqIF Specifications & Diagram",
		Direction:      split.Horizontal,
		IsSizeInPixel:  true,
		IsSelectedView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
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
								Direction: split.Vertical,
								AsSplitAreas: []*split.AsSplitArea{
									{
										Name:             "ReqIF Tree",
										Size:             72,
										ShowNameInHeader: false,
										Tree: &split.Tree{
											StackName: stager.treeStage.GetName(),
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
								},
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
				AsSplit: rightPane,
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name: "Probe",
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stage.GetProbeSplitStageName(),
				},
			},
		},
	})

	stager.splitStage.Commit()
}
