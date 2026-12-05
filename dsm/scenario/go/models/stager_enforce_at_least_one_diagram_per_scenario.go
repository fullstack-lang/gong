package models

import "time"

func (stager *Stager) enforceAtLeastOneDiagramPerScenario() (needCommit bool) {
	stage := stager.stage

	for _, scenario := range stage.GetInstancesSorted[*Scenario]() {
		if len(scenario.Diagrams) == 0 {
			hasCheckedDiagram := false
			for diagram_ := range *stage.GetInstancesSet[*Diagram]() {
				if diagram_.IsChecked {
					hasCheckedDiagram = true
					break
				}
			}

			diagramName := scenario.Name
			if diagramName == "" {
				diagramName = "Default Diagram"
			}

			defaultDiagram := (&Diagram{
				Name:                                diagramName,
				IsChecked:                           !hasCheckedDiagram,
				IsExpanded:                          true,
				IsInDrawMode:                        true,
				AxisOrign_X:                         150,
				AxisOrign_Y:                         300,
				HorizontalAxis_Right_X:              950,
				VerticalAxis_Top_Y:                  100,
				VerticalAxis_Bottom_Y:               500,
				VerticalAxis_StrokeWidth:            2,
				Start:                               time.Now(),
				End:                                 time.Now().AddDate(1, 0, 0),
				IsParametersNodeExpanded:            true,
				IsActorStatesNodeExpanded:           true,
				IsEvolutionDirectionsNodeExpanded:   true,
				IsParametersAggregatesNodeExpanded:  true,
				IsActorStateTransitionsNodeExpanded: true,
			}).Stage(stage)

			scenario.Diagrams = append(scenario.Diagrams, defaultDiagram)
			needCommit = true
			continue
		}

		// When a Scenario was created interactively with an empty Name (inline rename mode)
		// and then named on a subsequent commit, update its placeholder "Default Diagram" name to match.
		if len(scenario.Diagrams) == 1 && scenario.Name != "" {
			diag := scenario.Diagrams[0]
			if diag != nil && !diag.GetIsInRenameMode() && diag.Name == "Default Diagram" {
				diag.Name = scenario.Name
				needCommit = true
			}
		}
	}

	return
}
