// new file
package models

import (
	"slices"
	"time"
)

func (stager *Stager) enforceVisibility() (needCommit bool) {
	for _, diagram := range stager.stage.GetInstancesSorted[*Diagram]() {
		visibleElements := make(map[AbstractType]struct{})

		collectVisibleElements(diagram.Deliverable_Shapes, visibleElements)
		collectVisibleElements(diagram.Concern_Shapes, visibleElements)
		collectVisibleElements(diagram.Note_Shapes, visibleElements)
		collectVisibleElements(diagram.Stakeholder_Shapes, visibleElements)
		collectVisibleElements(diagram.Requirement_Shapes, visibleElements)
		collectVisibleElements(diagram.View_Shapes, visibleElements)
		collectVisibleElements(diagram.Concept_Shapes, visibleElements)
		collectVisibleElements(diagram.Library_Shapes, visibleElements)

		needCommit = removeInvisibleShapes(stager, &diagram.DeliverableComposition_Shapes, visibleElements) || needCommit

		needCommit = removeInvisibleShapes(stager, &diagram.ConcernComposition_Shapes, visibleElements) || needCommit
		needCommit = removeInvisibleShapes(stager, &diagram.ConcernInputShapes, visibleElements) || needCommit
		needCommit = removeInvisibleShapes(stager, &diagram.ConcernOutputShapes, visibleElements) || needCommit

		needCommit = removeInvisibleShapes(stager, &diagram.NoteDeliverableShapes, visibleElements) || needCommit
		needCommit = removeInvisibleShapes(stager, &diagram.NoteTaskShapes, visibleElements) || needCommit
		needCommit = removeInvisibleShapes(stager, &diagram.NoteResourceShapes, visibleElements) || needCommit
		needCommit = removeInvisibleShapes(stager, &diagram.NoteViewShapes, visibleElements) || needCommit
		needCommit = removeInvisibleShapes(stager, &diagram.NoteConceptShapes, visibleElements) || needCommit

		needCommit = removeInvisibleShapes(stager, &diagram.ResourceComposition_Shapes, visibleElements) || needCommit
		needCommit = removeInvisibleShapes(stager, &diagram.StakeholderConcernShapes, visibleElements) || needCommit

		needCommit = removeInvisibleShapes(stager, &diagram.DeliverableViewShapes, visibleElements) || needCommit
		needCommit = removeInvisibleShapes(stager, &diagram.ViewConceptShapes, visibleElements) || needCommit
		needCommit = removeInvisibleShapes(stager, &diagram.RequirementConcernShapes, visibleElements) || needCommit
		needCommit = removeInvisibleShapes(stager, &diagram.RequirementViewShapes, visibleElements) || needCommit
		needCommit = removeInvisibleShapes(stager, &diagram.RequirementConceptShapes, visibleElements) || needCommit
		needCommit = removeInvisibleShapes(stager, &diagram.DeliverableConceptShapes, visibleElements) || needCommit
	}
	return
}

func collectVisibleElements[T ConcreteType](shapes []T, visibleElements map[AbstractType]struct{}) {
	for _, s := range shapes {
		if e := s.GetAbstractElement(); e != nil {
			visibleElements[e] = struct{}{}
		}
	}
}

func removeInvisibleShapes[T AssociationConcreteType](stager *Stager, shapes *[]T, visibleElements map[AbstractType]struct{}) (needCommit bool) {
	for i := range slices.Backward(*shapes) {
		shape := (*shapes)[i]
		start := shape.GetAbstractStartElement()
		end := shape.GetAbstractEndElement()

		_, startVisible := visibleElements[start]
		_, endVisible := visibleElements[end]

		if !startVisible || !endVisible {
			*shapes = slices.Delete(*shapes, i, i+1)
			shape.UnstageVoid(stager.stage)
			stager.probeForm.AddNotification(time.Now(), "Removed shape: "+shape.GetName())
			needCommit = true
		}
	}
	return
}
