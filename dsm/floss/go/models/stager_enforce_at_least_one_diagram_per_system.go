package models

func (stager *Stager) enforceAtLeastOneDiagramPerSystem() (needCommit bool) {
	stage := stager.stage

	// enforce that there is at least one diagram per system
	for _, system := range stage.GetInstancesSorted[*System]() {
		if len(system.DiagramFlossEquations) == 0 {
			diagramName := system.Name
			if diagramName == "" {
				diagramName = "DiagramFlossEquation"
			}
			diagram := (&DiagramFlossEquation{
				Name:        diagramName,
				IsEditable_: true,
				Scale:       5.0,
			}).Stage(stage)
			system.DiagramFlossEquations = append(system.DiagramFlossEquations, diagram)
			needCommit = true
		} else if len(system.DiagramFlossEquations) == 1 && system.Name != "" {
			diag := system.DiagramFlossEquations[0]
			if diag != nil && !diag.GetIsInRenameMode() && diag.Name == "DiagramFlossEquation" {
				diag.Name = system.Name
				needCommit = true
			}
		}

		for _, diagram := range system.DiagramFlossEquations {
			if diagram.Scale == 0 {
				diagram.Scale = 5.0
				needCommit = true
			}
		}
	}

	return
}
