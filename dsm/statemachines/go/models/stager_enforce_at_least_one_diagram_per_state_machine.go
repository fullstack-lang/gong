package models

import (
	"fmt"
	"log"
	"time"
)

func (stager *Stager) enforceAtLeastOneDiagramPerStateMachine() (needCommit bool) {
	stage := stager.stage

	// enforce that there is at least one diagram per state machine
	for _, stateMachine := range stage.GetInstancesSorted[*StateMachine]() {
		if len(stateMachine.Diagrams) == 0 {
			msg := fmt.Sprintf("State Machine \"%s\": each state machine has to have at least one diagram, adding one", stateMachine.Name)
			log.Println(msg)
			if stager.probeForm != nil {
				stager.probeForm.AddNotification(time.Now(), msg)
			}

			hasCheckedDiagram := false
			for diagram_ := range *stage.GetInstancesSet[*Diagram]() {
				if diagram_.IsChecked {
					hasCheckedDiagram = true
					break
				}
			}

			diagramName := stateMachine.Name
			if diagramName == "" {
				diagramName = "New Diagram"
			}

			newDiagram := (&Diagram{
				Name:        diagramName,
				IsEditable_: true,
				IsChecked:   !hasCheckedDiagram,
			}).Stage(stage)
			stateMachine.Diagrams = append(stateMachine.Diagrams, newDiagram)

			needCommit = true
			continue
		}

		// When a StateMachine was created interactively with an empty Name (inline rename mode)
		// and then named on the next commit, update its placeholder "New Diagram" name to match.
		if len(stateMachine.Diagrams) == 1 && stateMachine.Name != "" {
			diag := stateMachine.Diagrams[0]
			if diag != nil && !diag.GetIsInRenameMode() && diag.Name == "New Diagram" {
				diag.Name = stateMachine.Name
				needCommit = true
			}
		}
	}

	return
}
