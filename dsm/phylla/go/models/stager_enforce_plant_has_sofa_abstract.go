package models

import (
	"fmt"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/sofa"
)

func (stager *Stager) enforcePlantHasSofaAbstract() (needCommit bool) {
	if stager.stage == nil || stager.stage.SofaStage == nil {
		return false
	}
	sofaStage := stager.stage.SofaStage

	for plant := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
		if plant.PlantType == Sofa {
			if plant.SofaAbstract == nil {
				sa := (&sofa.SofaAbstract{
					Name:              plant.Name + "-SofaAbstract",
					Width:             1.84,
					Depth:             0.86,
					SeatHeight:        0.40,
					ArmrestHeight:     0.56,
					BackrestHeight:    0.74,
					ArmrestWidth:      0.20,
					BackrestThickness: 0.22,
					SpectatorDistance: 3.00,
					SpectatorHeight:   1.72,
					Deformation:       0.0,
					RandomSeed:        42,
				}).Stage(sofaStage)
				plant.SofaAbstract = sa
				needCommit = true
				stager.logAndNotify(fmt.Sprintf("Plant %s: created missing SofaAbstract", plant.Name))
			}
		} else {
			if plant.SofaAbstract != nil {
				plant.SofaAbstract = nil
				needCommit = true
				stager.logAndNotify(fmt.Sprintf("Plant %s: removed SofaAbstract because PlantType is %s", plant.Name, plant.PlantType))
			}
		}
	}

	for sa := range *sofaStage.GetInstancesSet[*sofa.SofaAbstract]() {
		hasOwner := false
		for plant := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
			if plant.SofaAbstract == sa {
				hasOwner = true
				break
			}
		}
		if !hasOwner {
			sa.Unstage(sofaStage)
			needCommit = true
			stager.logAndNotify(fmt.Sprintf("Removed orphaned SofaAbstract %s", sa.Name))
		}
	}

	return needCommit
}

func (stager *Stager) enforceSofaAbstractName() (needCommit bool) {
	for plant := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
		if plant.PlantType == Sofa && plant.SofaAbstract != nil {
			expectedName := plant.Name + "-SofaAbstract"
			if plant.SofaAbstract.Name != expectedName {
				oldName := plant.SofaAbstract.Name
				plant.SofaAbstract.Name = expectedName
				needCommit = true
				stager.logAndNotify(fmt.Sprintf("Renamed SofaAbstract from '%s' to '%s'", oldName, expectedName))
			}
		}
	}
	return needCommit
}
