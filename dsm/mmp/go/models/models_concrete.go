package models

import (
	book "github.com/fullstack-lang/gong/dsm/book/go/models"
	capture "github.com/fullstack-lang/gong/dsm/capture/go/models"
)

// ContentCorrespondenceShape is the concrete visual rectangle representing a ContentCorrespondence on DiagramMmp.
type ContentCorrespondenceShape struct {
	Name string

	ContentCorrespondence *ContentCorrespondence

	RectShape
	ConcreteTypeFields
}

func (s *ContentCorrespondenceShape) GetAbstractElement() AbstractType {
	if s.ContentCorrespondence == nil {
		return nil
	}
	return s.ContentCorrespondence
}

func (s *ContentCorrespondenceShape) SetAbstractElement(abstractElement AbstractType) {
	if abstractElement == nil {
		s.ContentCorrespondence = nil
		return
	}
	s.ContentCorrespondence = abstractElement.(*ContentCorrespondence)
}

var _ ConcreteType = (*ContentCorrespondenceShape)(nil)

// DiagramCorrespondenceShape is the concrete visual rectangle representing a DiagramCorrespondence on DiagramMmp.
type DiagramCorrespondenceShape struct {
	Name string

	DiagramCorrespondence *DiagramCorrespondence

	RectShape
	ConcreteTypeFields
}

func (s *DiagramCorrespondenceShape) GetAbstractElement() AbstractType {
	if s.DiagramCorrespondence == nil {
		return nil
	}
	return s.DiagramCorrespondence
}

func (s *DiagramCorrespondenceShape) SetAbstractElement(abstractElement AbstractType) {
	if abstractElement == nil {
		s.DiagramCorrespondence = nil
		return
	}
	s.DiagramCorrespondence = abstractElement.(*DiagramCorrespondence)
}

var _ ConcreteType = (*DiagramCorrespondenceShape)(nil)

// --- Capture Endpoint Shapes ---

type CaptureConceptSetShape struct {
	Name              string
	CaptureConceptSet *CaptureConceptSet
	RectShape
	ConcreteTypeFields
}

func (s *CaptureConceptSetShape) GetAbstractElement() AbstractType {
	if s.CaptureConceptSet == nil {
		return nil
	}
	return s.CaptureConceptSet
}

func (s *CaptureConceptSetShape) SetAbstractElement(abstractElement AbstractType) {
	if abstractElement == nil {
		s.CaptureConceptSet = nil
		return
	}
	s.CaptureConceptSet = abstractElement.(*CaptureConceptSet)
}

var _ ConcreteType = (*CaptureConceptSetShape)(nil)

type CaptureStakeholderShape struct {
	Name        string
	Stakeholder *capture.Stakeholder
	RectShape
	ConcreteTypeFields
}

func (s *CaptureStakeholderShape) GetAbstractElement() AbstractType { return nil }
func (s *CaptureStakeholderShape) SetAbstractElement(AbstractType)  {}

var _ ConcreteType = (*CaptureStakeholderShape)(nil)

type CaptureConcernShape struct {
	Name    string
	Concern *capture.Concern
	RectShape
	ConcreteTypeFields
}

func (s *CaptureConcernShape) GetAbstractElement() AbstractType { return nil }
func (s *CaptureConcernShape) SetAbstractElement(AbstractType)  {}

var _ ConcreteType = (*CaptureConcernShape)(nil)

type CaptureDeliverableShape struct {
	Name        string
	Deliverable *capture.Deliverable
	RectShape
	ConcreteTypeFields
}

func (s *CaptureDeliverableShape) GetAbstractElement() AbstractType { return nil }
func (s *CaptureDeliverableShape) SetAbstractElement(AbstractType)  {}

var _ ConcreteType = (*CaptureDeliverableShape)(nil)

type CaptureRequirementShape struct {
	Name        string
	Requirement *capture.Requirement
	RectShape
	ConcreteTypeFields
}

func (s *CaptureRequirementShape) GetAbstractElement() AbstractType { return nil }
func (s *CaptureRequirementShape) SetAbstractElement(AbstractType)  {}

var _ ConcreteType = (*CaptureRequirementShape)(nil)

type CaptureViewShape struct {
	Name string
	View *capture.View
	RectShape
	ConcreteTypeFields
}

func (s *CaptureViewShape) GetAbstractElement() AbstractType { return nil }
func (s *CaptureViewShape) SetAbstractElement(AbstractType)  {}

var _ ConcreteType = (*CaptureViewShape)(nil)

type CaptureConceptShape struct {
	Name    string
	Concept *capture.Concept
	RectShape
	ConcreteTypeFields
}

func (s *CaptureConceptShape) GetAbstractElement() AbstractType { return nil }
func (s *CaptureConceptShape) SetAbstractElement(AbstractType)  {}

var _ ConcreteType = (*CaptureConceptShape)(nil)

type CaptureNoteShape struct {
	Name string
	Note *capture.Note
	RectShape
	ConcreteTypeFields
}

func (s *CaptureNoteShape) GetAbstractElement() AbstractType { return nil }
func (s *CaptureNoteShape) SetAbstractElement(AbstractType)  {}

var _ ConcreteType = (*CaptureNoteShape)(nil)

type CaptureDiagramShape struct {
	Name    string
	Diagram *capture.Diagram
	RectShape
	ConcreteTypeFields
}

func (s *CaptureDiagramShape) GetAbstractElement() AbstractType { return nil }
func (s *CaptureDiagramShape) SetAbstractElement(AbstractType)  {}

var _ ConcreteType = (*CaptureDiagramShape)(nil)

// --- Book Endpoint Shapes ---

type BookTargetBookShape struct {
	Name string
	Book *book.Book
	RectShape
	ConcreteTypeFields
}

func (s *BookTargetBookShape) GetAbstractElement() AbstractType { return nil }
func (s *BookTargetBookShape) SetAbstractElement(AbstractType)  {}

var _ ConcreteType = (*BookTargetBookShape)(nil)

type BookTargetChapterShape struct {
	Name    string
	Chapter *book.Chapter
	RectShape
	ConcreteTypeFields
}

func (s *BookTargetChapterShape) GetAbstractElement() AbstractType { return nil }
func (s *BookTargetChapterShape) SetAbstractElement(AbstractType)  {}

var _ ConcreteType = (*BookTargetChapterShape)(nil)

type BookTargetParagraphShape struct {
	Name      string
	Paragraph *book.Paragraph
	RectShape
	ConcreteTypeFields
}

func (s *BookTargetParagraphShape) GetAbstractElement() AbstractType { return nil }
func (s *BookTargetParagraphShape) SetAbstractElement(AbstractType)  {}

var _ ConcreteType = (*BookTargetParagraphShape)(nil)

type BookTargetImageShape struct {
	Name  string
	Image *book.Image
	RectShape
	ConcreteTypeFields
}

func (s *BookTargetImageShape) GetAbstractElement() AbstractType { return nil }
func (s *BookTargetImageShape) SetAbstractElement(AbstractType)  {}

var _ ConcreteType = (*BookTargetImageShape)(nil)
