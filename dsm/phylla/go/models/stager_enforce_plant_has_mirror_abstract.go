package models

import (
	"fmt"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/mirror"
)

func (stager *Stager) enforcePlantHasMirrorAbstract() (needCommit bool) {
	if stager.stage == nil || stager.stage.MirrorStage == nil {
		return false
	}
	mirrorStage := stager.stage.MirrorStage

	for plant := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
		if plant.PlantType == Mirror {
			if plant.MirrorAbstract == nil {
				ma := (&mirror.MirrorAbstract{
					Name:                  plant.Name + "-MirrorAbstract",
					RadialRepetitions:     1,
					IsReverseChirality:    true,
					PetalCount:            9,
					LogScaleA:             2.0,
					LogScaleB:             5.0,
					FirstCurveScale:       1.006,
					TipFilletRadius:       0.188,
					GapOffset:             0.066,
					Thickness:             0.085,
					Scale:                 102.0,
					UseDistinctPetalColor: true,
					SupportAltitude:       0.14,
					SupportBorderWidth:    0.18,
					SupportBackThickness:  0.08,
				}).Stage(mirrorStage)
				plant.MirrorAbstract = ma
				needCommit = true
				stager.logAndNotify(fmt.Sprintf("Plant %s: created missing MirrorAbstract", plant.Name))
			} else if plant.MirrorAbstract.RadialRepetitions < 1 {
				plant.MirrorAbstract.RadialRepetitions = 1
				needCommit = true
				stager.logAndNotify(fmt.Sprintf("Plant %s Mirror: default RadialRepetitions set to 1", plant.Name))
			}
		} else {
			if plant.MirrorAbstract != nil {
				plant.MirrorAbstract = nil
				needCommit = true
				stager.logAndNotify(fmt.Sprintf("Plant %s: removed MirrorAbstract because PlantType is %s", plant.Name, plant.PlantType))
			}
		}
	}

	for ma := range *mirrorStage.GetInstancesSet[*mirror.MirrorAbstract]() {
		hasOwner := false
		for plant := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
			if plant.MirrorAbstract == ma {
				hasOwner = true
				break
			}
		}
		if !hasOwner {
			ma.Unstage(mirrorStage)
			needCommit = true
			stager.logAndNotify(fmt.Sprintf("Removed orphaned MirrorAbstract %s", ma.Name))
		}
	}

	return needCommit
}

func (stager *Stager) enforceMirrorAbstractName() (needCommit bool) {
	for plant := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
		if plant.PlantType == Mirror && plant.MirrorAbstract != nil {
			expectedName := plant.Name + "-MirrorAbstract"
			if plant.MirrorAbstract.Name != expectedName {
				oldName := plant.MirrorAbstract.Name
				plant.MirrorAbstract.Name = expectedName
				needCommit = true
				stager.logAndNotify(fmt.Sprintf("Renamed MirrorAbstract from '%s' to '%s'", oldName, expectedName))
			}
		}
	}
	return needCommit
}
