package models

import (
	"fmt"
	"time"
)

func (stager *Stager) enforceLibraryHasAtLeastOneDiagram() (needCommit bool) {
	for _, library := range stager.stage.GetInstancesSorted[*Library]() {
		if len(library.Diagrams) == 0 {
			for diagram_ := range *stager.stage.GetInstancesSet[*Diagram]() {
				diagram_.IsChecked = false
			}
			diagramName := library.Name
			if diagramName == "" {
				diagramName = "Default Diagram"
			}
			newDiagram := &Diagram{
				Name:        diagramName,
				IsChecked:   true,
				IsEditable_: true,
				IsExpanded:  true,
			}
			newDiagram.Stage(stager.stage)
			library.Diagrams = append(library.Diagrams, newDiagram)

			if stager.probeForm != nil {
				stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Created diagram '%s' for library '%s'", diagramName, library.Name))
			}
			needCommit = true
			continue
		}

		// When a Library was created with an empty Name (e.g. inline rename mode)
		// and then named on a subsequent commit, update its placeholder "Default Diagram" name to match.
		if len(library.Diagrams) == 1 && library.Name != "" {
			diag := library.Diagrams[0]
			if diag != nil && !diag.GetIsInRenameMode() && diag.Name == "Default Diagram" {
				diag.Name = library.Name
				needCommit = true
			}
		}
	}
	return
}
