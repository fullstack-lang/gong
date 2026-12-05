package models

func (stager *Stager) enforceAtLeastOneDiagramPerCompareAnalysis() (needCommit bool) {
	stage := stager.stage

	// enforce that there is at least one diagram per compare analysis
	for _, compareAnalysis := range stage.GetInstancesSorted[*CompareAnalysis]() {
		if len(compareAnalysis.DiagramFlossEquations) == 0 {
			diagramName := compareAnalysis.Name
			if diagramName == "" {
				diagramName = "DiagramFlossEquation"
			}
			diagram := (&DiagramFlossEquation{
				Name:        diagramName,
				IsEditable_: true,
				Scale:       5.0,
			}).Stage(stage)
			compareAnalysis.DiagramFlossEquations = append(compareAnalysis.DiagramFlossEquations, diagram)
			needCommit = true
		} else if len(compareAnalysis.DiagramFlossEquations) == 1 && compareAnalysis.Name != "" {
			diag := compareAnalysis.DiagramFlossEquations[0]
			if diag != nil && !diag.GetIsInRenameMode() && diag.Name == "DiagramFlossEquation" {
				diag.Name = compareAnalysis.Name
				needCommit = true
			}
		}

		for _, diagram := range compareAnalysis.DiagramFlossEquations {
			if diagram.Scale == 0 {
				diagram.Scale = 5.0
				needCommit = true
			}
		}
	}

	return
}
