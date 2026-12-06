package models

import (
	"fmt"
	"time"
)

func (stager *Stager) enforceShapeOrphans() (needCommit bool) {
	reachableContentCorrShapes := make(map[*ContentCorrespondenceShape]struct{})
	reachableDiagramCorrShapes := make(map[*DiagramCorrespondenceShape]struct{})

	reachableConceptSetShapes := make(map[*CaptureConceptSetShape]struct{})
	reachableStakeholderShapes := make(map[*CaptureStakeholderShape]struct{})
	reachableConcernShapes := make(map[*CaptureConcernShape]struct{})
	reachableDeliverableShapes := make(map[*CaptureDeliverableShape]struct{})
	reachableRequirementShapes := make(map[*CaptureRequirementShape]struct{})
	reachableViewShapes := make(map[*CaptureViewShape]struct{})
	reachableConceptShapes := make(map[*CaptureConceptShape]struct{})
	reachableNoteShapes := make(map[*CaptureNoteShape]struct{})
	reachableCaptureDiagShapes := make(map[*CaptureDiagramShape]struct{})

	reachableBookShapes := make(map[*BookTargetBookShape]struct{})
	reachableChapterShapes := make(map[*BookTargetChapterShape]struct{})
	reachableParagraphShapes := make(map[*BookTargetParagraphShape]struct{})
	reachableImageShapes := make(map[*BookTargetImageShape]struct{})

	for _, diagram := range stager.stage.GetInstancesSorted[*DiagramMmp]() {
		collectShapes(diagram.ContentCorrespondence_Shapes, reachableContentCorrShapes)
		collectShapes(diagram.DiagramCorrespondence_Shapes, reachableDiagramCorrShapes)

		collectShapes(diagram.CaptureConceptSet_Shapes, reachableConceptSetShapes)
		collectShapes(diagram.CaptureStakeholder_Shapes, reachableStakeholderShapes)
		collectShapes(diagram.CaptureConcern_Shapes, reachableConcernShapes)
		collectShapes(diagram.CaptureDeliverable_Shapes, reachableDeliverableShapes)
		collectShapes(diagram.CaptureRequirement_Shapes, reachableRequirementShapes)
		collectShapes(diagram.CaptureView_Shapes, reachableViewShapes)
		collectShapes(diagram.CaptureConcept_Shapes, reachableConceptShapes)
		collectShapes(diagram.CaptureNote_Shapes, reachableNoteShapes)
		collectShapes(diagram.CaptureDiagram_Shapes, reachableCaptureDiagShapes)

		collectShapes(diagram.BookTargetBook_Shapes, reachableBookShapes)
		collectShapes(diagram.BookTargetChapter_Shapes, reachableChapterShapes)
		collectShapes(diagram.BookTargetParagraph_Shapes, reachableParagraphShapes)
		collectShapes(diagram.BookTargetImage_Shapes, reachableImageShapes)
	}

	needCommit = unstageUnreachableOrphans(stager, reachableContentCorrShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableDiagramCorrShapes) || needCommit

	needCommit = unstageUnreachableOrphans(stager, reachableConceptSetShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableStakeholderShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableConcernShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableDeliverableShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableRequirementShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableViewShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableConceptShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableNoteShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableCaptureDiagShapes) || needCommit

	needCommit = unstageUnreachableOrphans(stager, reachableBookShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableChapterShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableParagraphShapes) || needCommit
	needCommit = unstageUnreachableOrphans(stager, reachableImageShapes) || needCommit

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
