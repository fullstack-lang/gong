package models

import (
	"fmt"
	"time"
)

func (stager *Stager) enforceInfluenceConsistency() (needCommit bool) {
	stage := stager.stage

	for _, influence := range stager.stage.GetInstancesSorted[*Influence]() {
		if _, ok := GongUnwrapInterface(influence.Source); !ok {
			continue
		}
		if _, ok := GongUnwrapInterface(influence.Target); !ok {
			continue
		}

		expectedName := influence.Source.GetName() + " to " + influence.Target.GetName()
		if influence.Name != expectedName {
			oldName := influence.GetName()
			influence.Name = expectedName
			needCommit = true
			if stage.probeIF != nil {
				stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Influence %s has a name not consistent with its source and target, setting it to %s", oldName, influence.Name))
			}
		}
	}

	return
}
