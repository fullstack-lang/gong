package models

func (stager *Stager) enforceAtLeastOneDiagramPerProcess() (needCommit bool) {
	stage := stager.stage

	// enforce that there is at least one diagram per process
	for _, process := range stage.GetInstancesSorted[*Process]() {
		if len(process.DiagramProcesss) == 0 {
			diagramName := process.GetName()
			if diagramName == "" {
				diagramName = "DiagramProcess"
			}
			diagramProcess := (&DiagramProcess{
				Name:        diagramName,
				IsEditable_: true,
			}).Stage(stage)
			process.DiagramProcesss = append(process.DiagramProcesss, diagramProcess)

			processShapeName := "ProcessShape"
			if process.GetName() != "" {
				processShapeName = process.GetName() + "-" + diagramName
			}
			processShape := (&ProcessShape{
				Name:    processShapeName,
				Process: process,
				X:       100,
				Y:       50,
				Width:   500,
				Height:  1000,
			}).Stage(stage)
			diagramProcess.Process_Shapes = append(diagramProcess.Process_Shapes, processShape)

			needCommit = true
			continue
		}

		// When a Process was created interactively with an empty Name (inline rename mode)
		// and then named on the next commit, update its placeholder "DiagramProcess" name to match.
		if len(process.DiagramProcesss) == 1 && process.GetName() != "" {
			diag := process.DiagramProcesss[0]
			if diag != nil && !diag.GetIsInRenameMode() && diag.Name == "DiagramProcess" {
				diag.Name = process.GetName()
				if len(diag.Process_Shapes) == 1 && diag.Process_Shapes[0] != nil && diag.Process_Shapes[0].Name == "ProcessShape" {
					diag.Process_Shapes[0].Name = process.GetName() + "-" + diag.Name
				}
				needCommit = true
			}
		}
	}

	return
}
