package models

func copyConcreteShapes[T interface {
	ConcreteType
	GongCopy() GongstructIF
}](src []T, dst *[]T) {
	for _, s := range src {
		newShape := s.GongCopy().(T)
		if elem := s.GetAbstractElement(); elem != nil {
			newShape.SetAbstractElement(elem)
		}
		*dst = append(*dst, newShape)
	}
}

func copyAssociationShapes[T interface {
	AssociationConcreteType
	GongCopy() GongstructIF
}](src []T, dst *[]T) {
	for _, s := range src {
		newShape := s.GongCopy().(T)
		if start := s.GetAbstractStartElement(); start != nil {
			newShape.SetAbstractStartElement(start)
		}
		if end := s.GetAbstractEndElement(); end != nil {
			newShape.SetAbstractEndElement(end)
		}
		*dst = append(*dst, newShape)
	}
}

func onCopyDiagram(stager *Stager, diagram *Diagram) func() {
	return func() {
		newDiagram := new(Diagram)
		newDiagram.Name = diagram.Name + " copy"
		newDiagram.IsEditable_ = true

		library := stager.stage.Library_Diagrams_reverseMap[diagram]
		if library == nil {
			library = diagram.GetOwningLibrary()
		}
		if library == nil {
			library = stager.GetRootLibrary()
		}
		Append(&library.Diagrams, newDiagram)

		copyConcreteShapes(diagram.Deliverable_Shapes, &newDiagram.Deliverable_Shapes)
		copyAssociationShapes(diagram.DeliverableComposition_Shapes, &newDiagram.DeliverableComposition_Shapes)

		copyConcreteShapes(diagram.Concern_Shapes, &newDiagram.Concern_Shapes)
		copyAssociationShapes(diagram.ConcernComposition_Shapes, &newDiagram.ConcernComposition_Shapes)
		for _, s := range diagram.ConcernInputShapes {
			newShape := s.GongCopy().(*ConcernInputShape)
			newShape.Concern = s.Concern
			newShape.Deliverable = s.Deliverable
			newDiagram.ConcernInputShapes = append(newDiagram.ConcernInputShapes, newShape)
		}
		copyAssociationShapes(diagram.ConcernOutputShapes, &newDiagram.ConcernOutputShapes)

		copyConcreteShapes(diagram.Note_Shapes, &newDiagram.Note_Shapes)
		copyAssociationShapes(diagram.NoteDeliverableShapes, &newDiagram.NoteDeliverableShapes)
		copyAssociationShapes(diagram.NoteTaskShapes, &newDiagram.NoteTaskShapes)
		copyAssociationShapes(diagram.NoteResourceShapes, &newDiagram.NoteResourceShapes)
		copyAssociationShapes(diagram.NoteViewShapes, &newDiagram.NoteViewShapes)
		copyAssociationShapes(diagram.NoteConceptShapes, &newDiagram.NoteConceptShapes)

		copyConcreteShapes(diagram.Stakeholder_Shapes, &newDiagram.Stakeholder_Shapes)
		copyAssociationShapes(diagram.ResourceComposition_Shapes, &newDiagram.ResourceComposition_Shapes)
		copyAssociationShapes(diagram.StakeholderConcernShapes, &newDiagram.StakeholderConcernShapes)

		copyConcreteShapes(diagram.Requirement_Shapes, &newDiagram.Requirement_Shapes)
		copyAssociationShapes(diagram.RequirementConcernShapes, &newDiagram.RequirementConcernShapes)
		copyAssociationShapes(diagram.RequirementViewShapes, &newDiagram.RequirementViewShapes)
		copyAssociationShapes(diagram.RequirementConceptShapes, &newDiagram.RequirementConceptShapes)

		copyConcreteShapes(diagram.View_Shapes, &newDiagram.View_Shapes)
		copyAssociationShapes(diagram.DeliverableViewShapes, &newDiagram.DeliverableViewShapes)
		copyAssociationShapes(diagram.ViewConceptShapes, &newDiagram.ViewConceptShapes)

		copyConcreteShapes(diagram.Concept_Shapes, &newDiagram.Concept_Shapes)
		copyAssociationShapes(diagram.DeliverableConceptShapes, &newDiagram.DeliverableConceptShapes)

		copyConcreteShapes(diagram.Library_Shapes, &newDiagram.Library_Shapes)

		stager.stage.StageBranch(newDiagram)
		stager.stage.Commit()
	}
}
