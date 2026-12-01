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
// Clean garbage collect unstaged instances that are referenced by DataCorrespondenceShape
func (datacorrespondenceshape *DataCorrespondenceShape) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&datacorrespondenceshape.DataCorrespondence) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by DiagramArchi
func (diagramarchi *DiagramArchi) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&diagramarchi.ResourceAllocations) || modified
	modified = stage.CleanSlice(&diagramarchi.ResourceAllocation_Shapes) || modified
	modified = stage.CleanSlice(&diagramarchi.DataCorrespondences) || modified
	modified = stage.CleanSlice(&diagramarchi.DataCorrespondence_Shapes) || modified
	modified = stage.CleanSlice(&diagramarchi.ProcessParticipant_Shapes) || modified
	modified = stage.CleanSlice(&diagramarchi.ProcessResource_Shapes) || modified
	modified = stage.CleanSlice(&diagramarchi.ProcessData_Shapes) || modified
	modified = stage.CleanSlice(&diagramarchi.StructureSystem_Shapes) || modified
	modified = stage.CleanSlice(&diagramarchi.StructurePart_Shapes) || modified
	modified = stage.CleanSlice(&diagramarchi.StructureData_Shapes) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by Library
func (library *Library) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&library.SubLibraries) || modified
	modified = stage.CleanSlice(&library.ResourceAllocations) || modified
	modified = stage.CleanSlice(&library.DataCorrespondences) || modified
	modified = stage.CleanSlice(&library.Diagrams) || modified
	modified = stage.CleanSlice(&library.SubLibrariesWhoseNodeIsExpanded) || modified
	modified = stage.CleanSlice(&library.ResourceAllocationsWhoseNodeIsExpanded) || modified
	modified = stage.CleanSlice(&library.DataCorrespondencesWhoseNodeIsExpanded) || modified
	modified = stage.CleanSlice(&library.DiagramsWhoseNodeIsExpanded) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by ResourceAllocationShape
func (resourceallocationshape *ResourceAllocationShape) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&resourceallocationshape.ResourceAllocation) || modified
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
	if stage.ProcessStage != nil {
		if cs, ok := any(stage.ProcessStage).(interface{ GongCleanOnce(map[any]bool) bool }); ok {
			modified = cs.GongCleanOnce(visited) || modified
		} else {
			modified = stage.ProcessStage.Clean() || modified
		}
	}
	if stage.StructureStage != nil {
		if cs, ok := any(stage.StructureStage).(interface{ GongCleanOnce(map[any]bool) bool }); ok {
			modified = cs.GongCleanOnce(visited) || modified
		} else {
			modified = stage.StructureStage.Clean() || modified
		}
	}
	for inst := range stage.DataCorrespondences {
		if stage.ProcessStage != nil {
			modified = stage.ProcessStage.CleanSlice(&inst.ProcessDatas) || modified
		}
		if stage.StructureStage != nil {
			modified = stage.StructureStage.CleanSlice(&inst.StructureDatas) || modified
		}
	}
	for inst := range stage.ProcessDataShapes {
		if stage.ProcessStage != nil {
			modified = stage.ProcessStage.CleanPointer(&inst.Data) || modified
		}
	}
	for inst := range stage.ProcessParticipantShapes {
		if stage.ProcessStage != nil {
			modified = stage.ProcessStage.CleanPointer(&inst.Participant) || modified
		}
	}
	for inst := range stage.ProcessResourceShapes {
		if stage.ProcessStage != nil {
			modified = stage.ProcessStage.CleanPointer(&inst.Resource) || modified
		}
	}
	for inst := range stage.ResourceAllocations {
		if stage.ProcessStage != nil {
			modified = stage.ProcessStage.CleanSlice(&inst.ProcessParticipants) || modified
		}
		if stage.ProcessStage != nil {
			modified = stage.ProcessStage.CleanSlice(&inst.ProcessResources) || modified
		}
		if stage.StructureStage != nil {
			modified = stage.StructureStage.CleanSlice(&inst.StructureSystems) || modified
		}
		if stage.StructureStage != nil {
			modified = stage.StructureStage.CleanSlice(&inst.StructureParts) || modified
		}
	}
	for inst := range stage.StructureDataShapes {
		if stage.StructureStage != nil {
			modified = stage.StructureStage.CleanPointer(&inst.Data) || modified
		}
	}
	for inst := range stage.StructurePartShapes {
		if stage.StructureStage != nil {
			modified = stage.StructureStage.CleanPointer(&inst.Part) || modified
		}
	}
	for inst := range stage.StructureSystemShapes {
		if stage.StructureStage != nil {
			modified = stage.StructureStage.CleanPointer(&inst.System) || modified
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
