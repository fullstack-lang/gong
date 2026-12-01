package models

func (stager *Stager) enforceAtLeastOneDiagramPerSystem() (needCommit bool) {
	stage := stager.stage

	// enforce that there is at least one diagram per system
	for _, system := range stage.GetInstancesSorted[*System]() {
		if len(system.DiagramStructures) == 0 {
			diagramName := system.GetName()
			if diagramName == "" {
				diagramName = "DiagramStructure"
			}
			diagramStructure := (&DiagramStructure{
				Name:        diagramName,
				IsEditable_: true,
			}).Stage(stage)
			system.DiagramStructures = append(system.DiagramStructures, diagramStructure)

			systemShapeName := "SystemShape"
			if system.GetName() != "" {
				systemShapeName = system.GetName() + "-" + diagramName
			}
			systemShape := (&SystemShape{
				Name:   systemShapeName,
				System: system,
				X:      100,
				Y:      50,
				Width:  500,
				Height: 1000,
			}).Stage(stage)
			diagramStructure.System_Shapes = append(diagramStructure.System_Shapes, systemShape)

			needCommit = true
			continue
		}

		// When a System was created interactively with an empty Name (inline rename mode)
		// and then named on the next commit, update its placeholder "DiagramStructure" name to match.
		if len(system.DiagramStructures) == 1 && system.GetName() != "" {
			diag := system.DiagramStructures[0]
			if diag != nil && !diag.GetIsInRenameMode() && diag.Name == "DiagramStructure" {
				diag.Name = system.GetName()
				if len(diag.System_Shapes) == 1 && diag.System_Shapes[0] != nil && diag.System_Shapes[0].Name == "SystemShape" {
					diag.System_Shapes[0].Name = system.GetName() + "-" + diag.Name
				}
				needCommit = true
			}
		}
	}

	return
}
