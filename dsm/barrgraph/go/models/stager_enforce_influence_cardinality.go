package models

import (
	"fmt"
	"time"
)

func (stager *Stager) enforceInfluenceCardinality() (needCommit bool) {
	stage := stager.stage

	for _, influence := range stager.stage.GetInstancesSorted[*Influence]() {
		_, hasSource := GongUnwrapInterface(influence.Source)
		_, hasTarget := GongUnwrapInterface(influence.Target)

		if !hasSource || !hasTarget {
			influence.Unstage(stager.stage)
			needCommit = true
			if stage.probeIF != nil {
				stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Influence %s is missing source or target, unstaging it", influence.GetName()))
			}
		}
	}

	return
}
