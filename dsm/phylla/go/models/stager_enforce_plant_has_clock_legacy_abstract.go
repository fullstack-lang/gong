package models

import (
	"fmt"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/clocklegacy"
)

func (stager *Stager) enforcePlantHasClockLegacyAbstract() (needCommit bool) {
	if stager.stage == nil || stager.stage.ClocklegacyStage == nil {
		return false
	}
	clockLegacyStage := stager.stage.ClocklegacyStage

	for plant := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
		if plant.PlantType == ClockLegacy {
			if plant.ClockLegacyAbstract == nil {
				cla := (&clocklegacy.ClockLegacyAbstract{
					Name:                    plant.Name + "-ClockLegacyAbstract",
					RadialRepetitions:       1,
					RelativeTubeDiameter:    0.01,
					RelativeHeight3DTorus:   1.22,
					ClockTorusVerticalScale: 2.79,
					RelativeHeight:          1.0,
					ProjectionAngle:         31.2,
				}).Stage(clockLegacyStage)
				plant.ClockLegacyAbstract = cla
				needCommit = true
				stager.logAndNotify(fmt.Sprintf("Plant %s: created missing ClockLegacyAbstract", plant.Name))
			} else if plant.ClockLegacyAbstract.RadialRepetitions < 1 {
				plant.ClockLegacyAbstract.RadialRepetitions = 1
				needCommit = true
				stager.logAndNotify(fmt.Sprintf("Plant %s ClockLegacy: default RadialRepetitions set to 1", plant.Name))
			}
		} else {
			if plant.ClockLegacyAbstract != nil {
				plant.ClockLegacyAbstract = nil
				needCommit = true
				stager.logAndNotify(fmt.Sprintf("Plant %s: removed ClockLegacyAbstract because PlantType is %s", plant.Name, plant.PlantType))
			}
		}
	}

	for cla := range *clockLegacyStage.GetInstancesSet[*clocklegacy.ClockLegacyAbstract]() {
		hasOwner := false
		for plant := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
			if plant.ClockLegacyAbstract == cla {
				hasOwner = true
				break
			}
		}
		if !hasOwner {
			cla.Unstage(clockLegacyStage)
			needCommit = true
			stager.logAndNotify(fmt.Sprintf("Removed orphaned ClockLegacyAbstract %s", cla.Name))
		}
	}

	return needCommit
}

func (stager *Stager) enforceClockLegacyAbstractName() (needCommit bool) {
	for plant := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
		if plant.PlantType == ClockLegacy && plant.ClockLegacyAbstract != nil {
			expectedName := plant.Name + "-ClockLegacyAbstract"
			if plant.ClockLegacyAbstract.Name != expectedName {
				oldName := plant.ClockLegacyAbstract.Name
				plant.ClockLegacyAbstract.Name = expectedName
				needCommit = true
				stager.logAndNotify(fmt.Sprintf("Renamed ClockLegacyAbstract from '%s' to '%s'", oldName, expectedName))
			}
		}
	}
	return needCommit
}
