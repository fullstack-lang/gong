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
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.AirportHeliport) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.AirportHeliportCollocation) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.AirportHotSpot) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.AltimeterSource) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.NonMovementArea) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.SurveyControlPoint) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.WorkArea) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.Apron) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.ApronElement) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.AircraftStand) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.DeicingArea) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.PassengerLoadingBridge) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.Road) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.TouchDownLiftOff) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.TouchDownLiftOffSafeArea) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.Runway) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.RunwayElement) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.RunwayDirection) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.RunwayCentrelinePoint) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.RunwayBlastPad) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.RunwayProtectArea) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.RunwayVisualRange) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.VisualGlideSlopeIndicator) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.ArrestingGear) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.Taxiway) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.TaxiwayElement) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.TaxiHoldingPosition) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.GuidanceLine) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.SeaplaneLandingArea) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.SeaplaneRampSite) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.FloatingDockSite) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.MarkingBuoy) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.ApproachLightingSystem) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.RunwayDirectionLightSystem) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.RunwayProtectAreaLightSystem) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.TaxiwayLightSystem) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.TaxiHoldingPositionLightSystem) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.GuidanceLineLightSystem) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.ApronLightSystem) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.TouchDownLiftOffLightSystem) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.RunwayMarking) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.TaxiwayMarking) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.TaxiHoldingPositionMarking) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.StandMarking) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.ApronMarking) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.DeicingAreaMarking) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.GuidanceLineMarking) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.TouchDownLiftOffMarking) || modified
		}
		if stage.AixmfeaturesStage != nil {
			modified = stage.AixmfeaturesStage.CleanPointer(&inst.AirportProtectionAreaMarking) || modified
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
