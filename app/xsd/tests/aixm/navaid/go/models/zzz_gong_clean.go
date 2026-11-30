// generated code - do not edit
package models

import "time"

// CleanSlice is the Stage method that removes unstaged elements from a slice of pointers.
func (stage *Stage) CleanSlice[T GongstructPtr](slice *[]T) (modified bool) {
	if *slice == nil {
		return false
	}

	var cleanedSlice []T
	for _, element := range *slice {
		if stage.IsStaged(element) {
			cleanedSlice = append(cleanedSlice, element)
		}
	}
	modified = len(cleanedSlice) != len(*slice)
	if modified {
		*slice = cleanedSlice
	}
	return
}

// CleanPointer is the Stage method that sets the pointer to nil if the referenced element is not staged.
func (stage *Stage) CleanPointer[T GongstructPtr](element *T) (modified bool) {
	var zero T
	if *element == zero {
		return
	}

	if !stage.IsStaged(*element) {
		*element = zero
		modified = true
		return
	}
	return
}

// CleanInterface is the Stage method that sets the interface field to nil if the referenced element is nil, typed-nil, or not staged.
func (stage *Stage) CleanInterface[T any](element *T) (modified bool) {
	if any(*element) == nil {
		return false
	}
	inst, ok := GongUnwrapInterface(*element)
	if !ok || !stage.IsStaged(inst) {
		var zero T
		*element = zero
		return true
	}
	return false
}

// CleanInterfaceSlice is the Stage method that removes nil, typed-nil, and unstaged elements from a slice of interfaces.
func (stage *Stage) CleanInterfaceSlice[T any](slice *[]T) (modified bool) {
	if *slice == nil {
		return false
	}

	var cleanedSlice []T
	for _, element := range *slice {
		if inst, ok := GongUnwrapInterface(element); ok && stage.IsStaged(inst) {
			cleanedSlice = append(cleanedSlice, element)
		}
	}
	modified = len(cleanedSlice) != len(*slice)
	if modified {
		*slice = cleanedSlice
	}
	return
}

type GongCleaner interface {
	GongClean(stage *Stage) (modified bool)
}

// insertion point per named struct
// Clean garbage collect unstaged instances that are referenced by AIXMBasicMessage
func (aixmbasicmessage *AIXMBasicMessage) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&aixmbasicmessage.HasMember) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by AIXMBasicMessageType
func (aixmbasicmessagetype *AIXMBasicMessageType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&aixmbasicmessagetype.HasMember) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by staged elements
func (stage *Stage) Clean() (modified bool) {
	return stage.GongCleanOnce(make(map[any]bool))
}

func (stage *Stage) GongCleanOnce(visited map[any]bool) (modified bool) {
	if visited[stage] {
		return false
	}
	visited[stage] = true
	if stage.XlinkStage != nil {
		if cs, ok := any(stage.XlinkStage).(interface{ GongCleanOnce(map[any]bool) bool }); ok {
			modified = cs.GongCleanOnce(visited) || modified
		} else {
			modified = stage.XlinkStage.Clean() || modified
		}
	}
	if stage.GmlStage != nil {
		if cs, ok := any(stage.GmlStage).(interface{ GongCleanOnce(map[any]bool) bool }); ok {
			modified = cs.GongCleanOnce(visited) || modified
		} else {
			modified = stage.GmlStage.Clean() || modified
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		if cs, ok := any(stage.AixmabstractgmlobjecttypesStage).(interface{ GongCleanOnce(map[any]bool) bool }); ok {
			modified = cs.GongCleanOnce(visited) || modified
		} else {
			modified = stage.AixmabstractgmlobjecttypesStage.Clean() || modified
		}
	}
	if stage.AixmdatatypesStage != nil {
		if cs, ok := any(stage.AixmdatatypesStage).(interface{ GongCleanOnce(map[any]bool) bool }); ok {
			modified = cs.GongCleanOnce(visited) || modified
		} else {
			modified = stage.AixmdatatypesStage.Clean() || modified
		}
	}
	if stage.AixmfeaturesStage != nil {
		if cs, ok := any(stage.AixmfeaturesStage).(interface{ GongCleanOnce(map[any]bool) bool }); ok {
			modified = cs.GongCleanOnce(visited) || modified
		} else {
			modified = stage.AixmfeaturesStage.Clean() || modified
		}
	}
	for inst := range stage.AIXMBasicMessages {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.BoundedBy) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanPointer(&inst.MessageMetadata) || modified
		}
	}
	for inst := range stage.AIXMBasicMessageTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.BoundedBy) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanPointer(&inst.MessageMetadata) || modified
		}
	}
	for inst := range stage.BasicMessageMemberAIXMPropertyTypes {
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.Navaid) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.VOR) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.DME) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.TACAN) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.NDB) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.Localizer) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.Glidepath) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.MarkerBeacon) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.SDF) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.DirectionFinder) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.Azimuth) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.Elevation) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.CheckpointVOR) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.CheckpointINS) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.SpecialNavigationSystem) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.SpecialNavigationStation) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.DesignatedPoint) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.SignificantPointInAirspace) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.AngleIndication) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.DistanceIndication) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.RadarSystem) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.PrimarySurveillanceRadar) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.SecondarySurveillanceRadar) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.PrecisionApproachRadar) || modified
		}
	}
	for _, instance := range stage.GetInstances() {
		if cleaner, ok := any(instance).(GongCleaner); ok {
			modified = cleaner.GongClean(stage) || modified
		}
	}
	stage.SyncReverseInterfaces()
	if modified {
		if stage.probeIF != nil {
			stage.probeIF.AddNotification(time.Now(), "Stage clean generated a modification")
		}
	}
	return
}
