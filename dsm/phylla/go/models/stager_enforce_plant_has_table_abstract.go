package models

import (
	"fmt"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/lowtable"
)

func (stager *Stager) enforcePlantHasTableAbstract() (needCommit bool) {
	if stager.stage == nil || stager.stage.LowtableStage == nil {
		return false
	}
	tableStage := stager.stage.LowtableStage

	for plant := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
		if plant.PlantType == Table {
			if plant.TableAbstract == nil {
				ta := (&lowtable.TableAbstract{
					Name:               plant.Name + "-TableAbstract",
					RadialRepetitions:  1,
					IsReverseChirality: true,
					ExtensionCount:     4,
					IsStackedMode:      false,
					ExplosionOffset:    0.0,
					FirstCurveScale:    1.002,
					TipFilletRadius:    0.03,
					GapOffset:          0.012,
					TableThickness:     0.085,
					LegsHeight:         1.248,
					LegRadius:          0.084,
					InnerLegInset:      0.2741,
					ExtLegInset:        0.1174,
					Scale:              422.0,
				}).Stage(tableStage)
				plant.TableAbstract = ta
				needCommit = true
				stager.logAndNotify(fmt.Sprintf("Plant %s: created missing TableAbstract", plant.Name))
			} else if plant.TableAbstract.RadialRepetitions < 1 {
				plant.TableAbstract.RadialRepetitions = 1
				needCommit = true
				stager.logAndNotify(fmt.Sprintf("Plant %s Table: default RadialRepetitions set to 1", plant.Name))
			}
		} else {
			if plant.TableAbstract != nil {
				plant.TableAbstract = nil
				needCommit = true
				stager.logAndNotify(fmt.Sprintf("Plant %s: removed TableAbstract because PlantType is %s", plant.Name, plant.PlantType))
			}
		}
	}

	for ta := range *tableStage.GetInstancesSet[*lowtable.TableAbstract]() {
		hasOwner := false
		for plant := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
			if plant.TableAbstract == ta {
				hasOwner = true
				break
			}
		}
		if !hasOwner {
			ta.Unstage(tableStage)
			needCommit = true
			stager.logAndNotify(fmt.Sprintf("Removed orphaned TableAbstract %s", ta.Name))
		}
	}

	return needCommit
}

func (stager *Stager) enforceTableAbstractName() (needCommit bool) {
	for plant := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
		if plant.PlantType == Table && plant.TableAbstract != nil {
			expectedName := plant.Name + "-TableAbstract"
			if plant.TableAbstract.Name != expectedName {
				oldName := plant.TableAbstract.Name
				plant.TableAbstract.Name = expectedName
				needCommit = true
				stager.logAndNotify(fmt.Sprintf("Renamed TableAbstract from '%s' to '%s'", oldName, expectedName))
			}
		}
	}
	return needCommit
}
