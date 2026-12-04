package models

import (
	"fmt"
	"time"
)

func (stager *Stager) enforceShapeOrphans() (needCommit bool) {
	// 1. collect all shapes that are attached to a diagram
	reachableProductShapes := make(map[*ProductShape]struct{})
	reachableProductCompositionShapes := make(map[*ProductCompositionShape]struct{})
	reachableProductReferenceShapes := make(map[*ProductReferenceShape]struct{})
	reachableTaskShapes := make(map[*TaskShape]struct{})
	reachableTaskGroupShapes := make(map[*TaskGroupShape]struct{})
	reachableTaskCompositionShapes := make(map[*TaskCompositionShape]struct{})
	reachableTaskInputShapes := make(map[*TaskInputShape]struct{})
	reachableTaskOutputShapes := make(map[*TaskOutputShape]struct{})
	reachableTaskPredecessorShapes := make(map[*TaskPredecessorShape]struct{})
	reachableNoteShapes := make(map[*NoteShape]struct{})
	reachableNoteProductShapes := make(map[*NoteProductShape]struct{})
	reachableNoteTaskShapes := make(map[*NoteTaskShape]struct{})
	reachableNoteResourceShapes := make(map[*NoteResourceShape]struct{})
	reachableResourceShapes := make(map[*ResourceShape]struct{})
	reachableResourceCompositionShapes := make(map[*ResourceCompositionShape]struct{})
	reachableResourceTaskShapes := make(map[*ResourceTaskShape]struct{})

	for _, diagram := range stager.stage.GetInstancesSorted[*Diagram]() {
		collectShapes(diagram.Product_Shapes, reachableProductShapes)
		collectShapes(diagram.ProductComposition_Shapes, reachableProductCompositionShapes)
		collectShapes(diagram.ProductReference_Shapes, reachableProductReferenceShapes)
		collectShapes(diagram.Task_Shapes, reachableTaskShapes)
		collectShapes(diagram.TaskGroupShapes, reachableTaskGroupShapes)
		collectShapes(diagram.TaskComposition_Shapes, reachableTaskCompositionShapes)
		collectShapes(diagram.TaskInputShapes, reachableTaskInputShapes)
		collectShapes(diagram.TaskOutputShapes, reachableTaskOutputShapes)
		collectShapes(diagram.TaskPredecessorShapes, reachableTaskPredecessorShapes)
		collectShapes(diagram.Note_Shapes, reachableNoteShapes)
		collectShapes(diagram.NoteProductShapes, reachableNoteProductShapes)
		collectShapes(diagram.NoteTaskShapes, reachableNoteTaskShapes)
		collectShapes(diagram.NoteResourceShapes, reachableNoteResourceShapes)
		collectShapes(diagram.Resource_Shapes, reachableResourceShapes)
		collectShapes(diagram.ResourceComposition_Shapes, reachableResourceCompositionShapes)
		collectShapes(diagram.ResourceTaskShapes, reachableResourceTaskShapes)
	}

	// 2. unstage shapes that are not attached to a diagram
	needCommit = unstageUnreachableOrphans(stager, reachableProductShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableProductCompositionShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableProductReferenceShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableTaskShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableTaskGroupShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableTaskCompositionShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableTaskInputShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableTaskOutputShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableTaskPredecessorShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableNoteShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableNoteProductShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableNoteTaskShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableNoteResourceShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableResourceShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableResourceCompositionShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableResourceTaskShapes) || needCommit

	if needCommit {
		// some slice of pointers might be not clean
		stager.stage.Clean()
	}

	return
}

func collectShapes[T comparable](shapes []T, reachable map[T]struct{}) {
	for _, shape := range shapes {
		reachable[shape] = struct{}{}
	}
}

func unstageUnreachableOrphans[T PointerToGongstruct](stager *Stager, reachable map[T]struct{}) (needCommit bool) {
	for _, object := range stager.stage.GetInstancesSorted[T]() {
		if _, ok := reachable[object]; !ok {
			object.UnstageVoid(stager.stage)
			needCommit = true
			if stager.probeForm != nil {
				stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Unstaging orphan shape object \"%s\" of type \"%s\"",
					object.GetName(), object.GongGetGongstructName()))
			}
		}
	}
	return
}
