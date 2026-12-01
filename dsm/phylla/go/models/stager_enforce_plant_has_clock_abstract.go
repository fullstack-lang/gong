package models

import (
	"fmt"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/clock"
)

func (stager *Stager) enforcePlantHasClockAbstract() (needCommit bool) {
	if stager.stage == nil || stager.stage.ClockStage == nil {
		return false
	}
	clockStage := stager.stage.ClockStage

	for plant := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
		if plant.PlantType == Clock {
			if plant.ClockAbstract == nil {
				ca := (&clock.ClockAbstract{
					Name:                plant.Name + "-ClockAbstract",
					RadialRepetitions:   1,
					IsReverseChirality:  true,
					Hour:                2.08,
					Minute:              17.43,
					ZeroHourAngle:       1.8401,
					Scale:               76.96,
					MinutePlateScale:    1.0,
					ExtentExtraSpace:    1.6788,
					HourHoleRadialPos:   0.7089,
					HourHoleRadius:      0.2056,
					MinuteHoleRadialPos: 1.3365,
					MinuteHoleRadius:    0.0895,
					ShaftRadius:         3.0,
					PlateThickness:      3.0,
					LayerSpacing:        2.56,
					HasHangingKeyhole:   false,
					HangingBumpTipY:     60.0,
					HangingBumpDiamMM:   22.0,
					HasCurvedVCutout:    false,
					VCutoutHalfAngleDeg: 9.0,
					VCutoutConvexity:    0.045,
				}).Stage(clockStage)
				plant.ClockAbstract = ca
				needCommit = true
				stager.logAndNotify(fmt.Sprintf("Plant %s: created missing ClockAbstract", plant.Name))
			} else if plant.ClockAbstract.RadialRepetitions < 1 {
				plant.ClockAbstract.RadialRepetitions = 1
				needCommit = true
				stager.logAndNotify(fmt.Sprintf("Plant %s Clock: default RadialRepetitions set to 1", plant.Name))
			}
		} else {
			if plant.ClockAbstract != nil {
				plant.ClockAbstract = nil
				needCommit = true
				stager.logAndNotify(fmt.Sprintf("Plant %s: removed ClockAbstract because PlantType is %s", plant.Name, plant.PlantType))
			}
		}
	}

	// Unstage unreferenced ClockAbstract
	for ca := range *clockStage.GetInstancesSet[*clock.ClockAbstract]() {
		hasOwner := false
		for plant := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
			if plant.ClockAbstract == ca {
				hasOwner = true
				break
			}
		}
		if !hasOwner {
			ca.Unstage(clockStage)
			needCommit = true
			stager.logAndNotify(fmt.Sprintf("Removed orphaned ClockAbstract %s", ca.Name))
		}
	}

	return needCommit
}

func (stager *Stager) enforceClockAbstractName() (needCommit bool) {
	for plant := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
		if plant.PlantType == Clock && plant.ClockAbstract != nil {
			expectedName := plant.Name + "-ClockAbstract"
			if plant.ClockAbstract.Name != expectedName {
				oldName := plant.ClockAbstract.Name
				plant.ClockAbstract.Name = expectedName
				needCommit = true
				stager.logAndNotify(fmt.Sprintf("Renamed ClockAbstract from '%s' to '%s'", oldName, expectedName))
			}
		}
	}
	return needCommit
}
