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
// Clean garbage collect unstaged instances that are referenced by ArchimateElement
func (archimateelement *ArchimateElement) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&archimateelement.Properties) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by ConnectionShape
func (connectionshape *ConnectionShape) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&connectionshape.ControlPointShapes) || modified
	modified = stage.CleanSlice(&connectionshape.Properties) || modified
	// insertion point per field
	modified = stage.CleanPointer(&connectionshape.Relationship) || modified
	modified = stage.CleanPointer(&connectionshape.SourceElementShape) || modified
	modified = stage.CleanPointer(&connectionshape.TargetElementShape) || modified
	modified = stage.CleanPointer(&connectionshape.SourceGroupShape) || modified
	modified = stage.CleanPointer(&connectionshape.TargetGroupShape) || modified
	modified = stage.CleanPointer(&connectionshape.SourceNoteShape) || modified
	modified = stage.CleanPointer(&connectionshape.TargetNoteShape) || modified
	modified = stage.CleanPointer(&connectionshape.SourceConnectionShape) || modified
	modified = stage.CleanPointer(&connectionshape.TargetConnectionShape) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by Diagram
func (diagram *Diagram) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&diagram.Properties) || modified
	modified = stage.CleanSlice(&diagram.Elements) || modified
	modified = stage.CleanSlice(&diagram.Element_Shapes) || modified
	modified = stage.CleanSlice(&diagram.Group_Shapes) || modified
	modified = stage.CleanSlice(&diagram.Note_Shapes) || modified
	modified = stage.CleanSlice(&diagram.Relationships) || modified
	modified = stage.CleanSlice(&diagram.Connection_Shapes) || modified
	modified = stage.CleanSlice(&diagram.ElementsWhoseNodeIsExpanded) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by DiagramGroupShape
func (diagramgroupshape *DiagramGroupShape) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&diagramgroupshape.Properties) || modified
	// insertion point per field
	modified = stage.CleanPointer(&diagramgroupshape.ParentGroupShape) || modified
	modified = stage.CleanPointer(&diagramgroupshape.ParentElementShape) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by DiagramNoteShape
func (diagramnoteshape *DiagramNoteShape) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&diagramnoteshape.Properties) || modified
	// insertion point per field
	modified = stage.CleanPointer(&diagramnoteshape.ReferencedDiagram) || modified
	modified = stage.CleanPointer(&diagramnoteshape.ParentGroupShape) || modified
	modified = stage.CleanPointer(&diagramnoteshape.ParentElementShape) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by ElementShape
func (elementshape *ElementShape) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&elementshape.Properties) || modified
	// insertion point per field
	modified = stage.CleanPointer(&elementshape.Element) || modified
	modified = stage.CleanPointer(&elementshape.ParentElementShape) || modified
	modified = stage.CleanPointer(&elementshape.ParentGroupShape) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by Folder
func (folder *Folder) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&folder.SubFolders) || modified
	modified = stage.CleanSlice(&folder.Elements) || modified
	modified = stage.CleanSlice(&folder.Relationships) || modified
	modified = stage.CleanSlice(&folder.Diagrams) || modified
	modified = stage.CleanSlice(&folder.Properties) || modified
	modified = stage.CleanSlice(&folder.SubFoldersWhoseNodeIsExpanded) || modified
	modified = stage.CleanSlice(&folder.ElementsWhoseNodeIsExpanded) || modified
	modified = stage.CleanSlice(&folder.RelationshipsWhoseNodeIsExpanded) || modified
	modified = stage.CleanSlice(&folder.DiagramsWhoseNodeIsExpanded) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by Library
func (library *Library) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&library.SubLibraries) || modified
	modified = stage.CleanSlice(&library.Folders) || modified
	modified = stage.CleanSlice(&library.Elements) || modified
	modified = stage.CleanSlice(&library.Relationships) || modified
	modified = stage.CleanSlice(&library.Diagrams) || modified
	modified = stage.CleanSlice(&library.Properties) || modified
	modified = stage.CleanSlice(&library.SubLibrariesWhoseNodeIsExpanded) || modified
	modified = stage.CleanSlice(&library.FoldersWhoseNodeIsExpanded) || modified
	modified = stage.CleanSlice(&library.ElementsWhoseNodeIsExpanded) || modified
	modified = stage.CleanSlice(&library.RelationshipsWhoseNodeIsExpanded) || modified
	modified = stage.CleanSlice(&library.DiagramsWhoseNodeIsExpanded) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by Relationship
func (relationship *Relationship) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&relationship.Properties) || modified
	// insertion point per field
	modified = stage.CleanPointer(&relationship.Source) || modified
	modified = stage.CleanPointer(&relationship.Target) || modified
	modified = stage.CleanPointer(&relationship.SourceRelationship) || modified
	modified = stage.CleanPointer(&relationship.TargetRelationship) || modified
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
