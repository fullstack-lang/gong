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
// Clean garbage collect unstaged instances that are referenced by CaptureConceptSetShape
func (captureconceptsetshape *CaptureConceptSetShape) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&captureconceptsetshape.CaptureConceptSet) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by ContentCorrespondence
func (contentcorrespondence *ContentCorrespondence) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&contentcorrespondence.CaptureConceptSets) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by ContentCorrespondenceShape
func (contentcorrespondenceshape *ContentCorrespondenceShape) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&contentcorrespondenceshape.ContentCorrespondence) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by DiagramCorrespondence
func (diagramcorrespondence *DiagramCorrespondence) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&diagramcorrespondence.CaptureConceptSets) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by DiagramCorrespondenceShape
func (diagramcorrespondenceshape *DiagramCorrespondenceShape) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&diagramcorrespondenceshape.DiagramCorrespondence) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by DiagramMmp
func (diagrammmp *DiagramMmp) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&diagrammmp.ContentCorrespondences) || modified
	modified = stage.CleanSlice(&diagrammmp.ContentCorrespondence_Shapes) || modified
	modified = stage.CleanSlice(&diagrammmp.DiagramCorrespondences) || modified
	modified = stage.CleanSlice(&diagrammmp.DiagramCorrespondence_Shapes) || modified
	modified = stage.CleanSlice(&diagrammmp.CaptureConceptSet_Shapes) || modified
	modified = stage.CleanSlice(&diagrammmp.CaptureStakeholder_Shapes) || modified
	modified = stage.CleanSlice(&diagrammmp.CaptureConcern_Shapes) || modified
	modified = stage.CleanSlice(&diagrammmp.CaptureDeliverable_Shapes) || modified
	modified = stage.CleanSlice(&diagrammmp.CaptureRequirement_Shapes) || modified
	modified = stage.CleanSlice(&diagrammmp.CaptureView_Shapes) || modified
	modified = stage.CleanSlice(&diagrammmp.CaptureConcept_Shapes) || modified
	modified = stage.CleanSlice(&diagrammmp.CaptureNote_Shapes) || modified
	modified = stage.CleanSlice(&diagrammmp.CaptureDiagram_Shapes) || modified
	modified = stage.CleanSlice(&diagrammmp.BookTargetBook_Shapes) || modified
	modified = stage.CleanSlice(&diagrammmp.BookTargetChapter_Shapes) || modified
	modified = stage.CleanSlice(&diagrammmp.BookTargetParagraph_Shapes) || modified
	modified = stage.CleanSlice(&diagrammmp.BookTargetImage_Shapes) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by Library
func (library *Library) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&library.SubLibraries) || modified
	modified = stage.CleanSlice(&library.CaptureConceptSets) || modified
	modified = stage.CleanSlice(&library.ContentCorrespondences) || modified
	modified = stage.CleanSlice(&library.DiagramCorrespondences) || modified
	modified = stage.CleanSlice(&library.Diagrams) || modified
	modified = stage.CleanSlice(&library.SubLibrariesWhoseNodeIsExpanded) || modified
	modified = stage.CleanSlice(&library.ContentCorrespondencesWhoseNodeIsExpanded) || modified
	modified = stage.CleanSlice(&library.DiagramCorrespondencesWhoseNodeIsExpanded) || modified
	modified = stage.CleanSlice(&library.DiagramsWhoseNodeIsExpanded) || modified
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
	if stage.BookStage != nil {
		if cs, ok := any(stage.BookStage).(interface{ GongCleanOnce(map[any]bool) bool }); ok {
			modified = cs.GongCleanOnce(visited) || modified
		} else {
			modified = stage.BookStage.Clean() || modified
		}
	}
	if stage.CaptureStage != nil {
		if cs, ok := any(stage.CaptureStage).(interface{ GongCleanOnce(map[any]bool) bool }); ok {
			modified = cs.GongCleanOnce(visited) || modified
		} else {
			modified = stage.CaptureStage.Clean() || modified
		}
	}
	for inst := range stage.BookTargetBookShapes {
		if stage.BookStage != nil {
			modified = stage.BookStage.CleanPointer(&inst.Book) || modified
		}
	}
	for inst := range stage.BookTargetChapterShapes {
		if stage.BookStage != nil {
			modified = stage.BookStage.CleanPointer(&inst.Chapter) || modified
		}
	}
	for inst := range stage.BookTargetImageShapes {
		if stage.BookStage != nil {
			modified = stage.BookStage.CleanPointer(&inst.Image) || modified
		}
	}
	for inst := range stage.BookTargetParagraphShapes {
		if stage.BookStage != nil {
			modified = stage.BookStage.CleanPointer(&inst.Paragraph) || modified
		}
	}
	for inst := range stage.CaptureConceptShapes {
		if stage.CaptureStage != nil {
			modified = stage.CaptureStage.CleanPointer(&inst.Concept) || modified
		}
	}
	for inst := range stage.CaptureConcernShapes {
		if stage.CaptureStage != nil {
			modified = stage.CaptureStage.CleanPointer(&inst.Concern) || modified
		}
	}
	for inst := range stage.CaptureDeliverableShapes {
		if stage.CaptureStage != nil {
			modified = stage.CaptureStage.CleanPointer(&inst.Deliverable) || modified
		}
	}
	for inst := range stage.CaptureDiagramShapes {
		if stage.CaptureStage != nil {
			modified = stage.CaptureStage.CleanPointer(&inst.Diagram) || modified
		}
	}
	for inst := range stage.CaptureNoteShapes {
		if stage.CaptureStage != nil {
			modified = stage.CaptureStage.CleanPointer(&inst.Note) || modified
		}
	}
	for inst := range stage.CaptureRequirementShapes {
		if stage.CaptureStage != nil {
			modified = stage.CaptureStage.CleanPointer(&inst.Requirement) || modified
		}
	}
	for inst := range stage.CaptureStakeholderShapes {
		if stage.CaptureStage != nil {
			modified = stage.CaptureStage.CleanPointer(&inst.Stakeholder) || modified
		}
	}
	for inst := range stage.CaptureViewShapes {
		if stage.CaptureStage != nil {
			modified = stage.CaptureStage.CleanPointer(&inst.View) || modified
		}
	}
	for inst := range stage.ContentCorrespondences {
		if stage.CaptureStage != nil {
			modified = stage.CaptureStage.CleanSlice(&inst.CaptureStakeholders) || modified
		}
		if stage.CaptureStage != nil {
			modified = stage.CaptureStage.CleanSlice(&inst.CaptureConcerns) || modified
		}
		if stage.CaptureStage != nil {
			modified = stage.CaptureStage.CleanSlice(&inst.CaptureDeliverables) || modified
		}
		if stage.CaptureStage != nil {
			modified = stage.CaptureStage.CleanSlice(&inst.CaptureRequirements) || modified
		}
		if stage.CaptureStage != nil {
			modified = stage.CaptureStage.CleanSlice(&inst.CaptureViews) || modified
		}
		if stage.CaptureStage != nil {
			modified = stage.CaptureStage.CleanSlice(&inst.CaptureConcepts) || modified
		}
		if stage.CaptureStage != nil {
			modified = stage.CaptureStage.CleanSlice(&inst.CaptureNotes) || modified
		}
		if stage.BookStage != nil {
			modified = stage.BookStage.CleanSlice(&inst.TargetBooks) || modified
		}
		if stage.BookStage != nil {
			modified = stage.BookStage.CleanSlice(&inst.TargetChapters) || modified
		}
		if stage.BookStage != nil {
			modified = stage.BookStage.CleanSlice(&inst.TargetParagraphs) || modified
		}
	}
	for inst := range stage.DiagramCorrespondences {
		if stage.CaptureStage != nil {
			modified = stage.CaptureStage.CleanSlice(&inst.CaptureDiagrams) || modified
		}
		if stage.BookStage != nil {
			modified = stage.BookStage.CleanSlice(&inst.TargetImages) || modified
		}
		if stage.BookStage != nil {
			modified = stage.BookStage.CleanSlice(&inst.TargetChapters) || modified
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
